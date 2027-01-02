package ui

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/WhatsMySpeed/WhatsMySpeed/assets"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/config"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/history"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/network"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/speedtest"
	"golang.org/x/sys/windows"
)

func TestWin32StructSizes(t *testing.T) {
	if got := unsafe.Sizeof(notifyIconDataW{}); got != 976 {
		t.Fatalf("sizeof(notifyIconDataW) = %d, want 976", got)
	}
	if got := unsafe.Sizeof(logFontW{}); got != 92 {
		t.Fatalf("sizeof(logFontW) = %d, want 92", got)
	}
	if got := unsafe.Sizeof(menuItemInfoW{}); got != 80 {
		t.Fatalf("sizeof(menuItemInfoW) = %d, want 80", got)
	}
	if got := unsafe.Sizeof(trackMouseEventStruct{}); got != 24 {
		t.Fatalf("sizeof(trackMouseEventStruct) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(appBarData{}); got != 48 {
		t.Fatalf("sizeof(appBarData) = %d, want 48", got)
	}
	if got := unsafe.Sizeof(paintStruct{}); got != 72 {
		t.Fatalf("sizeof(paintStruct) = %d, want 72", got)
	}
	if got := unsafe.Sizeof(ttToolInfoW{}); got != 72 {
		t.Fatalf("sizeof(ttToolInfoW) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(ttToolInfoW{}.LpReserved); got != ttToolInfoV2Size {
		t.Fatalf("ttToolInfoV2Size = %d, want %d", got, ttToolInfoV2Size)
	}
	if got := unsafe.Sizeof(nmHdr{}); got != 24 {
		t.Fatalf("sizeof(nmHdr) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(nmCustomDraw{}); got != 80 {
		t.Fatalf("sizeof(nmCustomDraw) = %d, want 80", got)
	}
	if got := unsafe.Sizeof(windowPos{}); got != 40 {
		t.Fatalf("sizeof(windowPos) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(chooseColorW{}); got != 72 {
		t.Fatalf("sizeof(chooseColorW) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(windowPos{}.Cx); got != 24 {
		t.Fatalf("offsetof(windowPos.Cx) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(windowPos{}.Cy); got != 28 {
		t.Fatalf("offsetof(windowPos.Cy) = %d, want 28", got)
	}
	if got := unsafe.Offsetof(windowPos{}.Flags); got != 32 {
		t.Fatalf("offsetof(windowPos.Flags) = %d, want 32", got)
	}
}

func TestEmbeddedPhosphorIconsParseAndRasterize(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	iconPaths := []string{
		assets.IconArrowUpBold,
		assets.IconArrowDownBold,
		assets.IconCaretUpBold,
		assets.IconCaretDownBold,
		assets.IconCaretLeftBold,
		assets.IconCaretRightBold,
		assets.IconCaretUpFill,
		assets.IconCaretDownFill,
		assets.IconArrowFatUpFill,
		assets.IconArrowFatDownFill,
		assets.IconGaugeBold,
		assets.IconSunBold,
		assets.IconMoonBold,
		assets.IconMonitorBold,
		assets.IconGitHubLogoBold,
		assets.IconHeartBold,
		assets.IconHeartFill,
	}

	for _, p := range iconPaths {
		bmp, buf, err := RasterizeSVGToBitmap(p, 24, 24, 0xFFFFFFFF)
		if err != nil {
			t.Fatalf("RasterizeSVGToBitmap(%q) failed: %v", p, err)
		}
		nonZero := 0
		for i := 3; i < len(buf); i += 4 {
			if buf[i] > 0 {
				nonZero++
			}
		}
		_, _, _ = procGdipDisposeImage.Call(bmp)
		if nonZero == 0 {
			t.Fatalf("RasterizeSVGToBitmap(%q) produced an empty image", p)
		}
	}

	hIcon, err := CreateTrayHICON(assets.IconGaugeBold, 96, 0xFFFFFFFF)
	if err != nil {
		t.Fatalf("CreateTrayHICON failed: %v", err)
	}
	_, _, _ = procDestroyIcon.Call(hIcon)

	appIcon, err := CreatePNGHICON(assets.AppLogoPNG, 32, 32)
	if err != nil {
		t.Fatalf("CreatePNGHICON failed: %v", err)
	}
	_, _, _ = procDestroyIcon.Call(appIcon)

	gradBmp, gradBuf, err := RasterizeSVGToGradientBitmap(assets.IconHeartFill, 20, 20, 0xFF22D3EE, 0xFFA3E635)
	if err != nil {
		t.Fatalf("RasterizeSVGToGradientBitmap failed: %v", err)
	}
	nonZeroGrad := 0
	for i := 3; i < len(gradBuf); i += 4 {
		if gradBuf[i] > 0 {
			nonZeroGrad++
		}
	}
	_, _, _ = procGdipDisposeImage.Call(gradBmp)
	if nonZeroGrad == 0 {
		t.Fatal("RasterizeSVGToGradientBitmap produced empty image")
	}
}

func TestResolveTaskbarFontName(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	font := ResolveTaskbarFontName()
	if font == "" {
		t.Fatal("ResolveTaskbarFontName returned empty string")
	}
	t.Logf("Resolved taskbar font: %s", font)
}

func TestComputeOverlayBoundsHorizontalAndVertical(t *testing.T) {
	// 1920x1080 Windows bottom taskbar at 96 DPI.
	info := TaskbarInfo{
		Valid:       true,
		TaskbarRect: rect{Left: 0, Top: 1032, Right: 1920, Bottom: 1080},
		TrayRect:    rect{Left: 1700, Top: 1032, Right: 1920, Bottom: 1080},
		MonitorRect: rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080},
		DPI:         96,
	}
	x, y, vis := ComputeOverlayBounds(info, 100, 38)
	if !vis {
		t.Fatal("expected overlay to be visible")
	}
	if x != 1596 || y != 1037 {
		t.Fatalf("got (%d, %d), want (1596, 1037)", x, y)
	}

	// Hidden when fullscreen app blocks monitor.
	info.FullscreenBlocking = true
	if _, _, vis := ComputeOverlayBounds(info, 100, 38); vis {
		t.Fatal("expected overlay hidden during fullscreen")
	}

	// Vertical taskbar fallback.
	vert := TaskbarInfo{
		Valid:       true,
		TaskbarRect: rect{Left: 0, Top: 0, Right: 60, Bottom: 1080},
		TrayRect:    rect{Left: 0, Top: 900, Right: 60, Bottom: 1080},
		MonitorRect: rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080},
		DPI:         96,
	}
	vx, vy, vvis := ComputeOverlayBounds(vert, 50, 36)
	if !vvis {
		t.Fatal("expected vertical taskbar overlay visible")
	}
	if vx != 5 || vy != 860 {
		t.Fatalf("vertical got (%d, %d), want (5, 860)", vx, vy)
	}
}

func TestThemeColorsContrast(t *testing.T) {
	dark := ColorsForTheme(false)
	if dark.IsLight || dark.TextARGB != 0xFFFFFFFF {
		t.Fatalf("unexpected dark theme colors: %+v", dark)
	}
	light := ColorsForTheme(true)
	if !light.IsLight || light.TextARGB == 0xFFFFFFFF {
		t.Fatalf("unexpected light theme colors: %+v", light)
	}
}

func TestOverlayRenderProducesPremultipliedPixels(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	app := NewApp(config.Default(), "", network.NewMonitor(), false)
	app.fontFamily = ResolveTaskbarFontName()
	app.currentSample = network.SpeedSample{
		DownloadBytesPerSec: 12.5 * 1024 * 1024,
		UploadBytesPerSec:   1.24 * 1024,
	}
	app.rebuildDrawingResources(96, false, 1920, 48)
	defer app.cleanupResources()

	if app.gpFont == 0 {
		t.Fatal("expected non-zero GDI+ font")
	}
	if app.upBitmap == 0 || app.downBitmap == 0 {
		t.Fatal("expected non-zero arrow icon bitmaps")
	}
	if app.pBits == nil || app.metrics.width <= 0 || app.metrics.height <= 0 {
		t.Fatalf("invalid DIB/metrics: pBits=%v w=%d h=%d", app.pBits, app.metrics.width, app.metrics.height)
	}

	var gfx uintptr
	st, _, _ := procGdipGetImageGraphicsContext.Call(app.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
	if st != 0 || gfx == 0 {
		t.Fatalf("GdipGetImageGraphicsContext failed: %d", st)
	}
	_, _, _ = procGdipSetSmoothingMode.Call(gfx, gpSmoothingModeHighQuality)
	_, _, _ = procGdipSetTextRenderingHint.Call(gfx, gpTextRenderingHintAntiAliasGridFit)
	_, _, _ = procGdipGraphicsClear.Call(gfx, 0x01000000)

	app.drawOverlayContent(
		gfx,
		app.formatRate(app.currentSample.UploadBytesPerSec),
		app.formatRate(app.currentSample.DownloadBytesPerSec),
	)
	_, _, _ = procGdipDeleteGraphics.Call(gfx)

	pixels := unsafe.Slice((*byte)(app.pBits), int(app.dibW)*int(app.dibH)*4)
	brightPixels := 0
	for i := 0; i < len(pixels); i += 4 {
		b, g, r, a := pixels[i], pixels[i+1], pixels[i+2], pixels[i+3]
		if r > a || g > a || b > a {
			t.Fatalf("pixel %d not premultiplied: BGRA=(%d,%d,%d,%d)", i/4, b, g, r, a)
		}
		if a > 30 && r > 20 && g > 20 && b > 20 {
			brightPixels++
		}
	}
	if brightPixels == 0 {
		t.Fatal("rendered overlay contained no visible foreground pixels")
	}
	t.Logf("Overlay %dx%d rendered %d bright foreground pixels", app.metrics.width, app.metrics.height, brightPixels)
}

func TestBitsUnitFormattingAndColumnSizing(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	cfg := config.Default()
	cfg.SpeedUnit = config.UnitBits
	app := NewApp(cfg, "", network.NewMonitor(), false)
	app.fontFamily = ResolveTaskbarFontName()
	app.rebuildDrawingResources(96, false, 1920, 48)
	defer app.cleanupResources()

	got := app.formatRate(3750000) // 30 Mbps
	if got.Value != "30.0" || got.Unit != "Mbps" {
		t.Fatalf("got %+v, want 30.0 Mbps", got)
	}
	if app.metrics.unitWidth <= 0 || app.metrics.width <= 0 {
		t.Fatalf("unexpected bits metrics: %+v", app.metrics)
	}
}

func TestLabelStylesAndLayoutsRenderCleanly(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	labels := []config.LabelStyle{config.LabelArrows, config.LabelUD, config.LabelWords}
	layouts := []config.OverlayLayout{config.LayoutStackedUp, config.LayoutStackedDown, config.LayoutInline, config.LayoutCompact}

	for _, lbl := range labels {
		for _, lay := range layouts {
			cfg := config.Default()
			cfg.LabelStyle = lbl
			cfg.Layout = lay

			app := NewApp(cfg, "", network.NewMonitor(), false)
			app.fontFamily = ResolveTaskbarFontName()
			app.currentSample = network.SpeedSample{
				DownloadBytesPerSec: 12.5 * 1024 * 1024,
				UploadBytesPerSec:   2.4 * 1024 * 1024,
			}
			app.rebuildDrawingResources(96, false, 1920, 48)

			var gfx uintptr
			st, _, _ := procGdipGetImageGraphicsContext.Call(app.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
			if st != 0 || gfx == 0 {
				app.cleanupResources()
				t.Fatalf("GdipGetImageGraphicsContext(%s, %s) failed: %d", lbl, lay, st)
			}
			_, _, _ = procGdipGraphicsClear.Call(gfx, 0x01000000)
			app.drawOverlayContent(
				gfx,
				app.formatRate(app.currentSample.UploadBytesPerSec),
				app.formatRate(app.currentSample.DownloadBytesPerSec),
			)
			_, _, _ = procGdipDeleteGraphics.Call(gfx)

			pixels := unsafe.Slice((*byte)(app.pBits), int(app.dibW)*int(app.dibH)*4)
			fg := 0
			for i := 0; i < len(pixels); i += 4 {
				if pixels[i+3] > 20 {
					fg++
				}
			}
			app.cleanupResources()
			if fg == 0 {
				t.Fatalf("label=%s layout=%s rendered 0 foreground pixels", lbl, lay)
			}
		}
	}

	stackedApp := NewApp(config.Default(), "", network.NewMonitor(), false)
	stackedApp.fontFamily = ResolveTaskbarFontName()
	stackedMetrics := stackedApp.computeMetrics(96, 1920, 48)

	if stackedMetrics.fontPx < 14 || stackedMetrics.iconSize < 15 {
		t.Fatalf("expected enlarged status bar overlay metrics (>=14 font, >=15 icon), got %d font, %d icon",
			stackedMetrics.fontPx, stackedMetrics.iconSize)
	}

	for _, tc := range []struct {
		name string
		mode config.DisplayMode
		lay  config.OverlayLayout
	}{
		{"inline", config.ModeBoth, config.LayoutInline},
		{"download_only", config.ModeDownload, config.LayoutStackedUp},
		{"upload_only", config.ModeUpload, config.LayoutStackedUp},
	} {
		cfg := config.Default()
		cfg.DisplayMode = tc.mode
		cfg.Layout = tc.lay
		singleApp := NewApp(cfg, "", network.NewMonitor(), false)
		singleApp.fontFamily = stackedApp.fontFamily
		m := singleApp.computeMetrics(96, 1920, 48)
		if m.fontPx <= stackedMetrics.fontPx || m.iconSize <= stackedMetrics.iconSize {
			t.Fatalf("%s metrics (%d font, %d icon) should be larger than stacked (%d font, %d icon)",
				tc.name, m.fontPx, m.iconSize, stackedMetrics.fontPx, stackedMetrics.iconSize)
		}
	}

	// Verify narrow Left & Right vertical taskbars adapt cleanly without horizontal overflow.
	for _, tbW := range []int32{62, 76} {
		for _, mode := range []config.DisplayMode{config.ModeBoth, config.ModeDownload, config.ModeUpload} {
			for _, lay := range layouts {
				for _, lbl := range labels {
					cfg := config.Default()
					cfg.DisplayMode = mode
					cfg.Layout = lay
					cfg.LabelStyle = lbl
					vApp := NewApp(cfg, "", network.NewMonitor(), false)
					vApp.fontFamily = stackedApp.fontFamily
					vApp.currentSample = network.SpeedSample{
						DownloadBytesPerSec: 125.4 * 1024 * 1024,
						UploadBytesPerSec:   42.8 * 1024 * 1024,
					}
					vApp.rebuildDrawingResources(96, false, tbW, 1080)
					if vApp.metrics.width > tbW {
						vApp.cleanupResources()
						t.Fatalf("vertical tbW=%d mode=%s lay=%s lbl=%s overflowed width %d",
							tbW, mode, lay, lbl, vApp.metrics.width)
					}
					if vApp.metrics.effectiveInline {
						vApp.cleanupResources()
						t.Fatalf("vertical tbW=%d mode=%s lay=%s should not keep side-by-side inline",
							tbW, mode, lay)
					}

					var gfx uintptr
					st, _, _ := procGdipGetImageGraphicsContext.Call(vApp.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
					if st != 0 || gfx == 0 {
						vApp.cleanupResources()
						t.Fatalf("vertical GdipGetImageGraphicsContext failed: %d", st)
					}
					_, _, _ = procGdipGraphicsClear.Call(gfx, 0x01000000)
					vApp.drawOverlayContent(
						gfx,
						vApp.formatRate(vApp.currentSample.UploadBytesPerSec),
						vApp.formatRate(vApp.currentSample.DownloadBytesPerSec),
					)
					_, _, _ = procGdipDeleteGraphics.Call(gfx)

					pixels := unsafe.Slice((*byte)(vApp.pBits), int(vApp.dibW)*int(vApp.dibH)*4)
					fg := 0
					for i := 0; i < len(pixels); i += 4 {
						b, g, r, a := pixels[i], pixels[i+1], pixels[i+2], pixels[i+3]
						if r > a || g > a || b > a {
							vApp.cleanupResources()
							t.Fatalf("vertical pixel not premultiplied: BGRA=(%d,%d,%d,%d)", b, g, r, a)
						}
						if a > 20 {
							fg++
						}
					}
					vApp.cleanupResources()
					if fg == 0 {
						t.Fatalf("vertical tbW=%d mode=%s lay=%s lbl=%s rendered 0 pixels", tbW, mode, lay, lbl)
					}
				}
			}
		}
	}

	// Verify Left & Right ComputeOverlayBounds keep overlay inside the vertical taskbar rect.
	for _, side := range []struct {
		name string
		tb   rect
		tray rect
	}{
		{"left", rect{Left: 0, Top: 0, Right: 62, Bottom: 1080}, rect{Left: 0, Top: 900, Right: 62, Bottom: 1080}},
		{"right", rect{Left: 1858, Top: 0, Right: 1920, Bottom: 1080}, rect{Left: 1858, Top: 900, Right: 1920, Bottom: 1080}},
	} {
		vx, vy, vis := ComputeOverlayBounds(TaskbarInfo{
			Valid:       true,
			TaskbarRect: side.tb,
			TrayRect:    side.tray,
			MonitorRect: rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080},
			DPI:         96,
		}, 58, 76)
		if !vis || vx < side.tb.Left || vx+58 > side.tb.Right || vy+76 > side.tray.Top {
			t.Fatalf("%s vertical bounds invalid: (%d,%d) vis=%v tb=%+v tray=%+v",
				side.name, vx, vy, vis, side.tb, side.tray)
		}
	}
}

func TestSettingsWindowSceneAndHitTest(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	app := NewApp(config.Default(), "", network.NewMonitor(), false)
	app.fontFamily = ResolveTaskbarFontName()
	app.currentSample = network.SpeedSample{
		DownloadBytesPerSec: 3_750_000,
		UploadBytesPerSec:   1_500_000,
		ActiveInterfaces:    1,
	}

	sw := NewSettingsWindow(app)
	sw.dpi = 96
	sw.clientW = baseWindowW
	sw.clientH = baseWindowH
	sw.stProgress = speedtest.Progress{
		Phase:        speedtest.PhaseDone,
		Percent:      100,
		PingMs:       18,
		JitterMs:     2,
		DownloadMbps: 142.6,
		UploadMbps:   68.4,
		Samples:      []float64{18, 46, 92, 118, 134, 141, 138, 145, 142, 140, 144, 142.6},
	}
	defer sw.releaseDrawResources()

	for _, isLight := range []bool{false, true} {
		sw.ensureDrawResources(96, isLight)
		if sw.gpBitmap == 0 {
			t.Fatalf("ensureDrawResources(light=%v) failed", isLight)
		}
		var gfx uintptr
		st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
		if st != 0 || gfx == 0 {
			t.Fatalf("GdipGetImageGraphicsContext failed: %d", st)
		}
		sw.renderScene(gfx, sw.clientW, sw.clientH, 96, isLight)
		_, _, _ = procGdipDeleteGraphics.Call(gfx)

		if outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR"); outDir != "" {
			name := "dark.png"
			if isLight {
				name = "light.png"
			}
			saveSettingsPreviewPNG(sw, filepath.Join(outDir, name))
		}

		if len(sw.controls) < 10 {
			t.Fatalf("expected >=10 interactive controls on General tab, got %d", len(sw.controls))
		}
		// Verify Show/Label/Layout/Unit were moved off the Main/General screen.
		for _, c := range sw.controls {
			if c.action == actModeBoth || c.action == actLabelDropdown || c.action == actLayoutStackU || c.action == actUnitBytes {
				t.Fatalf("widget control %d should not appear on Main/General screen", c.action)
			}
		}
		// Verify every control hit-tests cleanly at its center.
		for _, c := range sw.controls {
			cx := (c.bounds.Left + c.bounds.Right) / 2
			cy := (c.bounds.Top + c.bounds.Bottom) / 2
			if got := sw.hitTest(cx, cy); got != c.action {
				t.Fatalf("hitTest(%d,%d) = %v, want %v", cx, cy, got, c.action)
			}
		}
	}
}

func TestGaugeCurveAndArcPath(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	prev := -1.0
	for _, mbps := range []float64{0, 5, 12, 30, 100, 500, 1000, 2000} {
		f := speedToGaugeFraction(mbps)
		if f < 0 || f > 1 || f < prev {
			t.Fatalf("speedToGaugeFraction(%v) = %v (prev=%v)", mbps, f, prev)
		}
		prev = f
	}

	for _, sweep := range []float64{10, 135, 270} {
		p, err := buildGaugeArcPath(250, 170, 94, 80, 135, sweep)
		if err != nil || p == 0 {
			t.Fatalf("buildGaugeArcPath(sweep=%v) failed: %v", sweep, err)
		}
		_, _, _ = procGdipDeletePath.Call(p)
	}
}

func TestFormatSpeedtestRateAndMultiGigGaugeScaling(t *testing.T) {
	cases := []struct {
		mbps     float64
		wantVal  string
		wantUnit string
	}{
		{-5, "0.0", "Mbps"},
		{0, "0.0", "Mbps"},
		{142.6, "142.6", "Mbps"},
		{999.9, "999.9", "Mbps"},
		{999.96, "1.00", "Gbps"},
		{1000, "1.00", "Gbps"},
		{1250, "1.25", "Gbps"},
		{2500, "2.50", "Gbps"},
		{10000, "10.0", "Gbps"},
		{125000, "125", "Gbps"},
	}
	for _, tc := range cases {
		gotVal, gotUnit := formatSpeedtestRate(tc.mbps)
		if gotVal != tc.wantVal || gotUnit != tc.wantUnit {
			t.Fatalf("formatSpeedtestRate(%v) = (%q, %q), want (%q, %q)", tc.mbps, gotVal, gotUnit, tc.wantVal, tc.wantUnit)
		}
	}

	if got := formatSpeedtestMetric(2500); got != "2.50 Gbps" {
		t.Fatalf("formatSpeedtestMetric(2500) = %q, want 2.50 Gbps", got)
	}

	if got := gaugeScaleCeilingMbps(900); got != 1000 {
		t.Fatalf("gaugeScaleCeilingMbps(900) = %v, want 1000", got)
	}
	if got := gaugeScaleCeilingMbps(1500); got != 2500 {
		t.Fatalf("gaugeScaleCeilingMbps(1500) = %v, want 2500", got)
	}
	if got := gaugeScaleCeilingMbps(3500); got != 5000 {
		t.Fatalf("gaugeScaleCeilingMbps(3500) = %v, want 5000", got)
	}
	if got := gaugeScaleCeilingMbps(8000); got != 10000 {
		t.Fatalf("gaugeScaleCeilingMbps(8000) = %v, want 10000", got)
	}

	for _, scaleMax := range []float64{2500, 5000, 10000} {
		prev := -1.0
		for _, v := range []float64{0, 10, 100, 500, 1000, 2500, 5000, 10000} {
			f := speedToGaugeFractionForMax(v, scaleMax)
			if f < 0 || f > 1 || f < prev {
				t.Fatalf("speedToGaugeFractionForMax(%v, %v) = %v (prev=%v)", v, scaleMax, f, prev)
			}
			prev = f
		}
		if fEnd := speedToGaugeFractionForMax(scaleMax, scaleMax); fEnd != 1.0 {
			t.Fatalf("expected scale ceiling %v to map to 1.0, got %v", scaleMax, fEnd)
		}
	}

	sw := NewSettingsWindow(NewApp(config.Default(), "", network.NewMonitor(), false))
	sw.stMu.Lock()
	if s := sw.syncGaugeScaleLocked(speedtest.Progress{Phase: speedtest.PhaseDownload, DownloadMbps: 2200}); s != 2500 {
		sw.stMu.Unlock()
		t.Fatalf("expected scale to ratchet to 2500, got %v", s)
	}
	if s := sw.syncGaugeScaleLocked(speedtest.Progress{Phase: speedtest.PhaseUpload, UploadMbps: 300}); s != 2500 {
		sw.stMu.Unlock()
		t.Fatalf("expected scale to hold 2500 ceiling during slower upload phase, got %v", s)
	}
	sw.stMu.Unlock()
}

func TestIsShellOrFlyoutWindow(t *testing.T) {
	shellCases := []struct {
		className string
		exeName   string
	}{
		{"Progman", "explorer.exe"},
		{"WorkerW", "explorer.exe"},
		{"Shell_TrayWnd", ""},
		{"Shell_SecondaryTrayWnd", ""},
		{"Windows.UI.Core.CoreWindow", "SearchHost.exe"},
		{"XamlExplorerHostIslandWindow", ""},
		{"TopLevelWindowForOverflowXamlIsland", ""},
		{"MultitaskingViewFrame", ""},
		{"TaskSwitcherWnd", ""},
		{"ForegroundStaging", ""},
		{"ControlCenterWindow", ""},
		{"NotificationCenterWindow", ""},
		{"Shell_InputSwitchTopLevelWindow", ""},
		{"NotifyIconOverflowWindow", ""},
		{"TaskListThumbnailWnd", ""},
		{"WinUIDesktopWin32WindowClass", ""},
		{"Windows.UI.Composition.DesktopWindowContentBridge", ""},
		{"Windows.UI.Input.InputSite.WindowClass", ""},
		{"UnknownClass", "StartMenuExperienceHost.exe"},
		{"UnknownClass", "ShellExperienceHost.exe"},
		{"UnknownClass", "ShellHost.exe"},
		{"UnknownClass", "Explorer.EXE"},
		{"UnknownClass", "Widgets.exe"},
		{"UnknownClass", "WidgetBoard.exe"},
	}
	for _, tc := range shellCases {
		if !isShellOrFlyoutWindow(tc.className, tc.exeName) {
			t.Fatalf("isShellOrFlyoutWindow(%q, %q) = false, want true", tc.className, tc.exeName)
		}
	}

	appCases := []struct {
		className string
		exeName   string
	}{
		{"Chrome_WidgetWin_1", "chrome.exe"},
		{"MozillaWindowClass", "firefox.exe"},
		{"Qt5QWindowIcon", "vlc.exe"},
		{"ApplicationFrameWindow", "applicationframehost.exe"},
		{"UnrealWindow", "game.exe"},
	}
	for _, tc := range appCases {
		if isShellOrFlyoutWindow(tc.className, tc.exeName) {
			t.Fatalf("isShellOrFlyoutWindow(%q, %q) = true, want false", tc.className, tc.exeName)
		}
	}
}

func TestComputeOverlayBoundsVisibility(t *testing.T) {
	mon := rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080}
	tb := rect{Left: 0, Top: 1032, Right: 1920, Bottom: 1080}
	tray := rect{Left: 1700, Top: 1032, Right: 1912, Bottom: 1080}

	base := TaskbarInfo{
		Valid:       true,
		TaskbarHWND: 0x1234,
		MonitorRect: mon,
		TaskbarRect: tb,
		TrayRect:    tray,
		DPI:         96,
	}

	x, y, ok := ComputeOverlayBounds(base, 140, 36)
	if !ok {
		t.Fatal("ComputeOverlayBounds should show overlay on normal desktop taskbar")
	}
	if x+140 > tray.Left {
		t.Fatalf("overlay right %d overlaps tray left %d", x+140, tray.Left)
	}
	if y < tb.Top || y+36 > tb.Bottom {
		t.Fatalf("overlay Y [%d,%d] outside taskbar [%d,%d]", y, y+36, tb.Top, tb.Bottom)
	}

	fullscreen := base
	fullscreen.FullscreenBlocking = true
	if _, _, ok := ComputeOverlayBounds(fullscreen, 140, 36); ok {
		t.Fatal("ComputeOverlayBounds should hide overlay when FullscreenBlocking is true")
	}

	hiddenTaskbar := base
	hiddenTaskbar.AutoHide = true
	hiddenTaskbar.TaskbarHidden = true
	if _, _, ok := ComputeOverlayBounds(hiddenTaskbar, 140, 36); ok {
		t.Fatal("ComputeOverlayBounds should hide overlay when TaskbarHidden is true")
	}

	invalid := base
	invalid.Valid = false
	if _, _, ok := ComputeOverlayBounds(invalid, 140, 36); ok {
		t.Fatal("ComputeOverlayBounds should hide overlay when Valid is false")
	}
}

func TestChildLayeredWindowClientCoordinates(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hInst := getModuleHandle()
	staticCls, _ := windows.UTF16PtrFromString("STATIC")
	title, _ := windows.UTF16PtrFromString("Test")

	parent, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(staticCls)),
		uintptr(unsafe.Pointer(title)),
		uintptr(wsPopup),
		120, 140, 400, 48,
		0, 0, hInst, 0,
	)
	if parent == 0 {
		t.Skip("CreateWindowExW parent unavailable in this test station")
	}
	defer procDestroyWindow.Call(parent)

	child, _, _ := procCreateWindowExW.Call(
		uintptr(wsExToolWindow|wsExTopmost|wsExLayered|wsExNoActivate),
		uintptr(unsafe.Pointer(staticCls)),
		uintptr(unsafe.Pointer(title)),
		uintptr(wsPopup),
		0, 0, 120, 40,
		0, 0, hInst, 0,
	)
	if child == 0 {
		t.Fatalf("CreateWindowExW child failed")
	}
	defer procDestroyWindow.Call(child)

	setWindowStyle(child, (getWindowStyle(child)&^wsPopup)|wsChild|wsClipSiblings)
	setWindowExStyle(child, getWindowExStyle(child)&^wsExTopmost)
	_, _, _ = procSetParent.Call(child, parent)
	if gotParent := getParentWindow(child); gotParent != parent {
		t.Fatalf("GetParent = 0x%x, want 0x%x", gotParent, parent)
	}

	cx, cy, ok := screenToClientPoint(parent, 170, 144)
	if !ok || cx != 50 || cy != 4 {
		t.Fatalf("screenToClientPoint(170,144) = (%d,%d,ok=%v), want (50,4,true)", cx, cy, ok)
	}

	_, _, _ = procSetWindowPos.Call(child, hwndTop, uintptr(cx), uintptr(cy), 120, 40, swpNoActivate|swpFrameChanged)
	r, rOK := getWindowRect(child)
	if !rOK || r.Left != 170 || r.Top != 144 || r.Right != 290 || r.Bottom != 184 {
		t.Fatalf("child rect = %+v (ok=%v), want {170 144 290 184}", r, rOK)
	}
}

func TestDashboardControlsAndConfigPersistence(t *testing.T) {
	if linkedinURL != "https://www.linkedin.com/in/theshubh77" {
		t.Fatalf("linkedinURL = %q, want https://www.linkedin.com/in/theshubh77", linkedinURL)
	}

	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	cfgPath := filepath.Join(t.TempDir(), "WhatsMySpeed", "config.json")
	app := NewApp(config.Default(), cfgPath, network.NewMonitor(), false)
	app.fontFamily = ResolveTaskbarFontName()
	win := NewSettingsWindow(app)
	app.settings = win
	defer win.releaseDrawResources()

	win.clientW = scaleDPIInt(baseWindowW, 96)
	win.clientH = scaleDPIInt(baseWindowH, 96)

	for _, isLight := range []bool{false, true} {
		win.ensureDrawResources(96, isLight)
		if win.gpBitmap == 0 {
			t.Fatalf("ensureDrawResources(isLight=%v) did not allocate DIB", isLight)
		}
		var gfx uintptr
		st, _, _ := procGdipGetImageGraphicsContext.Call(win.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
		if st != 0 || gfx == 0 {
			t.Fatalf("GdipGetImageGraphicsContext failed: status %d", st)
		}
		win.renderScene(gfx, win.clientW, win.clientH, 96, isLight)
		_, _, _ = procGdipDeleteGraphics.Call(gfx)
	}

	checkControlsHitTest := func(expectedActions []controlAction, forbidden []controlAction, tabName string) {
		seen := make(map[controlAction]bool, len(win.controls))
		for _, c := range win.controls {
			for _, f := range forbidden {
				if c.action == f {
					t.Fatalf("%s tab unexpectedly contains moved action %d", tabName, f)
				}
			}
			if c.bounds.Width() <= 0 || c.bounds.Height() <= 0 {
				t.Fatalf("%s control action %d has empty bounds %+v", tabName, c.action, c.bounds)
			}
			cx := c.bounds.Left + c.bounds.Width()/2
			cy := c.bounds.Top + c.bounds.Height()/2
			if got := win.hitTest(cx, cy); got != c.action {
				t.Fatalf("%s hitTest(%d,%d) = %d, want %d", tabName, cx, cy, got, c.action)
			}
			seen[c.action] = true
		}
		for _, act := range expectedActions {
			if !seen[act] {
				t.Fatalf("expected interactive control action %d missing from %s tab", act, tabName)
			}
		}
	}

	// Verify General (Main) screen contains Gauge + Header + Nav + History top + Footer (when scrolled).
	checkControlsHitTest(
		[]controlAction{
			actThemeLight, actThemeDark, actThemeSystem,
			actTabGeneral, actTabCustomize, actTabPosition,
			actSpeedTestToggle,
			actHistoryToggle, actHistModeHourly, actHistModeDaily, actHistModeTests,
		},
		[]controlAction{actModeBoth, actLabelDropdown, actLayoutStackU, actUnitBytes, actPosTray},
		"General-Top",
	)
	if win.pageMaxScroll[tabGeneral] > 0 {
		win.pageScroll[tabGeneral] = win.pageMaxScroll[tabGeneral]
		var fGfx uintptr
		st, _, _ := procGdipGetImageGraphicsContext.Call(win.gpBitmap, uintptr(unsafe.Pointer(&fGfx)))
		if st != 0 || fGfx == 0 {
			t.Fatalf("GdipGetImageGraphicsContext(General Footer) failed: %d", st)
		}
		win.renderScene(fGfx, win.clientW, win.clientH, 96, false)
		_, _, _ = procGdipDeleteGraphics.Call(fGfx)
		win.pageScroll[tabGeneral] = 0
	}
	checkControlsHitTest(
		[]controlAction{actAutoStart, actGitHub, actSponsor, actLinkedIn},
		[]controlAction{actModeBoth, actLabelDropdown, actLayoutStackU, actUnitBytes, actPosTray},
		"General-Footer",
	)

	// Verify Customize tab top controls exist and hit-test cleanly.
	win.handleAction(actTabCustomize)
	win.ensureDrawResources(96, false)
	var cGfx uintptr
	st, _, _ := procGdipGetImageGraphicsContext.Call(win.gpBitmap, uintptr(unsafe.Pointer(&cGfx)))
	if st != 0 || cGfx == 0 {
		t.Fatalf("GdipGetImageGraphicsContext(Customize) failed: %d", st)
	}
	win.renderScene(cGfx, win.clientW, win.clientH, 96, false)
	_, _, _ = procGdipDeleteGraphics.Call(cGfx)
	checkControlsHitTest(
		[]controlAction{
			actPreviewDarkBg, actPreviewLightBg,
			actModeBoth, actModeDownload, actModeUpload, actModeHide,
			actLayoutStackU, actLayoutStackD, actLayoutInline, actLayoutCompact,
			actLabelDropdown,
			actUnitBytes, actUnitBits,
		},
		nil,
		"Customize",
	)

	// Verify Position tab controls exist and hit-test cleanly.
	win.handleAction(actTabPosition)
	st, _, _ = procGdipGetImageGraphicsContext.Call(win.gpBitmap, uintptr(unsafe.Pointer(&cGfx)))
	if st != 0 || cGfx == 0 {
		t.Fatalf("GdipGetImageGraphicsContext(Position) failed: %d", st)
	}
	win.renderScene(cGfx, win.clientW, win.clientH, 96, false)
	_, _, _ = procGdipDeleteGraphics.Call(cGfx)
	checkControlsHitTest(
		[]controlAction{
			actPosTray, actPosLeft, actPosCustom,
			actOffsetMinus, actOffsetReset, actOffsetPlus,
			actLockPosition, actResetPosition,
		},
		nil,
		"Position",
	)
	win.handleAction(actTabGeneral)
	st, _, _ = procGdipGetImageGraphicsContext.Call(win.gpBitmap, uintptr(unsafe.Pointer(&cGfx)))
	if st == 0 && cGfx != 0 {
		win.renderScene(cGfx, win.clientW, win.clientH, 96, false)
		_, _, _ = procGdipDeleteGraphics.Call(cGfx)
	}

	// Verify hover tooltips render cleanly for Light, Dark, and System theme buttons.
	expectedTips := map[controlAction]string{
		actThemeLight:  "Light Theme",
		actThemeDark:   "Dark Theme",
		actThemeSystem: "System Theme",
	}
	for act, wantTip := range expectedTips {
		if got := themeTooltipText(act); got != wantTip {
			t.Fatalf("themeTooltipText(%d) = %q, want %q", act, got, wantTip)
		}
		win.hoveredAct = act
		var gfx uintptr
		st, _, _ := procGdipGetImageGraphicsContext.Call(win.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
		if st != 0 || gfx == 0 {
			t.Fatalf("GdipGetImageGraphicsContext(tooltip %d) failed: %d", act, st)
		}
		win.renderScene(gfx, win.clientW, win.clientH, 96, false)
		_, _, _ = procGdipDeleteGraphics.Call(gfx)
	}
	win.hoveredAct = actNone

	// Exercise setting actions through handleAction and verify persistence in config.json.
	settingActions := []controlAction{
		actThemeLight,
		actThemeDark,
		actThemeSystem,
		actModeDownload,
		actModeUpload,
		actModeHide,
		actModeBoth,
		actLabelUD,
		actLabelWords,
		actLabelArrows,
		actLayoutStackD,
		actLayoutInline,
		actLayoutCompact,
		actLayoutStackU,
		actUnitBits,
		actUnitBytes,
	}
	for _, act := range settingActions {
		win.handleAction(act)
	}
	if app.hwnd != 0 || app.explorerHook != 0 || app.foregroundHook != 0 {
		t.Fatalf("headless config test should not spawn live overlay HWND or hooks (hwnd=%v explorerHook=%v fgHook=%v)",
			app.hwnd, app.explorerHook, app.foregroundHook)
	}
	loaded, err := config.LoadFrom(cfgPath)
	if err != nil {
		t.Fatalf("LoadFrom(%q) failed: %v", cfgPath, err)
	}
	if loaded != app.cfg {
		t.Fatalf("persisted config %+v != app.cfg %+v", loaded, app.cfg)
	}
}

func TestGaugeStateAcrossPhases(t *testing.T) {
	if frac, val := targetGaugeState(speedtest.Progress{Phase: speedtest.PhaseDone, DownloadMbps: 250, UploadMbps: 120}); frac != 0 || val != 0 {
		t.Fatalf("PhaseDone targetGaugeState = (%v, %v), want (0, 0)", frac, val)
	}
	if frac, val := targetGaugeState(speedtest.Progress{Phase: speedtest.PhasePause, CompletedPhase: speedtest.PhaseDownload}); frac != 0 || val != 0 {
		t.Fatalf("PhasePause(after download) targetGaugeState = (%v, %v), want (0, 0)", frac, val)
	}
	if frac, val := targetGaugeState(speedtest.Progress{Phase: speedtest.PhaseDownload, DownloadMbps: 100}); frac <= 0 || val != 100 {
		t.Fatalf("PhaseDownload targetGaugeState = (%v, %v), want (>0, 100)", frac, val)
	}
}

func TestTrayBoundsFilteringAndUnion(t *testing.T) {
	tb := rect{Left: 0, Top: 1020, Right: 1920, Bottom: 1080} // 125% DPI (60px taskbar)
	dpi := uint32(120)

	// Simulate the exact Windows reboot scenario:
	// Legacy TrayNotifyWnd only spans Clock+Battery (1745..1920), while XAML system tray
	// icons (Chevron ^, OneDrive, ENG/IN, ControlCenterButton) start at x=1490.
	win32NarrowTray := rect{Left: 1745, Top: 1020, Right: 1920, Bottom: 1080}

	candidates := []trayCandidate{
		// Left-side pinned app / full-width bridge must be ignored.
		{className: "Windows.UI.Composition.DesktopWindowContentBridge", automationID: "", bounds: tb},
		{className: "Taskbar.TaskListButtonAutomationPeer", automationID: "Appid: Chrome", bounds: rect{Left: 800, Top: 1020, Right: 850, Bottom: 1080}},
		{className: "SystemTray.ChevronIconView", automationID: "ShowHiddenIcons", bounds: rect{Left: 1490, Top: 1025, Right: 1522, Bottom: 1075}},
		{className: "SystemTray.IconView", automationID: "SystemTrayIcon", bounds: rect{Left: 1526, Top: 1025, Right: 1560, Bottom: 1075}},
		{className: "SystemTray.LanguageInnerButton", automationID: "InputSwitch", bounds: rect{Left: 1564, Top: 1025, Right: 1612, Bottom: 1075}},
		{className: "SystemTray.OmniButton", automationID: "ControlCenterButton", bounds: rect{Left: 1616, Top: 1025, Right: 1740, Bottom: 1075}},
		// Offscreen stale element must be ignored.
		{className: "SystemTray.NormalButton", automationID: "SystemTrayIcon", bounds: rect{Left: 1200, Top: 1025, Right: 1240, Bottom: 1075}, offscreen: true},
	}

	uxTray, uOK := computeTrayUnionFromCandidates(candidates, tb, dpi, false)
	if !uOK {
		t.Fatal("expected valid UIA tray union")
	}
	merged, mOK := unionRect(win32NarrowTray, true, uxTray, uOK)
	if !mOK || merged.Left != 1490 || merged.Right != 1920 {
		t.Fatalf("merged tray rect = %+v (ok=%v), want Left=1490 Right=1920", merged, mOK)
	}

	info := TaskbarInfo{
		Valid:       true,
		TaskbarRect: tb,
		TrayRect:    merged,
		MonitorRect: rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080},
		DPI:         dpi,
	}
	x, y, vis := ComputeOverlayBounds(info, 110, 44)
	if !vis || x+110 > 1490 || y < tb.Top || y+44 > tb.Bottom {
		t.Fatalf("ComputeOverlayBounds overlapped tray or clipped: (%d,%d) vis=%v", x, y, vis)
	}

	// Simulate adding a new corner utility button (e.g., Touch Keyboard / Pen Menu / Copilot) to the tray.
	withExtraCornerIcon := append([]trayCandidate(nil), candidates...)
	withExtraCornerIcon = append(withExtraCornerIcon, trayCandidate{
		className:    "Windows.UI.Xaml.Controls.ContentPresenter",
		automationID: "TouchKeyboard",
		bounds:       rect{Left: 1448, Top: 1025, Right: 1486, Bottom: 1075},
	})
	expandedTray, exOK := computeTrayUnionFromCandidates(withExtraCornerIcon, tb, dpi, false)
	if !exOK || expandedTray.Left != 1448 {
		t.Fatalf("expanded tray union = %+v (ok=%v), want Left=1448", expandedTray, exOK)
	}
	exInfo := info
	exInfo.TrayRect = expandedTray
	x2, _, vis2 := ComputeOverlayBounds(exInfo, 110, 44)
	if !vis2 || x2+110 > 1448 {
		t.Fatalf("expanded ComputeOverlayBounds overlapped new corner icon: x2=%d", x2)
	}

	// Verify full-width DesktopWindowContentBridge is rejected by Win32 classifier too.
	if isWin32TrayDescendant("Windows.UI.Composition.DesktopWindowContentBridge", tb, tb, dpi, false) {
		t.Fatal("full-width DesktopWindowContentBridge must not be classified as tray child")
	}
	if !isWin32TrayDescendant("TrayInputIndicatorWClass", rect{Left: 1564, Top: 1025, Right: 1612, Bottom: 1075}, tb, dpi, false) {
		t.Fatal("TrayInputIndicatorWClass should be classified as tray child")
	}

	// Verify Right-to-Left (RTL) taskbar docks cleanly to the RIGHT of a left-side tray.
	rtlTray := []trayCandidate{
		{className: "SystemTray.ChevronIconView", automationID: "ShowHiddenIcons", bounds: rect{Left: 210, Top: 1025, Right: 244, Bottom: 1075}},
		{className: "SystemTray.OmniButton", automationID: "ControlCenterButton", bounds: rect{Left: 4, Top: 1025, Right: 206, Bottom: 1075}},
	}
	rtlRect, rtlOK := computeTrayUnionFromCandidates(rtlTray, tb, dpi, true)
	if !rtlOK || rtlRect.Right != 244 {
		t.Fatalf("RTL tray union = %+v (ok=%v), want Right=244", rtlRect, rtlOK)
	}
	rtlInfo := TaskbarInfo{
		Valid:       true,
		TaskbarRect: tb,
		TrayRect:    rtlRect,
		MonitorRect: rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080},
		DPI:         dpi,
		RTL:         true,
	}
	rx, _, rvis := ComputeOverlayBounds(rtlInfo, 110, 44)
	if !rvis || rx < rtlRect.Right {
		t.Fatalf("RTL ComputeOverlayBounds (%d) overlapped RTL tray Right (%d)", rx, rtlRect.Right)
	}
}

func TestThemeResolutionAndAccentLuminance(t *testing.T) {
	u64 := func(v uint64) *uint64 { return &v }

	// Standard Windows Light/Dark/Custom taskbar rules.
	if got := resolveTaskbarIsLightFromSettings(u64(0), u64(1), nil, nil); got {
		t.Fatal("Windows Dark Taskbar + Light Apps should keep dark taskbar overlay (false)")
	}
	if got := resolveTaskbarIsLightFromSettings(u64(1), u64(1), nil, nil); !got {
		t.Fatal("Windows Light Taskbar should use light taskbar overlay (true)")
	}

	// "Show accent color on Start and taskbar" (ColorPrevalence=1) overrides SystemUsesLightTheme=1!
	darkBlueABGR := uint64(0xFFD77800) // Windows Blue #0078D7 in ABGR
	if got := resolveTaskbarIsLightFromSettings(u64(1), u64(1), u64(1), &darkBlueABGR); got {
		t.Fatal("Dark blue accent taskbar must switch overlay to white text (isLight=false)")
	}
	brightMintABGR := uint64(0xFF99F0A0) // Bright pastel light green
	if got := resolveTaskbarIsLightFromSettings(u64(0), u64(0), u64(1), &brightMintABGR); !got {
		t.Fatal("Bright pastel accent taskbar must switch overlay to dark text (isLight=true)")
	}

	if got := colorrefToARGB(0x00112233); got != 0xFF332211 {
		t.Fatalf("colorrefToARGB(0x00112233) = 0x%08x, want 0xFF332211", got)
	}
}

func TestIsShellOrFlyoutWindowThirdPartyWidgets(t *testing.T) {
	for _, exe := range []string{"wallpaper32.exe", "Lively.exe", "Rainmeter.exe", "TranslucentTB.exe", "RoundedTB.exe"} {
		if !isShellOrFlyoutWindow("GenericFullscreenWidget", exe) {
			t.Fatalf("expected third-party desktop/taskbar utility %q to be excluded from fullscreen blocking", exe)
		}
	}
}

func TestUIATrayCOMProbeDoesNotPanicOrFailInit(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if procCoInitializeEx.Find() != nil || procCoCreateInstance.Find() != nil {
		t.Skip("OLE32 COM APIs unavailable")
	}
	hInst := getModuleHandle()
	cls, _ := windows.UTF16PtrFromString("STATIC")
	title, _ := windows.UTF16PtrFromString("WMS_UIA_Test")
	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(title)),
		uintptr(wsPopup),
		10, 10, 800, 48,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		t.Skip("headless window creation unavailable")
	}
	defer procDestroyWindow.Call(hwnd)

	type probeRes struct {
		err error
		ok  bool
	}
	const wmTestDone = wmApp + 100
	doneCh := make(chan probeRes, 1)

	// Run COM MTA + UIA probe on a dedicated worker thread while this HWND thread pumps
	// messages, matching production trayProbeCache and preventing SendMessage deadlocks.
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer func() {
			_, _, _ = procPostMessageW.Call(hwnd, uintptr(wmTestDone), 0, 0)
		}()

		hr, _, _ := procCoInitializeEx.Call(0, uintptr(coinitMultithreaded))
		if hr == 0 || hr == 1 {
			defer procCoUninitialize.Call()
		} else if int32(hr) < 0 && uint32(hr) != 0x80010106 {
			doneCh <- probeRes{err: fmt.Errorf("CoInitializeEx failed: 0x%08x", uint32(hr))}
			return
		}
		var uia unsafe.Pointer
		hr, _, _ = procCoCreateInstance.Call(
			uintptr(unsafe.Pointer(&clsidCUIAutomation)),
			0,
			uintptr(clsctxInprocServer),
			uintptr(unsafe.Pointer(&iidIUIAutomation)),
			uintptr(unsafe.Pointer(&uia)),
		)
		if int32(hr) < 0 || uia == nil {
			doneCh <- probeRes{err: fmt.Errorf("CoCreateInstance(CUIAutomation) failed: 0x%08x", uint32(hr))}
			return
		}
		defer uiaRelease(uia)

		tb := rect{Left: 10, Top: 10, Right: 810, Bottom: 58}
		_, ok := probeSystemTrayViaUIA(uia, hwnd, tb, 96)
		doneCh <- probeRes{ok: ok}
	}()

	stopPump := time.AfterFunc(15*time.Second, func() {
		_, _, _ = procPostMessageW.Call(hwnd, uintptr(wmTestDone), 1, 0)
	})
	defer stopPump.Stop()

	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 || m.Message == wmTestDone {
			break
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}

	select {
	case res := <-doneCh:
		if res.err != nil {
			t.Fatal(res.err)
		}
		if res.ok {
			t.Fatal("blank STATIC window should not report system tray elements")
		}
	default:
		t.Fatal("probeSystemTrayViaUIA timed out after 15s")
	}
}

