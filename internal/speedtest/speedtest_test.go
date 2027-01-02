package speedtest

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunAgainstLocalServer(t *testing.T) {
	payload := make([]byte, 512*1024)
	var upTotal atomic.Int64

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("CF-RAY", "8abc123-BOM")
		switch r.URL.Path {
		case "/__down":
			if r.URL.Query().Get("bytes") == "0" {
				time.Sleep(5 * time.Millisecond)
				w.WriteHeader(http.StatusOK)
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(payload)
		case "/__up":
			n, _ := io.Copy(io.Discard, r.Body)
			upTotal.Add(n)
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	var phases []Phase
	var pauseCount int
	res := Run(context.Background(), Options{
		BaseURL:          srv.URL,
		PingCount:        3,
		DownloadDuration: 450 * time.Millisecond,
		UploadDuration:   450 * time.Millisecond,
		Streams:          2,
		DownloadBytes:    int64(len(payload)),
		UploadChunkBytes: 128 * 1024,
		Warmup:           100 * time.Millisecond,
		PhaseGap:         60 * time.Millisecond,
		Client:           srv.Client(),
	}, func(p Progress) {
		phases = append(phases, p.Phase)
		if p.Phase == PhasePause {
			pauseCount++
		}
	})

	if res.Phase != PhaseDone {
		t.Fatalf("expected PhaseDone, got %s (err=%q)", res.Phase, res.Error)
	}
	if res.ServerLabel != "Cloudflare (BOM)" {
		t.Fatalf("unexpected server label: %q", res.ServerLabel)
	}
	if res.PingMs <= 0 {
		t.Fatalf("expected positive PingMs, got %v", res.PingMs)
	}
	if res.DownloadMbps <= 0 || res.DownloadBytes <= 0 {
		t.Fatalf("expected positive DownloadMbps and downloaded bytes, got %v (%d bytes)", res.DownloadMbps, res.DownloadBytes)
	}
	if res.UploadMbps <= 0 || upTotal.Load() == 0 || res.UploadBytes <= 0 {
		t.Fatalf("expected positive UploadMbps and uploaded bytes, got %v (srv=%d progress=%d bytes)", res.UploadMbps, upTotal.Load(), res.UploadBytes)
	}
	if res.Percent != 100 {
		t.Fatalf("expected 100%% completion, got %d%%", res.Percent)
	}
	if pauseCount < 2 {
		t.Fatalf("expected PhasePause transitions between stages, got %d (phases=%v)", pauseCount, phases)
	}
	if len(res.Samples) == 0 {
		t.Fatal("expected non-empty throughput samples for live waveform")
	}
	if len(phases) < 6 {
		t.Fatalf("expected multiple progress updates, got %v", phases)
	}
}

func TestRunCancellation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(60 * time.Millisecond)
		cancel()
	}()

	res := Run(ctx, Options{
		BaseURL:          srv.URL,
		PingCount:        5,
		DownloadDuration: 2 * time.Second,
		UploadDuration:   2 * time.Second,
		Client:           srv.Client(),
	}, nil)

	if res.Phase != PhaseCancelled {
		t.Fatalf("expected PhaseCancelled, got %s (err=%q)", res.Phase, res.Error)
	}
}

func TestDefaultOptionsIndustryStandards(t *testing.T) {
	opts := DefaultOptions().withDefaults()
	if opts.PingCount < 8 {
		t.Fatalf("expected PingCount >= 8, got %d", opts.PingCount)
	}
	if opts.DownloadDuration < 8*time.Second {
		t.Fatalf("expected DownloadDuration >= 8s, got %v", opts.DownloadDuration)
	}
	if opts.UploadDuration < 8*time.Second {
		t.Fatalf("expected UploadDuration >= 8s, got %v", opts.UploadDuration)
	}
	if opts.Warmup < 1500*time.Millisecond || opts.Warmup >= opts.DownloadDuration {
		t.Fatalf("unexpected Warmup %v for duration %v", opts.Warmup, opts.DownloadDuration)
	}
	if opts.Streams < 4 {
		t.Fatalf("expected Streams >= 4, got %d", opts.Streams)
	}
	if opts.PhaseGap != 1500*time.Millisecond {
		t.Fatalf("expected PhaseGap == 1.5s, got %v", opts.PhaseGap)
	}
	if opts.DownloadBytes >= 100_000_000 {
		t.Fatalf("DownloadBytes %d exceeds Cloudflare <100MB request limit", opts.DownloadBytes)
	}
	if opts.UploadChunkBytes < 4_000_000 {
		t.Fatalf("expected UploadChunkBytes >= 4MB to avoid per-MB RTT stalls, got %d", opts.UploadChunkBytes)
	}
	tr, ok := opts.Client.Transport.(*http.Transport)
	if !ok || tr.TLSNextProto == nil || tr.Proxy == nil || !tr.DisableCompression || tr.MaxIdleConnsPerHost < 24 {
		t.Fatal("expected HTTP/2 disabled, proxy resolver, DisableCompression, and multi-Gig connection pool on default transport")
	}
}

