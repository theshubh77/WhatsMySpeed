package history

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/WhatsMySpeed/WhatsMySpeed/internal/network"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/speedtest"
)

func TestPathFromConfig(t *testing.T) {
	if got := PathFromConfig(""); got != "" {
		t.Fatalf("PathFromConfig(\"\") = %q, want empty", got)
	}
	cfg := filepath.Join("C:", "Users", "alice", "AppData", "Roaming", "WhatsMySpeed", "config.json")
	want := filepath.Join("C:", "Users", "alice", "AppData", "Roaming", "WhatsMySpeed", "history.json")
	if got := PathFromConfig(cfg); got != want {
		t.Fatalf("PathFromConfig(%q) = %q, want %q", cfg, got, want)
	}
}

func TestRecordSampleHalfHourTimezoneAndRollover(t *testing.T) {
	ist := time.FixedZone("IST", 5*3600+1800)
	s, err := NewStore("")
	if err != nil {
		t.Fatal(err)
	}

	// Idle zero sample should not invent an active hour bucket.
	s.RecordSample(network.SpeedSample{
		Timestamp: time.Date(2026, 12, 7, 23, 10, 0, 0, ist),
	})
	snap0 := s.Snapshot(time.Date(2026, 12, 7, 23, 10, 0, 0, ist))
	if len(snap0.Hours) != 0 || len(snap0.Days) != 0 {
		t.Fatalf("expected zero buckets on idle sample, got hours=%d days=%d", len(snap0.Hours), len(snap0.Days))
	}

	// Two samples in the 23:00 IST wall-clock hour must share 23:00 local start, not UTC-aligned 22:30.
	t1 := time.Date(2026, 12, 7, 23, 15, 30, 0, ist)
	t2 := time.Date(2026, 12, 7, 23, 48, 0, 0, ist)
	t3 := time.Date(2026, 12, 8, 0, 5, 0, 0, ist)

	s.RecordSample(network.SpeedSample{
		Timestamp:           t1,
		DownloadBytes:       1000,
		UploadBytes:         400,
		DownloadBytesPerSec: 12000,
		UploadBytesPerSec:   3000,
	})
	s.RecordSample(network.SpeedSample{
		Timestamp:           t2,
		DownloadBytes:       2500,
		UploadBytes:         600,
		DownloadBytesPerSec: 8000,
		UploadBytesPerSec:   5000,
	})
	s.RecordSample(network.SpeedSample{
		Timestamp:           t3,
		DownloadBytes:       5000,
		UploadBytes:         2000,
		DownloadBytesPerSec: 50000,
		UploadBytesPerSec:   15000,
	})

	snapDay1 := s.Snapshot(t2)
	if len(snapDay1.Hours) != 2 {
		t.Fatalf("hours len = %d, want 2", len(snapDay1.Hours))
	}
	if snapDay1.Hours[0].Label != "00:00" || snapDay1.Hours[1].Label != "23:00" {
		t.Fatalf("unexpected hour labels newest-first: %q, %q", snapDay1.Hours[0].Label, snapDay1.Hours[1].Label)
	}
	wantKey23 := "2026-12-07T23:00:00+05:30"
	if snapDay1.Hours[1].Key != wantKey23 {
		t.Fatalf("hour 23 key = %q, want %q", snapDay1.Hours[1].Key, wantKey23)
	}
	if snapDay1.Hours[1].DownloadBytes != 3500 || snapDay1.Hours[1].UploadBytes != 1000 || snapDay1.Hours[1].SampleSeconds != 2 {
		t.Fatalf("unexpected 23:00 aggregates: %+v", snapDay1.Hours[1])
	}
	if snapDay1.Hours[1].PeakDownloadBps != 12000 || snapDay1.Hours[1].PeakUploadBps != 5000 {
		t.Fatalf("unexpected 23:00 peaks: %+v", snapDay1.Hours[1])
	}
	if snapDay1.TodayDown != 3500 || snapDay1.TodayUp != 1000 {
		t.Fatalf("Today on Dec 7 = down:%d up:%d, want 3500/1000", snapDay1.TodayDown, snapDay1.TodayUp)
	}
	if snapDay1.Total72hDown != 8500 || snapDay1.Total72hUp != 3000 {
		t.Fatalf("Total72h = down:%d up:%d, want 8500/3000", snapDay1.Total72hDown, snapDay1.Total72hUp)
	}

	snapDay2 := s.Snapshot(t3)
	if len(snapDay2.Days) != 2 {
		t.Fatalf("days len = %d, want 2", len(snapDay2.Days))
	}
	if snapDay2.Days[0].Date != "2026-12-08" || snapDay2.Days[1].Date != "2026-12-07" {
		t.Fatalf("unexpected day ordering: %q, %q", snapDay2.Days[0].Date, snapDay2.Days[1].Date)
	}
	if snapDay2.TodayDown != 5000 || snapDay2.TodayUp != 2000 || snapDay2.TodayPeakDown != 50000 {
		t.Fatalf("Today on Dec 8 = %+v", snapDay2)
	}
}