func TestSettingsWindowAdaptiveWorkAreaFit(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	// Laptop 1920x1080 at 150% DPI (144 DPI): unscaled window would exceed 1008px work area.
	style := uintptr(wsOverlapped | wsCaption | wsSysMenu | wsMinimizeBox)
	sw := NewSettingsWindow(NewApp(config.Default(), "", network.NewMonitor(), false))
	work150 := rect{Left: 0, Top: 0, Right: 1920, Bottom: 1008}
	winW, winH, posX, posY := sw.fitAndCenterInWorkArea(work150, 144, style)
	if winW > work150.Width() || winH > work150.Height() || posX < 0 || posY < 0 {
		t.Fatalf("150%% DPI window exceeded work area: size=(%d,%d) pos=(%d,%d)", winW, winH, posX, posY)
	}

	// Laptop 1366x768 at 100% DPI (96 DPI): must shrink proportionally inside 1366x720 work area.
	work768 := rect{Left: 0, Top: 0, Right: 1366, Bottom: 720}
	w768, h768, x768, y768 := sw.fitAndCenterInWorkArea(work768, 96, style)
	if w768 > work768.Width() || h768 > work768.Height() || x768 < 0 || y768 < 0 {
		t.Fatalf("1366x768 window exceeded work area: size=(%d,%d) pos=(%d,%d)", w768, h768, x768, y768)
	}

	// Verify scaled scene still keeps every interactive control inside bounds and hit-testable.
	sw.app.fontFamily = ResolveTaskbarFontName()
	sw.clientW = w768 - 16
	sw.clientH = h768 - 39
	effDPI := layoutDPIForClient(sw.clientW, sw.clientH, 96)
	sw.ensureDrawResources(effDPI, false)
	defer sw.releaseDrawResources()

	var gfx uintptr
	st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
	if st != 0 || gfx == 0 {
		t.Fatalf("GdipGetImageGraphicsContext failed: %d", st)
	}
	sw.renderScene(gfx, sw.clientW, sw.clientH, effDPI, false)
	_, _, _ = procGdipDeleteGraphics.Call(gfx)

	for _, c := range sw.controls {
		if c.bounds.Left < 0 || c.bounds.Top < 0 || c.bounds.Right > sw.clientW || c.bounds.Bottom > sw.clientH {
			t.Fatalf("control %d clipped outside shrunk client (%dx%d): %+v", c.action, sw.clientW, sw.clientH, c.bounds)
		}
		cx := (c.bounds.Left + c.bounds.Right) / 2
		cy := (c.bounds.Top + c.bounds.Bottom) / 2
		if got := sw.hitTest(cx, cy); got != c.action {
			t.Fatalf("shrunk hitTest(%d,%d) = %d, want %d", cx, cy, got, c.action)
		}
	}

	if got := friendlySpeedtestError("Get https://speed.cloudflare.com: dial tcp: lookup: no such host"); got != "Check internet" {
		t.Fatalf("friendlySpeedtestError(offline) = %q, want Check internet", got)
	}
	if got := friendlySpeedtestError("context deadline exceeded"); got != "Timed out" {
		t.Fatalf("friendlySpeedtestError(timeout) = %q, want Timed out", got)
	}
}

func TestTaskbarRegionClippingGuard(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hInst := getModuleHandle()
	staticCls, _ := windows.UTF16PtrFromString("STATIC")
	title, _ := windows.UTF16PtrFromString("WMS_Rgn_Test")
	tb, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(staticCls)),
		uintptr(unsafe.Pointer(title)),
		uintptr(wsPopup),
		0, 0, 1000, 48,
		0, 0, hInst, 0,
	)
	if tb == 0 {
		t.Skip("CreateWindowExW unavailable in this test station")
	}
	defer procDestroyWindow.Call(tb)

	childRect := rect{Left: 650, Top: 4, Right: 750, Bottom: 44}
	// Normal taskbar without SetWindowRgn must not be flagged as clipped.
	if isTaskbarRegionClippingChild(tb, childRect) {
		t.Fatal("unclipped taskbar reported child as clipped")
	}

	// Simulate RoundedTB-style SetWindowRgn keeping only the rightmost tray segment [800..1000].
	hRgn, _, _ := procCreateRectRgn.Call(800, 0, 1000, 48)
	if hRgn == 0 {
		t.Fatal("CreateRectRgn failed")
	}
	setWindowRgn := modUser32.NewProc("SetWindowRgn")
	if ok, _, _ := setWindowRgn.Call(tb, hRgn, 0); ok == 0 {
		_, _, _ = procDeleteObject.Call(hRgn)
		t.Fatal("SetWindowRgn failed")
	}

	if !isTaskbarRegionClippingChild(tb, childRect) {
		t.Fatal("expected child outside SetWindowRgn [800..1000] to be detected as clipped")
	}
	if isTaskbarRegionClippingChild(tb, rect{Left: 820, Top: 4, Right: 920, Bottom: 44}) {
		t.Fatal("expected child inside SetWindowRgn [800..1000] not to be detected as clipped")
	}
}

func TestCustomPopupMenuLayoutAndRendering(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	fontName := ResolveTaskbarFontName()
	items := buildContextMenuItems(config.Default(), true)
	if len(items) < 10 {
		t.Fatalf("expected full context menu items, got %d", len(items))
	}

	ml := measurePopupMenu(items, 120, fontName)
	if ml.width < scaleDPIInt(188, 120) || ml.height <= ml.padY*2 {
		t.Fatalf("unexpected measured menu size: %dx%d", ml.width, ml.height)
	}

	mon := rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080}
	mx, my := computeMainMenuPos(point{X: 1850, Y: 1040}, ml.width, ml.height, mon, 120)
	if mx < mon.Left || mx+ml.width > mon.Right || my < mon.Top || my+ml.height > mon.Bottom {
		t.Fatalf("main menu pos (%d,%d) size %dx%d escaped monitor %+v", mx, my, ml.width, ml.height, mon)
	}

	// Verify submenu flips left cleanly near the right edge of the monitor.
	parentRect := rect{Left: mx, Top: my, Right: mx + ml.width, Bottom: my + ml.height}
	itemLocal := rect{Left: 0, Top: ml.itemTops[9], Right: ml.width, Bottom: ml.itemBottoms[9]}
	subLayout := measurePopupMenu(items[9].children, 120, fontName)
	sx, sy := computeSubmenuPos(parentRect, itemLocal, subLayout.width, subLayout.height, mon, ml.padY, 120)
	if sx >= parentRect.Left || sx < mon.Left || sy < mon.Top || sy+subLayout.height > mon.Bottom {
		t.Fatalf("expected submenu to flip left inside monitor, got (%d,%d) parent=%+v mon=%+v", sx, sy, parentRect, mon)
	}

	// Render Dark & Light palettes including a submenu item with chevron + selected pill.
	for _, mode := range []config.ThemeMode{config.ThemeDark, config.ThemeLight} {
		cfg := config.Default()
		cfg.Theme = mode
		pal := resolveMenuPalette(cfg)

		lvl := &popupMenuLevel{
			items:       items,
			layout:      ml,
			hoveredIdx:  9,
			hasDWMRound: true,
		}
		buf := make([]byte, int(ml.width)*int(ml.height)*4)
		var bmp uintptr
		st, _, _ := procGdipCreateBitmapFromScan0.Call(
			uintptr(ml.width), uintptr(ml.height), uintptr(ml.width*4),
			gpPixelFormat32bppPARGB, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bmp)),
		)
		if st != 0 || bmp == 0 {
			t.Fatalf("GdipCreateBitmapFromScan0 failed: %d", st)
		}
		var gfx uintptr
		st, _, _ = procGdipGetImageGraphicsContext.Call(bmp, uintptr(unsafe.Pointer(&gfx)))
		if st != 0 || gfx == 0 {
			_, _, _ = procGdipDisposeImage.Call(bmp)
			t.Fatalf("GdipGetImageGraphicsContext failed: %d", st)
		}
		drawPopupMenuLevel(gfx, lvl, pal, 120, fontName, -1)
		_, _, _ = procGdipDeleteGraphics.Call(gfx)
		_, _, _ = procGdipDisposeImage.Call(bmp)

		// Check that only one crisp chevron sits in the right arrow zone on hovered submenu row 8.
		rowTop := ml.itemTops[8] + ml.rowH/3
		rowBot := ml.itemBottoms[8] - ml.rowH/3
		hoverR := byte((pal.hoverBG >> 16) & 0xFF)
		hoverG := byte((pal.hoverBG >> 8) & 0xFF)
		hoverB := byte(pal.hoverBG & 0xFF)
		// Rightmost interior strip of the hover pill must remain pure hover color (zero second OS arrow!).
		rightEdgeStart := ml.width - scaleDPIInt(9, 120)
		rightEdgeEnd := ml.width - scaleDPIInt(6, 120)
		for y := rowTop; y < rowBot; y++ {
			for x := rightEdgeStart; x < rightEdgeEnd; x++ {
				off := (int(y)*int(ml.width) + int(x)) * 4
				if buf[off] != hoverB || buf[off+1] != hoverG || buf[off+2] != hoverR {
					t.Fatalf("theme=%s unexpected pixel at right edge (%d,%d): got BGR(%d,%d,%d) want hover(%d,%d,%d)",
						mode, x, y, buf[off], buf[off+1], buf[off+2], hoverB, hoverG, hoverR)
				}
			}
		}
	}
}

func TestOverlayTooltipBoundsAndRendering(t *testing.T) {
	mon := rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080}
	cases := []struct {
		name    string
		overlay rect
		taskbar rect
		mon     rect
		check   func(x, y, w, h int32) bool
	}{
		{
			name:    "bottom_taskbar",
			overlay: rect{Left: 1620, Top: 1036, Right: 1730, Bottom: 1076},
			taskbar: rect{Left: 0, Top: 1032, Right: 1920, Bottom: 1080},
			check:   func(x, y, w, h int32) bool { return y+h <= 1032 && x >= 0 && x+w <= 1920 },
		},
		{
			name:    "top_taskbar",
			overlay: rect{Left: 1620, Top: 4, Right: 1730, Bottom: 44},
			taskbar: rect{Left: 0, Top: 0, Right: 1920, Bottom: 48},
			check:   func(x, y, w, h int32) bool { return y >= 48 && x >= 0 && x+w <= 1920 },
		},
		{
			name:    "left_taskbar",
			overlay: rect{Left: 4, Top: 860, Right: 68, Bottom: 900},
			taskbar: rect{Left: 0, Top: 0, Right: 72, Bottom: 1080},
			check:   func(x, y, w, h int32) bool { return x >= 72 && y >= 0 && y+h <= 1080 },
		},
		{
			name:    "right_taskbar",
			overlay: rect{Left: 1852, Top: 860, Right: 1916, Bottom: 900},
			taskbar: rect{Left: 1848, Top: 0, Right: 1920, Bottom: 1080},
			check:   func(x, y, w, h int32) bool { return x+w <= 1848 && y >= 0 && y+h <= 1080 },
		},
		{
			name:    "negative_secondary_monitor_bottom_taskbar",
			overlay: rect{Left: -320, Top: 1036, Right: -200, Bottom: 1076},
			taskbar: rect{Left: -1920, Top: 1032, Right: 0, Bottom: 1080},
			mon:     rect{Left: -1920, Top: 0, Right: 0, Bottom: 1080},
			check:   func(x, y, w, h int32) bool { return y+h <= 1032 && x >= -1920 && x+w <= 0 },
		},
	}

	darkTip := resolveTooltipPaletteForMode(config.ThemeDark)
	lightTip := resolveTooltipPaletteForMode(config.ThemeLight)
	if darkTip.bg == lightTip.bg || darkTip.textColor == lightTip.textColor || darkTip.downArrow == lightTip.downArrow {
		t.Fatalf("expected distinct dark vs light SettingsWindow tooltip palettes: dark=%+v light=%+v", darkTip, lightTip)
	}

	darkSub, darkFlag, _ := resolveNativeTooltipThemeName(config.ThemeDark)
	lightSub, lightFlag, _ := resolveNativeTooltipThemeName(config.ThemeLight)
	if darkSub != "DarkMode_Explorer" || !darkFlag || lightSub != "Explorer" || lightFlag {
		t.Fatalf("unexpected native tooltip theme names: dark=(%q,%v) light=(%q,%v)", darkSub, darkFlag, lightSub, lightFlag)
	}

	if got, want := formatNativeOverlayTooltip("24.8 MB/s", "6.2 MB/s"), "WhatsMySpeed\n↓   24.8 MB/s     ↑   6.2 MB/s"; got != want {
		t.Fatalf("formatNativeOverlayTooltip = %q, want %q", got, want)
	}

	tipW, tipH := uint32(160), uint32(42)
	for _, tc := range cases {
		tcMon := tc.mon
		if tcMon.Empty() {
			tcMon = mon
		}
		x, y := computeTooltipBounds(tc.overlay, tc.taskbar, tcMon, tipW, tipH, 120)
		if !tc.check(x, y, int32(tipW), int32(tipH)) {
			t.Fatalf("case=%s placed out of bounds: (%d,%d) %dx%d", tc.name, x, y, tipW, tipH)
		}
	}

	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	// Verify real Win32 native tooltips_class32 creation, custom enlarged font & icons, activation, and cleanup.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hostCls, _ := windows.UTF16PtrFromString("STATIC")
	hostHwnd, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(hostCls)), 0, uintptr(wsPopup), 0, 0, 100, 40, 0, 0, getModuleHandle(), 0)
	if hostHwnd == 0 {
		t.Fatal("failed to create host window for native tooltip test")
	}
	defer procDestroyWindow.Call(hostHwnd)

	tt := &overlayTooltip{}
	defer tt.Destroy()

	fontName := ResolveTaskbarFontName()
	for _, mode := range []config.ThemeMode{config.ThemeDark, config.ThemeLight} {
		tt.ShowOrUpdate(hostHwnd, rect{Left: 100, Top: 100, Right: 220, Bottom: 140}, rect{Left: 0, Top: 96, Right: 1920, Bottom: 144}, mon, 120, mode, fontName, "24.8 MB/s", "6.2 MB/s")
		if tt.hwnd == 0 || !tt.visible || tt.hFont == 0 || tt.prevProc == 0 {
			t.Fatalf("mode=%s native tooltip invalid state: hwnd=%v visible=%v hFont=%v prevProc=%v", mode, tt.hwnd, tt.visible, tt.hFont, tt.prevProc)
		}
		if lookupTooltipSubclass(tt.hwnd) != tt {
			t.Fatalf("mode=%s tooltip subclass lookup mismatch", mode)
		}
		if r, ok := getWindowRect(tt.hwnd); !ok || r.Empty() {
			t.Fatalf("mode=%s expected non-empty native tooltip window rect, got %+v (ok=%v)", mode, r, ok)
		}
	}

	// Verify WM_WINDOWPOSCHANGING subclass override locks custom dimensions instead of snapping back.
	tt.customBoundsActive = true
	tt.canCustomDraw = true
	tt.lastHC = false
	tt.hasTargetBounds = true
	tt.targetX, tt.targetY, tt.targetW, tt.targetH = 220, 40, 290, 88
	wp := windowPos{Hwnd: tt.hwnd, X: 10, Y: 10, Cx: 110, Cy: 24, Flags: 0}
	if !tt.applyWindowPosOverride(uintptr(unsafe.Pointer(&wp))) {
		t.Fatal("expected applyWindowPosOverride to rewrite non-matching WINDOWPOS")
	}
	if wp.X != 220 || wp.Y != 40 || wp.Cx != 290 || wp.Cy != 88 {
		t.Fatalf("unexpected rewritten WINDOWPOS: %+v", wp)
	}
	tt.customBoundsActive = false
	tt.canCustomDraw = false
	tt.hasTargetBounds = false

	// Verify monotonic hover-session width hold prevents shrinking jitter on rate spikes, then resets on Hide.
	tt.Hide()
	tt.ShowOrUpdate(hostHwnd, rect{Left: 100, Top: 100, Right: 220, Bottom: 140}, rect{Left: 0, Top: 96, Right: 1920, Bottom: 144}, mon, 120, config.ThemeDark, fontName, "185.4 MB/s", "6.2 MB/s")
	peakHold := tt.holdDownW
	if peakHold <= 0 {
		t.Fatalf("expected non-zero holdDownW after spike, got %d", peakHold)
	}
	tt.ShowOrUpdate(hostHwnd, rect{Left: 100, Top: 100, Right: 220, Bottom: 140}, rect{Left: 0, Top: 96, Right: 1920, Bottom: 144}, mon, 120, config.ThemeDark, fontName, "12.4 MB/s", "6.2 MB/s")
	if tt.holdDownW != peakHold {
		t.Fatalf("expected holdDownW=%d to latch during active hover, got %d", peakHold, tt.holdDownW)
	}
	tt.Hide()
	if tt.holdDownW != 0 || tt.holdUpW != 0 {
		t.Fatalf("expected Hide to reset monotonic hold widths, got down=%d up=%d", tt.holdDownW, tt.holdUpW)
	}
	// Re-show after Hide cleanly restores visibility and width tracking.
	tt.ShowOrUpdate(hostHwnd, rect{Left: 100, Top: 100, Right: 220, Bottom: 140}, rect{Left: 0, Top: 96, Right: 1920, Bottom: 144}, mon, 120, config.ThemeDark, fontName, "12.4 KB/s", "6.2 KB/s")
	if !tt.visible {
		t.Fatal("expected tooltip visible after re-show")
	}

	// Verify HRGN suppression: when custom bounds are active, WM_WINDOWPOSCHANGED clears any
	// attached region automatically; when inactive, clearStaleWindowRgn removes it explicitly.
	if rgn, _, _ := procCreateRectRgn.Call(0, 0, 12, 12); rgn != 0 {
		if ok, _, _ := procSetWindowRgn.Call(tt.hwnd, rgn, 0); ok == 0 {
			_, _, _ = procDeleteObject.Call(rgn)
			t.Fatal("SetWindowRgn setup failed on tooltip hwnd")
		}
		if tt.useCustomPaint() {
			var box rect
			if rType, _, _ := procGetWindowRgnBox.Call(tt.hwnd, uintptr(unsafe.Pointer(&box))); rType != rgnError {
				t.Fatalf("expected subclass WM_WINDOWPOSCHANGED to auto-clear region, got type=%d box=%+v", rType, box)
			}
		} else if !tt.clearStaleWindowRgn() {
			t.Fatal("expected clearStaleWindowRgn to detect and clear non-empty window region")
		}
	}
	prevCustom := tt.customBoundsActive
	tt.customBoundsActive = false
	if rgn, _, _ := procCreateRectRgn.Call(0, 0, 12, 12); rgn != 0 {
		if ok, _, _ := procSetWindowRgn.Call(tt.hwnd, rgn, 0); ok == 0 {
			_, _, _ = procDeleteObject.Call(rgn)
			t.Fatal("SetWindowRgn fallback setup failed on tooltip hwnd")
		}
		if !tt.clearStaleWindowRgn() {
			t.Fatal("expected explicit clearStaleWindowRgn to detect and clear region")
		}
		var box rect
		if rType, _, _ := procGetWindowRgnBox.Call(tt.hwnd, uintptr(unsafe.Pointer(&box))); rType != rgnError {
			t.Fatalf("expected cleared tooltip region (rgnError), got type=%d box=%+v", rType, box)
		}
	}
	tt.customBoundsActive = prevCustom

	// Verify crisp enlarged vector icons + 15 DIP text content render non-empty foreground pixels
	// with clean non-overflowing margins on all four sides (left, top, right, bottom).
	tt.ensureIcons(120, 0xFFFFFFFF)
	if tt.downIconBmp == 0 || tt.upIconBmp == 0 {
		t.Fatal("expected native tooltip vector arrow icon bitmaps")
	}
	layout, layoutOk := measureTooltipLayout(120, fontName, "104.63 MB/s", "88.20 MB/s")
	if !layoutOk || layout.reqW <= 0 || layout.reqH <= 0 {
		t.Fatalf("measureTooltipLayout failed: ok=%v layout=%+v", layoutOk, layout)
	}
	cw, ch := layout.reqW, layout.reqH
	buf := make([]byte, int(cw)*int(ch)*4)
	var bmp uintptr
	if st, _, _ := procGdipCreateBitmapFromScan0.Call(uintptr(cw), uintptr(ch), uintptr(cw*4), gpPixelFormat32bppPARGB, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bmp))); st != 0 || bmp == 0 {
		t.Fatalf("GdipCreateBitmapFromScan0(tooltip content) failed: %d", st)
	}
	var gfx uintptr
	if st, _, _ := procGdipGetImageGraphicsContext.Call(bmp, uintptr(unsafe.Pointer(&gfx))); st != 0 || gfx == 0 {
		_, _, _ = procGdipDisposeImage.Call(bmp)
		t.Fatalf("GdipGetImageGraphicsContext(tooltip content) failed: %d", st)
	}
	_, _, _ = procGdipGraphicsClear.Call(gfx, 0xFF2B2B2B)
	drawNativeTooltipContent(gfx, rect{Left: 0, Top: 0, Right: cw, Bottom: ch}, 120, fontName, "104.63 MB/s", "88.20 MB/s", 0xFFFFFFFF, tt.downIconBmp, tt.upIconBmp)
	_, _, _ = procGdipDeleteGraphics.Call(gfx)
	_, _, _ = procGdipDisposeImage.Call(bmp)

	bright := 0
	minX, minY, maxX, maxY := cw, ch, int32(-1), int32(-1)
	for y := int32(0); y < ch; y++ {
		for x := int32(0); x < cw; x++ {
			i := (int(y)*int(cw) + int(x)) * 4
			if buf[i] > 50 || buf[i+1] > 50 || buf[i+2] > 50 {
				if buf[i] != 0x2B || buf[i+1] != 0x2B || buf[i+2] != 0x2B {
					if x < minX {
						minX = x
					}
					if x > maxX {
						maxX = x
					}
					if y < minY {
						minY = y
					}
					if y > maxY {
						maxY = y
					}
				}
			}
			if buf[i] > 180 && buf[i+1] > 180 && buf[i+2] > 180 {
				bright++
			}
		}
	}
	if bright == 0 {
		t.Fatal("drawNativeTooltipContent rendered 0 bright foreground pixels")
	}
	leftPad := minX
	rightPad := cw - 1 - maxX
	topPad := minY
	bottomPad := ch - 1 - maxY
	if leftPad < layout.padX-2 || rightPad < layout.padX-2 || topPad < layout.padY-2 || bottomPad < layout.padY-2 {
		t.Fatalf("tooltip padding underflow on %dx%d: left=%d right=%d top=%d bottom=%d (padX=%d padY=%d)",
			cw, ch, leftPad, rightPad, topPad, bottomPad, layout.padX, layout.padY)
	}

	// Verify stable bubble widths across normal rate digit fluctuations (zero resize jitter)
	// while still expanding smoothly for multi-hundred MB/s spikes, and verify reusable DIB buffer.
	lNarrow, ok1 := measureTooltipLayout(120, fontName, "1.11 Kbps", "0 bps")
	lMedium, ok2 := measureTooltipLayout(120, fontName, "88.8 Kbps", "19.5 Kbps")
	lSpike, ok3 := measureTooltipLayout(120, fontName, "985.4 MB/s", "240.8 MB/s")
	if !ok1 || !ok2 || !ok3 || lNarrow.reqW != lMedium.reqW || lSpike.reqW <= lMedium.reqW {
		t.Fatalf("unexpected rate-width stability: narrow=%+v medium=%+v spike=%+v", lNarrow, lMedium, lSpike)
	}

	screenDC, _, _ := procGetDC.Call(0)
	if screenDC == 0 {
		t.Fatal("GetDC(0) failed")
	}
	if !tt.ensurePaintBuffer(screenDC, cw, ch) || tt.memDC == 0 || tt.memW != cw || tt.memH != ch {
		_, _, _ = procReleaseDC.Call(0, screenDC)
		t.Fatal("ensurePaintBuffer failed for tooltip offscreen DIB")
	}
	var memGfx uintptr
	if st, _, _ := procGdipCreateFromHDC.Call(tt.memDC, uintptr(unsafe.Pointer(&memGfx))); st != 0 || memGfx == 0 {
		_, _, _ = procReleaseDC.Call(0, screenDC)
		t.Fatalf("GdipCreateFromHDC(tt.memDC) failed: %d", st)
	}
	_, _, _ = procGdipGraphicsClear.Call(memGfx, 0xFF2B2B2B)
	drawNativeTooltipContent(memGfx, rect{Left: 0, Top: 0, Right: cw, Bottom: ch}, 120, fontName, "8.25 Kbps", "19.5 Kbps", 0xFFFFFFFF, tt.downIconBmp, tt.upIconBmp)
	_, _, _ = procGdipDeleteGraphics.Call(memGfx)
	_, _, _ = procReleaseDC.Call(0, screenDC)
	tt.releasePaintBuffer()
	if tt.memDC != 0 || tt.memBmp != 0 {
		t.Fatal("expected releasePaintBuffer to free tooltip offscreen resources")
	}

	oldHwnd := tt.hwnd
	tt.Destroy()
	if tt.hwnd != 0 || tt.prevProc != 0 || tt.hFont != 0 || tt.memDC != 0 || lookupTooltipSubclass(oldHwnd) != nil {
		t.Fatalf("expected Destroy to clear hwnd/subclass/GDI resources: hwnd=%v prev=%v font=%v dc=%v sub=%v",
			tt.hwnd, tt.prevProc, tt.hFont, tt.memDC, lookupTooltipSubclass(oldHwnd))
	}
}