func TestMeasureDownloadAbortsEarlyWhenAllStreamsFail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("bytes") == "0" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	start := time.Now()
	res := Run(context.Background(), Options{
		BaseURL:          srv.URL,
		PingCount:        2,
		DownloadDuration: 6 * time.Second,
		UploadDuration:   2 * time.Second,
		Streams:          2,
		PhaseGap:         -1,
		Client:           srv.Client(),
	}, nil)
	elapsed := time.Since(start)

	if res.Phase != PhaseError {
		t.Fatalf("expected PhaseError when all download streams fail, got %s", res.Phase)
	}
	if elapsed >= 2*time.Second {
		t.Fatalf("expected early abort (<2s), took %v", elapsed)
	}
}

func TestUploadPayloadReaderIncompressibleAndExactCount(t *testing.T) {
	var total phaseByteCounter
	const wantBytes int64 = 150_000
	r := &uploadPayloadReader{
		remaining: wantBytes,
		counter:   &total,
	}

	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("unexpected read error: %v", err)
	}
	if int64(len(got)) != wantBytes || total.load() != wantBytes {
		t.Fatalf("read %d bytes (counter=%d), want %d", len(got), total.load(), wantBytes)
	}

	// Ensure bytes are pseudo-random (not all zeros or single repeated byte).
	var seen [256]bool
	unique := 0
	for _, b := range got[:1024] {
		if !seen[b] {
			seen[b] = true
			unique++
		}
	}
	if unique < 200 {
		t.Fatalf("expected incompressible pseudo-random distribution, saw only %d unique bytes in 1KB", unique)
	}
}

func TestTrackThroughputWarmupAccuracy(t *testing.T) {
	// Stream exactly 1,000,000 bytes/sec (8.00 Mbps) across 900ms with 250ms warmup.
	var totalBytes atomic.Int64
	const targetBytesPerSec = 1_000_000.0
	const wantMbps = 8.0

	dur := 900 * time.Millisecond
	warmup := 250 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), dur)
	defer cancel()

	start := time.Now()
	go func() {
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		var fed int64
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				expected := int64(time.Since(start).Seconds() * targetBytesPerSec)
				if expected > fed {
					totalBytes.Add(expected - fed)
					fed = expected
				}
			}
		}
	}()

	gotMbps, _ := trackThroughput(ctx, dur, warmup, &totalBytes, nil)
	diff := gotMbps - wantMbps
	if diff < 0 {
		diff = -diff
	}
	if diff > wantMbps*0.10 {
		t.Fatalf("expected ~%.2f Mbps after warmup exclusion, got %.2f Mbps", wantMbps, gotMbps)
	}
}

func TestMeasureDownloadMidStreamTransientRetry(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/__down":
			if r.URL.Query().Get("bytes") == "0" {
				w.WriteHeader(http.StatusOK)
				return
			}
			n := hits.Add(1)
			w.Header().Set("Content-Length", "65536")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(make([]byte, 32768))
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			if n == 2 {
				// Simulate an abrupt mid-stream socket reset after partial bytes on request #2.
				if hj, ok := w.(http.Hijacker); ok {
					conn, _, err := hj.Hijack()
					if err == nil {
						_ = conn.Close()
						return
					}
				}
			}
			_, _ = w.Write(make([]byte, 32768))
		case "/__up":
			_, _ = io.Copy(io.Discard, r.Body)
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	res := Run(context.Background(), Options{
		BaseURL:          srv.URL,
		PingCount:        2,
		DownloadDuration: 450 * time.Millisecond,
		UploadDuration:   300 * time.Millisecond,
		Streams:          1,
		DownloadBytes:    65536,
		UploadChunkBytes: 32768,
		Warmup:           50 * time.Millisecond,
		PhaseGap:         -1,
		Client:           srv.Client(),
	}, nil)
	if res.Phase != PhaseDone || res.DownloadMbps <= 0 {
		t.Fatalf("expected Run to recover from transient mid-stream reset, got phase=%s err=%q mbps=%.2f", res.Phase, res.Error, res.DownloadMbps)
	}
}

