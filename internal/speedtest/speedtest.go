// Package speedtest implements a multi-stream HTTP latency, download, and upload speed test.
package speedtest

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Phase represents the current stage of a speed test run.
type Phase string

const (
	PhaseIdle      Phase = "idle"
	PhasePing      Phase = "ping"
	PhasePause     Phase = "pause"
	PhaseDownload  Phase = "download"
	PhaseUpload    Phase = "upload"
	PhaseDone      Phase = "done"
	PhaseCancelled Phase = "cancelled"
	PhaseError     Phase = "error"
)

// Progress carries live metrics and completion percentage during a test run.
type Progress struct {
	Phase          Phase
	CompletedPhase Phase
	NextPhase      Phase
	Percent        int
	PingMs         float64
	JitterMs       float64
	DownloadMbps   float64
	UploadMbps     float64
	DownloadBytes  int64
	UploadBytes    int64
	Samples        []float64
	ServerLabel    string
	StatusText     string
	Error          string
}

// Options configures endpoints, stream concurrency, durations, and phase pauses.
type Options struct {
	BaseURL          string
	PingCount        int
	DownloadDuration time.Duration
	UploadDuration   time.Duration
	Streams          int
	DownloadBytes    int64
	UploadChunkBytes int64
	Warmup           time.Duration
	PhaseGap         time.Duration
	Client           *http.Client
}

// DefaultOptions returns industry-standard settings (8 pings, 8s down/up windows
// with a 2s TCP slow-start warmup exclusion, 1.5s inter-phase breather gaps,
// across 4 parallel streams) against Cloudflare Edge.
func DefaultOptions() Options {
	return Options{
		BaseURL:          "https://speed.cloudflare.com",
		PingCount:        8,
		DownloadDuration: 8 * time.Second,
		UploadDuration:   8 * time.Second,
		Streams:          4,
		DownloadBytes:    75_000_000,
		UploadChunkBytes: 24_000_000,
		Warmup:           2 * time.Second,
		PhaseGap:         1500 * time.Millisecond,
	}
}