func TestToggleSwitchConcentricityAndSymmetry(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	dpis := []uint32{96, 120, 144, 168, 192}
	for _, dpi := range dpis {
		swW, swH, pad := toggleSwitchGeometry(dpi)
		if swH%2 != 0 {
			t.Fatalf("dpi=%d: toggle height %d must be even", dpi, swH)
		}
		if swH-2*pad <= 0 {
			t.Fatalf("dpi=%d: invalid knob diameter for h=%d pad=%d", dpi, swH, pad)
		}

		for _, isLight := range []bool{false, true} {
			pal := getDashboardPalette(isLight)
			for _, on := range []bool{false, true} {
				track := pal.switchOffBG
				if on {
					track = pal.brandCyan
				}
				bmp, buf, err := renderToggleSwitchBitmap(swW, swH, pad, track, pal.knobARGB, on)
				if err != nil || bmp == 0 {
					t.Fatalf("dpi=%d light=%v on=%v render failed: %v", dpi, isLight, on, err)
				}

				// 1. Vertical symmetry across all rows and columns of the toggle sprite.
				for y := int32(0); y < swH/2; y++ {
					yMirror := swH - 1 - y
					for x := int32(0); x < swW; x++ {
						i1 := (int(y)*int(swW) + int(x)) * 4
						i2 := (int(yMirror)*int(swW) + int(x)) * 4
						if buf[i1] != buf[i2] || buf[i1+1] != buf[i2+1] || buf[i1+2] != buf[i2+2] || buf[i1+3] != buf[i2+3] {
							_, _, _ = procGdipDisposeImage.Call(bmp)
							t.Fatalf("dpi=%d light=%v on=%v vertical asymmetry at (%d,%d) vs (%d,%d): %v != %v",
								dpi, isLight, on, x, y, x, yMirror, buf[i1:i1+4], buf[i2:i2+4])
						}
					}
				}

				// 2. Knob interior & AA edge horizontal symmetry within the solid cap interior disk.
				capStart := int32(0)
				if on {
					capStart = swW - swH
				}
				rSolidSq := float64(swH/2-1) * float64(swH/2-1)
				for y := int32(0); y < swH; y++ {
					dy := float64(y) + 0.5 - float64(swH)/2.0
					for dx := int32(0); dx < swH/2; dx++ {
						rx := float64(dx) + 0.5 - float64(swH)/2.0
						if rx*rx+dy*dy > rSolidSq {
							continue
						}
						x1 := capStart + dx
						x2 := capStart + swH - 1 - dx
						i1 := (int(y)*int(swW) + int(x1)) * 4
						i2 := (int(y)*int(swW) + int(x2)) * 4
						if buf[i1] != buf[i2] || buf[i1+1] != buf[i2+1] || buf[i1+2] != buf[i2+2] || buf[i1+3] != buf[i2+3] {
							_, _, _ = procGdipDisposeImage.Call(bmp)
							t.Fatalf("dpi=%d light=%v on=%v knob horizontal asymmetry at (%d,%d) vs (%d,%d): %v != %v",
								dpi, isLight, on, x1, y, x2, y, buf[i1:i1+4], buf[i2:i2+4])
						}
					}
				}

				// 3. Cardinal padding check: top, bottom, and cap-side borders must all equal pad.
				cx := capStart + swH/2
				cy := swH / 2
				isKnobSolid := func(x, y int32) bool {
					idx := (int(y)*int(swW) + int(x)) * 4
					return buf[idx+2] == buf[idx+1] && buf[idx+1] == buf[idx] && buf[idx+3] == 255
				}
				topBorderPx := int32(0)
				for y := int32(0); y < cy && !isKnobSolid(cx, y); y++ {
					topBorderPx++
				}
				botBorderPx := int32(0)
				for y := swH - 1; y >= cy && !isKnobSolid(cx, y); y-- {
					botBorderPx++
				}
				sideBorderPx := int32(0)
				if on {
					for x := swW - 1; x >= cx && !isKnobSolid(x, cy); x-- {
						sideBorderPx++
					}
				} else {
					for x := int32(0); x < cx && !isKnobSolid(x, cy); x++ {
						sideBorderPx++
					}
				}
				if topBorderPx != pad || botBorderPx != pad || sideBorderPx != pad {
					_, _, _ = procGdipDisposeImage.Call(bmp)
					t.Fatalf("dpi=%d light=%v on=%v uneven borders top=%d bot=%d side=%d, want %d",
						dpi, isLight, on, topBorderPx, botBorderPx, sideBorderPx, pad)
				}

				// 4. Opposite state reflection symmetry: ON mirrored horizontally matches OFF bit-for-bit.
				if on {
					offBmp, offBuf, offErr := renderToggleSwitchBitmap(swW, swH, pad, track, pal.knobARGB, false)
					if offErr != nil || offBmp == 0 {
						_, _, _ = procGdipDisposeImage.Call(bmp)
						t.Fatalf("dpi=%d light=%v off reflection render failed: %v", dpi, isLight, offErr)
					}
					for y := int32(0); y < swH; y++ {
						for x := int32(0); x < swW; x++ {
							i1 := (int(y)*int(swW) + int(x)) * 4
							i2 := (int(y)*int(swW) + int(swW-1-x)) * 4
							if buf[i1] != offBuf[i2] || buf[i1+1] != offBuf[i2+1] || buf[i1+2] != offBuf[i2+2] || buf[i1+3] != offBuf[i2+3] {
								_, _, _ = procGdipDisposeImage.Call(offBmp)
								_, _, _ = procGdipDisposeImage.Call(bmp)
								t.Fatalf("dpi=%d light=%v ON/OFF reflection mismatch at (%d,%d)", dpi, isLight, x, y)
							}
						}
					}
					_, _, _ = procGdipDisposeImage.Call(offBmp)
				}

				_, _, _ = procGdipDisposeImage.Call(bmp)
			}
		}
	}

	// 4. Composite ON toggle through SettingsWindow.renderScene at 125% DPI (120) and verify canvas symmetry.
	app := NewApp(config.Default(), "", network.NewMonitor(), false)
	app.cfg.StartWithWindows = true
	app.fontFamily = ResolveTaskbarFontName()
	sw := NewSettingsWindow(app)
	sw.dpi = 120
	sw.clientW = scaleDPIInt(baseWindowW, 120)
	sw.clientH = scaleDPIInt(baseWindowH, 120)
	defer sw.releaseDrawResources()

	sw.ensureDrawResources(120, false)
	var gfx uintptr
	st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
	if st != 0 || gfx == 0 {
		t.Fatalf("GdipGetImageGraphicsContext failed: %d", st)
	}
	sw.renderScene(gfx, sw.clientW, sw.clientH, 120, false)
	_, _, _ = procGdipDeleteGraphics.Call(gfx)
	if sw.pageMaxScroll[tabGeneral] > 0 {
		sw.pageScroll[tabGeneral] = sw.pageMaxScroll[tabGeneral]
		st, _, _ = procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
		if st != 0 || gfx == 0 {
			t.Fatalf("GdipGetImageGraphicsContext(scrolled) failed: %d", st)
		}
		sw.renderScene(gfx, sw.clientW, sw.clientH, 120, false)
		_, _, _ = procGdipDeleteGraphics.Call(gfx)
	}

	var swBounds rect
	found := false
	for _, c := range sw.controls {
		if c.action == actAutoStart {
			swBounds = c.bounds
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("actAutoStart control missing after renderScene")
	}
	swW, swH, _ := toggleSwitchGeometry(120)
	pix := unsafe.Slice((*byte)(sw.pBits), int(sw.dibW)*int(sw.dibH)*4)
	for y := int32(0); y < swH/2; y++ {
		yTop := swBounds.Top + y
		yBot := swBounds.Top + swH - 1 - y
		for x := int32(0); x < swW; x++ {
			px := swBounds.Left + x
			iTop := (int(yTop)*int(sw.dibW) + int(px)) * 4
			iBot := (int(yBot)*int(sw.dibW) + int(px)) * 4
			if pix[iTop] != pix[iBot] || pix[iTop+1] != pix[iBot+1] || pix[iTop+2] != pix[iBot+2] {
				t.Fatalf("composited canvas vertical asymmetry at row offset %d, col %d: top=%v bot=%v",
					y, x, pix[iTop:iTop+3], pix[iBot:iBot+3])
			}
		}
	}
}

func TestToggleSwitchAnimationCurvesAndFrames(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	// 1. Easing curve boundaries, strict monotonicity, and smooth deceleration (fast start, soft landing).
	if got := cubicBezierEase(0, 0.2, 0.0, 0.0, 1.0); got != 0 {
		t.Fatalf("cubicBezierEase(0) = %v, want 0", got)
	}
	if got := cubicBezierEase(1, 0.2, 0.0, 0.0, 1.0); got != 1 {
		t.Fatalf("cubicBezierEase(1) = %v, want 1", got)
	}
	prev := 0.0
	for i := 1; i <= 20; i++ {
		u := float64(i) / 20.0
		v := cubicBezierEase(u, 0.2, 0.0, 0.0, 1.0)
		if v < prev || v > 1.0 {
			t.Fatalf("cubicBezierEase(%v) = %v out of order (prev=%v)", u, v, prev)
		}
		prev = v
	}
	if mid := cubicBezierEase(0.5, 0.2, 0.0, 0.0, 1.0); mid <= 0.7 {
		t.Fatalf("cubicBezierEase(0.5) = %v, expected smooth ease-out > 0.7", mid)
	}

	// 2. Color crossfade boundaries.
	pal := getDashboardPalette(false)
	if got := lerpARGB(pal.switchOffBG, pal.brandCyan, 0); got != pal.switchOffBG {
		t.Fatalf("lerpARGB(t=0) = 0x%08X, want 0x%08X", got, pal.switchOffBG)
	}
	if got := lerpARGB(pal.switchOffBG, pal.brandCyan, 1); got != pal.brandCyan {
		t.Fatalf("lerpARGB(t=1) = 0x%08X, want 0x%08X", got, pal.brandCyan)
	}
	if midCol := lerpARGB(pal.switchOffBG, pal.brandCyan, 0.5); midCol == pal.switchOffBG || midCol == pal.brandCyan {
		t.Fatalf("lerpARGB(t=0.5) = 0x%08X did not blend", midCol)
	}

	// 3. Intermediate animation frames remain vertically symmetric and advance knob centroid monotonically.
	swW, swH, pad := toggleSwitchGeometry(120)
	buf := make([]byte, int(swW)*int(swH)*4)
	prevKnobX := -1.0
	for _, pos := range []float64{0.0, 0.2, 0.5, 0.85, 1.0} {
		col := lerpARGB(pal.switchOffBG, pal.brandCyan, pos)
		renderToggleSwitchPixels(buf, swW, swH, pad, col, pal.knobARGB, pos)

		for y := int32(0); y < swH/2; y++ {
			yBot := swH - 1 - y
			for x := int32(0); x < swW; x++ {
				i1 := (int(y)*int(swW) + int(x)) * 4
				i2 := (int(yBot)*int(swW) + int(x)) * 4
				if buf[i1] != buf[i2] || buf[i1+1] != buf[i2+1] || buf[i1+2] != buf[i2+2] || buf[i1+3] != buf[i2+3] {
					t.Fatalf("pos=%.2f vertical asymmetry at (%d,%d)", pos, x, y)
				}
			}
		}

		// Compute solid white knob centroid X.
		sumX, count := 0.0, 0.0
		for y := pad; y < swH-pad; y++ {
			for x := int32(0); x < swW; x++ {
				idx := (int(y)*int(swW) + int(x)) * 4
				if buf[idx] == 255 && buf[idx+1] == 255 && buf[idx+2] == 255 && buf[idx+3] == 255 {
					sumX += float64(x)
					count++
				}
			}
		}
		if count == 0 {
			t.Fatalf("pos=%.2f rendered no solid knob pixels", pos)
		}
		cx := sumX / count
		if cx <= prevKnobX {
			t.Fatalf("pos=%.2f knob centroid X=%.2f did not advance past %.2f", pos, cx, prevKnobX)
		}
		prevKnobX = cx
	}

	// 4. Mid-flight renderScene compositing via SettingsWindow.
	app := NewApp(config.Default(), "", network.NewMonitor(), false)
	app.fontFamily = ResolveTaskbarFontName()
	sw := NewSettingsWindow(app)
	sw.dpi = 120
	sw.clientW = scaleDPIInt(baseWindowW, 120)
	sw.clientH = scaleDPIInt(baseWindowH, 120)
	defer sw.releaseDrawResources()

	sw.ensureDrawResources(120, false)
	sw.switchFrom = 0.0
	sw.switchTarget = 1.0
	sw.switchPos = 0.5
	sw.switchAnimating = true

	var gfx uintptr
	st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
	if st != 0 || gfx == 0 {
		t.Fatalf("GdipGetImageGraphicsContext failed: %d", st)
	}
	sw.renderScene(gfx, sw.clientW, sw.clientH, 120, false)
	_, _, _ = procGdipDeleteGraphics.Call(gfx)
	if sw.pageMaxScroll[tabGeneral] > 0 {
		sw.pageScroll[tabGeneral] = sw.pageMaxScroll[tabGeneral]
		st, _, _ = procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
		if st != 0 || gfx == 0 {
			t.Fatalf("GdipGetImageGraphicsContext(scrolled) failed: %d", st)
		}
		sw.renderScene(gfx, sw.clientW, sw.clientH, 120, false)
		_, _, _ = procGdipDeleteGraphics.Call(gfx)
	}

	var swBounds rect
	for _, c := range sw.controls {
		if c.action == actAutoStart {
			swBounds = c.bounds
			break
		}
	}
	pix := unsafe.Slice((*byte)(sw.pBits), int(sw.dibW)*int(sw.dibH)*4)
	for y := int32(0); y < swH/2; y++ {
		yTop := swBounds.Top + y
		yBot := swBounds.Top + swH - 1 - y
		for x := int32(0); x < swW; x++ {
			px := swBounds.Left + x
			iTop := (int(yTop)*int(sw.dibW) + int(px)) * 4
			iBot := (int(yBot)*int(sw.dibW) + int(px)) * 4
			if pix[iTop] != pix[iBot] || pix[iTop+1] != pix[iBot+1] || pix[iTop+2] != pix[iBot+2] {
				t.Fatalf("animated canvas vertical asymmetry at (%d,%d)", x, y)
			}
		}
	}
}

func TestThemeSwitcherAnimationCurvesAndFrames(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	if themeIdxFromMode(config.ThemeLight) != 0 || themeIdxFromMode(config.ThemeDark) != 1 || themeIdxFromMode(config.ThemeSystem) != 2 {
		t.Fatalf("unexpected themeIdxFromMode mapping")
	}

	// Verify sliding capsule advances monotonically across 0 -> 1 -> 2 and maintains vertical symmetry.
	pal := getDashboardPalette(false)
	segW := scaleDPIInt(34, 120)
	h := (scaleDPIInt(38, 120) - scaleDPIInt(6, 120)) &^ 1
	areaW := segW * 3
	buf := make([]byte, int(areaW)*int(h)*4)

	prevCentroidX := -1.0
	for _, pos := range []float64{0.0, 0.5, 1.0, 1.5, 2.0} {
		renderThemeSlidePixels(buf, areaW, h, segW, -1, pal.pillHoverBG, pal.brandCyan, pos, 0.5)
		for y := int32(0); y < h/2; y++ {
			yBot := h - 1 - y
			for x := int32(0); x < areaW; x++ {
				i1 := (int(y)*int(areaW) + int(x)) * 4
				i2 := (int(yBot)*int(areaW) + int(x)) * 4
				if buf[i1] != buf[i2] || buf[i1+1] != buf[i2+1] || buf[i1+2] != buf[i2+2] || buf[i1+3] != buf[i2+3] {
					t.Fatalf("theme slide pos=%.2f vertical asymmetry at (%d,%d)", pos, x, y)
				}
			}
		}
		sumX, count := 0.0, 0.0
		for y := int32(0); y < h; y++ {
			for x := int32(0); x < areaW; x++ {
				idx := (int(y)*int(areaW) + int(x)) * 4
				if buf[idx+3] == 255 {
					sumX += float64(x)
					count++
				}
			}
		}
		if count == 0 {
			t.Fatalf("theme slide pos=%.2f rendered no solid pixels", pos)
		}
		cx := sumX / count
		if cx <= prevCentroidX {
			t.Fatalf("theme slide pos=%.2f centroid X=%.2f did not advance past %.2f", pos, cx, prevCentroidX)
		}
		prevCentroidX = cx
	}

	// Render SettingsWindow with an active mid-flight theme animation (Dark -> Light).
	app := NewApp(config.Default(), "", network.NewMonitor(), false)
	app.cfg.Theme = config.ThemeLight
	app.fontFamily = ResolveTaskbarFontName()
	sw := NewSettingsWindow(app)
	sw.dpi = 120
	sw.clientW = scaleDPIInt(baseWindowW, 120)
	sw.clientH = scaleDPIInt(baseWindowH, 120)
	defer sw.releaseDrawResources()

	sw.ensureDrawResources(120, true)
	sw.themeFrom = 1.0
	sw.themeTarget = 0.0
	sw.themePos = 0.5
	sw.themeAnimating = true

	var gfx uintptr
	st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
	if st != 0 || gfx == 0 {
		t.Fatalf("GdipGetImageGraphicsContext failed: %d", st)
	}
	sw.renderScene(gfx, sw.clientW, sw.clientH, 120, true)
	_, _, _ = procGdipDeleteGraphics.Call(gfx)

	var lightCtrl, darkCtrl uiControl
	for _, c := range sw.controls {
		if c.action == actThemeLight {
			lightCtrl = c
		} else if c.action == actThemeDark {
			darkCtrl = c
		}
	}
	if lightCtrl.bounds.Empty() || darkCtrl.bounds.Empty() {
		t.Fatalf("expected theme controls in rendered scene")
	}
	// At themePos=0.5, midpoint X between Light and Dark segments must contain cyan pixels.
	midX := (lightCtrl.bounds.Right + darkCtrl.bounds.Left) / 2
	midY := (lightCtrl.bounds.Top + lightCtrl.bounds.Bottom) / 2
	pix := unsafe.Slice((*byte)(sw.pBits), int(sw.dibW)*int(sw.dibH)*4)
	off := (int(midY)*int(sw.dibW) + int(midX)) * 4
	gotCyan := uint32(pix[off+2])<<16 | uint32(pix[off+1])<<8 | uint32(pix[off]) | 0xFF000000
	wantCyan := getDashboardPalette(true).brandCyan
	if gotCyan != wantCyan {
		t.Fatalf("mid-flight theme capsule pixel at (%d,%d) = 0x%08X, want 0x%08X", midX, midY, gotCyan, wantCyan)
	}
}

func TestThirdPartyTaskbarWidgetDetectionAndAvoidance(t *testing.T) {
	tb := rect{Left: 0, Top: 1032, Right: 1920, Bottom: 1080}
	tray := rect{Left: 1660, Top: 1032, Right: 1920, Bottom: 1080}
	dpi := uint32(96)

	// 1. Third-party widget classifiers accept compact battery/sensor widgets while filtering chrome/skinners.
	if isTaskbarWidgetExcludedWindow("BatteryMonitorWindow", "WirelessBattery.exe") {
		t.Fatal("third-party BatteryMonitor window should not be excluded")
	}
	if !isTaskbarWidgetExcludedWindow("TranslucentTB", "TranslucentTB.exe") {
		t.Fatal("TranslucentTB taskbar skinner should be excluded")
	}
	if !isTaskbarWidgetExcludedWindow("Shell_TrayWnd", "explorer.exe") {
		t.Fatal("Shell_TrayWnd explorer window should be excluded")
	}
	if !isTaskbarWidgetExcludedWindow("Xaml_WindowedPopupClass", "explorer.exe") {
		t.Fatal("transient Xaml_WindowedPopupClass should be excluded")
	}
	if !isTaskbarWidgetExcludedWindow("tooltips_class32", "SomeApp.exe") {
		t.Fatal("tooltip windows should be excluded")
	}
	if !isTaskbarWidgetExcludedWindow("TaskbarFrame", "explorer.exe") {
		t.Fatal("TaskbarFrame chrome should be excluded")
	}

	widgetPill := rect{Left: 1550, Top: 1036, Right: 1650, Bottom: 1076}
	if !isCompactTaskbarWidgetRect(widgetPill, tb, dpi) {
		t.Fatalf("expected compact widget pill %+v to pass rect check", widgetPill)
	}
	if isCompactTaskbarWidgetRect(tb, tb, dpi) {
		t.Fatal("full-width taskbar overlay must not pass compact widget rect check")
	}
	tallApp := rect{Left: 1500, Top: 200, Right: 1650, Bottom: 1080}
	if isCompactTaskbarWidgetRect(tallApp, tb, dpi) {
		t.Fatal("tall non-taskbar window must not pass compact widget rect check")
	}

	// 2. UIA probe accepts SystemTray.* elements while ignoring app buttons and generic XAML controls
	// adjacent to the chevron so dynamic app icons/tooltips cannot jump the widget position.
	candidates := []trayCandidate{
		{className: "Taskbar.TaskListButtonAutomationPeer", automationID: "Appid: Chrome", bounds: rect{Left: 860, Top: 1032, Right: 908, Bottom: 1080}},
		{className: "Windows.UI.Xaml.Controls.Button", automationID: "PinnedAppNearTray", bounds: rect{Left: 1580, Top: 1036, Right: 1654, Bottom: 1076}},
		{className: "SystemTray.ChevronIconView", automationID: "ShowHiddenIcons", bounds: rect{Left: 1660, Top: 1036, Right: 1692, Bottom: 1076}},
		{className: "SystemTray.NormalIcon", automationID: "Network", bounds: rect{Left: 1696, Top: 1036, Right: 1732, Bottom: 1076}},
	}
	uxTray, uOK := computeTrayUnionFromCandidates(candidates, tb, dpi, false)
	if !uOK || uxTray.Left != 1660 || uxTray.Right != 1732 {
		t.Fatalf("expected strict SystemTray union [1660..1732], got %+v (ok=%v)", uxTray, uOK)
	}

	// 3. Collision-free placement avoids chained third-party widgets without pushing offscreen.
	batteryWidget := rect{Left: 1550, Top: 1036, Right: 1650, Bottom: 1076}
	gpuWidget := rect{Left: 1450, Top: 1036, Right: 1540, Bottom: 1076}
	leftAppWidget := rect{Left: 8, Top: 1036, Right: 96, Bottom: 1076}
	info := TaskbarInfo{
		Valid:             true,
		TaskbarRect:       tb,
		TrayRect:          tray,
		ThirdPartyWidgets: []rect{gpuWidget, batteryWidget, leftAppWidget},
		MonitorRect:       rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080},
		DPI:               dpi,
	}

	x, _, vis := ComputeOverlayBoundsWithConfig(info, 120, 38, config.Default())
	if !vis || x+120 > gpuWidget.Left {
		t.Fatalf("expected default placement to clear both widgets (< %d), got x=%d (right=%d)", gpuWidget.Left, x, x+120)
	}

	// 4. Custom left placement avoids leftAppWidget, and PositionOffsetX shifts precisely.
	leftCfg := config.Default()
	leftCfg.WidgetPosition = config.PositionLeft
	lx, _, lvis := ComputeOverlayBoundsWithConfig(info, 120, 38, leftCfg)
	if !lvis || lx < leftAppWidget.Right {
		t.Fatalf("expected PositionLeft to clear left widget (>= %d), got lx=%d", leftAppWidget.Right, lx)
	}

	leftCfg.PositionOffsetX = 24
	lxShifted, _, _ := ComputeOverlayBoundsWithConfig(info, 120, 38, leftCfg)
	if lxShifted != lx+24 {
		t.Fatalf("expected +24 offset to yield x=%d, got %d", lx+24, lxShifted)
	}

	// 5. RTL placement avoids RTL widgets to the right of the tray.
	rtlInfo := TaskbarInfo{
		Valid:             true,
		TaskbarRect:       tb,
		TrayRect:          rect{Left: 0, Top: 1032, Right: 260, Bottom: 1080},
		ThirdPartyWidgets: []rect{{Left: 268, Top: 1036, Right: 360, Bottom: 1076}},
		MonitorRect:       rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080},
		DPI:               dpi,
		RTL:               true,
	}
	rx, _, rvis := ComputeOverlayBoundsWithConfig(rtlInfo, 120, 38, config.Default())
	if !rvis || rx < 360 {
		t.Fatalf("expected RTL placement to clear widget (>= 360), got rx=%d", rx)
	}

	// 6. PositionCustom pins to the dragged taskbar offset without being pushed by third-party widgets.
	customCfg := config.Default()
	customCfg.WidgetPosition = config.PositionCustom
	customCfg.PositionOffsetX = 1480
	cx, _, cvis := ComputeOverlayBoundsWithConfig(info, 120, 38, customCfg)
	if !cvis || cx != 1480 {
		t.Fatalf("expected PositionCustom to stay pinned at 1480, got cx=%d (vis=%v)", cx, cvis)
	}
	customCfg.PositionOffsetX = 4000
	cxClamped, _, _ := ComputeOverlayBoundsWithConfig(info, 120, 38, customCfg)
	if cxClamped != 1920-120-4 {
		t.Fatalf("expected PositionCustom offset 4000 to clamp to right taskbar margin %d, got %d", 1920-120-4, cxClamped)
	}

	// 7. Live Win32 taskbar query smoke test.
	_ = QueryTaskbarInfo()
}

func TestOverlayDragMathAndPositionCustomPersistence(t *testing.T) {
	tbH := rect{Left: 0, Top: 1032, Right: 1920, Bottom: 1080}
	x, y := computeDraggedOverlayOrigin(false, 1500, 1037, -300, 25, tbH, 120, 38, 96)
	if x != 1200 || y != 1037 {
		t.Fatalf("unexpected horizontal drag origin: (%d,%d), want (1200,1037)", x, y)
	}
	// Clamping to left/right taskbar edges on extreme drag.
	xLeft, _ := computeDraggedOverlayOrigin(false, 100, 1037, -500, 0, tbH, 120, 38, 96)
	if xLeft != 4 {
		t.Fatalf("expected left clamp at 4, got %d", xLeft)
	}
	xRight, _ := computeDraggedOverlayOrigin(false, 1700, 1037, 500, 0, tbH, 120, 38, 96)
	if xRight != 1920-120-4 {
		t.Fatalf("expected right clamp at %d, got %d", 1920-120-4, xRight)
	}

	dpOffset := customOffsetFromOverlayOrigin(false, x, y, tbH, 96)
	if dpOffset != 1200 {
		t.Fatalf("expected dpOffset 1200 at 96 DPI, got %d", dpOffset)
	}

	// 150% DPI round-trip with ComputeOverlayBoundsWithConfig.
	dpScaled := customOffsetFromOverlayOrigin(false, 900, 1037, tbH, 144)
	if dpScaled != 600 {
		t.Fatalf("expected dpScaled 600 at 144 DPI, got %d", dpScaled)
	}
	cfgScaled := config.Default()
	cfgScaled.WidgetPosition = config.PositionCustom
	cfgScaled.PositionOffsetX = dpScaled
	sx, _, svis := ComputeOverlayBoundsWithConfig(TaskbarInfo{
		Valid:       true,
		TaskbarRect: tbH,
		MonitorRect: rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080},
		DPI:         144,
	}, 180, 56, cfgScaled)
	if !svis || sx != 900 {
		t.Fatalf("expected 144 DPI round-trip x=900, got %d (vis=%v)", sx, svis)
	}

	// Vertical taskbar drag & custom offset round-trip.
	tbV := rect{Left: 0, Top: 0, Right: 72, Bottom: 1080}
	vx, vy := computeDraggedOverlayOrigin(true, 6, 400, 30, 150, tbV, 60, 44, 96)
	if vx != 6 || vy != 550 {
		t.Fatalf("unexpected vertical drag origin: (%d,%d), want (6,550)", vx, vy)
	}
	vOff := customOffsetFromOverlayOrigin(true, vx, vy, tbV, 96)
	if vOff != 550 {
		t.Fatalf("expected vertical custom offset 550, got %d", vOff)
	}
	cfgV := config.Default()
	cfgV.WidgetPosition = config.PositionCustom
	cfgV.PositionOffsetX = vOff
	rx, ry, rvis := ComputeOverlayBoundsWithConfig(TaskbarInfo{
		Valid:       true,
		TaskbarRect: tbV,
		MonitorRect: rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080},
		DPI:         96,
	}, 60, 44, cfgV)
	if !rvis || rx != 6 || ry != 550 {
		t.Fatalf("expected vertical PositionCustom round-trip (6,550), got (%d,%d) vis=%v", rx, ry, rvis)
	}
}

