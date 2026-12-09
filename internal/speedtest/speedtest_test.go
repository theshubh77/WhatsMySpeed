package speedtest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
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
	var total atomic.Int64
	const wantBytes int64 = 150_000
	r := &uploadPayloadReader{
		remaining: wantBytes,
		counter:   &total,
	}

	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("unexpected read error: %v", err)
	}
	if int64(len(got)) != wantBytes || total.Load() != wantBytes {
		t.Fatalf("read %d bytes (counter=%d), want %d", len(got), total.Load(), wantBytes)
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