func TestAdaptiveMultiGigStreamScaling(t *testing.T) {
	payload := make([]byte, 512*1024)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/__down":
			w.WriteHeader(http.StatusOK)
			if r.URL.Query().Get("bytes") == "0" {
				return
			}
			_, _ = w.Write(payload)
		case "/__up":
			_, _ = io.Copy(io.Discard, r.Body)
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	res := Run(context.Background(), Options{
		BaseURL:          srv.URL,
		PingCount:        2,
		DownloadDuration: 900 * time.Millisecond,
		UploadDuration:   900 * time.Millisecond,
		Streams:          4,
		DownloadBytes:    int64(len(payload)),
		UploadChunkBytes: int64(len(payload)),
		Warmup:           200 * time.Millisecond,
		PhaseGap:         -1,
		Client:           srv.Client(),
	}, nil)
	if res.Phase != PhaseDone || res.DownloadMbps < 400 || res.UploadMbps < 400 {
		t.Fatalf("expected adaptive loopback run to exceed 400 Mbps and finish cleanly, got %+v", res)
	}
}

func TestUploadPayloadReaderRollback(t *testing.T) {
	var total phaseByteCounter
	total.add(5000) // simulate bytes contributed by another stream

	r := &uploadPayloadReader{
		remaining: 64 * 1024,
		counter:   &total,
	}
	buf := make([]byte, 16*1024)
	n, err := r.Read(buf)
	if err != nil || n != len(buf) {
		t.Fatalf("Read() = (%d, %v), want (%d, nil)", n, err, len(buf))
	}
	if got := total.load(); got != 5000+int64(n) {
		t.Fatalf("counter after Read = %d, want %d", got, 5000+int64(n))
	}

	// Rollback must subtract only this reader's bytes and be idempotent.
	r.rollback()
	r.rollback()
	if got := total.load(); got != 5000 {
		t.Fatalf("counter after rollback = %d, want 5000", got)
	}

	// Subsequent reads after rollback must abort without mutating counter.
	n, err = r.Read(buf)
	if n != 0 || !errors.Is(err, errUploadAborted) {
		t.Fatalf("Read after rollback = (%d, %v), want (0, %v)", n, err, errUploadAborted)
	}
	if got := total.load(); got != 5000 {
		t.Fatalf("counter mutated after rollback: got %d, want 5000", got)
	}

	// Concurrent Read and rollback must leave no leaked bytes and stay race-free.
	t.Run("concurrent read and rollback", func(t *testing.T) {
		for i := 0; i < 64; i++ {
			var c phaseByteCounter
			c.add(1024)
			rd := &uploadPayloadReader{
				remaining: 1024 * 1024,
				counter:   &c,
			}
			var wg sync.WaitGroup
			wg.Add(2)
			go func() {
				defer wg.Done()
				tmp := make([]byte, 4096)
				for {
					if _, rErr := rd.Read(tmp); rErr != nil {
						return
					}
				}
			}()
			go func() {
				defer wg.Done()
				time.Sleep(time.Microsecond)
				rd.rollback()
			}()
			wg.Wait()
			if got := c.load(); got != 1024 {
				t.Fatalf("iteration %d: counter = %d, want 1024", i, got)
			}
		}
	})
}