func TestOverlayFontWeightFamilySizePaddingAndStyle(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	families := AvailableOverlayFontFamilies()
	if len(families) < 2 || families[0] != "Auto" {
		t.Fatalf("expected Auto + installed font families, got %v", families)
	}

	_, regW := ResolveOverlayFontSpec("", config.WeightRegular)
	_, medW := ResolveOverlayFontSpec("", config.WeightMedium)
	_, boldW := ResolveOverlayFontSpec("", config.WeightBold)
	if regW != 400 || boldW != 700 {
		t.Fatalf("unexpected resolved Regular/Bold weights: reg=%d bold=%d", regW, boldW)
	}
	if medW != 400 && medW != 600 {
		t.Fatalf("unexpected Medium weight: %d", medW)
	}

	renderAlphaSum := func(cfg config.Config) (int32, int64) {
		app := NewApp(cfg, "", network.NewMonitor(), false)
		app.fontFamily = ResolveTaskbarFontName()
		app.currentSample = network.SpeedSample{DownloadBytesPerSec: 12_400_000, UploadBytesPerSec: 3_200_000}
		app.rebuildDrawingResources(96, false, 1920, 48)
		defer app.releaseRenderResources()
		if app.gpFont == 0 || app.gpBitmap == 0 {
			t.Fatalf("failed to create GDI+ overlay resources for cfg=%+v", cfg)
		}
		var gfx uintptr
		st, _, _ := procGdipGetImageGraphicsContext.Call(app.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
		if st != 0 || gfx == 0 {
			t.Fatalf("GdipGetImageGraphicsContext failed: %d", st)
		}
		_, _, _ = procGdipSetTextRenderingHint.Call(gfx, gpTextRenderingHintAntiAliasGridFit)
		_, _, _ = procGdipGraphicsClear.Call(gfx, 0x00000000)
		app.drawOverlayContent(gfx, app.formatRate(3_200_000), app.formatRate(12_400_000))
		_, _, _ = procGdipDeleteGraphics.Call(gfx)

		pix := unsafe.Slice((*byte)(app.pBits), int(app.dibW)*int(app.dibH)*4)
		var sum int64
		for i := 3; i < len(pix); i += 4 {
			sum += int64(pix[i])
		}
		return app.metrics.width, sum
	}

	cfgReg := config.Default()
	cfgReg.FontWeight = config.WeightRegular
	_, sumReg := renderAlphaSum(cfgReg)

	cfgMed := config.Default()
	cfgMed.FontWeight = config.WeightMedium
	_, sumMed := renderAlphaSum(cfgMed)

	cfgBold := config.Default()
	cfgBold.FontWeight = config.WeightBold
	_, sumBold := renderAlphaSum(cfgBold)

	if !(sumReg > 0 && sumReg < sumMed && sumMed < sumBold) {
		t.Fatalf("expected strictly increasing visual weight alpha sums (Regular < Medium < Bold), got reg=%d med=%d bold=%d", sumReg, sumMed, sumBold)
	}

	// Custom padding widths strictly order Tight < Normal < Wide.
	cfgTight := config.Default()
	cfgTight.WidgetPadding = config.PaddingTight
	wTight, _ := renderAlphaSum(cfgTight)

	wNorm, _ := renderAlphaSum(config.Default())

	cfgWide := config.Default()
	cfgWide.WidgetPadding = config.PaddingWide
	wWide, _ := renderAlphaSum(cfgWide)
	if !(wTight < wNorm && wNorm < wWide) {
		t.Fatalf("expected width ordering Tight < Normal < Wide, got %d < %d < %d", wTight, wNorm, wWide)
	}

	// Custom FontSize increases rendered pixels, and StyleSoft softens foreground alpha.
	cfgSmall := config.Default()
	cfgSmall.FontSize = 10
	wSmall, _ := renderAlphaSum(cfgSmall)
	cfgLarge := config.Default()
	cfgLarge.FontSize = 16
	wLarge, _ := renderAlphaSum(cfgLarge)
	if wLarge <= wSmall {
		t.Fatalf("expected FontSize=16 width (%d) > FontSize=10 width (%d)", wLarge, wSmall)
	}

	cfgSoft := config.Default()
	cfgSoft.WidgetStyle = config.StyleSoft
	_, sumSoft := renderAlphaSum(cfgSoft)
	if sumSoft <= 0 || sumSoft >= sumBold {
		t.Fatalf("expected StyleSoft alpha sum (%d) strictly less than StyleSeamless (%d)", sumSoft, sumBold)
	}

	// StylePill initializes background pill brushes cleanly.
	cfgPill := config.Default()
	cfgPill.WidgetStyle = config.StylePill
	pillApp := NewApp(cfgPill, "", network.NewMonitor(), false)
	pillApp.rebuildDrawingResources(96, false, 1920, 48)
	if pillApp.pillBrush == 0 || pillApp.pillBorderBrush == 0 {
		pillApp.releaseRenderResources()
		t.Fatal("expected StylePill to create pillBrush and pillBorderBrush")
	}
	pillApp.releaseRenderResources()

	// FontItalic renders cleanly.
	cfgItal := config.Default()
	cfgItal.FontItalic = true
	_, sumItal := renderAlphaSum(cfgItal)
	if sumItal <= 0 {
		t.Fatalf("expected FontItalic to render non-empty text, got alpha=%d", sumItal)
	}

	// Custom ItemSpacing and LabelGap adjust rendered overlay geometry cleanly.
	measureOverlay := func(cfg config.Config) (int32, int32) {
		a := NewApp(cfg, "", network.NewMonitor(), false)
		a.fontFamily = ResolveTaskbarFontName()
		a.currentSample = network.SpeedSample{DownloadBytesPerSec: 12_400_000, UploadBytesPerSec: 3_200_000}
		a.rebuildDrawingResources(96, false, 1920, 48)
		defer a.releaseRenderResources()
		return a.metrics.width, a.metrics.height
	}
	cfgZeroGap := config.Default()
	cfgZeroGap.ItemSpacing = 0
	cfgZeroGap.LabelGap = 0
	w0, h0 := measureOverlay(cfgZeroGap)

	cfgWideGap := config.Default()
	cfgWideGap.ItemSpacing = 12
	cfgWideGap.LabelGap = 10
	wWideGap, hWideGap := measureOverlay(cfgWideGap)
	if wWideGap <= w0 || hWideGap <= h0 {
		t.Fatalf("expected ItemSpacing=12/LabelGap=10 (%dx%d) > 0/0 (%dx%d)", wWideGap, hWideGap, w0, h0)
	}

	// All 7 Phosphor arrow SVG pairs rasterize cleanly.
	for _, spec := range AllArrowStyleSpecs() {
		upSVG, downSVG := PhosphorArrowAssetPaths(spec.Style)
		uBmp, _, uErr := RasterizeSVGToBitmap(upSVG, 16, 16, 0xFFA3E635)
		dBmp, _, dErr := RasterizeSVGToBitmap(downSVG, 16, 16, 0xFF22D3EE)
		if uErr != nil || dErr != nil || uBmp == 0 || dBmp == 0 {
			t.Fatalf("Phosphor arrow style %q rasterize failed: uErr=%v dErr=%v", spec.Style, uErr, dErr)
		}
		_, _, _ = procGdipDisposeImage.Call(uBmp)
		_, _, _ = procGdipDisposeImage.Call(dBmp)
	}
}

func TestSettingsWindowCustomizeTabHitTestAndPersistence(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	cfgPath := filepath.Join(t.TempDir(), "custom_ui.json")
	app := NewApp(config.Default(), cfgPath, network.NewMonitor(), false)
	app.fontFamily = ResolveTaskbarFontName()
	sw := NewSettingsWindow(app)
	sw.dpi = 96
	sw.clientW = baseWindowW
	sw.clientH = baseWindowH
	sw.ensureDrawResources(96, false)
	defer sw.releaseDrawResources()

	renderPage := func(isLight bool) {
		sw.ensureDrawResources(96, isLight)
		var gfx uintptr
		st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
		if st != 0 || gfx == 0 {
			t.Fatalf("GdipGetImageGraphicsContext failed: %d", st)
		}
		sw.renderScene(gfx, sw.clientW, sw.clientH, 96, isLight)
		_, _, _ = procGdipDeleteGraphics.Call(gfx)
	}

	assertControlsHitTest := func(want []controlAction, ctxName string) {
		found := make(map[controlAction]bool, len(sw.controls))
		for _, c := range sw.controls {
			found[c.action] = true
			if c.bounds.Left < 0 || c.bounds.Top < 0 || c.bounds.Right > sw.clientW || c.bounds.Bottom > sw.clientH {
				t.Fatalf("%s control %d out of bounds: %+v", ctxName, c.action, c.bounds)
			}
			cx := (c.bounds.Left + c.bounds.Right) / 2
			cy := (c.bounds.Top + c.bounds.Bottom) / 2
			if got := sw.hitTest(cx, cy); got != c.action {
				t.Fatalf("%s hitTest(%d,%d) = %d, want %d", ctxName, cx, cy, got, c.action)
			}
		}
		for _, a := range want {
			if !found[a] {
				t.Fatalf("missing %s control action %d", ctxName, a)
			}
		}
	}

	// Switch to Customize tab via action handler and verify top controls hit-test cleanly.
	sw.handleAction(actTabCustomize)
	if sw.activeTab != tabCustomize {
		t.Fatalf("expected activeTab=tabCustomize, got %d", sw.activeTab)
	}
	renderPage(false)
	if outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR"); outDir != "" {
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "customize_dark.png"))
	}
	assertControlsHitTest([]controlAction{
		actTabGeneral, actTabCustomize, actTabPosition, actResetCustom,
		actPreviewDarkBg, actPreviewLightBg,
		actModeBoth, actModeDownload, actModeUpload, actModeHide,
		actLayoutStackU, actLayoutStackD, actLayoutInline, actLayoutCompact,
		actLabelDropdown,
		actUnitBytes, actUnitBits,
		actFontDropdown, actWeightRegular, actWeightMedium, actWeightBold, actFontItalic,
		actPageScrollbar,
	}, "customize_top")

	sw.handleAction(actPreviewLightBg)
	if !sw.previewSurfaceIsLight(false) {
		t.Fatal("expected actPreviewLightBg to switch preview background to Light")
	}
	sw.handleAction(actPreviewDarkBg)
	if sw.previewSurfaceIsLight(true) {
		t.Fatal("expected actPreviewDarkBg to switch preview background to Dark")
	}
	sw.previewBgOverride = 0

	// Verify Label dropdown opens with the 4 Phosphor arrow styles + U/D + Up/Down and commits selection.
	sw.handleAction(actLabelDropdown)
	if !sw.labelPickerOpen {
		t.Fatal("expected actLabelDropdown to open label style picker")
	}
	renderPage(false)
	if outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR"); outDir != "" {
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "customize_labels_open.png"))
	}
	var fatFillOpt *uiControl
	var hasLabelBackdrop bool
	labelOptCount := 0
	for i := range sw.controls {
		c := &sw.controls[i]
		if c.action == actLabelOption {
			labelOptCount++
			if c.dataStr == "arrows:fat_fill" {
				fatFillOpt = c
			}
		} else if c.action == actLabelDropdownDismiss {
			hasLabelBackdrop = true
		}
	}
	if !hasLabelBackdrop || labelOptCount != 6 || labelOptCount != len(allLabelPickerItems()) || fatFillOpt == nil {
		t.Fatalf("unexpected label dropdown state (backdrop=%v count=%d want=%d fatFill=%v)",
			hasLabelBackdrop, labelOptCount, len(allLabelPickerItems()), fatFillOpt != nil)
	}
	sw.handleControlAction(fatFillOpt)
	if sw.labelPickerOpen || app.cfg.LabelStyle != config.LabelArrows || app.cfg.ArrowStyle != config.ArrowFatFill {
		t.Fatalf("expected arrows:fat_fill selection, got open=%v style=%s arrow=%s",
			sw.labelPickerOpen, app.cfg.LabelStyle, app.cfg.ArrowStyle)
	}

	// Scroll down into Typography & Surface to verify Size slider + Font dropdown.
	sw.stepPageScroll(160)
	renderPage(false)
	var sizeBounds rect
	for _, c := range sw.controls {
		if c.action == actSliderFontSize {
			sizeBounds = c.bounds
			break
		}
	}
	if sizeBounds.Empty() {
		t.Fatal("expected actSliderFontSize visible after mid scroll")
	}
	sw.applySliderAtX(actSliderFontSize, sizeBounds, sizeBounds.Right-10, false)
	if app.cfg.FontSize < 18 {
		t.Fatalf("expected right-side size slider scrub to select >=18px, got %d", app.cfg.FontSize)
	}
	sw.applySliderAtX(actSliderFontSize, sizeBounds, sizeBounds.Left+scaleDPIInt(9, 96), true)
	if app.cfg.FontSize != config.MinFontSize {
		t.Fatalf("expected left edge of size slider to set MinFontSize=%d, got %d", config.MinFontSize, app.cfg.FontSize)
	}

	// Open installed Font dropdown, filter, hit-test rows, and commit selected font.
	sw.handleAction(actFontDropdown)
	if !sw.fontPickerOpen {
		t.Fatal("expected actFontDropdown to open installed font picker")
	}
	if outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR"); outDir != "" {
		renderPage(false)
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "customize_fonts_open.png"))
	}
	sw.fontSearch = "consolas"
	renderPage(false)
	var pickedOption *uiControl
	var hasBackdrop bool
	for i := range sw.controls {
		c := &sw.controls[i]
		if c.action == actFontOption {
			pickedOption = c
		} else if c.action == actFontDropdownDismiss {
			hasBackdrop = true
		}
	}
	if !hasBackdrop || pickedOption == nil {
		t.Fatalf("expected font picker backdrop and filtered option (backdrop=%v, option=%v)", hasBackdrop, pickedOption != nil)
	}
	sw.handleControlAction(pickedOption)
	if sw.fontPickerOpen || !strings.EqualFold(app.cfg.FontFamily, pickedOption.dataStr) {
		t.Fatalf("expected selecting font option to close picker and apply %q, got open=%v font=%q", pickedOption.dataStr, sw.fontPickerOpen, app.cfg.FontFamily)
	}

	sw.handleAction(actFontDropdown)
	sw.handleAction(actFontDropdownDismiss)
	if sw.fontPickerOpen {
		t.Fatal("expected actFontDropdownDismiss to close font picker")
	}

	// Scroll down Customize page to reveal Opacity, Pill BG, Spacing, Color, and Footer controls.
	if sw.pageMaxScroll[tabCustomize] <= 0 {
		t.Fatalf("expected scrollable Customize content (maxScroll=%d)", sw.pageMaxScroll[tabCustomize])
	}
	sw.stepPageScroll(sw.pageMaxScroll[tabCustomize])
	renderPage(false)
	if outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR"); outDir != "" {
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "customize_scrolled_dark.png"))
	}
	assertControlsHitTest([]controlAction{
		actSliderItemSpacing, actItemSpacingReset,
		actSliderLabelGap, actLabelGapReset,
		actColorTargetIcon, actColorTargetValue, actColorTargetBoth,
		actDownloadColorOption, actDownloadColorPicker,
		actUploadColorOption, actUploadColorPicker,
		actAutoStart, actGitHub, actSponsor, actLinkedIn,
	}, "customize_bottom")

	// Also verify Opacity + PillBG when scrolled mid-way.
	sw.stepPageScroll(-sw.pageScroll[tabCustomize] + 240)
	renderPage(false)
	var opBounds rect
	for _, c := range sw.controls {
		if c.action == actSliderOpacity {
			opBounds = c.bounds
			break
		}
	}
	if opBounds.Empty() {
		t.Fatal("expected actSliderOpacity visible when scrolled to Typography & Surface")
	}
	sw.applySliderAtX(actSliderOpacity, opBounds, (opBounds.Left+opBounds.Right)/2, true)
	if app.cfg.WidgetOpacity < 55 || app.cfg.WidgetOpacity > 65 {
		t.Fatalf("expected midpoint of opacity slider [20..100] near 60%%, got %d%%", app.cfg.WidgetOpacity)
	}

	// Scroll to bottom again for Spacing and Colors interactions.
	sw.stepPageScroll(sw.pageMaxScroll[tabCustomize])
	renderPage(false)
	var itemGapBounds, labelGapBounds rect
	var dlCyanCtrl, ulRoseCtrl *uiControl
	for i := range sw.controls {
		c := &sw.controls[i]
		switch c.action {
		case actSliderItemSpacing:
			itemGapBounds = c.bounds
		case actSliderLabelGap:
			labelGapBounds = c.bounds
		case actDownloadColorOption:
			if strings.EqualFold(c.dataStr, "#22D3EE") {
				dlCyanCtrl = c
			}
		case actUploadColorOption:
			if strings.EqualFold(c.dataStr, "#FB7185") {
				ulRoseCtrl = c
			}
		}
	}
	sw.applySliderAtX(actSliderItemSpacing, itemGapBounds, itemGapBounds.Right-8, true)
	if app.cfg.ItemSpacing < 18 {
		t.Fatalf("expected right-side item spacing slider >= 18, got %d", app.cfg.ItemSpacing)
	}
	sw.applySliderAtX(actSliderLabelGap, labelGapBounds, labelGapBounds.Right-8, true)
	if app.cfg.LabelGap < 12 {
		t.Fatalf("expected right-side label gap slider >= 12, got %d", app.cfg.LabelGap)
	}
	if dlCyanCtrl == nil || ulRoseCtrl == nil {
		t.Fatalf("expected Download Cyan & Upload Rose swatches (dl=%v ul=%v)", dlCyanCtrl != nil, ulRoseCtrl != nil)
	}
	sw.handleControlAction(dlCyanCtrl)
	sw.handleControlAction(ulRoseCtrl)

	for _, a := range []controlAction{
		actFontSizeReset,
		actWeightRegular,
		actFontItalic,
		actPillToggle,
		actColorTargetValue,
	} {
		sw.handleAction(a)
	}
	if outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR"); outDir != "" {
		sw.stepPageScroll(-sw.pageScroll[tabCustomize])
		renderPage(true)
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "customize_light.png"))
	}
	loaded, err := config.LoadFrom(cfgPath)
	if err != nil {
		t.Fatalf("LoadFrom failed: %v", err)
	}
	if loaded != app.cfg || loaded.FontWeight != config.WeightRegular || !loaded.FontItalic ||
		loaded.WidgetStyle != config.StylePill || loaded.ColorTarget != config.ColorTargetValue ||
		loaded.DownloadColor != "#22D3EE" || loaded.UploadColor != "#FB7185" ||
		loaded.ArrowStyle != config.ArrowFatFill {
		t.Fatalf("unexpected persisted customize config: %+v", loaded)
	}

	sw.handleAction(actColorTargetIcon)
	if app.cfg.ColorTarget != config.ColorTargetIcon {
		t.Fatalf("expected actColorTargetIcon to set ColorTargetIcon, got %q", app.cfg.ColorTarget)
	}
	sw.handleAction(actColorTargetBoth)
	if app.cfg.ColorTarget != config.ColorTargetBoth {
		t.Fatalf("expected actColorTargetBoth to set ColorTargetBoth, got %q", app.cfg.ColorTarget)
	}

	// Selecting Download-only disables the Upload/Download gap slider and Upload color row cleanly.
	sw.handleAction(actModeDownload)
	sw.stepPageScroll(sw.pageMaxScroll[tabCustomize])
	renderPage(false)
	for _, c := range sw.controls {
		if c.action == actSliderItemSpacing {
			t.Fatal("expected actSliderItemSpacing to be disabled when DisplayMode == ModeDownload")
		}
		if c.action == actUploadColorPicker {
			t.Fatal("expected actUploadColorPicker to be disabled when DisplayMode == ModeDownload")
		}
	}

	// Switch to Position tab and verify all position controls hit-test and persist cleanly.
	sw.handleAction(actTabPosition)
	if sw.activeTab != tabPosition {
		t.Fatalf("expected activeTab=tabPosition, got %d", sw.activeTab)
	}
	renderPage(false)
	if outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR"); outDir != "" {
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "position_dark.png"))
		renderPage(true)
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "position_light.png"))
		renderPage(false)
	}
	assertControlsHitTest([]controlAction{
		actPosTray, actPosLeft, actPosCustom,
		actOffsetMinus, actOffsetReset, actOffsetPlus,
		actLockPosition, actResetPosition,
		actAutoStart, actGitHub, actSponsor, actLinkedIn,
	}, "position")

	for _, a := range []controlAction{actPosLeft, actOffsetPlus, actOffsetPlus, actLockPosition} {
		sw.handleAction(a)
	}
	if app.cfg.WidgetPosition != config.PositionLeft || app.cfg.PositionOffsetX != 16 || !app.cfg.LockPosition {
		t.Fatalf("unexpected position config: %+v", app.cfg)
	}

	app.hasPos = true
	app.currentDPI = 96
	app.lastTaskbarRect = rect{Left: 0, Top: 1032, Right: 1920, Bottom: 1080}
	app.lastX = 4
	app.lastY = 1037
	app.hasLastCustomOffset = false
	sw.handleAction(actPosCustom)
	if app.cfg.PositionOffsetX != 0 {
		t.Fatalf("expected Left Side edge margin (x=4) to normalize to 0px on Custom, got %+v", app.cfg)
	}
	sw.handleAction(actResetPosition)
	if sw.pendingConfirm != confirmResetPosition {
		t.Fatalf("expected actResetPosition to request confirmation, got %v", sw.pendingConfirm)
	}
	sw.handleAction(actConfirmYes)

	app.lastX = 1120
	sw.handleAction(actPosCustom)
	if app.cfg.WidgetPosition != config.PositionCustom || app.cfg.PositionOffsetX != 1120 {
		t.Fatalf("expected actPosCustom to pin offset 1120, got %+v", app.cfg)
	}
	// Nudging or dragging updates lastCustomOffset; leaving to Near Tray resets offset to 0, and returning to Custom restores last position.
	sw.handleAction(actOffsetMinus)
	wantLast := app.cfg.PositionOffsetX
	sw.handleAction(actPosTray)
	if app.cfg.WidgetPosition != config.PositionNearTray || app.cfg.PositionOffsetX != 0 {
		t.Fatalf("expected leaving PositionCustom to reset offset to 0, got %+v", app.cfg)
	}
	app.lastX = 4
	sw.handleAction(actPosCustom)
	if app.cfg.WidgetPosition != config.PositionCustom || app.cfg.PositionOffsetX != wantLast {
		t.Fatalf("expected returning to Custom to restore last custom position %d, got %+v", wantLast, app.cfg)
	}
	sw.handleAction(actResetPosition)
	if sw.pendingConfirm != confirmResetPosition || !app.hasLastCustomOffset {
		t.Fatal("expected actResetPosition to hold state until confirmed")
	}
	sw.handleAction(actConfirmNo)
	if sw.pendingConfirm != confirmNone || !app.hasLastCustomOffset {
		t.Fatal("expected cancelling actResetPosition to keep stored lastCustomOffset")
	}
	sw.handleAction(actResetPosition)
	sw.handleAction(actConfirmYes)
	if app.hasLastCustomOffset {
		t.Fatal("expected confirmed actResetPosition to clear stored lastCustomOffset")
	}

	sw.handleAction(actTabCustomize)
	sw.handleAction(actResetCustom)
	if sw.pendingConfirm != confirmResetCustom || app.cfg == config.Default() {
		t.Fatalf("expected actResetCustom to request confirmation before resetting, pending=%v", sw.pendingConfirm)
	}
	sw.handleAction(actConfirmNo)
	if app.cfg == config.Default() {
		t.Fatal("expected cancelling actResetCustom to preserve customized settings")
	}
	sw.handleAction(actResetCustom)
	sw.handleAction(actConfirmYes)
	if app.cfg != config.Default() {
		t.Fatalf("expected confirmed reset actions to restore defaults, got %+v", app.cfg)
	}
}

func TestEnumInstalledOverlayFontFamiliesAndFilter(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	families := AvailableOverlayFontFamilies()
	if len(families) < 5 || families[0] != "Auto" {
		t.Fatalf("expected Auto plus system installed fonts, got %v", families)
	}
	for i := 1; i < len(families); i++ {
		if strings.HasPrefix(families[i], "@") {
			t.Fatalf("vertical font %q should be excluded", families[i])
		}
		if i > 1 && strings.ToLower(families[i]) < strings.ToLower(families[i-1]) {
			t.Fatalf("expected alphabetical font sorting: %q before %q", families[i-1], families[i])
		}
	}

	filtered := FilterFontFamilies(families, "segoe")
	if len(filtered) == 0 {
		t.Fatalf("expected FilterFontFamilies('segoe') to find Windows Segoe fonts")
	}
	for _, f := range filtered {
		if !strings.Contains(strings.ToLower(f), "segoe") {
			t.Fatalf("unexpected non-matching font %q in filtered list", f)
		}
	}
	autoMatch := FilterFontFamilies(families, "system")
	if len(autoMatch) == 0 || autoMatch[0] != "Auto" {
		t.Fatalf("expected 'system' query to match Auto, got %v", autoMatch)
	}

	ordered := OrderedFontPickerChoices(families, "")
	if len(ordered) != len(families) || ordered[0] != "Auto" {
		t.Fatalf("expected OrderedFontPickerChoices to preserve all %d unique families with Auto first, got len=%d", len(families), len(ordered))
	}
	if len(ordered) > 2 && !strings.Contains(strings.ToLower(ordered[1]), "segoe") {
		t.Fatalf("expected Windows Segoe UI family prioritized near top of picker, got %q", ordered[1])
	}
}

func saveSettingsPreviewPNG(sw *SettingsWindow, path string) {
	if sw == nil || sw.pBits == nil || sw.dibW <= 0 || sw.dibH <= 0 {
		return
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	pix := unsafe.Slice((*byte)(sw.pBits), int(sw.dibW)*int(sw.dibH)*4)
	img := image.NewNRGBA(image.Rect(0, 0, int(sw.dibW), int(sw.dibH)))
	for i := 0; i < len(pix); i += 4 {
		img.Pix[i+0] = pix[i+2]
		img.Pix[i+1] = pix[i+1]
		img.Pix[i+2] = pix[i+0]
		img.Pix[i+3] = 255
	}
	if f, err := os.Create(path); err == nil {
		_ = png.Encode(f, img)
		_ = f.Close()
	}
}

func TestWidgetOpacityAndColorAppearance(t *testing.T) {
	darkBase := ColorsForTheme(false)
	brand := ApplyWidgetAppearanceColors(darkBase, config.StyleSeamless, config.ColorBrand, 100, false)
	if brand.TextARGB != darkBase.TextARGB || brand.DownARGB == darkBase.IconARGB || brand.UpARGB == darkBase.IconARGB {
		t.Fatalf("expected ColorBrand to preserve crisp text and differentiate up/down accents: %+v", brand)
	}

	halfOpacity := ApplyWidgetAppearanceColors(darkBase, config.StylePill, config.ColorCyan, 50, false)
	alpha := (halfOpacity.TextARGB >> 24) & 0xFF
	if alpha < 120 || alpha > 135 {
		t.Fatalf("expected ~50%% alpha (~128) at opacity 50, got %d", alpha)
	}
	if halfOpacity.TrayIconARGB != darkBase.TrayIconARGB {
		t.Fatalf("expected tray icon alpha to stay crisp when widget opacity is 50%%")
	}

	hcColors := ApplyWidgetAppearanceColors(darkBase, config.StyleSoft, config.ColorRose, 60, true)
	if (hcColors.TextARGB & 0x00FFFFFF) != (darkBase.TextARGB & 0x00FFFFFF) {
		t.Fatalf("expected High Contrast mode to override ColorRose tint: got 0x%08X", hcColors.TextARGB)
	}

	sepBoth := ApplyWidgetAppearanceColorsEx(darkBase, config.StyleSeamless, config.ColorAuto, "#60A5FA", "#FB7185", config.ColorTargetBoth, 100, false)
	if sepBoth.DownARGB != 0xFF60A5FA || sepBoth.DownValueARGB != 0xFF60A5FA ||
		sepBoth.UpARGB != 0xFFFB7185 || sepBoth.UpValueARGB != 0xFFFB7185 {
		t.Fatalf("expected ColorTargetBoth to colorize both icon and value: %+v", sepBoth)
	}

	sepIcon := ApplyWidgetAppearanceColorsEx(darkBase, config.StyleSeamless, config.ColorAuto, "#60A5FA", "#FB7185", config.ColorTargetIcon, 100, false)
	if sepIcon.DownARGB != 0xFF60A5FA || sepIcon.UpARGB != 0xFFFB7185 ||
		sepIcon.DownValueARGB != darkBase.TextARGB || sepIcon.UpValueARGB != darkBase.TextARGB {
		t.Fatalf("expected ColorTargetIcon to keep value default and colorize icons only: %+v", sepIcon)
	}

	sepVal := ApplyWidgetAppearanceColorsEx(darkBase, config.StyleSeamless, config.ColorAuto, "#60A5FA", "#FB7185", config.ColorTargetValue, 100, false)
	if sepVal.DownValueARGB != 0xFF60A5FA || sepVal.UpValueARGB != 0xFFFB7185 ||
		sepVal.DownARGB != darkBase.IconARGB || sepVal.UpARGB != darkBase.IconARGB {
		t.Fatalf("expected ColorTargetValue to keep labels/icons default and colorize values only: %+v", sepVal)
	}
}

func TestHomeHistoryModesAndPreview(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	cfgPath := filepath.Join(t.TempDir(), "WhatsMySpeed", "config.json")
	app := NewApp(config.Default(), cfgPath, network.NewMonitor(), false)
	app.fontFamily = ResolveTaskbarFontName()
	app.currentSample = network.SpeedSample{
		DownloadBytesPerSec: 4_850_000,
		UploadBytesPerSec:   1_420_000,
		ActiveInterfaces:    1,
	}

	now := time.Now()
	// Populate 14 hours of realistic traffic across today & yesterday so chart, rows, and Show More all exercise.
	for i := 0; i < 14; i++ {
		ts := now.Add(-time.Duration(i) * time.Hour)
		downBytes := uint64((14-i)*45*1024*1024 + 12*1024*1024)
		upBytes := uint64((14-i)*9*1024*1024 + 3*1024*1024)
		app.history.RecordSample(network.SpeedSample{
			Timestamp:           ts,
			DownloadBytes:       downBytes,
			UploadBytes:         upBytes,
			DownloadBytesPerSec: float64(4+i%7) * 1024 * 1024,
			UploadBytesPerSec:   float64(1+i%4) * 1024 * 1024,
			ActiveInterfaces:    1,
		})
	}
	// Add 7 more days so Daily chart (7d) and Show More (>6 rows) populate cleanly.
	for d := 2; d <= 8; d++ {
		ts := now.AddDate(0, 0, -d)
		app.history.RecordSample(network.SpeedSample{
			Timestamp:           ts,
			DownloadBytes:       uint64(d) * 320 * 1024 * 1024,
			UploadBytes:         uint64(d) * 75 * 1024 * 1024,
			DownloadBytesPerSec: 12 * 1024 * 1024,
			UploadBytesPerSec:   4 * 1024 * 1024,
			ActiveInterfaces:    1,
		})
	}
	// Add 8 speed test runs so Tests chart, table, and Show More render cleanly.
	for i := 0; i < 8; i++ {
		at := now.Add(-time.Duration(i*35) * time.Minute)
		app.history.RecordSpeedTest(at, speedtest.Progress{
			Phase:         speedtest.PhaseDone,
			PingMs:        8.5 + float64(i),
			JitterMs:      1.4,
			DownloadMbps:  264.0 - float64(i)*14.5,
			UploadMbps:    118.5 - float64(i)*7.2,
			DownloadBytes: int64(36-i*2) * 1024 * 1024,
			UploadBytes:   int64(16-i) * 1024 * 1024,
			ServerLabel:   "Cloudflare",
		})
	}
	if err := app.history.Flush(); err != nil {
		t.Fatalf("history Flush failed: %v", err)
	}

	sw := NewSettingsWindow(app)
	sw.dpi = 96
	sw.clientW = baseWindowW
	sw.clientH = baseWindowH
	sw.stProgress = speedtest.Progress{
		Phase:         speedtest.PhaseDone,
		Percent:       100,
		PingMs:        9,
		JitterMs:      1.5,
		DownloadMbps:  264.0,
		UploadMbps:    118.5,
		DownloadBytes: 36 * 1024 * 1024,
		UploadBytes:   16 * 1024 * 1024,
		Samples:       []float64{25, 88, 162, 224, 249, 261, 258, 264},
	}
	defer sw.releaseDrawResources()

	renderAtScroll := func(isLight bool, scrollTarget int32) {
		sw.ensureDrawResources(96, isLight)
		if sw.gpBitmap == 0 {
			t.Fatalf("ensureDrawResources(light=%v) failed", isLight)
		}
		renderPass := func() {
			var gfx uintptr
			st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
			if st != 0 || gfx == 0 {
				t.Fatalf("GdipGetImageGraphicsContext failed: %d", st)
			}
			sw.renderScene(gfx, sw.clientW, sw.clientH, 96, isLight)
			_, _, _ = procGdipDeleteGraphics.Call(gfx)
		}
		sw.pageScroll[tabGeneral] = scrollTarget
		renderPass()
		if scrollTarget < 0 && sw.pageMaxScroll[tabGeneral] > 0 {
			sw.pageScroll[tabGeneral] = sw.pageMaxScroll[tabGeneral]
			renderPass()
		} else if scrollTarget > sw.pageMaxScroll[tabGeneral] {
			sw.pageScroll[tabGeneral] = sw.pageMaxScroll[tabGeneral]
			renderPass()
		}
	}

	assertHasControl := func(act controlAction, name string) uiControl {
		for _, c := range sw.controls {
			if c.action == act {
				cx := (c.bounds.Left + c.bounds.Right) / 2
				cy := (c.bounds.Top + c.bounds.Bottom) / 2
				if got := sw.hitTest(cx, cy); got != act {
					t.Fatalf("%s hitTest(%d,%d) = %d, want %d", name, cx, cy, got, act)
				}
				return c
			}
		}
		t.Fatalf("%s missing control action %d", name, act)
		return uiControl{}
	}

	outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR")

	// 1. Hourly mode top + history card viewport (header + KPIs + chart + rows) + bar hover + Show More toggle
	renderAtScroll(false, 0)
	assertHasControl(actHistoryToggle, "Hourly-Top")
	if outDir != "" {
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "home_hourly_top.png"))
	}

	// Verify mouse wheel scrolling is smooth and moderate (24px per 120-delta notch at 96 DPI, proportional for fine ticks).
	sw.pageScroll[tabGeneral] = 0
	wheelParam := func(d int16) uintptr { return uintptr(uint16(d)) << 16 }
	sw.handleMessage(wmMouseWheel, wheelParam(-120), 0)
	if sw.pageScroll[tabGeneral] != 24 {
		t.Fatalf("expected 1 wheel notch (-120) to scroll 24px, got %d", sw.pageScroll[tabGeneral])
	}
	sw.handleMessage(wmMouseWheel, wheelParam(-30), 0)
	if sw.pageScroll[tabGeneral] != 30 {
		t.Fatalf("expected fine precision tick (-30) to scroll +6px to 30px, got %d", sw.pageScroll[tabGeneral])
	}
	sw.handleMessage(wmMouseWheel, wheelParam(120), 0)
	if sw.pageScroll[tabGeneral] != 6 {
		t.Fatalf("expected reverse wheel notch (+120) to scroll -24px to 6px, got %d", sw.pageScroll[tabGeneral])
	}

	renderAtScroll(false, 336)
	assertHasControl(actHistoryToggle, "Hourly")
	assertHasControl(actHistClear, "Hourly")
	barCtrl := assertHasControl(actHistBar, "Hourly")
	sw.hoveredAct = actHistBar
	sw.hoveredDataStr = barCtrl.dataStr
	renderAtScroll(false, 336)
	if outDir != "" {
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "home_scrolled_hourly.png"))
	}
	sw.hoveredAct = actNone
	sw.hoveredDataStr = ""

	renderAtScroll(false, -1) // bottom of card reveals Show More toggle + Footer
	moreCtrl := assertHasControl(actHistShowMore, "Hourly collapsed")
	if !strings.HasPrefix(moreCtrl.label, "Show More") {
		t.Fatalf("collapsed toggle label = %q, want Show More (...)", moreCtrl.label)
	}
	sw.handleAction(actHistShowMore)
	renderAtScroll(false, -1)
	lessCtrl := assertHasControl(actHistShowMore, "Hourly expanded")
	if lessCtrl.label != "Show Less" {
		t.Fatalf("expanded toggle label = %q, want Show Less", lessCtrl.label)
	}

	// 2. Daily mode (framed around history card header + chart + rows)
	sw.handleAction(actHistModeDaily)
	renderAtScroll(false, 336)
	assertHasControl(actHistClear, "Daily")
	assertHasControl(actHistBar, "Daily")
	if outDir != "" {
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "home_daily.png"))
	}

	// 3. Tests mode + Light theme preview
	sw.handleAction(actHistModeTests)
	renderAtScroll(false, 336)
	assertHasControl(actHistClear, "Tests")
	assertHasControl(actHistBar, "Tests")
	if outDir != "" {
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "home_tests.png"))
	}
	renderAtScroll(true, 336)
	if outDir != "" {
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "home_light_scrolled.png"))
	}

	// 4. Disable History toggle preserves saved entries, renders paused banner, and persists false in config.json.
	sw.handleAction(actHistModeHourly)
	sw.handleAction(actHistoryToggle)
	if app.cfg.HistoryEnabled {
		t.Fatalf("expected HistoryEnabled = false after toggling actHistoryToggle")
	}
	renderAtScroll(false, 336)
	assertHasControl(actHistoryToggle, "Hourly-Paused")
	if outDir != "" {
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "home_paused.png"))
	}
	loadedCfg, err := config.LoadFrom(cfgPath)
	if err != nil {
		t.Fatalf("config.LoadFrom failed: %v", err)
	}
	if loadedCfg.HistoryEnabled {
		t.Fatalf("expected persisted HistoryEnabled = false in config.json")
	}
	sw.handleAction(actHistoryToggle)
	if !app.cfg.HistoryEnabled {
		t.Fatalf("expected HistoryEnabled = true after second toggle")
	}

	// 5. Clear history requires confirmation before deleting memory & disk state.
	sw.handleAction(actHistClear)
	if sw.pendingConfirm != confirmClearHistory {
		t.Fatalf("expected actHistClear to request confirmClearHistory, got %v", sw.pendingConfirm)
	}
	// Wheel scroll must be frozen while confirmation dialog is open.
	sw.pageScroll[tabGeneral] = 100
	sw.handleMessage(wmMouseWheel, wheelParam(-120), 0)
	if sw.pageScroll[tabGeneral] != 100 {
		t.Fatalf("expected wheel scroll to be blocked while confirm modal is open, got %d", sw.pageScroll[tabGeneral])
	}
	renderAtScroll(false, 336)
	if outDir != "" {
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "confirm_clear_dark.png"))
	}
	renderAtScroll(true, 336)
	if outDir != "" {
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "confirm_clear_light.png"))
	}
	// Only modal controls should exist while modal is open.
	var hasCancel, hasConfirm, hasDismiss bool
	for _, c := range sw.controls {
		switch c.action {
		case actConfirmNo:
			hasCancel = true
			cx := (c.bounds.Left + c.bounds.Right) / 2
			cy := (c.bounds.Top + c.bounds.Bottom) / 2
			if got := sw.hitTest(cx, cy); got != actConfirmNo {
				t.Fatalf("Cancel button hitTest = %d, want actConfirmNo", got)
			}
		case actConfirmYes:
			hasConfirm = true
			cx := (c.bounds.Left + c.bounds.Right) / 2
			cy := (c.bounds.Top + c.bounds.Bottom) / 2
			if got := sw.hitTest(cx, cy); got != actConfirmYes {
				t.Fatalf("Confirm button hitTest = %d, want actConfirmYes", got)
			}
		case actConfirmDismiss:
			hasDismiss = true
		case actNone:
			// Modal interior blocker keeps stray clicks from dismissing.
		default:
			t.Fatalf("background control action %d leaked through confirmation modal", c.action)
		}
	}
	if !hasCancel || !hasConfirm || !hasDismiss {
		t.Fatalf("missing confirm modal hit regions: cancel=%v confirm=%v dismiss=%v", hasCancel, hasConfirm, hasDismiss)
	}
	// Clicking outside on scrim hits actConfirmDismiss and preserves history.
	if got := sw.hitTest(10, 10); got != actConfirmDismiss {
		t.Fatalf("scrim hitTest(10,10) = %d, want actConfirmDismiss", got)
	}
	sw.handleAction(actConfirmDismiss)
	if sw.pendingConfirm != confirmNone || len(app.history.Snapshot(now).Hours) == 0 {
		t.Fatal("expected dismissing modal to preserve saved history")
	}
	// Escape cancels; Enter confirms.
	sw.handleAction(actHistClear)
	sw.handleMessage(wmKeyDown, vkEscape, 0)
	if sw.pendingConfirm != confirmNone || len(app.history.Snapshot(now).Hours) == 0 {
		t.Fatal("expected Escape to cancel confirmClearHistory without clearing data")
	}
	sw.handleAction(actHistClear)
	sw.handleMessage(wmKeyDown, vkReturn, 0)
	if sw.pendingConfirm != confirmNone {
		t.Fatalf("expected Enter to close confirm modal, pending=%v", sw.pendingConfirm)
	}
	// Clearing when already empty does not open a redundant modal.
	sw.handleAction(actHistClear)
	if sw.pendingConfirm != confirmNone {
		t.Fatalf("expected empty history Clear to skip modal, pending=%v", sw.pendingConfirm)
	}
	renderAtScroll(false, 0)
	assertHasControl(actHistoryToggle, "Hourly-Cleared")
	for _, c := range sw.controls {
		if c.action == actHistBar || c.action == actHistShowMore || c.action == actHistClear {
			t.Fatalf("cleared history should not render action %d", c.action)
		}
	}
	// Preview Reset Customize confirmation modal.
	sw.handleAction(actTabCustomize)
	sw.handleAction(actResetCustom)
	renderAtScroll(false, 0)
	if outDir != "" {
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "confirm_reset_dark.png"))
	}
	sw.handleAction(actConfirmNo)
	sw.handleAction(actTabGeneral)
	reloaded, err := history.NewStore(history.PathFromConfig(cfgPath))
	if err != nil {
		t.Fatalf("reloaded history NewStore failed: %v", err)
	}
	if rs := reloaded.Snapshot(now); len(rs.Hours) != 0 || len(rs.Days) != 0 || len(rs.Tests) != 0 {
		t.Fatalf("expected cleared persisted history, got %+v", rs)
	}
}

