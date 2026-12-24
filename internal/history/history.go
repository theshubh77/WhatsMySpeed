package history

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/WhatsMySpeed/WhatsMySpeed/internal/network"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/speedtest"
)

const (
	historyVersion      = 1
	MaxHourlyBuckets    = 72
	MaxDailyBuckets     = 90
	MaxTestRuns         = 50
	defaultFlushEvery   = 30 * time.Second
	saveRenameMaxTries  = 8
	saveRenameRetryStep = 15 * time.Millisecond
)

// HourEntry stores aggregated traffic and peak speed for one local wall-clock hour.
type HourEntry struct {
	Key             string  `json:"key"`
	StartUnix       int64   `json:"start_unix"`
	Label           string  `json:"label"`
	DownloadBytes   uint64  `json:"download_bytes"`
	UploadBytes     uint64  `json:"upload_bytes"`
	PeakDownloadBps float64 `json:"peak_download_bps"`
	PeakUploadBps   float64 `json:"peak_upload_bps"`
	SampleSeconds   uint64  `json:"sample_seconds"`
}

// TotalBytes returns combined download and upload bytes for the hour.
func (h HourEntry) TotalBytes() uint64 {
	return h.DownloadBytes + h.UploadBytes
}

// DayEntry stores aggregated traffic and peak speed for one local calendar date.
type DayEntry struct {
	Date            string  `json:"date"`
	StartUnix       int64   `json:"start_unix"`
	DownloadBytes   uint64  `json:"download_bytes"`
	UploadBytes     uint64  `json:"upload_bytes"`
	PeakDownloadBps float64 `json:"peak_download_bps"`
	PeakUploadBps   float64 `json:"peak_upload_bps"`
	SampleSeconds   uint64  `json:"sample_seconds"`
}

// TotalBytes returns combined download and upload bytes for the day.
func (d DayEntry) TotalBytes() uint64 {
	return d.DownloadBytes + d.UploadBytes
}

// TestRunEntry stores the result and bytes transferred of one completed speed test.
type TestRunEntry struct {
	TimestampUnix int64   `json:"timestamp_unix"`
	Timestamp     string  `json:"timestamp"`
	PingMs        float64 `json:"ping_ms"`
	JitterMs      float64 `json:"jitter_ms"`
	DownloadMbps  float64 `json:"download_mbps"`
	UploadMbps    float64 `json:"upload_mbps"`
	DownloadBytes uint64  `json:"download_bytes"`
	UploadBytes   uint64  `json:"upload_bytes"`
	ServerLabel   string  `json:"server_label,omitempty"`
}

// HistorySnapshot is a thread-safe copy of tracked usage and speed test runs ordered newest-first.
type HistorySnapshot struct {
	Hours         []HourEntry
	Days          []DayEntry
	Tests         []TestRunEntry
	TodayDown     uint64
	TodayUp       uint64
	TodayPeakDown float64
	TodayPeakUp   float64
	Total72hDown  uint64
	Total72hUp    uint64
	Total90dDown  uint64
	Total90dUp    uint64
	BestTestDown  float64
	BestTestUp    float64
}

type persistedHistory struct {
	Version int            `json:"version"`
	Hours   []HourEntry    `json:"hours"`
	Days    []DayEntry     `json:"days"`
	Tests   []TestRunEntry `json:"tests"`
}

// Store records per-hour usage, per-day rollups, and completed speed test runs locally.
type Store struct {
	mu            sync.RWMutex
	saveMu        sync.Mutex
	path          string
	flushInterval time.Duration
	lastFlush     time.Time
	dirty         bool

	hoursByKey map[string]*HourEntry
	daysByDate map[string]*DayEntry
	tests      []TestRunEntry
}

// PathFromConfig returns the sibling history.json path alongside cfgPath, or "" when cfgPath is empty.
func PathFromConfig(cfgPath string) string {
	if cfgPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(cfgPath), "history.json")
}

// NewStore opens or initializes a Store backed by path. If path is empty, persistence is disabled.
// Missing files start cleanly with nil error; corrupt JSON files return a usable empty Store alongside the error.
func NewStore(path string) (*Store, error) {
	s := &Store{
		path:          path,
		flushInterval: defaultFlushEvery,
		hoursByKey:    make(map[string]*HourEntry),
		daysByDate:    make(map[string]*DayEntry),
	}
	if path == "" {
		return s, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return s, err
	}
	if len(data) == 0 {
		return s, nil
	}

	var raw persistedHistory
	if err := json.Unmarshal(data, &raw); err != nil {
		return s, err
	}

	for i := range raw.Hours {
		h := raw.Hours[i]
		if h.Key == "" {
			continue
		}
		if h.Label == "" && h.StartUnix > 0 {
			h.Label = time.Unix(h.StartUnix, 0).Format("15:04")
		}
		cp := h
		s.hoursByKey[h.Key] = &cp
	}
	for i := range raw.Days {
		d := raw.Days[i]
		if d.Date == "" {
			continue
		}
		cp := d
		s.daysByDate[d.Date] = &cp
	}
	for _, t := range raw.Tests {
		if t.TimestampUnix <= 0 && t.Timestamp == "" {
			continue
		}
		s.tests = append(s.tests, t)
	}

	s.pruneLocked()
	return s, nil
}