func TestRecordSpeedTestAndPruning(t *testing.T) {
	s, err := NewStore("")
	if err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	// Non-final phases must not be recorded.
	s.RecordSpeedTest(base, speedtest.Progress{Phase: speedtest.PhaseDownload, DownloadMbps: 999})
	s.RecordSpeedTest(base, speedtest.Progress{Phase: speedtest.PhaseError, Error: "net down"})
	s.RecordSpeedTest(base, speedtest.Progress{Phase: speedtest.PhaseCancelled})

	if got := len(s.Snapshot(base).Tests); got != 0 {
		t.Fatalf("expected 0 tests recorded for non-done phases, got %d", got)
	}

	// Insert 60 tests; retention cap is MaxTestRuns (50).
	for i := 0; i < 60; i++ {
		at := base.Add(time.Duration(i) * time.Minute)
		s.RecordSpeedTest(at, speedtest.Progress{
			Phase:         speedtest.PhaseDone,
			PingMs:        12.5,
			JitterMs:      1.8,
			DownloadMbps:  float64(100 + i),
			UploadMbps:    float64(50 + i),
			DownloadBytes: int64(1024 * 1024 * (i + 1)),
			UploadBytes:   int64(512 * 1024 * (i + 1)),
			ServerLabel:   "Cloudflare",
		})
	}

	// Insert 80 hours and 100 days to test bucket pruning.
	for i := 0; i < 80; i++ {
		s.RecordSample(network.SpeedSample{
			Timestamp:     base.Add(time.Duration(i) * time.Hour),
			DownloadBytes: 100,
			UploadBytes:   50,
		})
	}
	for i := 0; i < 100; i++ {
		s.RecordSample(network.SpeedSample{
			Timestamp:     base.AddDate(0, 0, i),
			DownloadBytes: 200,
			UploadBytes:   100,
		})
	}

	snap := s.Snapshot(base.AddDate(0, 0, 99))
	if len(snap.Tests) != MaxTestRuns {
		t.Fatalf("tests len = %d, want %d", len(snap.Tests), MaxTestRuns)
	}
	if snap.Tests[0].DownloadMbps != 159 || snap.BestTestDown != 159 || snap.BestTestUp != 109 {
		t.Fatalf("unexpected newest/best test: first=%+v best=(%.1f, %.1f)", snap.Tests[0], snap.BestTestDown, snap.BestTestUp)
	}
	if len(snap.Hours) != MaxHourlyBuckets {
		t.Fatalf("hours len = %d, want %d", len(snap.Hours), MaxHourlyBuckets)
	}
	if len(snap.Days) != MaxDailyBuckets {
		t.Fatalf("days len = %d, want %d", len(snap.Days), MaxDailyBuckets)
	}
}