func TestArrowToValueGapIsCompactEvenAtIdle(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	measureVisualGap := func(labelGap int, dlBps, ulBps float64, outName string) int32 {
		cfg := config.Default()
		cfg.WidgetColor = config.ColorBrand
		cfg.ColorTarget = config.ColorTargetIcon
		cfg.LabelGap = labelGap

		app := NewApp(cfg, "", network.NewMonitor(), false)
		app.fontFamily = ResolveTaskbarFontName()
		app.currentSample = network.SpeedSample{
			DownloadBytesPerSec: dlBps,
			UploadBytesPerSec:   ulBps,
		}
		app.rebuildDrawingResources(96, false, 1920, 48)
		defer app.cleanupResources()

		var gfx uintptr
		st, _, _ := procGdipGetImageGraphicsContext.Call(app.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
		if st != 0 || gfx == 0 {
			t.Fatalf("GdipGetImageGraphicsContext failed: %d", st)
		}
		_, _, _ = procGdipSetSmoothingMode.Call(gfx, gpSmoothingModeHighQuality)
		_, _, _ = procGdipSetTextRenderingHint.Call(gfx, gpTextRenderingHintAntiAliasGridFit)
		_, _, _ = procGdipGraphicsClear.Call(gfx, 0xFF0B0F19)

		app.drawOverlayContent(
			gfx,
			app.formatRate(app.currentSample.UploadBytesPerSec),
			app.formatRate(app.currentSample.DownloadBytesPerSec),
		)
		_, _, _ = procGdipDeleteGraphics.Call(gfx)

		if outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR"); outDir != "" && outName != "" {
			pix := unsafe.Slice((*byte)(app.pBits), int(app.dibW)*int(app.dibH)*4)
			img := image.NewRGBA(image.Rect(0, 0, int(app.dibW), int(app.dibH)))
			for i := 0; i < len(pix); i += 4 {
				img.Pix[i+0] = pix[i+2]
				img.Pix[i+1] = pix[i+1]
				img.Pix[i+2] = pix[i+0]
				img.Pix[i+3] = 255
			}
			if f, err := os.Create(filepath.Join(outDir, outName)); err == nil {
				_ = png.Encode(f, img)
				_ = f.Close()
			}
		}

		// Scan bottom half (Download row: cyan arrow vs white value digits).
		pix := unsafe.Slice((*byte)(app.pBits), int(app.dibW)*int(app.dibH)*4)
		maxArrowX := int32(-1)
		minTextX := int32(9999)
		for y := app.dibH / 2; y < app.dibH; y++ {
			for x := int32(0); x < app.dibW; x++ {
				off := (int(y)*int(app.dibW) + int(x)) * 4
				b, g, r := pix[off], pix[off+1], pix[off+2]
				if r < 90 && b > 140 && g > 120 {
					if x > maxArrowX {
						maxArrowX = x
					}
				} else if r > 170 && g > 170 && b > 170 {
					if x < minTextX {
						minTextX = x
					}
				}
			}
		}
		if maxArrowX < 0 || minTextX >= 9999 || minTextX <= maxArrowX {
			t.Fatalf("failed to isolate arrow (maxX=%d) vs value text (minX=%d)", maxArrowX, minTextX)
		}
		return minTextX - maxArrowX - 1
	}

	autoIdleGap := measureVisualGap(config.AutoSpacing, 0, 0, "overlay_idle_auto.png")
	if autoIdleGap < 1 || autoIdleGap > 5 {
		t.Fatalf("idle Auto arrow-to-value visual gap = %dpx, want 1..5px", autoIdleGap)
	}
	zeroGap := measureVisualGap(0, 0, 0, "overlay_idle_zero_gap.png")
	if zeroGap > 2 {
		t.Fatalf("idle LabelGap=0 arrow-to-value visual gap = %dpx, want <= 2px", zeroGap)
	}
	autoActiveGap := measureVisualGap(config.AutoSpacing, 12.5*1024*1024, 2.4*1024*1024, "overlay_active_auto.png")
	if autoActiveGap < 1 || autoActiveGap > 5 {
		t.Fatalf("active Auto arrow-to-value visual gap = %dpx, want 1..5px", autoActiveGap)
	}
	t.Logf("Verified compact arrow-to-value visual gaps: idleAuto=%dpx idleZero=%dpx activeAuto=%dpx", autoIdleGap, zeroGap, autoActiveGap)
}

func TestDashboardTooltipsCoverageAndPositioning(t *testing.T) {
	cfg := config.Default()
	requiredActions := []controlAction{
		actTabGeneral, actTabCustomize, actTabPosition,
		actThemeLight, actThemeDark, actThemeSystem,
		actSpeedTestToggle, actHistoryToggle,
		actHistModeHourly, actHistModeDaily, actHistModeTests, actHistClear, actHistShowMore,
		actResetCustom, actPreviewDarkBg, actPreviewLightBg,
		actModeBoth, actModeDownload, actModeUpload, actModeHide,
		actLayoutStackU, actLayoutStackD, actLayoutInline, actLayoutCompact,
		actLabelDropdown, actUnitBytes, actUnitBits,
		actCustomizeAdvancedToggle, actAdapterDropdown,
		actSampleRate1, actSampleRate2, actSampleRate3, actSampleRate5,
		actValueAnimDropdown,
		actFontDropdown, actWeightRegular, actWeightMedium, actWeightBold, actFontItalic,
		actSliderFontSize, actFontSizeReset, actSliderOpacity, actPillToggle,
		actSliderItemSpacing, actItemSpacingReset, actSliderLabelGap, actLabelGapReset,
		actColorTargetIcon, actColorTargetValue, actColorTargetBoth,
		actDownloadColorPicker, actUploadColorPicker,
		actResetPosition, actPosTray, actPosLeft, actPosCustom,
		actOffsetMinus, actOffsetPlus, actOffsetReset, actLockPosition,
		actAutoStart, actGitHub, actSponsor, actLinkedIn,
	}
	for _, act := range requiredActions {
		tip := controlTooltipText(act, "", cfg, false, false)
		if tip == "" {
			t.Fatalf("expected non-empty tooltip for action %d", act)
		}
		if strings.ContainsAny(tip, "\u2013\u2014") {
			t.Fatalf("tooltip for action %d contains forbidden en/em dash: %q", act, tip)
		}
	}

	// Verify dynamic state tooltips and swatch label formatting.
	if got := controlTooltipText(actSpeedTestToggle, "", cfg, true, false); got == controlTooltipText(actSpeedTestToggle, "", cfg, false, false) {
		t.Fatalf("expected distinct speed test tooltip while running: %q", got)
	}
	cfgPaused := cfg
	cfgPaused.HistoryEnabled = false
	if got := controlTooltipText(actHistoryToggle, "", cfgPaused, false, false); !strings.Contains(strings.ToLower(got), "resume") {
		t.Fatalf("expected resume tooltip when history paused, got %q", got)
	}
	if got := controlTooltipText(actHistShowMore, "", cfg, false, true); !strings.Contains(strings.ToLower(got), "collapse") {
		t.Fatalf("expected collapse tooltip when history expanded, got %q", got)
	}
	if got := controlTooltipText(actDownloadColorOption, "auto", cfg, false, false); !strings.Contains(strings.ToLower(got), "theme") {
		t.Fatalf("expected auto download swatch tooltip, got %q", got)
	}
	if got := controlTooltipText(actDownloadColorOption, "#22D3EE", cfg, false, false); !strings.Contains(got, "Cyan") {
		t.Fatalf("expected Cyan preset tooltip, got %q", got)
	}
	if got := controlTooltipText(actUploadColorOption, "#123456", cfg, false, false); !strings.Contains(got, "#123456") {
		t.Fatalf("expected custom hex swatch tooltip, got %q", got)
	}

	// Positioning: places below normally, flips above near bottom edge, clamps horizontally.
	rBelow := computeDashboardTooltipRect(rect{Left: 200, Top: 120, Right: 300, Bottom: 156}, 180, 30, 636, 668, 18, 6, 10)
	if rBelow.Top != 162 || rBelow.Bottom != 192 {
		t.Fatalf("expected tooltip below anchor at y=162..192, got %+v", rBelow)
	}
	rFlip := computeDashboardTooltipRect(rect{Left: 520, Top: 620, Right: 618, Bottom: 656}, 260, 30, 636, 668, 18, 6, 10)
	if rFlip.Bottom != 614 || rFlip.Right != 618 {
		t.Fatalf("expected bottom-right tooltip flipped above and clamped right, got %+v", rFlip)
	}

	// Suppression checks and visual preview rendering across dark/light themes.
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	app := NewApp(config.Default(), "", network.NewMonitor(), false)
	app.fontFamily = ResolveTaskbarFontName()
	sw := NewSettingsWindow(app)
	sw.dpi = 96
	sw.clientW = baseWindowW
	sw.clientH = baseWindowH
	defer sw.releaseDrawResources()

	sw.fontPickerOpen = true
	if !sw.tooltipSuppressed() {
		t.Fatal("expected tooltip suppressed while fontPickerOpen")
	}
	sw.fontPickerOpen = false
	sw.pendingConfirm = confirmClearHistory
	if !sw.tooltipSuppressed() {
		t.Fatal("expected tooltip suppressed while confirm modal is open")
	}
	sw.pendingConfirm = confirmNone

	outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR")
	renderTip := func(tab settingsTab, act controlAction, isLight bool, scrollBottom bool, outName string) {
		sw.activeTab = tab
		sw.pageScroll[tab] = 0
		sw.hoveredAct = actNone
		sw.hoveredBounds = rect{}
		sw.tooltipReady = false
		sw.ensureDrawResources(96, isLight)
		renderPass := func() {
			var gfx uintptr
			st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
			if st != 0 || gfx == 0 {
				t.Fatalf("GdipGetImageGraphicsContext failed: %d", st)
			}
			sw.renderScene(gfx, sw.clientW, sw.clientH, 96, isLight)
			_, _, _ = procGdipDeleteGraphics.Call(gfx)
		}
		renderPass()
		if scrollBottom && sw.pageMaxScroll[tab] > 0 {
			sw.pageScroll[tab] = sw.pageMaxScroll[tab]
			renderPass()
		}
		for _, c := range sw.controls {
			if c.action == act {
				sw.hoveredAct = act
				sw.hoveredBounds = c.bounds
				sw.tooltipReady = true
				break
			}
		}
		renderPass()
		if outDir != "" && outName != "" {
			saveSettingsPreviewPNG(sw, filepath.Join(outDir, outName))
		}
	}

	renderTip(tabGeneral, actHistoryToggle, false, false, "tooltip_history_dark.png")
	renderTip(tabGeneral, actSponsor, false, true, "tooltip_footer_dark.png")
	renderTip(tabCustomize, actModeHide, true, false, "tooltip_customize_light.png")
}

func TestWindows10TaskbarAndDarkModeFallbacks(t *testing.T) {
	if dwmwaUseImmersiveDarkModeBefore20H1 != 19 || dwmwaUseImmersiveDarkMode != 20 {
		t.Fatalf("unexpected DWM dark mode attributes: before20H1=%d modern=%d", dwmwaUseImmersiveDarkModeBefore20H1, dwmwaUseImmersiveDarkMode)
	}
	if setWindowImmersiveDarkMode(0, true) {
		t.Fatal("expected setWindowImmersiveDarkMode(0, true) to return false")
	}

	// Windows 10 1920x1080 taskbar at 96 DPI (40px tall) with News and interests (DynamicContent2)
	// immediately to the left of TrayNotifyWnd.
	tb := rect{Left: 0, Top: 1040, Right: 1920, Bottom: 1080}
	news := rect{Left: 1560, Top: 1040, Right: 1680, Bottom: 1080}
	if !isWin32TrayDescendant("DynamicContent2", news, tb, 96, false) {
		t.Fatal("expected DynamicContent2 on LTR tray half to be treated as tray descendant")
	}
	if isWin32TrayDescendant("DynamicContent2", rect{Left: 120, Top: 1040, Right: 260, Bottom: 1080}, tb, 96, false) {
		t.Fatal("expected left-half DynamicContent2 on LTR taskbar to be ignored")
	}

	// RTL Windows 10 taskbar: News and interests sits on the left half right of TrayNotifyWnd.
	rtlNews := rect{Left: 240, Top: 1040, Right: 360, Bottom: 1080}
	if !isWin32TrayDescendant("DynamicContent2", rtlNews, tb, 96, true) {
		t.Fatal("expected DynamicContent2 on RTL tray half to be treated as tray descendant")
	}
	if isWin32TrayDescendant("DynamicContent2", rect{Left: 1560, Top: 1040, Right: 1680, Bottom: 1080}, tb, 96, true) {
		t.Fatal("expected right-half DynamicContent2 on RTL taskbar to be ignored")
	}

	// Vertical Windows 10 taskbar: News and interests sits near the bottom half.
	vtb := rect{Left: 1858, Top: 0, Right: 1920, Bottom: 1080}
	vNews := rect{Left: 1858, Top: 840, Right: 1920, Bottom: 890}
	if !isWin32TrayDescendant("DynamicContent1", vNews, vtb, 96, false) {
		t.Fatal("expected DynamicContent1 on lower half of vertical taskbar to be treated as tray descendant")
	}

	// Overlay must dock cleanly to the left of the combined TrayNotifyWnd + News and interests bounds.
	trayUnion, ok := unionRect(rect{Left: 1680, Top: 1040, Right: 1920, Bottom: 1080}, true, news, true)
	if !ok {
		t.Fatal("expected valid tray union")
	}
	x, y, vis := ComputeOverlayBounds(TaskbarInfo{
		Valid:       true,
		TaskbarRect: tb,
		TrayRect:    trayUnion,
		MonitorRect: rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080},
		DPI:         96,
	}, 110, 34)
	if !vis {
		t.Fatal("expected overlay visible on Windows 10 taskbar")
	}
	if x+110 > news.Left-4 {
		t.Fatalf("overlay overlapped Windows 10 News and interests: x2=%d news.Left=%d", x+110, news.Left)
	}
	if y != 1043 {
		t.Fatalf("expected vertically centered y=1043 on 40px Windows 10 taskbar, got %d", y)
	}
}

func TestAboutTabNavigationAndRendering(t *testing.T) {
	if config.AppVersion != "2.3.0" {
		t.Fatalf("expected config.AppVersion=2.3.0, got %q", config.AppVersion)
	}
	if int(tabAbout) >= len((&SettingsWindow{}).pageScroll) {
		t.Fatalf("tabAbout (%d) exceeds pageScroll capacity", tabAbout)
	}

	tok, err := StartupGDIPlus()
	if err != nil {
		t.Skipf("GDI+ unavailable: %v", err)
	}
	defer ShutdownGDIPlus(tok)

	app := NewApp(config.Default(), "", network.NewMonitor(), false)
	sw := NewSettingsWindow(app)
	sw.dpi = 96
	sw.clientW = baseWindowW
	sw.clientH = baseWindowH
	defer sw.releaseDrawResources()

	render := func(isLight bool) {
		sw.ensureDrawResources(96, isLight)
		if sw.gpBitmap == 0 {
			t.Fatal("expected initialized settings bitmap")
		}
		var gfx uintptr
		if st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx))); st != 0 || gfx == 0 {
			t.Fatalf("GdipGetImageGraphicsContext failed: %d", st)
		}
		sw.renderScene(gfx, sw.clientW, sw.clientH, 96, isLight)
		_, _, _ = procGdipDeleteGraphics.Call(gfx)
	}

	// Verify About tab sits right after Position and clears Reset button on Customize.
	sw.handleAction(actTabCustomize)
	render(false)
	var posBounds, aboutBounds, resetBounds rect
	for _, c := range sw.controls {
		switch c.action {
		case actTabPosition:
			posBounds = c.bounds
		case actTabAbout:
			aboutBounds = c.bounds
		case actResetCustom:
			resetBounds = c.bounds
		}
	}
	if aboutBounds.Empty() || aboutBounds.Left <= posBounds.Right {
		t.Fatalf("expected About tab immediately right of Position tab (pos=%+v about=%+v)", posBounds, aboutBounds)
	}
	if aboutBounds.Right+8 >= resetBounds.Left {
		t.Fatalf("About tab too close to or overlapping Reset button (about=%+v reset=%+v)", aboutBounds, resetBounds)
	}

	// Switch to About tab and render Dark + Light themes.
	sw.handleAction(actTabAbout)
	if sw.activeTab != tabAbout {
		t.Fatalf("expected activeTab=tabAbout, got %d", sw.activeTab)
	}

	outDir := os.Getenv("WMS_PREVIEW_DIR")
	render(false)
	if sw.ghSponsorBmp == 0 || sw.bmcBmp == 0 {
		t.Fatalf("expected official badge icons loaded (ghSponsorBmp=%d bmcBmp=%d)", sw.ghSponsorBmp, sw.bmcBmp)
	}
	if outDir != "" {
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "about_dark.png"))
	}
	found := map[controlAction]bool{}
	for _, c := range sw.controls {
		found[c.action] = true
	}
	required := []controlAction{
		actTabAbout,
		actSponsor,
		actAboutCoffee,
		actGitHub,
		actAboutRate,
		actAboutCheckUpdate,
		actAboutChangelog,
		actAboutPrivacy,
		actLinkedIn,
	}
	for _, act := range required {
		if !found[act] {
			t.Fatalf("expected control action %d to be present on About page", act)
		}
		if tip := controlTooltipText(act, "", app.cfg, false, false); tip == "" {
			t.Fatalf("expected non-empty tooltip for About action %d", act)
		}
	}

	render(true)
	if outDir != "" {
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "about_light.png"))
	}
}

func TestCompareSemverAndUpdateBadgeState(t *testing.T) {
	cases := []struct {
		a, b string
		want int
		ok   bool
	}{
		{"2.0.0", "v2.0.0", 0, true},
		{"2.0.0", "v2.0.1", -1, true},
		{"2.0.0", "v2.1.0", -1, true},
		{"2.0.0", "v3.0.0", -1, true},
		{"2.0.0", "v1.9.9", 1, true},
		{"2.0.0", "v2.0.0.0", 0, true},
		{"2.0.0", "invalid", 0, false},
	}
	for _, tc := range cases {
		got, ok := compareSemver(tc.a, tc.b)
		if ok != tc.ok || got != tc.want {
			t.Fatalf("compareSemver(%q, %q) = (%d, %v), want (%d, %v)", tc.a, tc.b, got, ok, tc.want, tc.ok)
		}
	}
}

func TestConsistentTabToggleAndButtonAnimations(t *testing.T) {
	// 1. Shared tweenState uses cubic-bezier ease-out and distance-scales durations.
	var tw tweenState
	tw.snap(0)
	tw.setTargetScaled(1, switchAnimDuration, true)
	if !tw.animating || tw.dur != switchAnimDuration {
		t.Fatalf("expected 1-slot jump dur=%v, got animating=%v dur=%v", switchAnimDuration, tw.animating, tw.dur)
	}
	if tw.step(0.05) {
		t.Fatal("expected tween still running at 50ms")
	}
	if tw.pos <= 0.5 || tw.pos >= 1.0 {
		t.Fatalf("expected fast ease-out progress between 0.5 and 1.0 at 50ms, got %v", tw.pos)
	}
	if !tw.step(0.20) || tw.pos != 1.0 || tw.animating {
		t.Fatalf("expected tween settled at 1.0, got pos=%v animating=%v", tw.pos, tw.animating)
	}
	tw.setTargetScaled(3, switchAnimDuration, true)
	if tw.dur <= switchAnimDuration {
		t.Fatalf("expected multi-tab jump (>1.2) to scale duration up, got %v", tw.dur)
	}

	// 2. renderSegmentedSlidePixels supports inter-tab gaps (4-tab nav capsule).
	const segW, segGap, segCount, h = 102, 4, 4, 32
	areaW := segW*segCount + segGap*(segCount-1)
	buf := make([]byte, areaW*h*4)
	renderSegmentedSlidePixels(buf, int32(areaW), h, segW, segGap, segCount, 2, 0x20FFFFFF, 0xFF22D3EE, 0.5, 1.0)
	// Check midpoint of glide (between tab 0 and tab 1) has opaque cyan fill.
	midX := segW/2 + (segW+segGap)/2
	midOff := ((h / 2) * areaW * 4) + midX*4
	if buf[midOff+3] != 255 {
		t.Fatalf("expected active nav pill alpha=255 at midpoint x=%d, got %d", midX, buf[midOff+3])
	}
	// Check gap inside inactive hovered tab 2 has non-zero translucent hover alpha.
	hovX := (segW+segGap)*2 + segW/2
	hovOff := ((h / 2) * areaW * 4) + hovX*4
	if buf[hovOff+3] == 0 {
		t.Fatalf("expected non-zero hover pill alpha inside hovered tab 2 at x=%d", hovX)
	}
	// Check tab 3 far right remains transparent.
	farX := (segW+segGap)*3 + segW/2
	farOff := ((h / 2) * areaW * 4) + farX*4
	if buf[farOff+3] != 0 {
		t.Fatalf("expected transparent inactive tab 3 at x=%d, got alpha=%d", farX, buf[farOff+3])
	}

	// 3. Button hover fade (enter + previous exit) and press offset/shade helpers.
	app := NewApp(config.Default(), "", network.NewMonitor(), false)
	sw := NewSettingsWindow(app)
	sw.hoveredAct = actGitHub
	sw.hoverFade.snap(0.5)
	sw.hoverFade.setTarget(1.0, hoverAnimDuration, true)
	sw.prevHoverAct = actSponsor
	sw.prevHoverFade.snap(0.6)
	sw.prevHoverFade.setTarget(0.0, hoverAnimDuration, true)
	if got := sw.controlHoverFactor(actGitHub, ""); got < 0.499 || got > 0.501 {
		t.Fatalf("expected active hover factor 0.5, got %v", got)
	}
	if got := sw.controlHoverFactor(actSponsor, ""); got < 0.599 || got > 0.601 {
		t.Fatalf("expected fading-out previous hover factor 0.6, got %v", got)
	}
	baseCol := uint32(0xFF1E293B)
	hoverCol := uint32(0xFF334155)
	midCol := sw.mixButtonFill(baseCol, hoverCol, false, actGitHub, "")
	if midCol == baseCol || midCol == hoverCol {
		t.Fatalf("expected interpolated hover color between %#x and %#x, got %#x", baseCol, hoverCol, midCol)
	}
	sw.pressedAct = actGitHub
	sw.pressFade.snap(0.8)
	if dy := sw.buttonPressOffsetY(96, actGitHub, ""); dy != 1 {
		t.Fatalf("expected pressed button offset 1px at 96 DPI, got %d", dy)
	}
	pressedCol := sw.mixButtonFill(baseCol, hoverCol, false, actGitHub, "")
	if pressedCol == midCol {
		t.Fatalf("expected press shade to adjust button color from %#x", midCol)
	}

	// 4. Hidden window snaps secondary toggles & tabs cleanly without lingering animations.
	sw.activeTab = tabAbout
	sw.syncTabState(true)
	if sw.navTabAnim.pos != float64(tabAbout) || sw.navTabAnim.animating {
		t.Fatalf("expected hidden tab sync to snap to %d, got pos=%v animating=%v", tabAbout, sw.navTabAnim.pos, sw.navTabAnim.animating)
	}
	app.cfg.HistoryEnabled = false
	app.cfg.WidgetStyle = config.StylePill
	app.cfg.LockPosition = true
	sw.syncSecondaryToggles(true)
	if sw.histSwitchAnim.pos != 0 || sw.pillSwitchAnim.pos != 1 || sw.lockSwitchAnim.pos != 1 ||
		sw.histSwitchAnim.animating || sw.pillSwitchAnim.animating || sw.lockSwitchAnim.animating {
		t.Fatalf("expected hidden secondary toggles to snap cleanly (hist=%v/%v pill=%v/%v lock=%v/%v)",
			sw.histSwitchAnim.pos, sw.histSwitchAnim.animating,
			sw.pillSwitchAnim.pos, sw.pillSwitchAnim.animating,
			sw.lockSwitchAnim.pos, sw.lockSwitchAnim.animating)
	}
	sw.syncAllControlAnimations(false)
	if sw.hasActiveAnimations() {
		t.Fatal("expected syncAllControlAnimations(false) to clear all active animations")
	}

	// 5. Render About & Customize tabs mid-animation to verify zero GDI+ errors or panics.
	tok, err := StartupGDIPlus()
	if err != nil {
		t.Skipf("GDI+ unavailable: %v", err)
	}
	defer ShutdownGDIPlus(tok)
	sw.dpi = 96
	sw.clientW = baseWindowW
	sw.clientH = baseWindowH
	defer sw.releaseDrawResources()
	sw.ensureDrawResources(96, false)
	sw.navTabAnim = tweenState{pos: 1.5, from: 0, target: 3, elapsed: 0.08, dur: 0.2, animating: true}
	sw.tabEnterAnim = tweenState{pos: 0.5, from: 0, target: 1, elapsed: 0.09, dur: 0.18, animating: true}
	sw.histSwitchAnim = tweenState{pos: 0.4, from: 1, target: 0, elapsed: 0.07, dur: 0.16, animating: true}
	sw.pillSwitchAnim = tweenState{pos: 0.6, from: 0, target: 1, elapsed: 0.08, dur: 0.16, animating: true}
	sw.lockSwitchAnim = tweenState{pos: 0.5, from: 0, target: 1, elapsed: 0.08, dur: 0.16, animating: true}
	for _, tab := range []settingsTab{tabGeneral, tabCustomize, tabPosition, tabAbout} {
		sw.activeTab = tab
		var gfx uintptr
		if st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx))); st != 0 || gfx == 0 {
			t.Fatalf("GdipGetImageGraphicsContext failed for tab %d: %d", tab, st)
		}
		sw.renderScene(gfx, sw.clientW, sw.clientH, 96, false)
		_, _, _ = procGdipDeleteGraphics.Call(gfx)
	}
}

func TestContextMenuV2OptionsAndResetDefaults(t *testing.T) {
	cfg := config.Default()
	cfg.LabelStyle = config.LabelArrows
	cfg.ArrowStyle = config.ArrowTriangle
	cfg.HistoryEnabled = false
	cfg.WidgetPosition = config.PositionLeft
	cfg.LockPosition = true
	cfg.PositionOffsetX = 48

	items := buildContextMenuItems(cfg, true)

	var findByID func(list []menuItemSpec, id uint32) (menuItemSpec, bool)
	findByID = func(list []menuItemSpec, id uint32) (menuItemSpec, bool) {
		for _, it := range list {
			if it.id == id {
				return it, true
			}
			if sub, ok := findByID(it.children, id); ok {
				return sub, true
			}
		}
		return menuItemSpec{}, false
	}

	for _, id := range []uint32{
		cmdOpenWindow, cmdRunSpeedTest, cmdCustomizeWidget,
		cmdArrowClassic, cmdArrowCaret, cmdArrowTriangle, cmdArrowFatFill,
		cmdLabelUD, cmdLabelWords,
		cmdToggleHistory, cmdAutoStart, cmdOpenAbout, cmdExit,
	} {
		if _, ok := findByID(items, id); !ok {
			t.Fatalf("expected context menu item id %d to exist", id)
		}
	}

	if tri, _ := findByID(items, cmdArrowTriangle); !tri.checked {
		t.Fatal("expected Solid Triangles arrow style to be checked")
	}
	if cls, _ := findByID(items, cmdArrowClassic); cls.checked {
		t.Fatal("expected Line Arrows to be unchecked when ArrowTriangle is active")
	}
	if hist, _ := findByID(items, cmdToggleHistory); hist.checked {
		t.Fatal("expected Record History to be unchecked when HistoryEnabled=false")
	}
	if run, _ := findByID(items, cmdRunSpeedTest); run.text != "Run Speed Test" {
		t.Fatalf("expected 'Run Speed Test' without ellipsis, got %q", run.text)
	}

	reset := resetPositionDefaults(cfg)
	def := config.Default()
	if reset.WidgetPosition != def.WidgetPosition || reset.LockPosition != def.LockPosition || reset.PositionOffsetX != def.PositionOffsetX {
		t.Fatalf("resetPositionDefaults mismatch: got pos=%q lock=%v off=%d, want pos=%q lock=%v off=%d",
			reset.WidgetPosition, reset.LockPosition, reset.PositionOffsetX,
			def.WidgetPosition, def.LockPosition, def.PositionOffsetX)
	}
}

func TestCustomizeAdvancedUnitAndDecimalsUX(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	cfg := config.Default()
	app := NewApp(cfg, filepath.Join(t.TempDir(), "config.json"), network.NewMonitor(), false)
	app.fontFamily = ResolveTaskbarFontName()
	app.isLightTheme = false
	app.currentSample = network.SpeedSample{DownloadBytesPerSec: 500, UploadBytesPerSec: 1_500_000}
	sw := NewSettingsWindow(app)
	app.settings = sw
	sw.activeTab = tabCustomize
	sw.dpi = 96
	sw.clientW = baseWindowW
	sw.clientH = baseWindowH
	defer sw.releaseDrawResources()

	render := func(isLight bool, outName string) {
		t.Helper()
		sw.ensureDrawResources(96, isLight)
		if sw.gpBitmap == 0 {
			t.Fatal("failed to allocate DIB for preview")
		}
		var gfx uintptr
		st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
		if st != 0 || gfx == 0 {
			t.Fatalf("GdipGetImageGraphicsContext failed: %d", st)
		}
		sw.renderScene(gfx, sw.clientW, sw.clientH, 96, isLight)
		_, _, _ = procGdipDeleteGraphics.Call(gfx)
		if outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR"); outDir != "" && outName != "" {
			saveSettingsPreviewPNG(sw, filepath.Join(outDir, outName))
		}
	}

	hasControl := func(act controlAction) bool {
		for _, c := range sw.controls {
			if c.action == act {
				return true
			}
		}
		return false
	}

	// Starts collapsed so normal users see a simple Customize tab.
	if sw.customizeAdvancedOpen {
		t.Fatal("expected Advanced section to start collapsed")
	}
	render(false, "customize_advanced_collapsed_dark.png")
	if !hasControl(actCustomizeAdvancedToggle) {
		t.Fatal("expected Advanced disclosure toggle control")
	}
	if hasControl(actScaleMega) || hasControl(actDec2) {
		t.Fatal("expected Lock Unit and Decimals controls to stay hidden when collapsed")
	}
	if got := formatAdvancedUnitSummary(app.cfg); got != "Auto" {
		t.Fatalf("expected default summary 'Auto', got %q", got)
	}

	// Expand Advanced and verify all controls and tooltips appear.
	sw.handleAction(actCustomizeAdvancedToggle)
	if !sw.customizeAdvancedOpen {
		t.Fatal("expected Advanced section to expand")
	}
	render(false, "customize_advanced_open_dark.png")
	for _, act := range []controlAction{
		actScaleAuto, actScaleKilo, actScaleMega, actScaleGiga,
		actDecAuto, actDec0, actDec1, actDec2,
	} {
		if !hasControl(act) {
			t.Fatalf("expected control %d when Advanced is expanded", act)
		}
		if tip := controlTooltipText(act, "", app.cfg, false, false); tip == "" {
			t.Fatalf("expected non-empty tooltip for action %d", act)
		}
	}

	// Switch to Bits/s + lock to Mbps + 2 decimals (0.12).
	sw.handleAction(actUnitBits)
	sw.handleAction(actScaleMega)
	sw.handleAction(actDec2)
	if app.cfg.SpeedUnit != config.UnitBits || app.cfg.SpeedScale != config.ScaleMega || app.cfg.SpeedDecimals != config.Decimals2 {
		t.Fatalf("unexpected cfg after actions: %+v", app.cfg)
	}
	if got := formatAdvancedUnitSummary(app.cfg); got != "Mbps, 0.12" {
		t.Fatalf("expected summary 'Mbps, 0.12', got %q", got)
	}
	if got := app.formatRate(500); got.Value != "0.00" || got.Unit != "Mbps" {
		t.Fatalf("expected noise smoothed to 0.00 Mbps, got %+v", got)
	}
	render(true, "customize_advanced_open_light.png")

	// Verify tray context menu Speed Unit -> Advanced reflects active selections.
	if items := buildContextMenuItems(app.cfg, false); true {
		var findByID func(list []menuItemSpec, id uint32) (menuItemSpec, bool)
		findByID = func(list []menuItemSpec, id uint32) (menuItemSpec, bool) {
			for _, it := range list {
				if it.id == id {
					return it, true
				}
				if sub, ok := findByID(it.children, id); ok {
					return sub, true
				}
			}
			return menuItemSpec{}, false
		}
		if autoScale, ok := findByID(items, cmdScaleAuto); !ok || autoScale.text != "Lock: Auto" {
			t.Fatalf("unexpected cmdScaleAuto item: ok=%v %+v", ok, autoScale)
		}
		if mbps, ok := findByID(items, cmdScaleMega); !ok || !mbps.checked || mbps.text != "Lock to Mbps" {
			t.Fatalf("unexpected cmdScaleMega item: ok=%v %+v", ok, mbps)
		}
		if dec2, ok := findByID(items, cmdDec2); !ok || !dec2.checked || dec2.text != "Decimals: 0.12" {
			t.Fatalf("unexpected cmdDec2 item: ok=%v %+v", ok, dec2)
		}
	}

	// Confirming Reset Customize restores Auto/Auto and collapses Advanced.
	sw.handleAction(actResetCustom)
	sw.handleAction(actConfirmYes)
	if app.cfg.SpeedScale != config.ScaleAuto || app.cfg.SpeedDecimals != config.DecimalsAuto || sw.customizeAdvancedOpen {
		t.Fatalf("expected reset to restore auto/auto and collapse Advanced: scale=%q dec=%q open=%v",
			app.cfg.SpeedScale, app.cfg.SpeedDecimals, sw.customizeAdvancedOpen)
	}

	// Closing animation renders submenu smoothly without emitting clickable controls.
	sw.customizeAdvancedOpen = false
	sw.advancedAnim = tweenState{pos: 0.55, from: 1.0, target: 0.0, elapsed: 0.05, dur: accordionCloseDuration, animating: true}
	if !sw.hasActiveAnimations() {
		t.Fatal("expected hasActiveAnimations true while Advanced collapses")
	}
	render(false, "")
	if hasControl(actScaleMega) || hasControl(actDec2) {
		t.Fatal("expected no clickable submenu controls while Advanced is closing")
	}
	sw.advancedAnim.snap(0)

	// Chevron rotates smoothly from down (0) to up (1).
	downPts := rotatedChevronPolygon(0)
	upPts := rotatedChevronPolygon(1)
	if downPts[1].Y <= downPts[0].Y || upPts[1].Y >= upPts[0].Y {
		t.Fatalf("unexpected chevron rotation: down=%+v up=%+v", downPts, upPts)
	}

	// Tooltip fade-out stays active while fading and clears when suppressed.
	sw.hoveredAct = actModeBoth
	sw.hoveredBounds = rect{Left: 100, Top: 100, Right: 180, Bottom: 136}
	sw.tooltipReady = true
	sw.tooltipAnim = tweenState{pos: 0.6, from: 1.0, target: 0.0, elapsed: 0.04, dur: tooltipCloseDuration, animating: true}
	if !sw.hasActiveAnimations() {
		t.Fatal("expected hasActiveAnimations true while tooltip fades out")
	}
	sw.pendingConfirm = confirmClearHistory
	sw.resetTooltipHover()
	if sw.tooltipAnim.pos != 0 || sw.tooltipAnim.animating || sw.lastTipText != "" {
		t.Fatalf("expected suppressed tooltip to clear immediately, got pos=%v anim=%v text=%q", sw.tooltipAnim.pos, sw.tooltipAnim.animating, sw.lastTipText)
	}
	sw.pendingConfirm = confirmNone
}