func (o Options) withDefaults() Options {
	d := DefaultOptions()
	if o.BaseURL == "" {
		o.BaseURL = d.BaseURL
	}
	o.BaseURL = strings.TrimRight(o.BaseURL, "/")
	if o.PingCount <= 0 {
		o.PingCount = d.PingCount
	}
	if o.DownloadDuration <= 0 {
		o.DownloadDuration = d.DownloadDuration
	}
	if o.UploadDuration <= 0 {
		o.UploadDuration = d.UploadDuration
	}
	if o.Streams <= 0 {
		o.Streams = d.Streams
	}
	if o.DownloadBytes <= 0 {
		o.DownloadBytes = d.DownloadBytes
	}
	if o.UploadChunkBytes <= 0 {
		o.UploadChunkBytes = d.UploadChunkBytes
	}
	if o.Warmup < 0 {
		o.Warmup = 0
	}
	if o.PhaseGap < 0 {
		o.PhaseGap = 0
	} else if o.PhaseGap == 0 {
		o.PhaseGap = d.PhaseGap
	}
	if o.Client == nil {
		// Disable HTTP/2 multiplexing so concurrent worker streams use independent
		// parallel TCP connections instead of sharing one HTTP/2 flow-controlled socket.
		maxIdle := o.Streams * 4
		if maxIdle < 24 {
			maxIdle = 24
		}
		tr := &http.Transport{
			Proxy: resolveProxy,
			DialContext: (&net.Dialer{
				Timeout:   10 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 15 * time.Second,
			MaxIdleConns:          maxIdle,
			MaxIdleConnsPerHost:   maxIdle,
			IdleConnTimeout:       30 * time.Second,
			WriteBufferSize:       64 * 1024,
			ReadBufferSize:        64 * 1024,
			DisableCompression:    true,
			TLSNextProto:          make(map[string]func(authority string, c *tls.Conn) http.RoundTripper),
		}
		clientTimeout := 30 * time.Second
		if maxPhase := maxDuration(o.DownloadDuration, o.UploadDuration) + 15*time.Second; maxPhase > clientTimeout {
			clientTimeout = maxPhase
		}
		o.Client = &http.Client{
			Transport: tr,
			Timeout:   clientTimeout,
		}
	}
	return o
}

func maxDuration(a, b time.Duration) time.Duration {
	if a >= b {
		return a
	}
	return b
}

// Run executes Ping, multi-stream Download, and multi-stream Upload sequentially.
func Run(ctx context.Context, opts Options, onProgress func(Progress)) Progress {
	ownClient := opts.Client == nil
	opts = opts.withDefaults()
	if ownClient && opts.Client != nil {
		defer opts.Client.CloseIdleConnections()
	}
	emit := func(p Progress) {
		if onProgress != nil {
			onProgress(p)
		}
	}

	state := Progress{
		Phase:       PhasePing,
		Percent:     2,
		ServerLabel: "Cloudflare Edge",
		StatusText:  "Connecting & measuring latency...",
	}
	emit(state)

	pingMs, jitterMs, pop, err := measurePing(ctx, opts, func(step int, curMedian, curJitter float64) {
		state.Percent = 2 + (step*8)/opts.PingCount
		if curMedian > 0 {
			state.PingMs = curMedian
			state.JitterMs = curJitter
		}
		emit(state)
	})
	if pop != "" {
		state.ServerLabel = fmt.Sprintf("Cloudflare (%s)", pop)
	}
	if err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			state.Phase = PhaseCancelled
			state.StatusText = "Speed test cancelled"
			emit(state)
			return state
		}
		state.Phase = PhaseError
		state.Error = err.Error()
		state.StatusText = "Speed test failed"
		emit(state)
		return state
	}
	state.PingMs = pingMs
	state.JitterMs = jitterMs
	state.Percent = 10

	if opts.PhaseGap > 0 {
		state.Phase = PhasePause
		state.CompletedPhase = PhasePing
		state.NextPhase = PhaseDownload
		state.StatusText = "Starting download..."
		emit(state)
		if err := waitPhaseGap(ctx, opts.PhaseGap); err != nil {
			state.CompletedPhase = ""
			state.NextPhase = ""
			if errors.Is(ctx.Err(), context.Canceled) {
				state.Phase = PhaseCancelled
				state.StatusText = "Speed test cancelled"
			} else {
				state.Phase = PhaseError
				if ctx.Err() != nil {
					state.Error = ctx.Err().Error()
				} else {
					state.Error = err.Error()
				}
				state.StatusText = "Speed test failed"
			}
			emit(state)
			return state
		}
	}

	state.CompletedPhase = ""
	state.NextPhase = ""
	state.Phase = PhaseDownload
	state.StatusText = fmt.Sprintf("Testing download (%d streams)...", opts.Streams)
	emit(state)

	dlMbps, dlMoved, dlSamples, err := measureDownload(ctx, opts, func(frac float64, curMbps float64, curBytes int64, samples []float64) {
		state.Percent = 10 + int(frac*45.0)
		state.DownloadMbps = curMbps
		state.DownloadBytes = curBytes
		state.Samples = samples
		emit(state)
	})
	if err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			state.Phase = PhaseCancelled
			state.StatusText = "Speed test cancelled"
			emit(state)
			return state
		}
		state.Phase = PhaseError
		state.Error = err.Error()
		state.StatusText = "Download test failed"
		emit(state)
		return state
	}
	state.DownloadMbps = dlMbps
	state.DownloadBytes = dlMoved
	state.Samples = dlSamples
	state.Percent = 55

	if opts.PhaseGap > 0 {
		state.Phase = PhasePause
		state.CompletedPhase = PhaseDownload
		state.NextPhase = PhaseUpload
		state.StatusText = "Preparing upload..."
		emit(state)
		if err := waitPhaseGap(ctx, opts.PhaseGap); err != nil {
			state.CompletedPhase = ""
			state.NextPhase = ""
			if errors.Is(ctx.Err(), context.Canceled) {
				state.Phase = PhaseCancelled
				state.StatusText = "Speed test cancelled"
			} else {
				state.Phase = PhaseError
				if ctx.Err() != nil {
					state.Error = ctx.Err().Error()
				} else {
					state.Error = err.Error()
				}
				state.StatusText = "Speed test failed"
			}
			emit(state)
			return state
		}
	}

	state.CompletedPhase = ""
	state.NextPhase = ""
	state.Samples = nil
	state.Phase = PhaseUpload
	state.StatusText = fmt.Sprintf("Testing upload (%d streams)...", opts.Streams)
	emit(state)

	ulMbps, ulMoved, _, err := measureUpload(ctx, opts, func(frac float64, curMbps float64, curBytes int64, samples []float64) {
		state.Percent = 55 + int(frac*44.0)
		state.UploadMbps = curMbps
		state.UploadBytes = curBytes
		state.Samples = samples
		emit(state)
	})
	if err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			state.Phase = PhaseCancelled
			state.StatusText = "Speed test cancelled"
			emit(state)
			return state
		}
		state.Phase = PhaseError
		state.Error = err.Error()
		state.StatusText = "Upload test failed"
		emit(state)
		return state
	}

	state.UploadMbps = ulMbps
	state.UploadBytes = ulMoved
	if opts.PhaseGap > 0 {
		state.Phase = PhasePause
		state.CompletedPhase = PhaseUpload
		state.NextPhase = PhaseDone
		state.Percent = 99
		state.StatusText = "Finalizing results..."
		emit(state)
		if err := waitPhaseGap(ctx, opts.PhaseGap); err != nil {
			state.CompletedPhase = ""
			state.NextPhase = ""
			if errors.Is(ctx.Err(), context.Canceled) {
				state.Phase = PhaseCancelled
				state.StatusText = "Speed test cancelled"
			} else {
				state.Phase = PhaseError
				if ctx.Err() != nil {
					state.Error = ctx.Err().Error()
				} else {
					state.Error = err.Error()
				}
				state.StatusText = "Speed test failed"
			}
			emit(state)
			return state
		}
	}

	state.CompletedPhase = ""
	state.NextPhase = ""
	state.Samples = dlSamples
	state.Percent = 100
	state.Phase = PhaseDone
	state.StatusText = "Completed"
	emit(state)
	return state
}