func TestPersistenceThrottleFlushClearAndCorruptRecovery(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")

	s, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore missing file error = %v", err)
	}

	t0 := time.Date(2026, 12, 7, 14, 0, 0, 0, time.Local)
	s.RecordSample(network.SpeedSample{
		Timestamp:           t0,
		DownloadBytes:       4096,
		UploadBytes:         1024,
		DownloadBytesPerSec: 4096,
		UploadBytesPerSec:   1024,
	})
	s.RecordSpeedTest(t0.Add(time.Second), speedtest.Progress{
		Phase:         speedtest.PhaseDone,
		PingMs:        8.4,
		JitterMs:      1.2,
		DownloadMbps:  245.5,
		UploadMbps:    112.0,
		DownloadBytes: 30 * 1024 * 1024,
		UploadBytes:   14 * 1024 * 1024,
		ServerLabel:   "Cloudflare",
	})

	// First FlushIfDue flushes immediately because lastFlush is zero.
	if err := s.FlushIfDue(t0); err != nil {
		t.Fatalf("first FlushIfDue failed: %v", err)
	}

	// Second update within 10s should defer writing due to throttle.
	s.RecordSample(network.SpeedSample{
		Timestamp:     t0.Add(10 * time.Second),
		DownloadBytes: 2048,
	})
	if err := s.FlushIfDue(t0.Add(10 * time.Second)); err != nil {
		t.Fatalf("throttled FlushIfDue failed: %v", err)
	}

	reloadedMid, err := NewStore(path)
	if err != nil {
		t.Fatalf("reload mid failed: %v", err)
	}
	if got := reloadedMid.Snapshot(t0).TodayDown; got != 4096 {
		t.Fatalf("expected deferred write to stay 4096 on disk, got %d", got)
	}

	// After 30s interval elapses, FlushIfDue persists the second delta.
	if err := s.FlushIfDue(t0.Add(35 * time.Second)); err != nil {
		t.Fatalf("due FlushIfDue failed: %v", err)
	}
	reloaded, err := NewStore(path)
	if err != nil {
		t.Fatalf("reload after flush failed: %v", err)
	}
	snap := reloaded.Snapshot(t0)
	if snap.TodayDown != 6144 || snap.TodayUp != 1024 || len(snap.Tests) != 1 || snap.Tests[0].DownloadBytes != 30*1024*1024 {
		t.Fatalf("unexpected persisted snapshot: %+v", snap)
	}

	// Clear wipes in-memory and disk state cleanly.
	if err := reloaded.Clear(); err != nil {
		t.Fatalf("Clear failed: %v", err)
	}
	afterClear, err := NewStore(path)
	if err != nil {
		t.Fatalf("reload after Clear failed: %v", err)
	}
	cs := afterClear.Snapshot(t0)
	if len(cs.Hours) != 0 || len(cs.Days) != 0 || len(cs.Tests) != 0 {
		t.Fatalf("expected empty snapshot after Clear, got %+v", cs)
	}

	// Corrupt JSON returns usable empty Store alongside non-nil error.
	if err := os.WriteFile(path, []byte("{corrupt"), 0644); err != nil {
		t.Fatal(err)
	}
	recovered, err := NewStore(path)
	if err == nil {
		t.Fatal("expected error for corrupt JSON, got nil")
	}
	if recovered == nil {
		t.Fatal("expected non-nil usable Store on corrupt JSON")
	}
	recovered.RecordSample(network.SpeedSample{
		Timestamp:     t0,
		DownloadBytes: 512,
	})
	if err := recovered.Flush(); err != nil {
		t.Fatalf("recovered Flush failed: %v", err)
	}
}

func TestRecordSampleWithDurationTracksSampleSeconds(t *testing.T) {
	s, err := NewStore("")
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Date(2026, 12, 24, 14, 0, 0, 0, time.Local)
	s.RecordSampleWithDuration(network.SpeedSample{
		Timestamp:           t0,
		DownloadBytes:       5000,
		UploadBytes:         1000,
		DownloadBytesPerSec: 1000,
		UploadBytesPerSec:   200,
	}, 5)
	s.RecordSampleWithDuration(network.SpeedSample{
		Timestamp:           t0.Add(3 * time.Second),
		DownloadBytes:       3000,
		UploadBytes:         600,
		DownloadBytesPerSec: 1000,
		UploadBytesPerSec:   200,
	}, 3)
	// Zero duration falls back to 1 second.
	s.RecordSampleWithDuration(network.SpeedSample{
		Timestamp:     t0.Add(4 * time.Second),
		DownloadBytes: 500,
	}, 0)

	snap := s.Snapshot(t0.Add(4 * time.Second))
	if len(snap.Hours) != 1 || len(snap.Days) != 1 {
		t.Fatalf("expected 1 hour and 1 day bucket, got hours=%d days=%d", len(snap.Hours), len(snap.Days))
	}
	if snap.Hours[0].SampleSeconds != 9 || snap.Days[0].SampleSeconds != 9 {
		t.Fatalf("SampleSeconds = hour:%d day:%d, want 9/9", snap.Hours[0].SampleSeconds, snap.Days[0].SampleSeconds)
	}
	if snap.Hours[0].DownloadBytes != 8500 || snap.Hours[0].UploadBytes != 1600 {
		t.Fatalf("unexpected byte totals: %+v", snap.Hours[0])
	}
}