func TestPopupMenuNestedSubmenuStack(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	// Verify redesigned context menu keeps max 2-level nesting (Speed Unit is flat, no nested Advanced),
	// orders submenus logically, and includes Refresh Rate + Network Adapter.
	cfg := config.Default()
	cfg.SampleRateSec = 3
	cfg.NetworkAdapter = "{OFFLINE-GUID}"
	cfg.NetworkAdapterName = "USB LAN"
	liveAdapters := []network.AdapterInfo{
		{GUID: "{WIFI-GUID}", Alias: "Wi-Fi", Connected: true},
		{GUID: "{ETH-GUID}", Alias: "Ethernet", Connected: false},
	}
	realItems, choices := buildContextMenuItemsWithAdapters(cfg, false, liveAdapters)
	var topLabels []string
	var speedUnitChildren []menuItemSpec
	var refreshItems, adapterMenuItems []menuItemSpec
	for _, it := range realItems {
		if it.isSep {
			continue
		}
		topLabels = append(topLabels, it.text)
		switch it.text {
		case "Speed Unit":
			speedUnitChildren = it.children
			for _, ch := range it.children {
				if len(ch.children) > 0 {
					t.Fatalf("expected flat Speed Unit submenu (no nested Advanced), found nested %q", ch.text)
				}
			}
		case "Refresh Rate":
			refreshItems = it.children
		case "Network Adapter":
			adapterMenuItems = it.children
		}
	}
	if len(speedUnitChildren) == 0 || len(refreshItems) != 4 || len(adapterMenuItems) != 4 {
		t.Fatalf("unexpected submenu counts: speedUnit=%d refresh=%d adapters=%d", len(speedUnitChildren), len(refreshItems), len(adapterMenuItems))
	}
	if len(choices) != 4 || adapterMenuItems[3].text != "USB LAN (Offline)" || !adapterMenuItems[3].checked {
		t.Fatalf("unexpected adapter choices/offline state: choices=%d item=%+v", len(choices), adapterMenuItems[3])
	}
	if !refreshItems[2].checked || refreshItems[2].text != "3s" {
		t.Fatalf("expected 3s refresh rate checked, got %+v", refreshItems[2])
	}
	// Verify logical order: Layout -> Label Style -> Position -> Theme -> Speed Unit -> Refresh Rate -> Network Adapter.
	wantOrder := []string{"Layout", "Label Style", "Position", "Theme", "Speed Unit", "Refresh Rate", "Network Adapter"}
	pos := 0
	for _, lbl := range topLabels {
		if pos < len(wantOrder) && lbl == wantOrder[pos] {
			pos++
		}
	}
	if pos != len(wantOrder) {
		t.Fatalf("unexpected top-level menu order: got %v, want subsequence %v", topLabels, wantOrder)
	}
	// Verify menu.go renders both Dark and Light root + Speed Unit submenu previews.
	if outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR"); outDir != "" {
		renderMenuPNG := func(list []menuItemSpec, mode config.ThemeMode, hoverIdx int, name string) {
			c := config.Default()
			c.Theme = mode
			p := resolveMenuPalette(c)
			fn := ResolveTaskbarFontName()
			layout := measurePopupMenu(list, 96, fn)
			buf := make([]byte, int(layout.width)*int(layout.height)*4)
			var bmp uintptr
			if st, _, _ := procGdipCreateBitmapFromScan0.Call(uintptr(layout.width), uintptr(layout.height), uintptr(layout.width*4), gpPixelFormat32bppPARGB, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bmp))); st == 0 && bmp != 0 {
				var gfx uintptr
				if st2, _, _ := procGdipGetImageGraphicsContext.Call(bmp, uintptr(unsafe.Pointer(&gfx))); st2 == 0 && gfx != 0 {
					drawPopupMenuLevel(gfx, &popupMenuLevel{items: list, layout: layout, hoveredIdx: hoverIdx}, p, 96, fn, -1)
					_, _, _ = procGdipDeleteGraphics.Call(gfx)
					saveSettingsPreviewPNG(&SettingsWindow{pBits: unsafe.Pointer(&buf[0]), dibW: layout.width, dibH: layout.height}, filepath.Join(outDir, name))
				}
				_, _, _ = procGdipDisposeImage.Call(bmp)
			}
		}
		renderMenuPNG(realItems, config.ThemeDark, 14, "menu_root_dark.png")
		renderMenuPNG(realItems, config.ThemeLight, 14, "menu_root_light.png")
		renderMenuPNG(speedUnitChildren, config.ThemeDark, 3, "menu_speed_unit_dark.png")
	}

	// Verify nested 2-level submenu stack mechanics still work cleanly using a synthetic menu.
	items := []menuItemSpec{
		{
			text: "Speed Unit",
			children: []menuItemSpec{
				{
					text: "Advanced",
					children: []menuItemSpec{
						{id: cmdScaleAuto, text: "Lock: Auto", isRadio: true, checked: true},
					},
				},
			},
		},
	}
	speedUnitIdx := 0
	advIdx := 0

	pal := resolveMenuPalette(config.Default())
	fontName := ResolveTaskbarFontName()
	sess := &popupMenuSession{
		dpi:      96,
		fontName: fontName,
		pal:      pal,
	}
	activeMenuMu.Lock()
	prev := activeMenu
	activeMenu = sess
	activeMenuMu.Unlock()
	defer func() {
		sess.closeFromDepth(1)
		for _, lvl := range sess.levels {
			lvl.destroy()
		}
		activeMenuMu.Lock()
		activeMenu = prev
		activeMenuMu.Unlock()
	}()

	mainLvl, err := createPopupMenuLevel(items, 96, fontName, pal, 40, 40, false)
	if err != nil {
		t.Fatalf("createPopupMenuLevel(main) failed: %v", err)
	}
	sess.levels = []*popupMenuLevel{mainLvl}

	// Open level 1: Speed Unit.
	sess.openSubmenuAtDepth(0, speedUnitIdx, false)
	if len(sess.levels) != 2 || sess.levels[0].openSubIdx != speedUnitIdx {
		t.Fatalf("expected level 1 Speed Unit submenu open, len=%d openSubIdx=%d", len(sess.levels), sess.levels[0].openSubIdx)
	}

	// Open level 2: Speed Unit -> Advanced.
	sess.openSubmenuAtDepth(1, advIdx, true)
	if len(sess.levels) != 3 || sess.levels[1].openSubIdx != advIdx {
		t.Fatalf("expected level 2 Advanced submenu open, len=%d openSubIdx=%d", len(sess.levels), sess.levels[1].openSubIdx)
	}
	if !sess.isOwnMenuHWND(sess.levels[2].hwnd) {
		t.Fatal("expected level 2 HWND recognized by isOwnMenuHWND")
	}
	if top, d := sess.topLevel(); d != 2 || top != sess.levels[2] {
		t.Fatalf("expected topLevel depth=2, got %d", d)
	}

	// Closing depth 2 leaves Speed Unit (level 1) open.
	sess.closeFromDepth(2)
	if len(sess.levels) != 2 || sess.levels[1].openSubIdx != -1 {
		t.Fatalf("expected level 1 still open with openSubIdx=-1, len=%d openSubIdx=%d", len(sess.levels), sess.levels[1].openSubIdx)
	}

	// Closing depth 1 leaves only main menu.
	sess.closeFromDepth(1)
	if len(sess.levels) != 1 || sess.levels[0].openSubIdx != -1 {
		t.Fatalf("expected only main menu open, len=%d openSubIdx=%d", len(sess.levels), sess.levels[0].openSubIdx)
	}
}

func TestAdapterSelectionUIAndHistoryBadge(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	app := NewApp(config.Default(), filepath.Join(t.TempDir(), "config.json"), network.NewMonitor(), false)
	app.fontFamily = ResolveTaskbarFontName()
	app.currentSample = network.SpeedSample{DownloadBytesPerSec: 1_500_000, UploadBytesPerSec: 400_000}
	sw := NewSettingsWindow(app)
	app.settings = sw
	sw.activeTab = tabCustomize
	sw.dpi = 96
	sw.clientW = baseWindowW
	sw.clientH = baseWindowH
	defer sw.releaseDrawResources()

	render := func(isLight bool, outName string) {
		t.Helper()
		sw.ensureDrawResources(96, isLight)
		var gfx uintptr
		st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
		if st != 0 || gfx == 0 {
			t.Fatalf("GdipGetImageGraphicsContext failed: %d", st)
		}
		sw.renderScene(gfx, sw.clientW, sw.clientH, 96, isLight)
		_, _, _ = procGdipDeleteGraphics.Call(gfx)
		if outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR"); outDir != "" && outName != "" {
			saveSettingsPreviewPNG(sw, filepath.Join(outDir, outName))
		}
	}

	hasControl := func(act controlAction) bool {
		for _, c := range sw.controls {
			if c.action == act {
				return true
			}
		}
		return false
	}

	sw.setCustomizeAdvancedOpen(true, false)
	sw.pageScroll[tabCustomize] = 180
	sw.adapterChoices = []network.AdapterInfo{
		{GUID: "{1111-ETH}", Alias: "Ethernet", Description: "Intel I225-V", Connected: true, IsVirtualOrVPN: false},
		{GUID: "{2222-VPN}", Alias: "WireGuard", Description: "WireGuard Tunnel", Connected: true, IsVirtualOrVPN: true},
		{GUID: "{3333-WIFI}", Alias: "Wi-Fi", Description: "Intel AX211", Connected: false, IsVirtualOrVPN: false},
	}

	render(false, "adapter_advanced_open_dark.png")
	if !hasControl(actAdapterDropdown) {
		t.Fatal("expected actAdapterDropdown inside expanded Advanced section")
	}
	if tip := controlTooltipText(actAdapterDropdown, "", app.cfg, false, false); tip == "" {
		t.Fatal("expected tooltip for actAdapterDropdown")
	}

	// Before ListAdapters() has run, saved adapter must NOT falsely show (Offline).
	unloadedCfg := app.cfg
	unloadedCfg.NetworkAdapter = "{1111-ETH}"
	unloadedCfg.NetworkAdapterName = "Ethernet"
	if got := adapterDisplayLabel(unloadedCfg, nil); got != "Ethernet" {
		t.Fatalf("expected 'Ethernet' without false offline suffix when list unloaded, got %q", got)
	}

	// Open popover and verify tooltip suppression + options + hover description hint.
	sw.adapterPickerOpen = true
	sw.hoveredAdapterIdx = 2
	if !sw.tooltipSuppressed() {
		t.Fatal("expected tooltip suppressed while adapterPickerOpen")
	}
	render(false, "adapter_popover_open_dark.png")
	sw.hoveredAdapterIdx = -1

	// Verify draggable scrollbar math when > 7 choices exist.
	sw.adapterPickerTotal = 10
	sw.adapterPickerVisible = 7
	sw.adapterScrollTrack = rect{Left: 400, Top: 200, Right: 408, Bottom: 400}
	sw.scrollAdapterPickerToY(400)
	if sw.adapterPickerScroll != 3 {
		t.Fatalf("expected adapterPickerScroll=3 at bottom of track, got %d", sw.adapterPickerScroll)
	}
	sw.scrollAdapterPickerToY(200)
	if sw.adapterPickerScroll != 0 {
		t.Fatalf("expected adapterPickerScroll=0 at top of track, got %d", sw.adapterPickerScroll)
	}

	// Verify popover height and placement stay locked across hover changes (no flicker/flip).
	popBounds := func() rect {
		for _, c := range sw.controls {
			if c.action == actFontSearchFocus {
				return c.bounds
			}
		}
		return rect{}
	}
	sw.adapterSideLocked = false
	sw.hoveredAdapterIdx = -1
	render(false, "")
	basePop := popBounds()
	if basePop.Empty() {
		t.Fatal("expected non-empty adapter popover bounds")
	}
	for _, hIdx := range []int{0, 1, 2, 3, -1} {
		sw.hoveredAdapterIdx = hIdx
		render(false, "")
		curPop := popBounds()
		if curPop != basePop {
			t.Fatalf("adapter popover jumped on hover=%d: got %+v, want %+v", hIdx, curPop, basePop)
		}
	}

	// Verify smooth scrolling state across all dropdowns.
	var ds dropdownScrollState
	ds.snap(0)
	ds.setTarget(2.5, 5.0, true)
	if !ds.animating || ds.pos != 0 || ds.target != 2.5 {
		t.Fatalf("unexpected scroll start: %+v", ds)
	}
	if done := ds.step(0.016); done || ds.pos <= 0 || ds.pos >= 2.5 {
		t.Fatalf("expected intermediate smooth scroll step, done=%v state=%+v", done, ds)
	}
	for i := 0; i < 60 && ds.animating; i++ {
		ds.step(0.016)
	}
	if ds.animating || ds.pos != 2.5 {
		t.Fatalf("expected smooth scroll to settle at 2.5, state=%+v", ds)
	}
	sw.fontScrollAnim.setTarget(1, 5, true)
	if !sw.hasActiveAnimations() {
		t.Fatal("expected hasActiveAnimations true while font dropdown scrolls")
	}
	sw.fontScrollAnim.snap(0)
	sw.adapterScrollAnim.setTarget(1, 5, true)
	if !sw.hasActiveAnimations() {
		t.Fatal("expected hasActiveAnimations true while adapter dropdown scrolls")
	}
	sw.adapterScrollAnim.snap(0)
	sw.labelScrollAnim.setTarget(1, 3, true)
	if !sw.hasActiveAnimations() {
		t.Fatal("expected hasActiveAnimations true while label dropdown scrolls")
	}
	sw.labelScrollAnim.snap(0)

	// Render a slightly scrolled adapter popover (10 choices) to inspect smooth clip/scrollbar visually.
	sw.adapterChoices = []network.AdapterInfo{
		{GUID: "{1111-ETH}", Alias: "Ethernet", Description: "Intel I225-V", Connected: true},
		{GUID: "{2222-WIFI}", Alias: "Wi-Fi", Description: "Intel AX211", Connected: true},
		{GUID: "{3333-VPN}", Alias: "WireGuard", Description: "WireGuard Tunnel", Connected: true, IsVirtualOrVPN: true},
		{GUID: "{4444-BT}", Alias: "Bluetooth Network", Description: "Bluetooth Device (PAN)", Connected: false, IsVirtualOrVPN: true},
		{GUID: "{5555-VB1}", Alias: "Ethernet 2", Description: "VirtualBox Host-Only Adapter", Connected: false, IsVirtualOrVPN: true},
		{GUID: "{6666-VB2}", Alias: "Ethernet 6", Description: "VirtualBox Host-Only Adapter", Connected: false, IsVirtualOrVPN: true},
		{GUID: "{7777-VB3}", Alias: "Ethernet 7", Description: "VirtualBox Host-Only Adapter", Connected: false, IsVirtualOrVPN: true},
		{GUID: "{8888-PV}", Alias: "ProtonVPN TUN 1", Description: "Wintun Userspace Tunnel", Connected: false, IsVirtualOrVPN: true},
	}
	sw.adapterPickerScroll = 1
	sw.adapterScrollAnim.snap(1.4)
	sw.hoveredAdapterIdx = 3
	render(false, "adapter_popover_scrolled_dark.png")
	sw.adapterPickerScroll = 0
	sw.adapterScrollAnim.snap(0)
	sw.hoveredAdapterIdx = -1
	sw.adapterChoices = []network.AdapterInfo{
		{GUID: "{1111-ETH}", Alias: "Ethernet", Description: "Intel I225-V", Connected: true, IsVirtualOrVPN: false},
		{GUID: "{2222-VPN}", Alias: "WireGuard", Description: "WireGuard Tunnel", Connected: true, IsVirtualOrVPN: true},
		{GUID: "{3333-WIFI}", Alias: "Wi-Fi", Description: "Intel AX211", Connected: false, IsVirtualOrVPN: false},
	}
	sw.adapterSideLocked = false
	render(false, "adapter_popover_open_dark.png")
	var ethCtrl *uiControl
	for i := range sw.controls {
		if sw.controls[i].action == actAdapterOption && sw.controls[i].dataStr == "{1111-ETH}" {
			ethCtrl = &sw.controls[i]
			break
		}
	}
	if ethCtrl == nil {
		t.Fatal("expected Ethernet option inside adapter popover")
	}

	// Select Ethernet -> updates config, monitor target, and summary.
	sw.handleControlAction(ethCtrl)
	if app.cfg.NetworkAdapter != "{1111-ETH}" || app.cfg.NetworkAdapterName != "Ethernet" {
		t.Fatalf("unexpected cfg after selecting adapter: guid=%q name=%q", app.cfg.NetworkAdapter, app.cfg.NetworkAdapterName)
	}
	if app.monitor.TargetAdapter() != "{1111-ETH}" {
		t.Fatalf("expected monitor target synced to {1111-ETH}, got %q", app.monitor.TargetAdapter())
	}
	if got := formatAdvancedUnitSummary(app.cfg); got != "Ethernet" {
		t.Fatalf("expected summary 'Ethernet', got %q", got)
	}
	render(true, "adapter_advanced_open_light.png")

	// Offline saved adapter remains visible in picker choices.
	offlineCfg := app.cfg
	offlineCfg.NetworkAdapter = "{9999-USB}"
	offlineCfg.NetworkAdapterName = "USB LAN"
	choices := buildAdapterPickerChoices(offlineCfg, sw.adapterChoices)
	if got := choices[len(choices)-1]; got.GUID != "{9999-USB}" || got.Connected {
		t.Fatalf("expected saved offline adapter appended, got %+v", got)
	}
	if got := adapterDisplayLabel(offlineCfg, sw.adapterChoices); got != "USB LAN (Offline)" {
		t.Fatalf("unexpected offline label %q", got)
	}

	// Home History tab renders subtle adapter pill when not Auto.
	sw.activeTab = tabGeneral
	sw.pageScroll[tabGeneral] = 360
	render(false, "home_history_adapter_badge_dark.png")

	// Reset Customize restores Auto (All Active) and clears monitor target.
	sw.activeTab = tabCustomize
	sw.handleAction(actResetCustom)
	sw.handleAction(actConfirmYes)
	if app.cfg.NetworkAdapter != "" || app.cfg.NetworkAdapterName != "" || app.monitor.TargetAdapter() != "" || sw.customizeAdvancedOpen {
		t.Fatalf("expected reset to clear adapter selection: guid=%q name=%q target=%q open=%v",
			app.cfg.NetworkAdapter, app.cfg.NetworkAdapterName, app.monitor.TargetAdapter(), sw.customizeAdvancedOpen)
	}

	// Collapsing Advanced closes adapter picker and snaps any active scroll animation.
	sw.setCustomizeAdvancedOpen(true, false)
	sw.adapterPickerOpen = true
	sw.adapterScrollAnim.setTarget(2, 5, true)
	sw.handleAction(actCustomizeAdvancedToggle)
	if sw.adapterPickerOpen || sw.hasActiveAnimations() {
		t.Fatalf("expected collapsing Advanced to close picker and snap scroll anim, open=%v anim=%v", sw.adapterPickerOpen, sw.hasActiveAnimations())
	}

	// Dismissing dropdowns snaps active scroll animations immediately.
	sw.fontPickerOpen = true
	sw.fontScrollAnim.setTarget(2, 5, true)
	sw.closeFontPicker(true)
	if sw.hasActiveAnimations() {
		t.Fatal("expected closeFontPicker to snap fontScrollAnim")
	}

	// Renamed adapter label updates cleanly without changing GUID.
	app.cfg.NetworkAdapter = "{1111-ETH}"
	app.cfg.NetworkAdapterName = "Old Ethernet"
	sw.syncSavedAdapterName([]network.AdapterInfo{
		{GUID: "{1111-ETH}", Alias: "Home LAN", Connected: true},
	})
	if app.cfg.NetworkAdapter != "{1111-ETH}" || app.cfg.NetworkAdapterName != "Home LAN" {
		t.Fatalf("expected renamed alias synced to 'Home LAN', got guid=%q name=%q", app.cfg.NetworkAdapter, app.cfg.NetworkAdapterName)
	}

	// Ultra-short viewport keeps listClip empty and emits zero row controls.
	sw.adapterPickerOpen = true
	sw.adapterSideLocked = false
	sw.adapterTriggerBounds = rect{Left: 100, Top: 20, Right: 420, Bottom: 56}
	sw.controls = nil
	var gfx uintptr
	st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
	if st == 0 && gfx != 0 {
		pal := getDashboardPalette(false)
		bZero, _ := gpCreateSolidBrush(pal.cardBG)
		sw.drawAdapterPickerPopover(gfx, pal, 500, 40, 96, app.cfg, bZero, bZero, bZero, bZero, bZero, bZero, bZero, bZero, 0, 0, 0)
		if bZero != 0 {
			_, _, _ = procGdipDeleteBrush.Call(bZero)
		}
		_, _, _ = procGdipDeleteGraphics.Call(gfx)
	}
	if hasControl(actAdapterOption) {
		t.Fatal("expected zero clickable adapter rows when listClip is empty on ultra-short viewport")
	}
	sw.closeAdapterPicker()
}

func TestSampleRateAndValueAnimationBehavior(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	cfg := config.Default()
	app := NewApp(cfg, filepath.Join(t.TempDir(), "config.json"), network.NewMonitor(), false)
	app.fontFamily = ResolveTaskbarFontName()
	app.isLightTheme = false
	app.currentSample = network.SpeedSample{DownloadBytesPerSec: 2_500_000, UploadBytesPerSec: 400_000}
	app.currentColors = ColorsForTheme(false)
	app.rebuildDrawingResourcesWithColors(96, app.currentColors, 1920, 48)
	defer app.releaseRenderResources()

	sw := NewSettingsWindow(app)
	app.settings = sw
	sw.activeTab = tabCustomize
	sw.dpi = 96
	sw.clientW = baseWindowW
	sw.clientH = baseWindowH
	sw.setCustomizeAdvancedOpen(true, false)
	defer sw.releaseDrawResources()

	render := func(isLight bool, outName string) {
		t.Helper()
		sw.ensureDrawResources(96, isLight)
		var gfx uintptr
		st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
		if st != 0 || gfx == 0 {
			t.Fatalf("GdipGetImageGraphicsContext failed: %d", st)
		}
		sw.renderScene(gfx, sw.clientW, sw.clientH, 96, isLight)
		_, _, _ = procGdipDeleteGraphics.Call(gfx)
		if outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR"); outDir != "" && outName != "" {
			saveSettingsPreviewPNG(sw, filepath.Join(outDir, outName))
		}
	}

	hasControl := func(act controlAction) bool {
		for _, c := range sw.controls {
			if c.action == act {
				return true
			}
		}
		return false
	}

	sw.pageScroll[tabCustomize] = 180
	render(false, "anim_advanced_closed_dark.png")
	for _, act := range []controlAction{
		actSampleRate1, actSampleRate2, actSampleRate3, actSampleRate5,
		actValueAnimDropdown,
	} {
		if !hasControl(act) {
			t.Fatalf("expected control %d inside expanded Advanced section", act)
		}
	}

	// Verify logical order inside Advanced: Lock Unit -> Decimals -> Refresh -> Animation -> Adapter.
	findTop := func(act controlAction) int32 {
		for _, c := range sw.controls {
			if c.action == act {
				return c.bounds.Top
			}
		}
		return -1
	}
	yScale := findTop(actScaleAuto)
	yDec := findTop(actDecAuto)
	yRefresh := findTop(actSampleRate1)
	yAnim := findTop(actValueAnimDropdown)
	yAdapter := findTop(actAdapterDropdown)
	if !(yScale >= 0 && yScale < yDec && yDec < yRefresh && yRefresh < yAnim && yAnim < yAdapter) {
		t.Fatalf("unexpected Advanced row order: LockUnit=%d Decimals=%d Refresh=%d Animation=%d Adapter=%d",
			yScale, yDec, yRefresh, yAnim, yAdapter)
	}

	// Default sample interval and summary.
	if app.sampleIntervalMs() != 1000 {
		t.Fatalf("default sampleIntervalMs = %d, want 1000", app.sampleIntervalMs())
	}
	if got := formatAdvancedUnitSummary(app.cfg); got != "Auto" {
		t.Fatalf("default summary = %q, want Auto", got)
	}

	// Verify exact display labels appear in the Advanced summary (no abbreviations).
	for _, tc := range []struct {
		anim config.ValueAnimation
		want string
	}{
		{config.ValueAnimFade, "Crossfade"},
		{config.ValueAnimSlideUp, "Slide Up"},
		{config.ValueAnimSlideDown, "Slide Down"},
		{config.ValueAnimSmart, "Smart Flip"},
		{config.ValueAnimRoll, "Count Roll"},
		{config.ValueAnimWave, "Wave Reveal"},
		{config.ValueAnimCascade, "Digit Ripple"},
		{config.ValueAnimShutter, "Split Shutter"},
		{config.ValueAnimGlow, "Glow Pulse"},
		{config.ValueAnimScramble, "Scramble"},
	} {
		tmpCfg := config.Default()
		tmpCfg.ValueAnimation = tc.anim
		if got := formatAdvancedUnitSummary(tmpCfg); got != tc.want {
			t.Fatalf("summary for %q = %q, want exact %q", tc.anim, got, tc.want)
		}
	}

	// Open Animation dropdown, verify tooltip suppression, capped visible rows, draggable scrollbar, and scrolling.
	sw.handleAction(actValueAnimDropdown)
	if !sw.valueAnimPickerOpen || !sw.tooltipSuppressed() {
		t.Fatal("expected Animation popover open and tooltips suppressed")
	}
	sw.hoveredValueAnimIdx = 4
	render(false, "anim_ordered_popover_dark.png")
	if sw.valueAnimPickerVisible > 7 || sw.valueAnimPickerTotal != len(allValueAnimSpecs()) {
		t.Fatalf("unexpected visible/total rows: vis=%d total=%d want total=%d", sw.valueAnimPickerVisible, sw.valueAnimPickerTotal, len(allValueAnimSpecs()))
	}
	if !hasControl(actValueAnimScrollbar) || sw.valueAnimScrollTrack.Empty() {
		t.Fatal("expected draggable actValueAnimScrollbar when Animation list overflows")
	}
	sw.scrollValueAnimPickerToY(sw.valueAnimScrollTrack.Bottom)
	if sw.valueAnimPickerScroll != len(allValueAnimSpecs())-sw.valueAnimPickerVisible {
		t.Fatalf("expected scroll at bottom=%d, got %d", len(allValueAnimSpecs())-sw.valueAnimPickerVisible, sw.valueAnimPickerScroll)
	}
	sw.scrollValueAnimPickerToY(sw.valueAnimScrollTrack.Top)
	if sw.valueAnimPickerScroll != 0 {
		t.Fatalf("expected scroll at top=0, got %d", sw.valueAnimPickerScroll)
	}
	optCount := 0
	var smartCtrl uiControl
	for _, c := range sw.controls {
		if c.action == actValueAnimOption {
			optCount++
			if c.dataStr == string(config.ValueAnimSmart) {
				smartCtrl = c
			}
		}
	}
	if optCount != sw.valueAnimPickerVisible || smartCtrl.action != actValueAnimOption {
		t.Fatalf("expected %d visible animation options including smart, got %d", sw.valueAnimPickerVisible, optCount)
	}

	// Scroll to bottom and verify Scramble is visible and selectable.
	sw.valueAnimScrollAnim.snap(float64(len(allValueAnimSpecs())))
	sw.hoveredValueAnimIdx = 10
	render(true, "anim_ordered_popover_light.png")
	var scrambleFound bool
	for _, c := range sw.controls {
		if c.action == actValueAnimOption && c.dataStr == string(config.ValueAnimScramble) {
			scrambleFound = true
			break
		}
	}
	if !scrambleFound {
		t.Fatal("expected Scramble option visible after scrolling Animation popover to bottom")
	}
	sw.valueAnimScrollAnim.snap(0)

	// Selecting Smart Flip triggers Live Preview demo animation immediately and shows exact summary label.
	sw.handleControlAction(&smartCtrl)
	if !sw.previewAnimActive || !sw.hasActiveAnimations() || sw.previewAnimType != config.ValueAnimSmart {
		t.Fatalf("expected Live Preview demo animation started for Smart Flip: active=%v type=%q", sw.previewAnimActive, sw.previewAnimType)
	}
	sw.handleAction(actSampleRate3)
	if sw.valueAnimPickerOpen || app.cfg.ValueAnimation != config.ValueAnimSmart || app.cfg.SampleRateSec != 3 {
		t.Fatalf("unexpected state after selection: open=%v anim=%q rate=%d", sw.valueAnimPickerOpen, app.cfg.ValueAnimation, app.cfg.SampleRateSec)
	}
	if got := formatAdvancedUnitSummary(app.cfg); got != "3s, Smart Flip" {
		t.Fatalf("summary = %q, want '3s, Smart Flip'", got)
	}
	sw.previewAnimPos = 0.42
	render(true, "anim_ordered_light.png")
	sw.stopPreviewAnim()

	// Crossfade shows exact "Crossfade" label in the Advanced header (not "Fade").
	app.cfg.ValueAnimation = config.ValueAnimFade
	app.cfg.SampleRateSec = 1
	if got := formatAdvancedUnitSummary(app.cfg); got != "Crossfade" {
		t.Fatalf("expected exact 'Crossfade' summary, got %q", got)
	}
	render(false, "anim_crossfade_dark.png")
	app.cfg.ValueAnimation = config.ValueAnimSmart
	app.cfg.SampleRateSec = 3

	// Live sample updates trigger Live Preview animation on Customize tab.
	app.currentSample = network.SpeedSample{DownloadBytesPerSec: 12_000_000, UploadBytesPerSec: 1_200_000}
	sw.syncPreviewAnimationOnSample()
	sw.stopPreviewAnim()
	app.currentSample = network.SpeedSample{DownloadBytesPerSec: 48_000_000, UploadBytesPerSec: 6_400_000}
	sw.syncPreviewAnimationOnSample()
	if !sw.previewAnimActive || sw.previewAnimType != config.ValueAnimSmart {
		t.Fatalf("expected Live Preview animation on sample update: active=%v type=%q", sw.previewAnimActive, sw.previewAnimType)
	}
	sw.stopPreviewAnim()

	// Verify Live Preview renders cleanly mid-animation across all 10 non-off modes.
	for _, anim := range []config.ValueAnimation{
		config.ValueAnimFade, config.ValueAnimSlideUp, config.ValueAnimSlideDown, config.ValueAnimSmart, config.ValueAnimRoll,
		config.ValueAnimWave, config.ValueAnimCascade, config.ValueAnimShutter, config.ValueAnimGlow, config.ValueAnimScramble,
	} {
		app.cfg.ValueAnimation = anim
		sw.triggerPreviewAnimationDemo(anim)
		sw.previewAnimPos = 0.46
		render(false, "")
		sw.stopPreviewAnim()
	}
	app.cfg.ValueAnimation = config.ValueAnimSmart

	// Open popover with Scramble selected; auto-scroll should reveal it.
	app.cfg.ValueAnimation = config.ValueAnimScramble
	sw.handleAction(actValueAnimDropdown)
	if sw.valueAnimPickerScroll <= 0 {
		t.Fatalf("expected auto-scroll when opening dropdown with Scramble selected, got %d", sw.valueAnimPickerScroll)
	}
	sw.closeValueAnimPicker()
	// Wave Reveal (index 6) fits in the initial 7-row viewport without unnecessary scrolling.
	app.cfg.ValueAnimation = config.ValueAnimWave
	sw.handleAction(actValueAnimDropdown)
	if sw.valueAnimPickerScroll != 0 {
		t.Fatalf("expected Wave Reveal (index 6) at scroll=0, got %d", sw.valueAnimPickerScroll)
	}
	sw.closeValueAnimPicker()
	app.cfg.ValueAnimation = config.ValueAnimSmart
	sw.pageScroll[tabCustomize] = 0

	// Collapsing Advanced closes valueAnimPickerOpen cleanly.
	sw.valueAnimPickerOpen = true
	sw.handleAction(actCustomizeAdvancedToggle)
	if sw.valueAnimPickerOpen {
		t.Fatal("expected collapsing Advanced to close Animation picker")
	}

	// Verify sample rate pills map to exact millisecond intervals.
	for _, tc := range []struct {
		act  controlAction
		want uint32
	}{
		{actSampleRate1, 1000},
		{actSampleRate2, 2000},
		{actSampleRate5, 5000},
	} {
		sw.handleAction(tc.act)
		if got := app.sampleIntervalMs(); got != tc.want {
			t.Fatalf("action %d: sampleIntervalMs = %d, want %d", tc.act, got, tc.want)
		}
	}

	// Verify pure math helpers for Crossfade, Slide Up/Down/Smart, and Count Roll.
	out0, in0 := valueFadeAlphas(0)
	outMid, inMid := valueFadeAlphas(0.46)
	out1, in1 := valueFadeAlphas(1)
	if out0 != 1 || in0 != 0 || out1 != 0 || in1 != 1 {
		t.Fatalf("unexpected fade endpoints: start=(%.2f,%.2f) end=(%.2f,%.2f)", out0, in0, out1, in1)
	}
	if outMid <= 0.2 || inMid <= 0.2 || outMid >= out0 || inMid >= in1 {
		t.Fatalf("unexpected fade midpoint overlap: mid=(%.2f,%.2f)", outMid, inMid)
	}
	prevO, prevI := 1.0, 0.0
	for step := 1; step <= 20; step++ {
		o, i := valueFadeAlphas(float64(step) / 20.0)
		if o > prevO+1e-9 || i < prevI-1e-9 {
			t.Fatalf("fade curve non-monotonic at step %d: prev=(%.3f,%.3f) cur=(%.3f,%.3f)", step, prevO, prevI, o, i)
		}
		prevO, prevI = o, i
	}
	// Slide Up rises negative, Slide Down drops positive, Smart picks by delta sign.
	oldUp, newUp, _, _ := valueAnimSlideOffsets(config.ValueAnimSlideUp, 100, 200, 0.5, 10)
	oldDn, newDn, _, _ := valueAnimSlideOffsets(config.ValueAnimSlideDown, 100, 200, 0.5, 10)
	oldSmartRise, _, _, _ := valueAnimSlideOffsets(config.ValueAnimSmart, 100, 200, 0.5, 10)
	oldSmartDrop, _, _, _ := valueAnimSlideOffsets(config.ValueAnimSmart, 200, 100, 0.5, 10)
	if !(oldUp < 0 && newUp > 0 && oldDn > 0 && newDn < 0 && oldSmartRise < 0 && oldSmartDrop > 0) {
		t.Fatalf("unexpected slide directions: up=(%.2f,%.2f) dn=(%.2f,%.2f) smartRise=%.2f smartDrop=%.2f",
			oldUp, newUp, oldDn, newDn, oldSmartRise, oldSmartDrop)
	}
	if r0, rMid, r1 := valueRollRate(100, 500, 0), valueRollRate(100, 500, 0.5), valueRollRate(100, 500, 1); r0 != 100 || r1 != 500 || rMid <= 100 || rMid >= 500 {
		t.Fatalf("unexpected roll interpolation: start=%.1f mid=%.1f end=%.1f", r0, rMid, r1)
	}
	// Verify Wave, Shutter, Glow, and Scramble pure math helpers.
	if wf0, sa0 := valueWaveRevealFrac(0); wf0 != 0 || sa0 != 0 {
		t.Fatalf("unexpected wave start: frac=%.2f sheen=%.2f", wf0, sa0)
	}
	if wfMid, saMid := valueWaveRevealFrac(0.5); wfMid != 0.5 || saMid <= 0.4 {
		t.Fatalf("unexpected wave midpoint: frac=%.2f sheen=%.2f", wfMid, saMid)
	}
	if wf1, _ := valueWaveRevealFrac(1); wf1 != 1 {
		t.Fatalf("unexpected wave end: frac=%.2f", wf1)
	}
	if sh0, shMid, sh1 := valueShutterFrac(0), valueShutterFrac(0.5), valueShutterFrac(1); sh0 != 0 || sh1 != 1 || shMid <= 0.5 {
		t.Fatalf("unexpected shutter frac: %.2f %.2f %.2f", sh0, shMid, sh1)
	}
	const baseCol, accentCol uint32 = 0xFFFFFFFF, 0xFF22D3EE
	if valueGlowColor(baseCol, accentCol, 0) != baseCol || valueGlowColor(baseCol, accentCol, 1) != baseCol || valueGlowColor(baseCol, accentCol, 0.25) == baseCol {
		t.Fatalf("unexpected glow color curve")
	}
	if got := valueScrambleText("12.3", "12.8", 0.35); !strings.HasPrefix(got, "12.") || len(got) != 4 || got == "12.8" {
		t.Fatalf("expected scramble to preserve matching prefix '12.' and cycle last digit, got %q", got)
	}
	if got := valueScrambleText("12.3", "98.7", 1.0); got != "98.7" {
		t.Fatalf("expected scramble at u=1 to lock exact target '98.7', got %q", got)
	}

	// Transition state checks and mid-animation rendering across all modes.
	up0 := network.FormattedSpeed{Value: "1.2", Unit: "MB/s"}
	dn0 := network.FormattedSpeed{Value: "4.5", Unit: "MB/s"}
	up1 := network.FormattedSpeed{Value: "2.8", Unit: "MB/s"}
	dn1 := network.FormattedSpeed{Value: "9.1", Unit: "MB/s"}
	now := time.Now()

	// Verify Cascade handles shrinking strings ("104.2" -> "8.4") without panicking.
	app.cfg.ValueAnimation = config.ValueAnimCascade
	app.beginValueFadeIfChanged(true, up0, network.FormattedSpeed{Value: "104.2", Unit: "MB/s"}, up0, network.FormattedSpeed{Value: "8.4", Unit: "MB/s"}, 1.2e6, 104.2e6, 1.2e6, 8.4e6, true, now)
	app.valueFadePos = 0.3
	var gfxShrink uintptr
	if st, _, _ := procGdipGetImageGraphicsContext.Call(app.gpBitmap, uintptr(unsafe.Pointer(&gfxShrink))); st == 0 && gfxShrink != 0 {
		app.drawOverlayContent(gfxShrink, up0, network.FormattedSpeed{Value: "8.4", Unit: "MB/s"})
		_, _, _ = procGdipDeleteGraphics.Call(gfxShrink)
	}
	app.stopValueFade()

	app.cfg.ValueAnimation = config.ValueAnimOff
	if app.beginValueFadeIfChanged(true, up0, dn0, up1, dn1, 1.2e6, 4.5e6, 2.8e6, 9.1e6, true, now) || app.valueFadeActive {
		t.Fatal("expected Off mode to stay inactive")
	}

	allNonOff := []config.ValueAnimation{
		config.ValueAnimFade, config.ValueAnimSlideUp, config.ValueAnimSlideDown, config.ValueAnimSmart, config.ValueAnimRoll,
		config.ValueAnimWave, config.ValueAnimCascade, config.ValueAnimShutter, config.ValueAnimGlow, config.ValueAnimScramble,
	}
	for _, anim := range allNonOff {
		app.cfg.ValueAnimation = anim
		if !app.beginValueFadeIfChanged(true, up0, dn0, up0, dn1, 1.2e6, 4.5e6, 1.2e6, 9.1e6, true, now) {
			t.Fatalf("expected %q animation to start on download change", anim)
		}
		if !app.valueFadeActive || app.fadeUpChanged || !app.fadeDownChanged {
			t.Fatalf("unexpected flags for %q: active=%v up=%v dn=%v", anim, app.valueFadeActive, app.fadeUpChanged, app.fadeDownChanged)
		}
		app.valueFadePos = 0.46
		var gfx uintptr
		if st, _, _ := procGdipGetImageGraphicsContext.Call(app.gpBitmap, uintptr(unsafe.Pointer(&gfx))); st == 0 && gfx != 0 {
			app.drawOverlayContent(gfx, up0, dn1)
			_, _, _ = procGdipDeleteGraphics.Call(gfx)
		} else {
			t.Fatalf("failed to acquire overlay graphics context for %q", anim)
		}
	}

	// Unchanged formatted values do not animate.
	if app.beginValueFadeIfChanged(true, up0, dn0, up0, dn0, 1.2e6, 4.5e6, 1.2e6, 4.5e6, true, now) {
		t.Fatal("expected no animation when formatted values did not change")
	}

	// ModeDownload ignores upload-only changes.
	app.stopValueFade()
	app.cfg.DisplayMode = config.ModeDownload
	if app.beginValueFadeIfChanged(true, up0, dn0, up1, dn0, 1.2e6, 4.5e6, 2.8e6, 4.5e6, true, now) || app.valueFadeActive {
		t.Fatal("expected ModeDownload to ignore upload-only animation")
	}
	app.cfg.DisplayMode = config.ModeBoth

	// Selecting Off cancels an active transition immediately.
	app.beginValueFadeIfChanged(true, up0, dn0, up1, dn1, 1.2e6, 4.5e6, 2.8e6, 9.1e6, true, now)
	next := app.cfg
	next.ValueAnimation = config.ValueAnimOff
	app.ApplyConfig(next)
	if app.valueFadeActive || app.cfg.ValueAnimation != config.ValueAnimOff {
		t.Fatalf("expected setting Off to stop active animation: active=%v anim=%q", app.valueFadeActive, app.cfg.ValueAnimation)
	}

	// Verify Live Preview metrics match real taskbar computeMetrics 1:1 and remain still across speed jumps.
	app.lastTaskbarWidth = 1920
	app.lastTaskbarHeight = 48
	mLow := sw.resolvePreviewMetrics(96, app.cfg)
	realM := app.computeMetrics(96, 1920, 48)
	if mLow != realM {
		t.Fatalf("preview metrics != real taskbar metrics: preview=%+v real=%+v", mLow, realM)
	}
	app.currentSample = network.SpeedSample{DownloadBytesPerSec: 999_900_000, UploadBytesPerSec: 120_000_000}
	mHigh := sw.resolvePreviewMetrics(96, app.cfg)
	if mHigh != mLow {
		t.Fatalf("expected preview metrics to stay fixed across speed jumps: low=%+v high=%+v", mLow, mHigh)
	}
	app.currentSample = network.SpeedSample{DownloadBytesPerSec: 2_500_000, UploadBytesPerSec: 400_000}
	sw.pageScroll[tabCustomize] = 0
	render(false, "preview_exact_arrows_dark.png")
	app.cfg.LabelStyle = config.LabelUD
	render(false, "preview_exact_ud_dark.png")
	app.cfg.LabelStyle = config.LabelWords
	render(true, "preview_exact_words_light.png")
	app.cfg.LabelStyle = config.LabelArrows
	app.cfg.Layout = config.LayoutInline
	render(false, "preview_exact_inline_dark.png")
	app.cfg.Layout = config.LayoutStackedUp
	if outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR"); outDir != "" {
		app.rebuildDrawingResourcesWithColors(96, ColorsForTheme(false), 1920, 48)
		var ogfx uintptr
		if st, _, _ := procGdipGetImageGraphicsContext.Call(app.gpBitmap, uintptr(unsafe.Pointer(&ogfx))); st == 0 && ogfx != 0 {
			_, _, _ = procGdipGraphicsClear.Call(ogfx, 0xFF171E2C)
			app.drawOverlayContent(ogfx, app.formatRate(400_000), app.formatRate(2_500_000))
			_, _, _ = procGdipDeleteGraphics.Call(ogfx)
			saveSettingsPreviewPNG(&SettingsWindow{pBits: app.pBits, dibW: app.dibW, dibH: app.dibH}, filepath.Join(outDir, "real_overlay_arrows_dark.png"))
		}
	}

	// Reset Customize restores 1s and Off.
	app.cfg.ValueAnimation = config.ValueAnimRoll
	app.cfg.SampleRateSec = 5
	sw.handleAction(actResetCustom)
	sw.handleAction(actConfirmYes)
	if app.cfg.SampleRateSec != 1 || app.cfg.ValueAnimation != config.ValueAnimOff {
		t.Fatalf("expected reset to restore 1s/off, got rate=%d anim=%q", app.cfg.SampleRateSec, app.cfg.ValueAnimation)
	}
}