func waitPhaseGap(ctx context.Context, gap time.Duration) error {
	if gap <= 0 {
		return nil
	}
	t := time.NewTimer(gap)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func parseCloudflarePOP(hdr http.Header) string {
	ray := hdr.Get("CF-RAY")
	if ray == "" {
		return ""
	}
	idx := strings.LastIndex(ray, "-")
	if idx < 0 || idx+1 >= len(ray) {
		return ""
	}
	return strings.TrimSpace(ray[idx+1:])
}

func applyRequestHeaders(req *http.Request, baseURL string) {
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Cache-Control", "no-store, no-cache")
	if strings.Contains(strings.ToLower(baseURL), "cloudflare.com") {
		req.Header.Set("Origin", "https://speed.cloudflare.com")
		req.Header.Set("Referer", "https://speed.cloudflare.com/")
	}
}

func measurePing(ctx context.Context, opts Options, onStep func(int, float64, float64)) (float64, float64, string, error) {
	url := fmt.Sprintf("%s/__down?bytes=0", opts.BaseURL)

	// Warm-up request establishes DNS + TCP + TLS session so pings measure true RTT.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, 0, "", err
	}
	applyRequestHeaders(req, opts.BaseURL)
	resp, err := opts.Client.Do(req)
	if err != nil {
		return 0, 0, "", err
	}
	pop := parseCloudflarePOP(resp.Header)
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode >= 400 {
		return 0, 0, pop, fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
	}

	samples := make([]float64, 0, opts.PingCount)
	coldRetries := 0
	for len(samples) < opts.PingCount {
		if ctx.Err() != nil {
			return 0, 0, pop, ctx.Err()
		}
		var connReused atomic.Bool
		trace := &httptrace.ClientTrace{
			GotConn: func(info httptrace.GotConnInfo) {
				connReused.Store(info.Reused)
			},
		}
		reqCtx := httptrace.WithClientTrace(ctx, trace)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
		if err != nil {
			return 0, 0, pop, err
		}
		applyRequestHeaders(req, opts.BaseURL)
		t0 := time.Now()
		resp, err := opts.Client.Do(req)
		if err != nil {
			return 0, 0, pop, err
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode >= 400 {
			return 0, 0, pop, fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
		}
		// Skip occasional TCP+TLS reconnect handshake spikes when measuring RTT.
		if !connReused.Load() && coldRetries < 2 {
			coldRetries++
			continue
		}
		rttMs := float64(time.Since(t0).Microseconds()) / 1000.0
		samples = append(samples, rttMs)
		if onStep != nil {
			onStep(len(samples), medianFloat64(samples), computeJitterMs(samples))
		}
	}

	return medianFloat64(samples), computeJitterMs(samples), pop, nil
}

func computeJitterMs(vals []float64) float64 {
	if len(vals) < 2 {
		return 0
	}
	var sumDiff float64
	for i := 1; i < len(vals); i++ {
		d := vals[i] - vals[i-1]
		if d < 0 {
			d = -d
		}
		sumDiff += d
	}
	return sumDiff / float64(len(vals)-1)
}

func medianFloat64(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	cp := append([]float64(nil), vals...)
	sort.Float64s(cp)
	mid := len(cp) / 2
	if len(cp)%2 == 1 {
		return cp[mid]
	}
	return (cp[mid-1] + cp[mid]) / 2.0
}

type errBox struct {
	err error
}

type phaseByteCounter struct {
	mu             sync.Mutex
	total          int64
	warmupDone     bool
	warmupSnapshot int64
	rollbackSeq    uint64
	extTotal       *atomic.Int64 // optional bridge for unit tests using *atomic.Int64
}

func (c *phaseByteCounter) add(n int64) (preWarmup bool) {
	c.mu.Lock()
	if c.extTotal != nil {
		c.total = c.extTotal.Add(n)
	} else {
		c.total += n
	}
	preWarmup = !c.warmupDone
	c.mu.Unlock()
	return preWarmup
}

func (c *phaseByteCounter) rollback(preWarmup, postWarmup int64) {
	delta := preWarmup + postWarmup
	if delta <= 0 {
		return
	}
	c.mu.Lock()
	if c.extTotal != nil {
		c.total = c.extTotal.Load()
	}
	c.total -= delta
	if c.total < 0 {
		c.total = 0
	}
	if c.extTotal != nil {
		c.extTotal.Store(c.total)
	}
	if c.warmupDone && preWarmup > 0 {
		c.warmupSnapshot -= preWarmup
		if c.warmupSnapshot < 0 {
			c.warmupSnapshot = 0
		}
	}
	if c.warmupSnapshot > c.total {
		c.warmupSnapshot = c.total
	}
	c.rollbackSeq++
	c.mu.Unlock()
}

func (c *phaseByteCounter) markWarmupDone() int64 {
	c.mu.Lock()
	if !c.warmupDone {
		c.warmupDone = true
		if c.extTotal != nil {
			c.total = c.extTotal.Load()
		}
		c.warmupSnapshot = c.total
	}
	snap := c.warmupSnapshot
	c.mu.Unlock()
	return snap
}

func (c *phaseByteCounter) snapshot() (total, warmupBaseline int64, warmupDone bool) {
	total, warmupBaseline, warmupDone, _ = c.snapshotWithRollbackSeq()
	return total, warmupBaseline, warmupDone
}

func (c *phaseByteCounter) snapshotWithRollbackSeq() (total, warmupBaseline int64, warmupDone bool, rollbackSeq uint64) {
	c.mu.Lock()
	if c.extTotal != nil {
		c.total = c.extTotal.Load()
	}
	total = c.total
	warmupBaseline = c.warmupSnapshot
	warmupDone = c.warmupDone
	rollbackSeq = c.rollbackSeq
	c.mu.Unlock()
	return total, warmupBaseline, warmupDone, rollbackSeq
}

func (c *phaseByteCounter) load() int64 {
	c.mu.Lock()
	if c.extTotal != nil {
		c.total = c.extTotal.Load()
	}
	v := c.total
	c.mu.Unlock()
	return v
}

func runMultiStreamPhase(
	ctx context.Context,
	dur time.Duration,
	warmup time.Duration,
	baseStreams int,
	emptyErrMsg string,
	onUpdate func(frac, mbps float64, movedBytes int64, samples []float64),
	workerFn func(phaseCtx context.Context, counter *phaseByteCounter, stagger time.Duration) error,
) (float64, int64, []float64, error) {
	phaseCtx, cancel := context.WithTimeout(ctx, dur)
	defer cancel()

	var counter phaseByteCounter
	var activeWorkers atomic.Int32
	var totalSpawned atomic.Int32
	var errorExits atomic.Int32
	var abortedEarly atomic.Bool
	var firstErr atomic.Pointer[errBox]
	var wg sync.WaitGroup

	spawnWorker := func(stagger time.Duration) {
		totalSpawned.Add(1)
		activeWorkers.Add(1)
		wg.Add(1)
		go func() {
			defer func() {
				if activeWorkers.Add(-1) == 0 {
					if errorExits.Load() == totalSpawned.Load() && phaseCtx.Err() == nil {
						abortedEarly.Store(true)
					}
					cancel()
				}
				wg.Done()
			}()
			if err := workerFn(phaseCtx, &counter, stagger); err != nil {
				errorExits.Add(1)
				firstErr.CompareAndSwap(nil, &errBox{err: err})
			}
		}()
	}

	for i := 0; i < baseStreams; i++ {
		spawnWorker(time.Duration(i) * 40 * time.Millisecond)
	}

	// Scale parallel TCP connections automatically on multi-Gigabit links while leaving
	// slower connections on 4 streams to avoid bufferbloat and rate-limit pressure.
	var onScale func(elapsed time.Duration, mbps float64)
	if baseStreams >= 4 {
		var stage atomic.Int32
		onScale = func(elapsed time.Duration, mbps float64) {
			if phaseCtx.Err() != nil {
				return
			}
			if elapsed >= 500*time.Millisecond && mbps >= 400 && stage.CompareAndSwap(0, 1) {
				for i := 0; i < 4; i++ {
					spawnWorker(0)
				}
			}
			if elapsed >= 900*time.Millisecond && mbps >= 2000 && stage.CompareAndSwap(1, 2) {
				for i := 0; i < 4; i++ {
					spawnWorker(0)
				}
			}
		}
	}

	finalMbps, samples := trackThroughputWithScale(phaseCtx, dur, warmup, &counter, onUpdate, onScale, wg.Wait)
	moved := counter.load()

	if ctx.Err() != nil {
		return finalMbps, moved, samples, ctx.Err()
	}
	if moved == 0 || abortedEarly.Load() {
		if box := firstErr.Load(); box != nil && box.err != nil {
			return 0, moved, nil, box.err
		}
		return 0, moved, nil, errors.New(emptyErrMsg)
	}
	return finalMbps, moved, samples, nil
}

func measureDownload(ctx context.Context, opts Options, onUpdate func(frac, mbps float64, movedBytes int64, samples []float64)) (float64, int64, []float64, error) {
	url := fmt.Sprintf("%s/__down?bytes=%d", opts.BaseURL, opts.DownloadBytes)
	return runMultiStreamPhase(
		ctx,
		opts.DownloadDuration,
		opts.Warmup,
		opts.Streams,
		"no download bytes received",
		onUpdate,
		func(phaseCtx context.Context, counter *phaseByteCounter, stagger time.Duration) error {
			if stagger > 0 {
				if err := waitPhaseGap(phaseCtx, stagger); err != nil {
					return nil
				}
			}
			buf := make([]byte, 64*1024)
			rateRetries := 0
			transientRetries := 0
			emptyResponses := 0
			hadSuccess := false
			for phaseCtx.Err() == nil {
				req, err := http.NewRequestWithContext(phaseCtx, http.MethodGet, url, nil)
				if err != nil {
					return err
				}
				applyRequestHeaders(req, opts.BaseURL)
				resp, err := opts.Client.Do(req)
				if err != nil {
					if phaseCtx.Err() != nil {
						return nil
					}
					if hadSuccess && transientRetries < 2 {
						transientRetries++
						if waitErr := waitPhaseGap(phaseCtx, 50*time.Millisecond); waitErr != nil {
							return nil
						}
						continue
					}
					return err
				}
				if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable {
					_ = resp.Body.Close()
					if rateRetries < 2 {
						rateRetries++
						if err := waitPhaseGap(phaseCtx, time.Duration(rateRetries)*400*time.Millisecond); err != nil {
							return nil
						}
						continue
					}
					return fmt.Errorf("download HTTP %d", resp.StatusCode)
				}
				if resp.StatusCode >= 400 {
					_ = resp.Body.Close()
					return fmt.Errorf("download HTTP %d", resp.StatusCode)
				}
				rateRetries = 0
				var respBytes int64
				var readErr error
				for {
					n, rErr := resp.Body.Read(buf)
					if n > 0 {
						hadSuccess = true
						respBytes += int64(n)
						counter.add(int64(n))
					}
					if rErr != nil {
						readErr = rErr
						break
					}
				}
				_ = resp.Body.Close()
				if readErr != nil && !errors.Is(readErr, io.EOF) {
					if phaseCtx.Err() != nil {
						return nil
					}
					if transientRetries < 2 {
						transientRetries++
						if waitErr := waitPhaseGap(phaseCtx, 50*time.Millisecond); waitErr != nil {
							return nil
						}
						continue
					}
					return readErr
				}
				if respBytes == 0 {
					emptyResponses++
					if emptyResponses >= 3 {
						return nil
					}
					if waitErr := waitPhaseGap(phaseCtx, 50*time.Millisecond); waitErr != nil {
						return nil
					}
					continue
				}
				emptyResponses = 0
				transientRetries = 0
			}
			return nil
		},
	)
}

const uploadPatternChunkSize = 64 * 1024

var (
	uploadPatternOnce  sync.Once
	uploadPatternChunk []byte
)

func getUploadPatternChunk() []byte {
	uploadPatternOnce.Do(func() {
		buf := make([]byte, uploadPatternChunkSize)
		// Deterministic incompressible pattern so proxies/WAN/VPN compression cannot inflate speeds.
		state := uint32(0x6d2b79f5)
		for i := range buf {
			state ^= state << 13
			state ^= state >> 17
			state ^= state << 5
			buf[i] = byte(state >> 24)
		}
		uploadPatternChunk = buf
	})
	return uploadPatternChunk
}

var errUploadAborted = errors.New("upload body aborted")

type uploadPayloadReader struct {
	mu              sync.Mutex
	remaining       int64
	offset          int
	preWarmupBytes  int64
	postWarmupBytes int64
	rolledBack      bool
	counter         *phaseByteCounter
}

func (r *uploadPayloadReader) Read(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.rolledBack {
		return 0, errUploadAborted
	}
	if r.remaining <= 0 {
		return 0, io.EOF
	}
	n := len(p)
	if int64(n) > r.remaining {
		n = int(r.remaining)
	}
	pattern := getUploadPatternChunk()
	written := 0
	for written < n {
		chunk := copy(p[written:n], pattern[r.offset:])
		r.offset = (r.offset + chunk) % len(pattern)
		written += chunk
	}
	r.remaining -= int64(n)
	if r.counter != nil {
		if r.counter.add(int64(n)) {
			r.preWarmupBytes += int64(n)
		} else {
			r.postWarmupBytes += int64(n)
		}
	} else {
		r.preWarmupBytes += int64(n)
	}
	return n, nil
}

// rollback subtracts this request's contributed bytes from counter at most once.
func (r *uploadPayloadReader) rollback() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.rolledBack {
		return
	}
	r.rolledBack = true
	if r.counter != nil {
		r.counter.rollback(r.preWarmupBytes, r.postWarmupBytes)
	}
	r.preWarmupBytes = 0
	r.postWarmupBytes = 0
}