func TestPhaseByteCounterWarmupRollbackPreservesHealthyStream(t *testing.T) {
	var c phaseByteCounter

	// Stream A sends 10 MB during warmup; Stream B has not started yet.
	streamA := &uploadPayloadReader{remaining: 10 * 1024 * 1024, counter: &c}
	if _, err := io.Copy(io.Discard, streamA); err != nil {
		t.Fatalf("streamA read failed: %v", err)
	}
	if snap := c.markWarmupDone(); snap != 10*1024*1024 {
		t.Fatalf("warmup snapshot = %d, want %d", snap, 10*1024*1024)
	}

	// Stream B successfully sends 6 MB after warmup ends.
	const healthyPostWarmup = 6 * 1024 * 1024
	streamB := &uploadPayloadReader{remaining: healthyPostWarmup, counter: &c}
	if _, err := io.Copy(io.Discard, streamB); err != nil {
		t.Fatalf("streamB read failed: %v", err)
	}

	// Stream A now fails and rolls back its pre-warmup 10 MB.
	// Stream B's 6 MB post-warmup delta must remain intact (not swallowed into warmupBaseline).
	streamA.rollback()
	total, warmupBase, done := c.snapshot()
	if !done || total != healthyPostWarmup || warmupBase != 0 || total-warmupBase != healthyPostWarmup {
		t.Fatalf("after warmup rollback: total=%d warmupBase=%d done=%v delta=%d, want total=%d warmupBase=0 delta=%d",
			total, warmupBase, done, total-warmupBase, healthyPostWarmup, healthyPostWarmup)
	}

	// A post-warmup failure (Stream C) rolls back only post-warmup bytes, keeping warmupBase intact.
	streamC := &uploadPayloadReader{remaining: 2 * 1024 * 1024, counter: &c}
	if _, err := io.Copy(io.Discard, streamC); err != nil {
		t.Fatalf("streamC read failed: %v", err)
	}
	streamC.rollback()
	total, warmupBase, _ = c.snapshot()
	if total != healthyPostWarmup || warmupBase != 0 {
		t.Fatalf("after post-warmup rollback: total=%d warmupBase=%d, want (%d, 0)", total, warmupBase, healthyPostWarmup)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestMeasureUploadRetryRollsBackFailedAttempts(t *testing.T) {
	const chunkSize int64 = 64 * 1024
	var attempts atomic.Int32
	var okBytes atomic.Int64

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, _ := io.Copy(io.Discard, r.Body)
		switch attempts.Add(1) {
		case 1:
			w.WriteHeader(http.StatusTooManyRequests)
		case 2:
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			okBytes.Add(n)
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Cancel right after the first 200 OK so no subsequent chunk starts.
	baseTransport := srv.Client().Transport
	client := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			resp, err := baseTransport.RoundTrip(req)
			if err == nil && resp.StatusCode == http.StatusOK {
				cancel()
			}
			return resp, err
		}),
	}

	opts := Options{
		BaseURL:          srv.URL,
		UploadDuration:   5 * time.Second,
		Warmup:           0,
		Streams:          1,
		UploadChunkBytes: chunkSize,
		Client:           client,
	}
	_, moved, _, err := measureUpload(ctx, opts, func(_, mbps float64, movedBytes int64, _ []float64) {
		if mbps < 0 || movedBytes < 0 {
			t.Errorf("negative progress update during rollback: mbps=%.2f movedBytes=%d", mbps, movedBytes)
		}
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled after post-OK cancel, got %v", err)
	}
	if attempts.Load() != 3 {
		t.Fatalf("expected 3 attempts (429, 503, 200), got %d", attempts.Load())
	}
	if moved != okBytes.Load() {
		t.Fatalf("moved bytes = %d, want %d (only successful 200 OK bytes)", moved, okBytes.Load())
	}
}

func TestMeasureUploadRollsBackOnFailure(t *testing.T) {
	const chunkSize int64 = 128 * 1024

	t.Run("HTTP 500 early response", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.CopyN(io.Discard, r.Body, 16*1024)
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		mbps, moved, _, err := measureUpload(context.Background(), Options{
			BaseURL:          srv.URL,
			UploadDuration:   2 * time.Second,
			Streams:          1,
			UploadChunkBytes: chunkSize,
			Client:           srv.Client(),
		}, nil)
		if err == nil {
			t.Fatal("expected error on HTTP 500, got nil")
		}
		if moved != 0 || mbps != 0 {
			t.Fatalf("expected rolled-back zero accounting, got moved=%d mbps=%.2f", moved, mbps)
		}
	})

	t.Run("transport error mid-body", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.CopyN(io.Discard, r.Body, 16*1024)
			if hj, ok := w.(http.Hijacker); ok {
				if conn, _, err := hj.Hijack(); err == nil {
					_ = conn.Close()
					return
				}
			}
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		mbps, moved, _, err := measureUpload(context.Background(), Options{
			BaseURL:          srv.URL,
			UploadDuration:   2 * time.Second,
			Streams:          1,
			UploadChunkBytes: chunkSize,
			Client:           srv.Client(),
		}, nil)
		if err == nil {
			t.Fatal("expected transport error, got nil")
		}
		if moved != 0 || mbps != 0 {
			t.Fatalf("expected rolled-back zero accounting, got moved=%d mbps=%.2f", moved, mbps)
		}
	})
}