// localHourStart snaps t down to the start of its current local wall-clock hour,
// preserving non-integer timezone offsets such as +05:30 instead of truncating to UTC hours.
func localHourStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), 0, 0, 0, t.Location())
}

func localDayStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// RecordSample accumulates a 1-second network sample's byte deltas and peak throughput into hourly and daily buckets.
func (s *Store) RecordSample(sample network.SpeedSample) {
	s.RecordSampleWithDuration(sample, 1)
}

// RecordSampleWithDuration accumulates a network sample's byte deltas, peak throughput, and elapsed sample seconds into hourly and daily buckets.
func (s *Store) RecordSampleWithDuration(sample network.SpeedSample, seconds uint64) {
	if s == nil {
		return
	}
	if seconds == 0 {
		seconds = 1
	}
	hasActivity := sample.DownloadBytes > 0 ||
		sample.UploadBytes > 0 ||
		sample.DownloadBytesPerSec > 0 ||
		sample.UploadBytesPerSec > 0
	if !hasActivity {
		return
	}

	ts := sample.Timestamp
	if ts.IsZero() {
		ts = time.Now()
	}

	hourStart := localHourStart(ts)
	hourKey := hourStart.Format(time.RFC3339)
	dayStart := localDayStart(ts)
	dayKey := dayStart.Format("2006-01-02")

	downBps := sample.DownloadBytesPerSec
	if downBps < 0 {
		downBps = 0
	}
	upBps := sample.UploadBytesPerSec
	if upBps < 0 {
		upBps = 0
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	h, ok := s.hoursByKey[hourKey]
	if !ok {
		h = &HourEntry{
			Key:       hourKey,
			StartUnix: hourStart.Unix(),
			Label:     hourStart.Format("15:04"),
		}
		s.hoursByKey[hourKey] = h
	}
	h.DownloadBytes += sample.DownloadBytes
	h.UploadBytes += sample.UploadBytes
	if downBps > h.PeakDownloadBps {
		h.PeakDownloadBps = downBps
	}
	if upBps > h.PeakUploadBps {
		h.PeakUploadBps = upBps
	}
	h.SampleSeconds += seconds

	d, ok := s.daysByDate[dayKey]
	if !ok {
		d = &DayEntry{
			Date:      dayKey,
			StartUnix: dayStart.Unix(),
		}
		s.daysByDate[dayKey] = d
	}
	d.DownloadBytes += sample.DownloadBytes
	d.UploadBytes += sample.UploadBytes
	if downBps > d.PeakDownloadBps {
		d.PeakDownloadBps = downBps
	}
	if upBps > d.PeakUploadBps {
		d.PeakUploadBps = upBps
	}
	d.SampleSeconds += seconds

	s.pruneLocked()
	s.dirty = true
}

// RecordSpeedTest stores a completed speed test run. Incomplete or failed phases are ignored.
func (s *Store) RecordSpeedTest(at time.Time, p speedtest.Progress) {
	if s == nil || p.Phase != speedtest.PhaseDone {
		return
	}
	if at.IsZero() {
		at = time.Now()
	}

	var downBytes uint64
	if p.DownloadBytes > 0 {
		downBytes = uint64(p.DownloadBytes)
	}
	var upBytes uint64
	if p.UploadBytes > 0 {
		upBytes = uint64(p.UploadBytes)
	}

	entry := TestRunEntry{
		TimestampUnix: at.Unix(),
		Timestamp:     at.Format(time.RFC3339),
		PingMs:        p.PingMs,
		JitterMs:      p.JitterMs,
		DownloadMbps:  p.DownloadMbps,
		UploadMbps:    p.UploadMbps,
		DownloadBytes: downBytes,
		UploadBytes:   upBytes,
		ServerLabel:   p.ServerLabel,
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.tests = append(s.tests, entry)
	s.pruneLocked()
	s.dirty = true
}

// Clear deletes all stored hourly, daily, and speed test records and persists the empty state.
func (s *Store) Clear() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	s.hoursByKey = make(map[string]*HourEntry)
	s.daysByDate = make(map[string]*DayEntry)
	s.tests = nil
	s.dirty = true
	s.mu.Unlock()

	return s.Flush()
}

// Snapshot returns a point-in-time sorted copy of history metrics plus Today/Period/Best aggregates.
func (s *Store) Snapshot(now time.Time) HistorySnapshot {
	if s == nil {
		return HistorySnapshot{}
	}
	if now.IsZero() {
		now = time.Now()
	}
	todayKey := localDayStart(now).Format("2006-01-02")

	s.mu.RLock()
	defer s.mu.RUnlock()

	hours := s.sortedHoursLocked()
	days := s.sortedDaysLocked()
	tests := make([]TestRunEntry, len(s.tests))
	copy(tests, s.tests)
	sortTestsNewestFirst(tests)

	snap := HistorySnapshot{
		Hours: hours,
		Days:  days,
		Tests: tests,
	}

	if td, ok := s.daysByDate[todayKey]; ok {
		snap.TodayDown = td.DownloadBytes
		snap.TodayUp = td.UploadBytes
		snap.TodayPeakDown = td.PeakDownloadBps
		snap.TodayPeakUp = td.PeakUploadBps
	}

	for _, h := range hours {
		snap.Total72hDown += h.DownloadBytes
		snap.Total72hUp += h.UploadBytes
	}
	for _, d := range days {
		snap.Total90dDown += d.DownloadBytes
		snap.Total90dUp += d.UploadBytes
	}
	for _, t := range tests {
		if t.DownloadMbps > snap.BestTestDown {
			snap.BestTestDown = t.DownloadMbps
		}
		if t.UploadMbps > snap.BestTestUp {
			snap.BestTestUp = t.UploadMbps
		}
	}

	return snap
}

// FlushIfDue persists dirty changes only if at least flushInterval has elapsed since the previous flush.
func (s *Store) FlushIfDue(now time.Time) error {
	if s == nil {
		return nil
	}
	if now.IsZero() {
		now = time.Now()
	}

	s.mu.RLock()
	shouldFlush := s.dirty && s.path != "" && (s.lastFlush.IsZero() || now.Sub(s.lastFlush) >= s.flushInterval)
	s.mu.RUnlock()
	if !shouldFlush {
		return nil
	}
	return s.flushAt(now)
}

// Flush immediately writes any pending changes to disk.
func (s *Store) Flush() error {
	if s == nil {
		return nil
	}
	return s.flushAt(time.Now())
}

func (s *Store) flushAt(now time.Time) error {
	if s.path == "" {
		return nil
	}

	s.saveMu.Lock()
	defer s.saveMu.Unlock()

	s.mu.Lock()
	if !s.dirty {
		s.mu.Unlock()
		return nil
	}
	payload := persistedHistory{
		Version: historyVersion,
		Hours:   s.sortedHoursLocked(),
		Days:    s.sortedDaysLocked(),
		Tests:   append([]TestRunEntry(nil), s.tests...),
	}
	sortTestsNewestFirst(payload.Tests)
	s.dirty = false
	s.lastFlush = now
	s.mu.Unlock()

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		s.markDirty()
		return err
	}
	if err := writeAtomically(s.path, data); err != nil {
		s.markDirty()
		return err
	}
	return nil
}