func measureUpload(ctx context.Context, opts Options, onUpdate func(frac, mbps float64, movedBytes int64, samples []float64)) (float64, int64, []float64, error) {
	url := fmt.Sprintf("%s/__up", opts.BaseURL)
	return runMultiStreamPhase(
		ctx,
		opts.UploadDuration,
		opts.Warmup,
		opts.Streams,
		"no upload bytes transmitted",
		onUpdate,
		func(phaseCtx context.Context, counter *phaseByteCounter, stagger time.Duration) error {
			if stagger > 0 {
				if err := waitPhaseGap(phaseCtx, stagger); err != nil {
					return nil
				}
			}
			rateRetries := 0
			transientRetries := 0
			hadSuccess := false
			for phaseCtx.Err() == nil {
				body := &uploadPayloadReader{
					remaining: opts.UploadChunkBytes,
					counter:   counter,
				}
				req, err := http.NewRequestWithContext(phaseCtx, http.MethodPost, url, body)
				if err != nil {
					return err
				}
				applyRequestHeaders(req, opts.BaseURL)
				req.ContentLength = opts.UploadChunkBytes
				req.Header.Set("Content-Type", "application/octet-stream")
				resp, err := opts.Client.Do(req)
				if err != nil {
					if phaseCtx.Err() != nil && (errors.Is(phaseCtx.Err(), context.DeadlineExceeded) || errors.Is(err, phaseCtx.Err())) {
						return nil
					}
					body.rollback()
					if hadSuccess && transientRetries < 2 {
						transientRetries++
						if waitErr := waitPhaseGap(phaseCtx, 50*time.Millisecond); waitErr != nil {
							return nil
						}
						continue
					}
					return err
				}
				if resp.StatusCode >= 400 {
					body.rollback()
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
				if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable {
					if rateRetries < 2 {
						rateRetries++
						if err := waitPhaseGap(phaseCtx, time.Duration(rateRetries)*400*time.Millisecond); err != nil {
							return nil
						}
						continue
					}
					return fmt.Errorf("upload HTTP %d", resp.StatusCode)
				}
				if resp.StatusCode >= 400 {
					return fmt.Errorf("upload HTTP %d", resp.StatusCode)
				}
				hadSuccess = true
				rateRetries = 0
			}
			return nil
		},
	)
}

func trackThroughput(
	phaseCtx context.Context,
	totalDur time.Duration,
	warmup time.Duration,
	totalBytes *atomic.Int64,
	onUpdate func(frac, mbps float64, samples []float64),
) (float64, []float64) {
	var wrapped func(frac, mbps float64, movedBytes int64, samples []float64)
	if onUpdate != nil {
		wrapped = func(frac, mbps float64, _ int64, samples []float64) {
			onUpdate(frac, mbps, samples)
		}
	}
	return trackThroughputWithScale(phaseCtx, totalDur, warmup, &phaseByteCounter{extTotal: totalBytes}, wrapped, nil, nil)
}

func trackThroughputWithScale(
	phaseCtx context.Context,
	totalDur time.Duration,
	warmup time.Duration,
	counter *phaseByteCounter,
	onUpdate func(frac, mbps float64, movedBytes int64, samples []float64),
	onScale func(elapsed time.Duration, mbps float64),
	waitWorkers func(),
) (float64, []float64) {
	start := time.Now()
	prevTickTime := start
	var prevTickBytes int64
	var lastRollbackSeq uint64
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()

	var warmupDone bool
	var warmupTime time.Time
	var emaMbps float64
	var waveform []float64

	minPostWarmupDt := 0.50
	if rem := totalDur.Seconds() - warmup.Seconds(); rem > 0 && rem*0.4 < minPostWarmupDt {
		minPostWarmupDt = rem * 0.4
		if minPostWarmupDt < 0.10 {
			minPostWarmupDt = 0.10
		}
	}

	avgMbps := func(now time.Time) (mbps float64, curBytes int64, baseBytes int64, rbSeq uint64) {
		elapsed := now.Sub(start)
		if warmup > 0 && !warmupDone && elapsed >= warmup {
			warmupDone = true
			counter.markWarmupDone()
			warmupTime = now
		}
		curBytes, baseBytes, _, rbSeq = counter.snapshotWithRollbackSeq()
		if warmupDone {
			dt := now.Sub(warmupTime).Seconds()
			if dt >= minPostWarmupDt {
				delta := curBytes - baseBytes
				if delta < 0 {
					delta = 0
				}
				return float64(delta) * 8.0 / 1_000_000.0 / dt, curBytes, baseBytes, rbSeq
			}
		}
		dt := elapsed.Seconds()
		if dt <= 0 {
			return 0, curBytes, baseBytes, rbSeq
		}
		return float64(curBytes) * 8.0 / 1_000_000.0 / dt, curBytes, baseBytes, rbSeq
	}

	for {
		select {
		case <-phaseCtx.Done():
			endTime := time.Now()
			if waitWorkers != nil {
				waitWorkers()
			}
			finalVal, curBytes, _, _ := avgMbps(endTime)
			wfCopy := append([]float64(nil), waveform...)
			if onUpdate != nil {
				onUpdate(1.0, finalVal, curBytes, wfCopy)
			}
			return finalVal, wfCopy
		case now := <-ticker.C:
			curBytes, _, _, rbSeq := counter.snapshotWithRollbackSeq()
			rolledBack := rbSeq != lastRollbackSeq
			if rolledBack {
				lastRollbackSeq = rbSeq
				emaMbps = 0
				prevTickBytes = curBytes
				prevTickTime = now
			}
			stepDt := now.Sub(prevTickTime).Seconds()
			var instMbps float64
			if !rolledBack && stepDt > 0.01 {
				dBytes := curBytes - prevTickBytes
				if dBytes < 0 {
					dBytes = 0
				}
				instMbps = float64(dBytes) * 8.0 / 1_000_000.0 / stepDt
				prevTickTime = now
				prevTickBytes = curBytes

				if emaMbps == 0 {
					emaMbps = instMbps
				} else {
					emaMbps = 0.25*instMbps + 0.75*emaMbps
				}
				waveform = append(waveform, emaMbps)
				if len(waveform) > 48 {
					waveform = waveform[len(waveform)-48:]
				}
			}

			steadyAvg, latestBytes, _, _ := avgMbps(now)
			curBytes = latestBytes

			displayMbps := steadyAvg
			if emaMbps > 0 && now.Sub(start) < warmup {
				displayMbps = emaMbps
			} else if steadyAvg > 0 && emaMbps > 0 {
				displayMbps = 0.20*emaMbps + 0.80*steadyAvg
			}

			if onScale != nil && !rolledBack {
				scaleMbps := steadyAvg
				if emaMbps > scaleMbps {
					scaleMbps = emaMbps
				}
				onScale(now.Sub(start), scaleMbps)
			}
			frac := now.Sub(start).Seconds() / totalDur.Seconds()
			if frac > 1.0 {
				frac = 1.0
			}
			if onUpdate != nil {
				wfCopy := append([]float64(nil), waveform...)
				onUpdate(frac, displayMbps, curBytes, wfCopy)
			}
		}
	}
}