func TestRunMultiStreamPhaseMixedErrorTypes(t *testing.T) {
	var seq atomic.Int32
	_, _, _, err := runMultiStreamPhase(
		context.Background(),
		2*time.Second,
		0,
		2,
		"empty",
		nil,
		func(phaseCtx context.Context, counter *phaseByteCounter, stagger time.Duration) error {
			if seq.Add(1) == 1 {
				return &url.Error{Op: "Post", URL: "http://example.invalid", Err: errors.New("boom")}
			}
			time.Sleep(15 * time.Millisecond)
			return errors.New("download HTTP 503")
		},
	)
	if err == nil {
		t.Fatal("expected error from failing streams")
	}
}

func TestRunMultiStreamPhaseWaitsBeforeFinalUpdate(t *testing.T) {
	var (
		finalCalled atomic.Bool
		finalMbps   float64
		finalBytes  int64
	)
	mbps, moved, _, err := runMultiStreamPhase(
		context.Background(),
		120*time.Millisecond,
		0,
		1,
		"empty",
		func(frac, m float64, movedBytes int64, _ []float64) {
			if frac >= 1.0 {
				finalCalled.Store(true)
				finalMbps = m
				finalBytes = movedBytes
			}
		},
		func(phaseCtx context.Context, counter *phaseByteCounter, _ time.Duration) error {
			counter.add(64 * 1024)
			<-phaseCtx.Done()
			// Simulate HTTP >= 400 rollback completing right after phaseCtx expires.
			time.Sleep(25 * time.Millisecond)
			counter.rollback(64*1024, 0)
			return nil
		},
	)
	if !finalCalled.Load() {
		t.Fatal("expected final progress update")
	}
	if err == nil {
		t.Fatal("expected empty error when all bytes were rolled back before wg.Wait()")
	}
	if moved != 0 || mbps != 0 || finalBytes != 0 || finalMbps != 0 {
		t.Fatalf("mismatch after post-deadline rollback: moved=%d mbps=%.2f finalBytes=%d finalMbps=%.2f",
			moved, mbps, finalBytes, finalMbps)
	}
}

func TestPhaseByteCounterExtTotalRollback(t *testing.T) {
	var ext atomic.Int64
	c := &phaseByteCounter{extTotal: &ext}
	if !c.add(1000) {
		t.Fatal("expected pre-warmup add")
	}
	c.markWarmupDone()
	if c.add(500) {
		t.Fatal("expected post-warmup add")
	}
	c.rollback(1000, 200)
	if got := c.load(); got != 300 || ext.Load() != 300 {
		t.Fatalf("got load=%d ext=%d, want 300/300", got, ext.Load())
	}
	tot, base, done := c.snapshot()
	if !done || tot != 300 || base != 0 {
		t.Fatalf("unexpected snapshot: tot=%d base=%d done=%v", tot, base, done)
	}
}

func TestMeasureDownloadStopsOnEmpty200(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	_, moved, _, err := measureDownload(context.Background(), Options{
		BaseURL:          srv.URL,
		DownloadDuration: 2 * time.Second,
		Streams:          1,
		DownloadBytes:    64 * 1024,
		Client:           srv.Client(),
	}, nil)
	if err == nil {
		t.Fatal("expected error for empty 200 download")
	}
	if moved != 0 {
		t.Fatalf("moved = %d, want 0", moved)
	}
	if hits.Load() != 3 {
		t.Fatalf("expected capped 3 empty retries, got %d hits", hits.Load())
	}
}

func TestGetUploadPatternChunkLazyAndDeterministic(t *testing.T) {
	first := getUploadPatternChunk()
	if len(first) != uploadPatternChunkSize {
		t.Fatalf("len(getUploadPatternChunk()) = %d, want %d", len(first), uploadPatternChunkSize)
	}
	var seen [256]bool
	for _, b := range first {
		seen[b] = true
	}
	distinct := 0
	for _, ok := range seen {
		if ok {
			distinct++
		}
	}
	if distinct < 200 {
		t.Fatalf("expected high-entropy incompressible upload pattern, got only %d distinct byte values", distinct)
	}
	second := getUploadPatternChunk()
	if len(second) != len(first) || &second[0] != &first[0] {
		t.Fatal("expected subsequent calls to reuse the same lazily initialized slice")
	}
}