func (s *Store) markDirty() {
	s.mu.Lock()
	s.dirty = true
	s.mu.Unlock()
}

func (s *Store) sortedHoursLocked() []HourEntry {
	out := make([]HourEntry, 0, len(s.hoursByKey))
	for _, h := range s.hoursByKey {
		out = append(out, *h)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].StartUnix != out[j].StartUnix {
			return out[i].StartUnix > out[j].StartUnix
		}
		return out[i].Key > out[j].Key
	})
	return out
}

func (s *Store) sortedDaysLocked() []DayEntry {
	out := make([]DayEntry, 0, len(s.daysByDate))
	for _, d := range s.daysByDate {
		out = append(out, *d)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].StartUnix != out[j].StartUnix {
			return out[i].StartUnix > out[j].StartUnix
		}
		return out[i].Date > out[j].Date
	})
	return out
}

func sortTestsNewestFirst(tests []TestRunEntry) {
	sort.SliceStable(tests, func(i, j int) bool {
		if tests[i].TimestampUnix != tests[j].TimestampUnix {
			return tests[i].TimestampUnix > tests[j].TimestampUnix
		}
		return tests[i].Timestamp > tests[j].Timestamp
	})
}

func (s *Store) pruneLocked() {
	if len(s.hoursByKey) > MaxHourlyBuckets {
		hours := s.sortedHoursLocked()
		for _, drop := range hours[MaxHourlyBuckets:] {
			delete(s.hoursByKey, drop.Key)
		}
	}
	if len(s.daysByDate) > MaxDailyBuckets {
		days := s.sortedDaysLocked()
		for _, drop := range days[MaxDailyBuckets:] {
			delete(s.daysByDate, drop.Date)
		}
	}
	if len(s.tests) > MaxTestRuns {
		sortTestsNewestFirst(s.tests)
		s.tests = s.tests[:MaxTestRuns]
	}
}

func writeAtomically(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, "history-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	var renameErr error
	for attempt := 0; attempt < saveRenameMaxTries; attempt++ {
		if err := os.Rename(tmpPath, path); err == nil {
			cleanupTmp = false
			return nil
		} else {
			renameErr = err
			time.Sleep(time.Duration(attempt+1) * saveRenameRetryStep)
		}
	}
	return renameErr
}