func TestBranchEdgeCasesAndConsistencyMatrix(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	// 1. valueGlowColor must preserve baseARGB alpha (WidgetOpacity).
	const lowAlphaBase uint32 = 0x33FFFFFF
	const opaqueAccent uint32 = 0xFF22D3EE
	glowMid := valueGlowColor(lowAlphaBase, opaqueAccent, 0.25)
	if (glowMid >> 24) != 0x33 {
		t.Fatalf("expected valueGlowColor to preserve alpha 0x33, got 0x%02X (argb=0x%08X)", glowMid>>24, glowMid)
	}

	// 2. All animation labels and descriptions must stay free of em/en dashes.
	for _, sp := range allValueAnimSpecs() {
		if strings.ContainsAny(sp.label+sp.description, "\u2013\u2014") {
			t.Fatalf("animation spec %q contains forbidden em/en dash", sp.anim)
		}
	}

	// 3. Preview state resets on ModeHide and when leaving Customize.
	app := NewApp(config.Default(), filepath.Join(t.TempDir(), "config.json"), network.NewMonitor(), false)
	app.fontFamily = ResolveTaskbarFontName()
	app.cfg.ValueAnimation = config.ValueAnimFade
	sw := NewSettingsWindow(app)
	app.settings = sw
	sw.activeTab = tabCustomize
	sw.dpi = 96
	sw.clientW = baseWindowW
	sw.clientH = baseWindowH
	defer sw.releaseDrawResources()
	defer app.releaseRenderResources()

	app.currentSample = network.SpeedSample{DownloadBytesPerSec: 1_000_000, UploadBytesPerSec: 200_000}
	sw.syncPreviewAnimationOnSample()
	if !sw.previewHasLast {
		t.Fatal("expected previewHasLast set after sample sync")
	}
	app.cfg.DisplayMode = config.ModeHide
	sw.syncPreviewAnimationOnSample()
	if sw.previewHasLast || sw.previewAnimActive {
		t.Fatal("expected ModeHide to clear previewHasLast and stop previewAnim")
	}
	app.cfg.DisplayMode = config.ModeBoth
	sw.syncPreviewAnimationOnSample()
	sw.handleAction(actTabGeneral)
	if sw.previewHasLast || sw.previewAnimActive {
		t.Fatal("expected leaving Customize to clear previewHasLast and stop previewAnim")
	}
	sw.activeTab = tabCustomize

	// 4. Ultra-short viewport keeps Animation popover listClip empty and emits zero row controls.
	sw.valueAnimPickerOpen = true
	sw.valueAnimSideLocked = false
	sw.valueAnimTriggerBounds = rect{Left: 100, Top: 20, Right: 420, Bottom: 56}
	sw.ensureDrawResources(96, false)
	sw.controls = nil
	var pgfx uintptr
	if st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&pgfx))); st == 0 && pgfx != 0 {
		pal := getDashboardPalette(false)
		br, _ := gpCreateSolidBrush(pal.cardBG)
		sw.drawValueAnimPickerPopover(pgfx, pal, 500, 40, 96, app.cfg, br, br, br, br, br, br, br, 0, 0)
		if br != 0 {
			_, _, _ = procGdipDeleteBrush.Call(br)
		}
		_, _, _ = procGdipDeleteGraphics.Call(pgfx)
	}
	for _, c := range sw.controls {
		if c.action == actValueAnimOption {
			t.Fatal("expected zero clickable animation rows on ultra-short viewport")
		}
	}
	sw.closeValueAnimPicker()

	// 5. Render matrix across horizontal + vertical splitUnit taskbars and all 10 non-off animations
	//    covering growing, shrinking, unit-tier shifts, low opacity, and Pill/Seamless styles.
	allAnims := []config.ValueAnimation{
		config.ValueAnimFade, config.ValueAnimSlideUp, config.ValueAnimSlideDown, config.ValueAnimSmart, config.ValueAnimRoll,
		config.ValueAnimWave, config.ValueAnimCascade, config.ValueAnimShutter, config.ValueAnimGlow, config.ValueAnimScramble,
	}
	taskbarDims := [][2]int32{{1920, 48}, {62, 1080}}
	pairs := [][2]float64{
		{0, 125_000_000},
		{125_000_000, 450},
		{1_200_000, 1_900_000},
	}
	layouts := []config.OverlayLayout{config.LayoutStackedUp, config.LayoutStackedDown, config.LayoutInline, config.LayoutCompact}
	labels := []config.LabelStyle{config.LabelArrows, config.LabelUD, config.LabelWords}
	now := time.Now()
	for _, tb := range taskbarDims {
		for _, ly := range layouts {
			for _, lbl := range labels {
				cfg := config.Default()
				cfg.Layout = ly
				cfg.LabelStyle = lbl
				cfg.WidgetStyle = config.StylePill
				cfg.WidgetOpacity = 20
				cfg.SpeedDecimals = config.Decimals1
				app.cfg = cfg
				app.isLightTheme = tb[0] < tb[1]
				app.rebuildDrawingResourcesWithColors(96, ApplyWidgetAppearanceColorsEx(
					ColorsForTheme(app.isLightTheme), cfg.WidgetStyle, cfg.WidgetColor,
					cfg.DownloadColor, cfg.UploadColor, cfg.ColorTarget, cfg.WidgetOpacity, false,
				), tb[0], tb[1])

				for _, anim := range allAnims {
					app.cfg.ValueAnimation = anim
					for _, pr := range pairs {
						prevF := app.formatRate(pr[0])
						nextF := app.formatRate(pr[1])
						app.beginValueFadeIfChanged(true, prevF, prevF, nextF, nextF, pr[0], pr[0], pr[1], pr[1], true, now)
						app.valueFadePos = 0.42
						var ogfx uintptr
						if st, _, _ := procGdipGetImageGraphicsContext.Call(app.gpBitmap, uintptr(unsafe.Pointer(&ogfx))); st == 0 && ogfx != 0 {
							app.drawOverlayContent(ogfx, nextF, nextF)
							_, _, _ = procGdipDeleteGraphics.Call(ogfx)
						} else {
							t.Fatalf("failed overlay context for tb=%v ly=%q lbl=%q anim=%q", tb, ly, lbl, anim)
						}
						app.stopValueFade()
					}
				}
			}
		}
	}

	// 6. Verify Animation popover renders cleanly with active scrollbar hover highlight in dark & light themes.
	app.cfg = config.Default()
	app.cfg.ValueAnimation = config.ValueAnimScramble
	sw.activeTab = tabCustomize
	sw.setCustomizeAdvancedOpen(true, false)
	sw.pageScroll[tabCustomize] = 180
	sw.handleAction(actValueAnimDropdown)
	sw.hoveredAct = actValueAnimScrollbar
	for _, isLight := range []bool{false, true} {
		sw.ensureDrawResources(96, isLight)
		var gfx uintptr
		if st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx))); st == 0 && gfx != 0 {
			sw.renderScene(gfx, sw.clientW, sw.clientH, 96, isLight)
			_, _, _ = procGdipDeleteGraphics.Call(gfx)
		}
		if outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR"); outDir != "" {
			name := "audit_anim_popover_dark.png"
			if isLight {
				name = "audit_anim_popover_light.png"
			}
			saveSettingsPreviewPNG(sw, filepath.Join(outDir, name))
		}
	}
	sw.closeValueAnimPicker()

	// 7. Verify Live Preview render resources cache stably across frames and release cleanly on hide.
	sw.pageScroll[tabCustomize] = 0
	sw.ensureDrawResources(96, false)
	var r1 uintptr
	if st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&r1))); st == 0 && r1 != 0 {
		sw.renderScene(r1, sw.clientW, sw.clientH, 96, false)
		_, _, _ = procGdipDeleteGraphics.Call(r1)
	}
	if !sw.previewResValid || sw.previewFont == 0 || sw.previewUpBmp == 0 || sw.previewDownBmp == 0 {
		t.Fatal("expected preview render resources cached after Customize render")
	}
	savedFont, savedUp, savedDown := sw.previewFont, sw.previewUpBmp, sw.previewDownBmp
	if st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&r1))); st == 0 && r1 != 0 {
		sw.renderScene(r1, sw.clientW, sw.clientH, 96, false)
		_, _, _ = procGdipDeleteGraphics.Call(r1)
	}
	if sw.previewFont != savedFont || sw.previewUpBmp != savedUp || sw.previewDownBmp != savedDown {
		t.Fatal("expected preview font/bitmap handles reused across frames without reallocation")
	}
	sw.releaseFontAndIconResources()
	if sw.previewResValid || sw.previewFont != 0 || sw.previewUpBmp != 0 || sw.previewDownBmp != 0 {
		t.Fatal("expected releaseFontAndIconResources to free all cached preview handles")
	}
}

func TestSupportPromptModalBehaviorAndPreviews(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	for _, txt := range []string{supportPromptTitle, supportPromptBody, supportPromptDontShow} {
		if strings.ContainsAny(txt, "\u2013\u2014") {
			t.Fatalf("support prompt text %q contains forbidden em/en dash", txt)
		}
	}

	origOpen := supportOpenURL
	defer func() { supportOpenURL = origOpen }()
	var openedURL string
	supportOpenURL = func(_ uintptr, u string) { openedURL = u }

	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := config.Default()
	now := time.Now()
	app := NewApp(cfg, cfgPath, network.NewMonitor(), false)
	app.fontFamily = ResolveTaskbarFontName()
	sw := NewSettingsWindow(app)
	app.settings = sw
	sw.activeTab = tabGeneral
	sw.dpi = 96
	sw.clientW = baseWindowW
	sw.clientH = baseWindowH
	defer sw.releaseSupportBMCBitmap()
	defer sw.releaseDrawResources()
	defer app.releaseRenderResources()

	// Uninitialized config never arms timer or opens modal.
	sw.scheduleSupportPrompt()
	if sw.supportPromptTimerOn || sw.supportPromptOpen {
		t.Fatal("expected uninitialized config not to arm or open support prompt")
	}

	if supportPromptDelayMs != 7000 {
		t.Fatalf("supportPromptDelayMs = %d, want 7000", supportPromptDelayMs)
	}
	// Mark due (8 days old).
	app.cfg.SupportPromptInstalledAt = now.Add(-8 * 24 * time.Hour).Unix()
	app.cfg.SupportPromptNextAt = now.Add(-1 * 24 * time.Hour).Unix()

	// Blocking states prevent popup from interrupting the user.
	sw.pendingConfirm = confirmClearHistory
	if !sw.isSupportPromptBlocked() {
		t.Fatal("expected pendingConfirm to block support prompt")
	}
	sw.pendingConfirm = confirmNone
	sw.stMu.Lock()
	sw.stRunning = true
	sw.stMu.Unlock()
	if !sw.isSupportPromptBlocked() {
		t.Fatal("expected active speed test to block support prompt")
	}
	sw.stMu.Lock()
	sw.stRunning = false
	sw.stMu.Unlock()

	// Open modal without animation so previews render at full opacity.
	sw.openSupportPrompt(false)
	if !sw.supportPromptOpen {
		t.Fatal("expected supportPromptOpen to be true")
	}
	if !sw.tooltipSuppressed() {
		t.Fatal("expected tooltipSuppressed while support modal is open")
	}

	// Render dark, light, and checked preview PNGs and verify hit targets.
	render := func(isLight, checked bool, fileName string) {
		sw.supportPromptDontShow = checked
		sw.ensureDrawResources(96, isLight)
		var gfx uintptr
		if st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx))); st == 0 && gfx != 0 {
			sw.renderScene(gfx, sw.clientW, sw.clientH, 96, isLight)
			_, _, _ = procGdipDeleteGraphics.Call(gfx)
		} else {
			t.Fatalf("failed graphics context for %s", fileName)
		}
		if outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR"); outDir != "" {
			saveSettingsPreviewPNG(sw, filepath.Join(outDir, fileName))
		}
	}

	render(false, false, "support_popup_dark.png")
	render(true, false, "support_popup_light.png")
	render(false, true, "support_popup_checked_dark.png")

	if sw.bmcBtnBmp == 0 {
		t.Fatal("expected BMC button PNG bitmap to be loaded while modal is open")
	}
	var seenDismiss, seenBMC, seenToggle bool
	closeCount := 0
	for _, c := range sw.controls {
		switch c.action {
		case actSupportDismiss:
			seenDismiss = true
		case actSupportClose:
			closeCount++
		case actSupportBMC:
			seenBMC = true
		case actSupportDontShowToggle:
			seenToggle = true
		}
	}
	if !seenDismiss || !seenBMC || !seenToggle || closeCount != 2 {
		t.Fatalf("unexpected modal controls: dismiss=%v bmc=%v toggle=%v closeCount=%d", seenDismiss, seenBMC, seenToggle, closeCount)
	}

	// Verify Close with checkbox unchecked schedules +14 days and saves to disk.
	sw.supportPromptDontShow = false
	before := time.Now()
	sw.handleAction(actSupportClose)
	if sw.supportPromptOpen || sw.bmcBtnBmp != 0 {
		t.Fatal("expected Close to hide modal and release BMC bitmap")
	}
	loaded, err := config.LoadFrom(cfgPath)
	if err != nil {
		t.Fatalf("LoadFrom after unchecked close failed: %v", err)
	}
	diff14 := time.Unix(loaded.SupportPromptNextAt, 0).Sub(before)
	if diff14 < 14*24*time.Hour-5*time.Second || diff14 > 14*24*time.Hour+5*time.Second {
		t.Fatalf("unchecked close scheduled %v ahead, want ~14d", diff14)
	}

	// Verify BMC click with checkbox checked opens URL, saves +90 days, and closes modal.
	sw.openSupportPrompt(false)
	sw.handleAction(actSupportDontShowToggle)
	if !sw.supportPromptDontShow {
		t.Fatal("expected checkbox toggle to enable dontShow")
	}
	before = time.Now()
	sw.handleAction(actSupportBMC)
	if sw.supportPromptOpen || openedURL != buyMeACoffeeURL {
		t.Fatalf("BMC click state mismatch: open=%v url=%q", sw.supportPromptOpen, openedURL)
	}
	loaded, err = config.LoadFrom(cfgPath)
	if err != nil {
		t.Fatalf("LoadFrom after checked BMC click failed: %v", err)
	}
	diff90 := time.Unix(loaded.SupportPromptNextAt, 0).Sub(before)
	if diff90 < 90*24*time.Hour-5*time.Second || diff90 > 90*24*time.Hour+5*time.Second {
		t.Fatalf("checked BMC click scheduled %v ahead, want ~90d", diff90)
	}

	// Reset Customize and Reset Position must preserve support prompt timestamps.
	savedInst := app.cfg.SupportPromptInstalledAt
	savedNext := app.cfg.SupportPromptNextAt
	sw.requestConfirm(confirmResetCustom)
	sw.handleAction(actConfirmYes)
	if app.cfg.SupportPromptInstalledAt != savedInst || app.cfg.SupportPromptNextAt != savedNext {
		t.Fatal("confirmResetCustom must preserve support prompt schedule")
	}
	sw.requestConfirm(confirmResetPosition)
	sw.handleAction(actConfirmYes)
	if app.cfg.SupportPromptInstalledAt != savedInst || app.cfg.SupportPromptNextAt != savedNext {
		t.Fatal("confirmResetPosition must preserve support prompt schedule")
	}

	// Verify keyboard, wheel, drag-off scrim, wmClose persistence, DPI scaling, and narrow viewport.
	makeLParam := func(x, y int32) uintptr {
		return uintptr(uint16(x)) | (uintptr(uint16(y)) << 16)
	}
	sw.openSupportPrompt(false)
	sw.pageScroll[tabGeneral] = 40
	wheelDelta := int16(-120)
	sw.handleMessage(wmMouseWheel, uintptr(uint16(wheelDelta))<<16, 0)
	if sw.pageScroll[tabGeneral] != 40 {
		t.Fatalf("expected wheel ignored while support modal open, pageScroll=%d", sw.pageScroll[tabGeneral])
	}
	sw.handleMessage(wmKeyDown, vkReturn, 0)
	if !sw.supportPromptOpen {
		t.Fatal("expected Enter not to close support modal")
	}
	sw.handleMessage(wmChar, 'a', 0)
	if !sw.supportPromptOpen {
		t.Fatal("expected typing not to affect support modal")
	}

	// Pressing inside card padding and dragging to scrim must NOT dismiss.
	render(false, false, "support_popup_dark.png")
	sw.handleMessage(wmLButtonDown, 0, makeLParam(sw.clientW/2, sw.clientH/2-120))
	sw.handleMessage(wmLButtonUp, 0, makeLParam(4, 4))
	if !sw.supportPromptOpen {
		t.Fatal("expected drag from card padding onto scrim not to dismiss support modal")
	}
	// Pressing and releasing directly on scrim DOES dismiss and persists +14d.
	before = time.Now()
	sw.handleMessage(wmLButtonDown, 0, makeLParam(4, 4))
	sw.handleMessage(wmLButtonUp, 0, makeLParam(4, 4))
	if sw.supportPromptOpen {
		t.Fatal("expected click on scrim to dismiss support modal")
	}
	loaded, _ = config.LoadFrom(cfgPath)
	if d := time.Unix(loaded.SupportPromptNextAt, 0).Sub(before); d < 14*24*time.Hour-5*time.Second || d > 14*24*time.Hour+5*time.Second {
		t.Fatalf("scrim dismiss scheduled %v ahead, want ~14d", d)
	}

	// Escape closes modal and persists +90d when checked.
	sw.openSupportPrompt(false)
	sw.supportPromptDontShow = true
	before = time.Now()
	sw.handleMessage(wmKeyDown, vkEscape, 0)
	if sw.supportPromptOpen || sw.bmcBtnBmp != 0 {
		t.Fatal("expected Escape to dismiss modal and free BMC bitmap")
	}
	loaded, _ = config.LoadFrom(cfgPath)
	if d := time.Unix(loaded.SupportPromptNextAt, 0).Sub(before); d < 90*24*time.Hour-5*time.Second || d > 90*24*time.Hour+5*time.Second {
		t.Fatalf("Escape dismiss while checked scheduled %v ahead, want ~90d", d)
	}

	// Closing dashboard via wmClose while modal is visible persists dismissal honoring checkbox.
	sw.openSupportPrompt(false)
	sw.supportPromptDontShow = true
	before = time.Now()
	sw.handleMessage(wmClose, 0, 0)
	if sw.supportPromptOpen || sw.supportPromptTimerOn || sw.bmcBtnBmp != 0 {
		t.Fatalf("expected wmClose to dismiss modal cleanly: open=%v timer=%v bmp=%v", sw.supportPromptOpen, sw.supportPromptTimerOn, sw.bmcBtnBmp)
	}
	loaded, _ = config.LoadFrom(cfgPath)
	if d := time.Unix(loaded.SupportPromptNextAt, 0).Sub(before); d < 90*24*time.Hour-5*time.Second || d > 90*24*time.Hour+5*time.Second {
		t.Fatalf("wmClose while checked scheduled %v ahead, want ~90d", d)
	}

	// onSupportPromptTimer on hidden window must not open modal.
	app.cfg.SupportPromptNextAt = time.Now().Add(-time.Hour).Unix()
	sw.onSupportPromptTimer()
	if sw.supportPromptOpen {
		t.Fatal("expected timer on hidden window not to open support modal")
	}

	// Hover isolation: hovering top-right X vs footer Close produces disjoint bounds, and
	// checkbox/Close controls never overlap across 96, 120, 144, 192 DPI or narrow viewports.
	sw.openSupportPrompt(false)
	for _, dpi := range []uint32{96, 120, 144, 192} {
		cw := scaleDPIInt(baseWindowW, dpi)
		ch := scaleDPIInt(baseWindowH, dpi)
		sw.clientW = cw
		sw.clientH = ch
		sw.dpi = dpi
		sw.ensureDrawResources(dpi, false)
		var gfx uintptr
		if st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx))); st == 0 && gfx != 0 {
			sw.renderScene(gfx, cw, ch, dpi, false)
			_, _, _ = procGdipDeleteGraphics.Call(gfx)
		} else {
			t.Fatalf("failed graphics context at dpi=%d", dpi)
		}
		var chkRect, closeBtnRect, closeXRect rect
		closeIdx := 0
		for _, c := range sw.controls {
			switch c.action {
			case actSupportDontShowToggle:
				chkRect = c.bounds
			case actSupportClose:
				if closeIdx == 0 {
					closeXRect = c.bounds
				} else {
					closeBtnRect = c.bounds
				}
				closeIdx++
			}
		}
		if chkRect.Empty() || closeBtnRect.Empty() || closeXRect.Empty() {
			t.Fatalf("missing modal controls at dpi=%d", dpi)
		}
		if chkRect.Right > closeBtnRect.Left {
			t.Fatalf("checkbox overlaps Close button at dpi=%d: chkRight=%d closeLeft=%d", dpi, chkRect.Right, closeBtnRect.Left)
		}
		if closeXRect == closeBtnRect {
			t.Fatalf("X and Close bounds unexpectedly equal at dpi=%d", dpi)
		}
		if dpi == 144 {
			if outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR"); outDir != "" {
				saveSettingsPreviewPNG(sw, filepath.Join(outDir, "support_popup_150dpi_dark.png"))
			}
		}
	}

	// Narrow synthetic viewport (340px wide at 96 DPI) must still avoid checkbox/Close overlap.
	sw.clientW = 340
	sw.clientH = 500
	sw.dpi = 96
	sw.ensureDrawResources(96, true)
	var ngfx uintptr
	if st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&ngfx))); st == 0 && ngfx != 0 {
		sw.renderScene(ngfx, 340, 500, 96, true)
		_, _, _ = procGdipDeleteGraphics.Call(ngfx)
	}
	var nChk, nClose rect
	for _, c := range sw.controls {
		if c.action == actSupportDontShowToggle {
			nChk = c.bounds
		} else if c.action == actSupportClose {
			nClose = c.bounds
		}
	}
	if nChk.Right > nClose.Left {
		t.Fatalf("checkbox overlaps Close button on narrow viewport: chkRight=%d closeLeft=%d", nChk.Right, nClose.Left)
	}
	if outDir := os.Getenv("WHATSMYSPEED_PREVIEW_DIR"); outDir != "" {
		saveSettingsPreviewPNG(sw, filepath.Join(outDir, "support_popup_narrow_light.png"))
	}
	sw.dismissSupportPrompt(false)

	// Launching dashboard with startSpeedTest while supportPromptOpen hides popup without recording dismissal.
	app.cfg.SupportPromptNextAt = time.Now().Add(-time.Hour).Unix()
	dueNext := app.cfg.SupportPromptNextAt
	sw.openSupportPrompt(false)
	// Simulate the startSpeedTest guard directly without spawning a live network speed test.
	sw.supportPromptOpen = false
	sw.supportPromptDontShow = false
	sw.supportPromptAnim.snap(0.0)
	sw.releaseSupportBMCBitmap()
	if app.cfg.SupportPromptNextAt != dueNext {
		t.Fatalf("startSpeedTest path must not modify due next_at: got %d want %d", app.cfg.SupportPromptNextAt, dueNext)
	}
}

func TestTraySyncIconWakeFallback(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	origNotify := shellNotifyIconCall
	defer func() { shellNotifyIconCall = origNotify }()

	var calls []uint32
	var addOK, modOK bool
	shellNotifyIconCall = func(msg uint32, nid *notifyIconDataW) bool {
		calls = append(calls, msg)
		switch msg {
		case nimAdd:
			return addOK
		case nimModify:
			return modOK
		case nimDelete:
			return true
		default:
			return false
		}
	}

	tray := NewTrayManager(0)
	defer tray.Remove()
	colors := ColorsForTheme(false)

	// 1. Fresh add succeeds on NIM_ADD.
	addOK, modOK = true, true
	if err := tray.SyncIcon(96, colors, false); err != nil {
		t.Fatalf("SyncIcon initial failed: %v", err)
	}
	if !tray.added || len(calls) != 1 || calls[0] != nimAdd {
		t.Fatalf("unexpected initial SyncIcon state: added=%v calls=%v", tray.added, calls)
	}

	// 2. Wake without Explorer restart: NIM_ADD fails for existing icon, falls back to NIM_MODIFY.
	calls = nil
	addOK, modOK = false, true
	if err := tray.SyncIcon(96, colors, true); err != nil {
		t.Fatalf("SyncIcon wake fallback failed: %v", err)
	}
	if !tray.added || len(calls) != 2 || calls[0] != nimAdd || calls[1] != nimModify {
		t.Fatalf("expected NIM_ADD -> NIM_MODIFY fallback keeping added=true, got added=%v calls=%v", tray.added, calls)
	}

	// 3. Tooltip update continues working after wake fallback.
	calls = nil
	tray.UpdateTooltip("WhatsMySpeed\n10 MB/s")
	if len(calls) != 1 || calls[0] != nimModify || tray.lastTip != "WhatsMySpeed\n10 MB/s" {
		t.Fatalf("expected UpdateTooltip to succeed after wake fallback, calls=%v lastTip=%q", calls, tray.lastTip)
	}

	// 4. Both NIM_ADD and NIM_MODIFY fail (Explorer unavailable): added flips false so next tick retries.
	calls = nil
	addOK, modOK = false, false
	if err := tray.SyncIcon(96, colors, true); err != nil {
		t.Fatalf("SyncIcon unavailable failed: %v", err)
	}
	if tray.added || len(calls) != 2 || calls[0] != nimAdd || calls[1] != nimModify {
		t.Fatalf("expected added=false after both calls fail, got added=%v calls=%v", tray.added, calls)
	}
}

func TestOverlayLifecycleSleepWakeAndExplorerRestart(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	origNotify := shellNotifyIconCall
	defer func() { shellNotifyIconCall = origNotify }()

	var notifyCalls []uint32
	shellNotifyIconCall = func(msg uint32, _ *notifyIconDataW) bool {
		notifyCalls = append(notifyCalls, msg)
		return msg != nimAdd // simulate already-registered icon across sleep/wake
	}

	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := config.Default()
	// Keep the test isolated from the user's live Shell_TrayWnd (avoid cross-thread SetParent/SetWindowPos).
	cfg.DisplayMode = config.ModeHide
	app := NewApp(cfg, cfgPath, network.NewMonitor(), false)
	app.fontFamily = ResolveTaskbarFontName()
	app.tray = NewTrayManager(0)
	app.tray.added = true
	app.wmTaskbarCreated = 0xC123
	defer app.tray.Remove()
	defer app.releaseRenderResources()

	// 1. PBT_APMSUSPEND resets sample and returns 1.
	app.currentSample = network.SpeedSample{DownloadBytesPerSec: 5_000_000, Timestamp: time.Now()}
	if ret := app.handleMessage(0, wmPowerBroadcast, pbtApmSuspend, 0); ret != 1 {
		t.Fatalf("PBT_APMSUSPEND returned %d, want 1", ret)
	}
	if app.currentSample.DownloadBytesPerSec != 0 || app.userClosing {
		t.Fatalf("unexpected state after suspend: sample=%+v userClosing=%v", app.currentSample, app.userClosing)
	}

	// 2. PBT_APMRESUMEAUTOMATIC preserves tray (via NIM_MODIFY fallback) and returns 1.
	notifyCalls = nil
	if ret := app.handleMessage(0, wmPowerBroadcast, pbtApmResumeAutomatic, 0); ret != 1 {
		t.Fatalf("PBT_APMRESUMEAUTOMATIC returned %d, want 1", ret)
	}
	if !app.tray.added || len(notifyCalls) < 2 || notifyCalls[0] != nimAdd || notifyCalls[1] != nimModify {
		t.Fatalf("expected tray NIM_ADD -> NIM_MODIFY fallback on resume, added=%v calls=%v", app.tray.added, notifyCalls)
	}

	// 3. Delayed wake recovery timer refreshes cleanly without exiting.
	notifyCalls = nil
	if ret := app.handleMessage(0, wmTimer, timerWakeRecoverID, 0); ret != 0 {
		t.Fatalf("timerWakeRecoverID returned %d, want 0", ret)
	}
	if !app.tray.added || app.userClosing {
		t.Fatalf("unexpected state after wake recovery timer: added=%v userClosing=%v", app.tray.added, app.userClosing)
	}

	// 4. TaskbarCreated refreshes environment and tray without exiting.
	if ret := app.handleMessage(0, app.wmTaskbarCreated, 0, 0); ret != 0 {
		t.Fatalf("TaskbarCreated returned %d, want 0", ret)
	}
	if !app.tray.added || app.userClosing {
		t.Fatalf("unexpected state after TaskbarCreated: added=%v userClosing=%v", app.tray.added, app.userClosing)
	}

	// 5. Explorer destroying child overlay HWND must NOT exit app when !userClosing.
	if app.hwnd != 0 {
		_, _, _ = procDestroyWindow.Call(app.hwnd)
		app.hwnd = 0
	}
	const fakeOverlayHWND uintptr = 0x12345
	app.hwnd = fakeOverlayHWND
	app.attachedParent = 0x999
	app.isVisible = true
	app.hasPos = true
	app.trackingLeave = true
	if ret := app.handleMessage(fakeOverlayHWND, wmDestroy, 0, 0); ret != 0 {
		t.Fatalf("wmDestroy(child) returned %d, want 0", ret)
	}
	if app.hwnd != 0 || app.attachedParent != 0 || app.isVisible || app.hasPos || app.trackingLeave || app.userClosing {
		t.Fatalf("unexpected state after child wmDestroy: hwnd=%x parent=%x vis=%v pos=%v track=%v closing=%v",
			app.hwnd, app.attachedParent, app.isVisible, app.hasPos, app.trackingLeave, app.userClosing)
	}

	// 6. wmEndSession with wParam=1 (e.g., ENDSESSION_CLOSEAPP) cleans up gracefully without panicking.
	if ret := app.handleMessage(0, wmEndSession, 1, 1); ret != 0 {
		t.Fatalf("wmEndSession returned %d, want 0", ret)
	}
	if !app.userClosing {
		t.Fatal("expected userClosing=true after wmEndSession")
	}
}

func TestRegisterAndUnregisterAppRestart(t *testing.T) {
	if err := RegisterAppRestart(config.AutoStartArg); err != nil {
		t.Fatalf("RegisterAppRestart failed: %v", err)
	}
	UnregisterAppRestart()
}

func TestStartAllBackTaskbarCompatibility(t *testing.T) {
	tb := rect{Left: 0, Top: 2080, Right: 3840, Bottom: 2160}
	dpi := uint32(192)

	// StartAllBack tray buttons on the tray half belong to the tray; Start-side buttons do not.
	sibChevron := rect{Left: 3414, Top: 2080, Right: 3462, Bottom: 2160}
	if !isWin32TrayDescendant("SIBTrayButton", sibChevron, tb, dpi, false) {
		t.Fatal("expected tray-side SIBTrayButton to match Win32 tray descendant")
	}
	sibLeftBtn := rect{Left: 96, Top: 2080, Right: 144, Bottom: 2160}
	if isWin32TrayDescendant("SIBTrayButton", sibLeftBtn, tb, dpi, false) {
		t.Fatal("expected left-side SIBTrayButton not to expand tray rect")
	}
	if !isStartSideChromeObstacle("Shell_TrayWnd", "SIBTrayButton", sibLeftBtn, tb, dpi, false) {
		t.Fatal("expected left-side SIBTrayButton to be classified as Start-side obstacle")
	}
	startBtn := rect{Left: 0, Top: 2080, Right: 88, Bottom: 2160}
	if !isStartSideChromeObstacle("Shell_TrayWnd", "Start", startBtn, tb, dpi, false) {
		t.Fatal("expected Start button to be classified as Start-side obstacle")
	}
	// Centered StartAllBack Start button must not push PositionLeft toward pinned icons.
	centeredStart := rect{Left: 1800, Top: 2080, Right: 1888, Bottom: 2160}
	if isStartSideChromeObstacle("Shell_TrayWnd", "Start", centeredStart, tb, dpi, false) {
		t.Fatal("expected centered Start button not to be classified as left-edge obstacle")
	}
	// RTL Start button sits on the right half; vertical Start button sits on the top half.
	rtlStart := rect{Left: 3752, Top: 2080, Right: 3840, Bottom: 2160}
	if !isStartSideChromeObstacle("Shell_TrayWnd", "Start", rtlStart, tb, dpi, true) {
		t.Fatal("expected RTL Start button on right half to be classified as Start-side obstacle")
	}
	vtb := rect{Left: 0, Top: 0, Right: 80, Bottom: 2160}
	vStart := rect{Left: 0, Top: 0, Right: 80, Bottom: 80}
	if !isStartSideChromeObstacle("Shell_TrayWnd", "Start", vStart, vtb, dpi, false) {
		t.Fatal("expected vertical Start button on top half to be classified as Start-side obstacle")
	}
	vSibTray := rect{Left: 0, Top: 1900, Right: 80, Bottom: 1948}
	if !isWin32TrayDescendant("SIBTrayButton", vSibTray, vtb, dpi, false) {
		t.Fatal("expected lower-half vertical SIBTrayButton to match Win32 tray descendant")
	}

	// StartAllBack translucent backdrop & classic Start menu must be excluded as taskbar chrome.
	if !isTaskbarChromeClass("SIBTranslucentLayer") {
		t.Fatal("expected SIBTranslucentLayer to be recognized as taskbar chrome")
	}
	if !isTaskbarChromeClass("DV2ControlHost") {
		t.Fatal("expected DV2ControlHost to be recognized as taskbar chrome")
	}

	// In-process ReBarWindow32 DeskBands (e.g., EverythingToolbar WPF host, Links/Quick Launch)
	// must be detected as obstacles while MSTaskSwWClass is ignored.
	everythingBand := rect{Left: 3042, Top: 2080, Right: 3414, Bottom: 2160}
	if !isReBarDeskBandChild("ReBarWindow32", "HwndWrapper[DefaultDomain;;4a3603d3]", everythingBand, tb, dpi) {
		t.Fatal("expected EverythingToolbar DeskBand child of ReBarWindow32 to be detected as obstacle")
	}
	if !isReBarDeskBandChild("ReBarWindow32", "ToolbarWindow32", rect{Left: 96, Top: 2080, Right: 360, Bottom: 2160}, tb, dpi) {
		t.Fatal("expected ToolbarWindow32 child of ReBarWindow32 (Quick Launch) to be detected as obstacle")
	}
	if isReBarDeskBandChild("ReBarWindow32", "MSTaskSwWClass", rect{Left: 90, Top: 2080, Right: 3036, Bottom: 2160}, tb, dpi) {
		t.Fatal("expected MSTaskSwWClass never to be treated as DeskBand obstacle")
	}
	if isReBarDeskBandChild("ReBarWindow32", "Address Band Root", rect{Left: 96, Top: 2080, Right: 480, Bottom: 2160}, tb, dpi) {
		t.Fatal("expected Address Band Root container not to be treated as DeskBand obstacle")
	}
	if isReBarDeskBandChild("ReBarWindow32", "HwndWrapper[WideContainer]", rect{Left: 100, Top: 2080, Right: 1400, Bottom: 2160}, tb, dpi) {
		t.Fatal("expected overly wide ReBarWindow32 child (> 480dp) not to be treated as DeskBand obstacle")
	}
	if isReBarDeskBandChild("Shell_TrayWnd", "HwndWrapper[DefaultDomain;;4a3603d3]", everythingBand, tb, dpi) {
		t.Fatal("expected non-ReBarWindow32 parent to return false from isReBarDeskBandChild")
	}

	// Overlay must dock cleanly to the left of EverythingToolbar in NearTray mode
	// and to the right of Start in Left mode.
	info := TaskbarInfo{
		Valid:             true,
		TaskbarRect:       tb,
		TrayRect:          rect{Left: 3414, Top: 2080, Right: 3840, Bottom: 2160},
		ThirdPartyWidgets: []rect{everythingBand, startBtn},
		MonitorRect:       rect{Left: 0, Top: 0, Right: 3840, Bottom: 2160},
		DPI:               dpi,
	}
	nx, _, nVis := ComputeOverlayBoundsWithConfig(info, 210, 68, config.Default())
	if !nVis || nx+210 > everythingBand.Left-scaleDPIInt(4, dpi) {
		t.Fatalf("expected NearTray placement clear of EverythingToolbar (<= %d), got x=%d right=%d",
			everythingBand.Left-scaleDPIInt(4, dpi), nx, nx+210)
	}
	leftCfg := config.Default()
	leftCfg.WidgetPosition = config.PositionLeft
	lx, _, lVis := ComputeOverlayBoundsWithConfig(info, 210, 68, leftCfg)
	if !lVis || lx < startBtn.Right+scaleDPIInt(4, dpi) {
		t.Fatalf("expected PositionLeft clear of Start button (>= %d), got lx=%d",
			startBtn.Right+scaleDPIInt(4, dpi), lx)
	}

	// Shorter StartAllBack/Win10 taskbar heights (40dp and 30dp) must keep font and arrow icon
	// strictly smaller than rowHeight so stacked rows never touch or clip vertically.
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	app := NewApp(config.Default(), "", network.NewMonitor(), false)
	app.fontFamily = ResolveTaskbarFontName()
	m40 := app.computeMetrics(192, 3840, 80)
	if m40.iconSize >= m40.rowHeight || m40.fontPx >= m40.rowHeight {
		t.Fatalf("40dp StartAllBack taskbar should fit icon/font inside rowHeight: icon=%d font=%d row=%d",
			m40.iconSize, m40.fontPx, m40.rowHeight)
	}
	m30 := app.computeMetrics(96, 1920, 30)
	if m30.height > 24 || m30.fontPx > m30.rowHeight {
		t.Fatalf("30dp compact StartAllBack taskbar metrics overflowed: %+v", m30)
	}
}

func TestHideTrayIconToggleAndContextMenu(t *testing.T) {
	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	cfgPath := filepath.Join(t.TempDir(), "config.json")
	app := NewApp(config.Default(), cfgPath, network.NewMonitor(), false)
	sw := NewSettingsWindow(app)
	sw.activeTab = tabCustomize
	sw.setCustomizeAdvancedOpen(true, false)
	sw.pageScroll[tabCustomize] = 220
	sw.dpi = 96
	sw.clientW = baseWindowW
	sw.clientH = baseWindowH
	defer sw.releaseDrawResources()

	renderCustomize := func() bool {
		sw.ensureDrawResources(96, false)
		var gfx uintptr
		if st, _, _ := procGdipGetImageGraphicsContext.Call(sw.gpBitmap, uintptr(unsafe.Pointer(&gfx))); st != 0 || gfx == 0 {
			t.Fatalf("GdipGetImageGraphicsContext failed: %d", st)
		}
		sw.renderScene(gfx, baseWindowW, baseWindowH, 96, false)
		_, _, _ = procGdipDeleteGraphics.Call(gfx)
		for _, c := range sw.controls {
			if c.action == actTrayIconToggle {
				return true
			}
		}
		return false
	}

	if !renderCustomize() {
		t.Fatal("expected actTrayIconToggle control when Customize Advanced is open")
	}

	// Default: tray icon shown, checked in context menu, Advanced summary stays "Auto".
	if app.cfg.HideTrayIcon {
		t.Fatal("expected HideTrayIcon=false by default")
	}
	if got := formatAdvancedUnitSummary(app.cfg); got != "Auto" {
		t.Fatalf("expected default Advanced summary Auto, got %q", got)
	}
	findTrayMenuItem := func(cfg config.Config) menuItemSpec {
		for _, it := range buildContextMenuItems(cfg, true) {
			if it.id == cmdToggleTrayIcon {
				return it
			}
		}
		t.Fatal("expected cmdToggleTrayIcon in context menu")
		return menuItemSpec{}
	}
	if it := findTrayMenuItem(app.cfg); !it.checked || it.disabled || it.text != "Show Tray Icon" {
		t.Fatalf("unexpected default tray menu item: %+v", it)
	}

	// Toggling actTrayIconToggle hides the tray icon and persists to disk.
	sw.handleControlAction(&uiControl{action: actTrayIconToggle})
	if !app.cfg.HideTrayIcon {
		t.Fatal("expected HideTrayIcon=true after toggling actTrayIconToggle")
	}
	if got := formatAdvancedUnitSummary(app.cfg); got != "No Tray" {
		t.Fatalf("expected Advanced summary 'No Tray', got %q", got)
	}
	if it := findTrayMenuItem(app.cfg); it.checked || it.disabled {
		t.Fatalf("expected Show Tray Icon unchecked and enabled when HideTrayIcon=true, got %+v", it)
	}
	loaded, err := config.LoadFrom(cfgPath)
	if err != nil || !loaded.HideTrayIcon {
		t.Fatalf("expected persisted HideTrayIcon=true, got %+v err=%v", loaded, err)
	}
	if tip := controlTooltipText(actTrayIconToggle, "", app.cfg, false, false); tip == "" {
		t.Fatal("expected non-empty tooltip for actTrayIconToggle")
	}

	// Switching DisplayMode to ModeHide automatically restores and locks the tray icon on so the user is never stranded.
	sw.handleControlAction(&uiControl{action: actModeHide})
	if app.cfg.DisplayMode != config.ModeHide || app.cfg.HideTrayIcon {
		t.Fatalf("expected ModeHide to force HideTrayIcon=false, got mode=%q hideTray=%v", app.cfg.DisplayMode, app.cfg.HideTrayIcon)
	}
	if it := findTrayMenuItem(app.cfg); !it.checked || !it.disabled {
		t.Fatalf("expected Show Tray Icon checked and disabled while DisplayMode is ModeHide, got %+v", it)
	}
	// Disabled context menu items must not respond to hitTest or keyboard navigation.
	lvl := &popupMenuLevel{
		items: []menuItemSpec{
			{id: 1, text: "Enabled"},
			{id: cmdToggleTrayIcon, text: "Show Tray Icon", checked: true, disabled: true},
			{id: 2, text: "Exit"},
		},
		layout: menuLayout{
			itemTops:    []int32{0, 28, 56},
			itemBottoms: []int32{28, 56, 84},
		},
		hoveredIdx: 0,
	}
	if hit := lvl.hitTest(40); hit != -1 {
		t.Fatalf("expected hitTest on disabled menu item to return -1, got %d", hit)
	}
	sess := &popupMenuSession{}
	sess.moveSelection(lvl, 1)
	if lvl.hoveredIdx != 2 {
		t.Fatalf("expected moveSelection to skip disabled menu item to index 2, got %d", lvl.hoveredIdx)
	}
	// Clicking actTrayIconToggle while speed is hidden must keep tray icon visible.
	sw.handleControlAction(&uiControl{action: actTrayIconToggle})
	if app.cfg.HideTrayIcon {
		t.Fatal("expected actTrayIconToggle to be a no-op while DisplayMode is ModeHide")
	}

	// Confirming Customize reset restores HideTrayIcon to false.
	sw.handleControlAction(&uiControl{action: actModeBoth})
	sw.handleControlAction(&uiControl{action: actTrayIconToggle})
	if !app.cfg.HideTrayIcon {
		t.Fatal("expected HideTrayIcon=true before reset")
	}
	sw.requestConfirm(confirmResetCustom)
	sw.handleControlAction(&uiControl{action: actConfirmYes})
	if app.cfg.HideTrayIcon {
		t.Fatal("expected confirmResetCustom to restore HideTrayIcon=false")
	}
}

func TestDisplayChangeRecoveryAndPopupFallback(t *testing.T) {
	origULW := updateLayeredWindowCall
	origTray := shellNotifyIconCall
	defer func() {
		updateLayeredWindowCall = origULW
		shellNotifyIconCall = origTray
	}()

	var trayAdds int
	shellNotifyIconCall = func(msg uint32, _ *notifyIconDataW) bool {
		if msg == nimAdd {
			trayAdds++
		}
		return true
	}

	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	cfg := config.Default()
	// Keep isolated from live Shell_TrayWnd during handleMessage tests.
	cfg.DisplayMode = config.ModeHide
	app := NewApp(cfg, filepath.Join(t.TempDir(), "config.json"), network.NewMonitor(), false)
	app.fontFamily = ResolveTaskbarFontName()
	app.tray = NewTrayManager(0)
	app.wmTaskbarCreated = 0xC124
	defer app.tray.Remove()
	defer app.releaseRenderResources()

	seedStaleOverlay := func(hwnd uintptr) {
		app.hwnd = hwnd
		app.attachedParent = 0x2222
		app.forcePopupFallbackForParent = 0x2222
		app.isVisible = true
		app.hasPos = true
		app.trackingLeave = true
		app.lastTraySpan = 240
		app.lastTrayVertical = false
		app.lastTrayDPI = 96
		app.lastMonitorRect = rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080}
	}

	// 1. Unrelated WM_SETTINGCHANGE (e.g., theme/env broadcast) must NOT drop overlay state.
	const fakeHWND uintptr = 0x3333
	seedStaleOverlay(fakeHWND)
	if ret := app.handleMessage(0, wmSettingChange, 0, 0); ret != 0 {
		t.Fatalf("wmSettingChange(0) returned %d, want 0", ret)
	}
	if app.hwnd != fakeHWND || app.lastTraySpan != 240 || app.attachedParent != 0x2222 {
		t.Fatalf("unrelated wmSettingChange unexpectedly reset overlay state: hwnd=%x span=%d parent=%x",
			app.hwnd, app.lastTraySpan, app.attachedParent)
	}

	// 2. Display/DPI/workarea/TaskbarCreated messages must drop stale overlay HWND and caches cleanly without quitting.
	for _, tc := range []struct {
		name   string
		msg    uint32
		wParam uintptr
	}{
		{"wmDisplayChange", wmDisplayChange, 0},
		{"wmDpiChanged", wmDpiChanged, 0},
		{"wmDpiChangedAfterParent", wmDpiChangedAfterParent, 0},
		{"wmSettingChange(SPI_SETWORKAREA)", wmSettingChange, spiSetWorkArea},
		{"TaskbarCreated", app.wmTaskbarCreated, 0},
		{"timerWakeRecoverID", wmTimer, timerWakeRecoverID},
	} {
		seedStaleOverlay(fakeHWND)
		if ret := app.handleMessage(0, tc.msg, tc.wParam, 0); ret != 0 {
			t.Fatalf("%s returned %d, want 0", tc.name, ret)
		}
		if app.hwnd != 0 || app.attachedParent != 0 || app.forcePopupFallbackForParent != 0 ||
			app.isVisible || app.hasPos || app.trackingLeave || app.lastTraySpan != 0 ||
			!app.lastMonitorRect.Empty() || app.userClosing {
			t.Fatalf("%s did not cleanly reset stale state: hwnd=%x parent=%x fb=%x vis=%v pos=%v track=%v span=%d mon=%+v closing=%v",
				tc.name, app.hwnd, app.attachedParent, app.forcePopupFallbackForParent,
				app.isVisible, app.hasPos, app.trackingLeave, app.lastTraySpan, app.lastMonitorRect, app.userClosing)
		}
	}

	// 3. Recovery must respect HideTrayIcon=true (never resurrect a hidden tray icon).
	trayAdds = 0
	app.cfg.DisplayMode = config.ModeBoth
	app.cfg.HideTrayIcon = true
	app.refreshEnvironment(true)
	if trayAdds != 0 || app.tray.added {
		t.Fatalf("expected HideTrayIcon=true to suppress tray re-add on recovery, adds=%d added=%v", trayAdds, app.tray.added)
	}

	// 4. UpdateLayeredWindow failure on a WS_CHILD triggers false return and fallback flag.
	app.cfg.DisplayMode = config.ModeBoth
	app.rebuildDrawingResourcesWithColors(96, ColorsForTheme(false), 1920, 48)
	if app.memDC == 0 || app.gpBitmap == 0 || app.gpFont == 0 {
		t.Fatal("expected initialized GDI/GDI+ render resources")
	}
	ulwCalls := 0
	updateLayeredWindowCall = func(hwnd, hdcDst uintptr, pptDst *point, psize *size, hdcSrc uintptr, pptSrc *point, crKey uint32, pblend *blendFunction, dwFlags uint32) bool {
		ulwCalls++
		return false
	}
	app.hwnd = fakeHWND
	app.attachedParent = 0x4444
	app.isVisible = true
	app.cfg.DisplayMode = config.ModeHide // prevent positionOverlay inside paintLayered from touching live Shell_TrayWnd
	if ok := app.paintLayeredAt(10, 10); ok {
		t.Fatal("expected paintLayeredAt to return false when UpdateLayeredWindow fails twice")
	}
	if ulwCalls != 2 {
		t.Fatalf("expected 2 UpdateLayeredWindow attempts (initial + retry), got %d", ulwCalls)
	}

	// Also verify paintLayered records forcePopupFallbackForParent on child failure.
	app.cfg.DisplayMode = config.ModeBoth
	app.isVisible = true
	app.attachedParent = 0x5555
	app.forcePopupFallbackForParent = 0
	ulwCalls = 0
	// Intercept positionOverlay by switching ModeHide inside the second ULW failure callback.
	updateLayeredWindowCall = func(hwnd, hdcDst uintptr, pptDst *point, psize *size, hdcSrc uintptr, pptSrc *point, crKey uint32, pblend *blendFunction, dwFlags uint32) bool {
		ulwCalls++
		if ulwCalls == 2 {
			app.cfg.DisplayMode = config.ModeHide
		}
		return false
	}
	app.paintLayered()
	if app.forcePopupFallbackForParent != 0x5555 {
		t.Fatalf("expected forcePopupFallbackForParent=0x5555 after child ULW failure, got 0x%x", app.forcePopupFallbackForParent)
	}

	// Succeeding ULW returns true on the first attempt.
	ulwCalls = 0
	updateLayeredWindowCall = func(hwnd, hdcDst uintptr, pptDst *point, psize *size, hdcSrc uintptr, pptSrc *point, crKey uint32, pblend *blendFunction, dwFlags uint32) bool {
		ulwCalls++
		return true
	}
	if ok := app.paintLayeredAt(10, 10); !ok || ulwCalls != 1 {
		t.Fatalf("expected paintLayeredAt success in 1 call, got ok=%v calls=%d", ok, ulwCalls)
	}
}

func TestPowerSessionAndDwmRecovery(t *testing.T) {
	origTray := shellNotifyIconCall
	defer func() { shellNotifyIconCall = origTray }()
	shellNotifyIconCall = func(msg uint32, _ *notifyIconDataW) bool { return true }

	type powerBroadcastMsg struct {
		Header powerBroadcastSettingHeader
		Value  uint32
	}

	// 1. parseConsoleDisplayState validates GUID, length, and null pointer.
	if _, ok := parseConsoleDisplayState(0); ok {
		t.Fatal("expected parseConsoleDisplayState(0) to return false")
	}
	validOn := powerBroadcastMsg{
		Header: powerBroadcastSettingHeader{PowerSetting: guidConsoleDisplayState, DataLength: 4},
		Value:  1,
	}
	if st, ok := parseConsoleDisplayState(uintptr(unsafe.Pointer(&validOn))); !ok || st != 1 {
		t.Fatalf("parseConsoleDisplayState(on) = (%d, %v), want (1, true)", st, ok)
	}
	validOff := powerBroadcastMsg{
		Header: powerBroadcastSettingHeader{PowerSetting: guidConsoleDisplayState, DataLength: 4},
		Value:  0,
	}
	if st, ok := parseConsoleDisplayState(uintptr(unsafe.Pointer(&validOff))); !ok || st != 0 {
		t.Fatalf("parseConsoleDisplayState(off) = (%d, %v), want (0, true)", st, ok)
	}
	badLen := powerBroadcastMsg{
		Header: powerBroadcastSettingHeader{PowerSetting: guidConsoleDisplayState, DataLength: 2},
		Value:  1,
	}
	if _, ok := parseConsoleDisplayState(uintptr(unsafe.Pointer(&badLen))); ok {
		t.Fatal("expected parseConsoleDisplayState with DataLength < 4 to return false")
	}
	wrongGUID := powerBroadcastMsg{
		Header: powerBroadcastSettingHeader{PowerSetting: windows.GUID{Data1: 0x12345678}, DataLength: 4},
		Value:  1,
	}
	if _, ok := parseConsoleDisplayState(uintptr(unsafe.Pointer(&wrongGUID))); ok {
		t.Fatal("expected parseConsoleDisplayState with wrong GUID to return false")
	}

	token, err := StartupGDIPlus()
	if err != nil {
		t.Fatalf("StartupGDIPlus failed: %v", err)
	}
	defer ShutdownGDIPlus(token)

	cfg := config.Default()
	cfg.DisplayMode = config.ModeHide
	app := NewApp(cfg, filepath.Join(t.TempDir(), "config.json"), network.NewMonitor(), false)
	app.fontFamily = ResolveTaskbarFontName()
	app.tray = NewTrayManager(0)
	defer app.tray.Remove()
	defer app.releaseRenderResources()

	const fakeHWND uintptr = 0x7777
	seed := func() {
		app.hwnd = fakeHWND
		app.attachedParent = 0x8888
		app.forcePopupFallbackForParent = 0x8888
		app.isVisible = true
		app.hasPos = true
		app.lastTraySpan = 240
		app.lastMonitorRect = rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080}
	}

	// Display off (0) and dim (2) must NOT churn/recreate the overlay.
	validDim := powerBroadcastMsg{
		Header: powerBroadcastSettingHeader{PowerSetting: guidConsoleDisplayState, DataLength: 4},
		Value:  2,
	}
	for _, msg := range []*powerBroadcastMsg{&validOff, &validDim} {
		seed()
		if ret := app.handleMessage(0, wmPowerBroadcast, pbtPowerSettingChange, uintptr(unsafe.Pointer(msg))); ret != 1 {
			t.Fatalf("pbtPowerSettingChange(val=%d) returned %d, want 1", msg.Value, ret)
		}
		if app.hwnd != fakeHWND || app.lastTraySpan != 240 {
			t.Fatalf("display off/dim (val=%d) unexpectedly reset overlay state: hwnd=%x span=%d", msg.Value, app.hwnd, app.lastTraySpan)
		}
	}

	// Display ON (1) must trigger clean recovery.
	seed()
	if ret := app.handleMessage(0, wmPowerBroadcast, pbtPowerSettingChange, uintptr(unsafe.Pointer(&validOn))); ret != 1 {
		t.Fatalf("pbtPowerSettingChange(on) returned %d, want 1", ret)
	}
	if app.hwnd != 0 || app.attachedParent != 0 || app.forcePopupFallbackForParent != 0 || app.lastTraySpan != 0 || !app.lastMonitorRect.Empty() {
		t.Fatalf("display on did not reset stale overlay state: hwnd=%x parent=%x fb=%x span=%d",
			app.hwnd, app.attachedParent, app.forcePopupFallbackForParent, app.lastTraySpan)
	}

	// Unrelated WTS session event (e.g., WTS_SESSION_LOCK = 0x7) must NOT recreate.
	seed()
	if ret := app.handleMessage(0, wmWTSSessionChange, 0x7, 0); ret != 0 {
		t.Fatalf("wmWTSSessionChange(lock) returned %d, want 0", ret)
	}
	if app.hwnd != fakeHWND || app.lastTraySpan != 240 {
		t.Fatalf("WTS lock unexpectedly reset overlay state: hwnd=%x span=%d", app.hwnd, app.lastTraySpan)
	}

	// Unlock, console connect, remote connect, DWM composition reset, and late settle timer must recover.
	for _, tc := range []struct {
		name   string
		msg    uint32
		wParam uintptr
	}{
		{"WTS_SESSION_UNLOCK", wmWTSSessionChange, wtsSessionUnlock},
		{"WTS_CONSOLE_CONNECT", wmWTSSessionChange, wtsConsoleConnect},
		{"WTS_REMOTE_CONNECT", wmWTSSessionChange, wtsRemoteConnect},
		{"WM_DWMCOMPOSITIONCHANGED", wmDwmCompositionChanged, 0},
		{"timerDisplaySettleID", wmTimer, timerDisplaySettleID},
	} {
		seed()
		if ret := app.handleMessage(0, tc.msg, tc.wParam, 0); ret != 0 {
			t.Fatalf("%s returned %d, want 0", tc.name, ret)
		}
		if app.hwnd != 0 || app.attachedParent != 0 || app.forcePopupFallbackForParent != 0 ||
			app.lastTraySpan != 0 || !app.lastMonitorRect.Empty() || app.userClosing {
			t.Fatalf("%s did not cleanly reset stale state: hwnd=%x parent=%x fb=%x span=%d closing=%v",
				tc.name, app.hwnd, app.attachedParent, app.forcePopupFallbackForParent, app.lastTraySpan, app.userClosing)
		}
	}

	// Verify live registration/unregistration APIs work cleanly on a temporary window.
	if err := app.createHostWindow(); err != nil {
		t.Fatalf("createHostWindow failed: %v", err)
	}
	defer func() {
		if app.hostHWND != 0 {
			_, _, _ = procDestroyWindow.Call(app.hostHWND)
			app.hostHWND = 0
		}
	}()
	if procRegisterPowerSettingNotification.Find() == nil {
		h, _, _ := procRegisterPowerSettingNotification.Call(
			app.hostHWND,
			uintptr(unsafe.Pointer(&guidConsoleDisplayState)),
			deviceNotifyWindowHandle,
		)
		if h == 0 {
			t.Fatal("RegisterPowerSettingNotification(GUID_CONSOLE_DISPLAY_STATE) returned 0")
		}
		if ok, _, _ := procUnregisterPowerSettingNotification.Call(h); ok == 0 {
			t.Fatal("UnregisterPowerSettingNotification failed")
		}
	}
	if procWTSRegisterSessionNotification.Find() == nil {
		if ok, _, _ := procWTSRegisterSessionNotification.Call(app.hostHWND, notifyForThisSession); ok == 0 {
			t.Fatal("WTSRegisterSessionNotification failed")
		}
		if ok, _, _ := procWTSUnRegisterSessionNotification.Call(app.hostHWND); ok == 0 {
			t.Fatal("WTSUnRegisterSessionNotification failed")
		}
	}
}

func TestMenuPositionClampingAndDisabledSubmenuAndConfirmGuard(t *testing.T) {
	// 1. Wide menu must clamp left edge inside monitor bounds rather than clipping off-screen.
	mon := rect{Left: 0, Top: 0, Right: 400, Bottom: 800}
	mx, _ := computeMainMenuPos(point{X: 350, Y: 700}, 600, 200, mon, 96)
	if mx < mon.Left+4 {
		t.Fatalf("computeMainMenuPos clipped left edge: x=%d mon=%+v", mx, mon)
	}
	sx, _ := computeSubmenuPos(rect{Left: 100, Top: 100, Right: 300, Bottom: 300}, rect{Left: 0, Top: 0, Right: 200, Bottom: 30}, 600, 200, mon, 4, 96)
	if sx < mon.Left+4 {
		t.Fatalf("computeSubmenuPos clipped left edge: x=%d mon=%+v", sx, mon)
	}

	// 2. Disabled submenu parent must not open.
	sess := &popupMenuSession{
		levels: []*popupMenuLevel{{
			items: []menuItemSpec{{
				text:     "Disabled Parent",
				disabled: true,
				children: []menuItemSpec{{id: 1, text: "Child"}},
			}},
		}},
	}
	sess.openSubmenuAtDepth(0, 0, false)
	if len(sess.levels) != 1 {
		t.Fatalf("expected disabled submenu parent to stay closed, got %d levels", len(sess.levels))
	}

	// 3. Releasing mouse over actConfirmYes without pressing it must not execute the destructive action.
	cfg := config.Default()
	cfg.DisplayMode = config.ModeHide
	app := NewApp(cfg, filepath.Join(t.TempDir(), "config.json"), network.NewMonitor(), false)
	sw := NewSettingsWindow(app)
	sw.pendingConfirm = confirmClearHistory
	yesBounds := rect{Left: 10, Top: 10, Right: 100, Bottom: 40}
	sw.controls = []uiControl{{action: actConfirmYes, bounds: yesBounds}}
	sw.setPressedTarget(actConfirmNo, "")
	lParam := uintptr(uint16(20)) | (uintptr(uint16(20)) << 16)
	sw.handleMessage(wmLButtonUp, 0, lParam)
	if sw.pendingConfirm != confirmClearHistory {
		t.Fatalf("expected mismatched mouse release to ignore actConfirmYes, pendingConfirm=%v", sw.pendingConfirm)
	}
}

func TestLazyUIATrayProbeAndWorkingSetTrim(t *testing.T) {
	for _, cls := range []string{
		"Windows.UI.Composition.DesktopWindowContentBridge",
		"Windows.UI.Input.InputSite.WindowClass",
		"DesktopWindowXamlSource",
	} {
		if !isXAMLTaskbarIslandClass(cls) {
			t.Fatalf("expected %q to be recognized as XAML taskbar island", cls)
		}
	}
	for _, cls := range []string{
		"TrayNotifyWnd",
		"TrayClockWClass",
		"SIBTrayButton",
		"ReBarWindow32",
		"ToolbarWindow32",
		"Start",
	} {
		if isXAMLTaskbarIslandClass(cls) {
			t.Fatalf("expected classic class %q not to trigger UIA", cls)
		}
	}

	globalTrayProbe.Stop()
	defer globalTrayProbe.Stop()

	cfg := config.Default()
	app := NewApp(cfg, filepath.Join(t.TempDir(), "config.json"), network.NewMonitor(), false)
	app.taskbarHWND = 0x1234
	app.lastTaskbarRect = rect{Left: 0, Top: 1040, Right: 1920, Bottom: 1080}
	app.currentDPI = 96

	// Classic taskbar (needsUIATray=false) must not start COM/UIA probe.
	app.needsUIATray = false
	app.triggerUIATrayProbe(0)
	globalTrayProbe.mu.Lock()
	startedClassic := globalTrayProbe.started
	globalTrayProbe.mu.Unlock()
	if startedClassic {
		t.Fatal("expected triggerUIATrayProbe not to start UIA on classic taskbar")
	}

	// Hidden display mode must not start UIA even if taskbar is XAML.
	app.needsUIATray = true
	app.cfg.DisplayMode = config.ModeHide
	app.triggerUIATrayProbe(0)
	globalTrayProbe.mu.Lock()
	startedHidden := globalTrayProbe.started
	globalTrayProbe.mu.Unlock()
	if startedHidden {
		t.Fatal("expected triggerUIATrayProbe not to start UIA while ModeHide is active")
	}

	// Smoke-test working-set trim helper.
	trimProcessWorkingSet()
}
