package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadFromMissingReturnsDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "config.json")
	cfg, err := LoadFrom(path)
	if err != nil {
		t.Fatalf("LoadFrom missing returned error: %v", err)
	}
	if cfg.DisplayMode != ModeBoth {
		t.Fatalf("expected ModeBoth, got %q", cfg.DisplayMode)
	}
}

func TestSaveToAndLoadFromRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "WhatsMySpeed", "config.json")
	modes := []DisplayMode{ModeBoth, ModeDownload, ModeUpload, ModeHide}
	units := []SpeedUnit{UnitBytes, UnitBits}
	labels := []LabelStyle{LabelArrows, LabelUD, LabelWords}
	layouts := []OverlayLayout{LayoutStackedUp, LayoutStackedDown, LayoutInline, LayoutCompact}
	themes := []ThemeMode{ThemeSystem, ThemeDark, ThemeLight}
	autoStarts := []bool{false, true}

	for _, mode := range modes {
		for _, unit := range units {
			for _, label := range labels {
				for _, layout := range layouts {
					for _, theme := range themes {
						for _, autoStart := range autoStarts {
							want := Default()
							want.DisplayMode = mode
							want.SpeedUnit = unit
							want.LabelStyle = label
							want.Layout = layout
							want.Theme = theme
							want.StartWithWindows = autoStart
							if err := SaveTo(path, want); err != nil {
								t.Fatalf("SaveTo(%+v) failed: %v", want, err)
							}
							got, err := LoadFrom(path)
							if err != nil {
								t.Fatalf("LoadFrom(%+v) failed: %v", want, err)
							}
							if got != want {
								t.Fatalf("config mismatch: got %+v, want %+v", got, want)
							}
						}
					}
				}
			}
		}
	}
}

func TestLoadFromLegacyConfigDefaultsNewFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"display_mode":"download"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFrom(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.DisplayMode != ModeDownload || cfg.SpeedUnit != UnitBytes || cfg.LabelStyle != LabelArrows || cfg.ArrowStyle != ArrowClassic ||
		cfg.Layout != LayoutStackedUp || cfg.Theme != ThemeSystem || !cfg.StartWithWindows || !cfg.HistoryEnabled ||
		cfg.WidgetPosition != PositionNearTray || cfg.PositionOffsetX != 0 || cfg.FontFamily != "" || cfg.FontWeight != WeightBold || cfg.FontItalic ||
		cfg.FontSize != 0 || cfg.WidgetPadding != PaddingNormal || cfg.ItemSpacing != AutoSpacing || cfg.LabelGap != AutoSpacing ||
		cfg.WidgetStyle != StyleSeamless || cfg.WidgetOpacity != DefaultWidgetOpacity || cfg.WidgetColor != ColorAuto ||
		cfg.DownloadColor != "auto" || cfg.UploadColor != "auto" || cfg.ColorTarget != ColorTargetBoth {
		t.Fatalf("unexpected config %+v", cfg)
	}
}

func TestSaveToAndLoadFromCustomizationOptionsAndClamping(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom.json")
	want := Config{
		DisplayMode:      ModeBoth,
		SpeedUnit:        UnitBits,
		SpeedScale:       ScaleAuto,
		SpeedDecimals:    DecimalsAuto,
		SampleRateSec:    DefaultSampleRateSec,
		ValueAnimation:   ValueAnimOff,
		LabelStyle:       LabelArrows,
		ArrowStyle:       ArrowFatFill,
		Layout:           LayoutInline,
		Theme:            ThemeDark,
		StartWithWindows: false,
		WidgetPosition:   PositionCustom,
		PositionOffsetX:  1520,
		LockPosition:     true,
		FontFamily:       "Consolas",
		FontWeight:       WeightRegular,
		FontItalic:       true,
		FontSize:         13,
		WidgetPadding:    PaddingTight,
		ItemSpacing:      12,
		LabelGap:         6,
		WidgetStyle:      StylePill,
		WidgetOpacity:    75,
		WidgetColor:      ColorAuto,
		DownloadColor:    "#22D3EE",
		UploadColor:      "#A3E635",
		ColorTarget:      ColorTargetIcon,
		HistoryEnabled:   false,
	}
	if err := SaveTo(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := LoadFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("custom config round-trip mismatch: got %+v, want %+v", got, want)
	}

	// Out-of-range offsets, invalid enum strings, spacing, colors, and Auto font family normalize safely.
	unbounded := Config{
		WidgetPosition:  WidgetPosition("top_center"),
		ArrowStyle:      ArrowStyle("bad_arrow"),
		PositionOffsetX: 25000,
		FontFamily:      "  Auto  ",
		FontWeight:      FontWeight("heavy"),
		FontSize:        99,
		WidgetPadding:   WidgetPadding("huge"),
		ItemSpacing:     100,
		LabelGap:        -5,
		WidgetStyle:     WidgetStyle("neon"),
		WidgetOpacity:   5,
		WidgetColor:     WidgetColor("rainbow"),
		DownloadColor:   "22d3ee",
		UploadColor:     "#zzzzzz",
		ColorTarget:     ColorTarget("none"),
	}
	norm := Normalize(unbounded)
	if norm.WidgetPosition != PositionNearTray || norm.ArrowStyle != ArrowClassic || norm.PositionOffsetX != MaxPositionOffsetX ||
		norm.FontFamily != "" || norm.FontWeight != WeightBold || norm.FontSize != MaxFontSize ||
		norm.WidgetPadding != PaddingNormal || norm.ItemSpacing != MaxItemSpacing || norm.LabelGap != AutoSpacing ||
		norm.WidgetStyle != StyleSeamless || norm.WidgetOpacity != MinWidgetOpacity || norm.WidgetColor != ColorAuto ||
		norm.DownloadColor != "#22D3EE" || norm.UploadColor != "auto" || norm.ColorTarget != ColorTargetBoth {
		t.Fatalf("unexpected normalized config: %+v", norm)
	}
	if NormalizeWidgetOpacity(0) != DefaultWidgetOpacity || NormalizeWidgetOpacity(180) != MaxWidgetOpacity {
		t.Fatalf("NormalizeWidgetOpacity bounds failed")
	}
	if NormalizeFontSize(4) != MinFontSize || NormalizeFontSize(-3) != 0 {
		t.Fatalf("NormalizeFontSize failed bounds")
	}
	if ClampPositionOffsetX(-9999) != MinPositionOffsetX {
		t.Fatalf("ClampPositionOffsetX min bound failed")
	}
	if !ValidColorTarget(ColorTargetBoth) || !ValidColorTarget(ColorTargetIcon) || !ValidColorTarget(ColorTargetValue) || ValidColorTarget("unknown") {
		t.Fatalf("ValidColorTarget check failed")
	}
	valOnly := Normalize(Config{ColorTarget: ColorTargetValue})
	if valOnly.ColorTarget != ColorTargetValue {
		t.Fatalf("expected Normalize to preserve ColorTargetValue, got %q", valOnly.ColorTarget)
	}
	for _, legacy := range []ArrowStyle{"fat", "double_caret", "circle"} {
		if got := Normalize(Config{ArrowStyle: legacy}); got.ArrowStyle != ArrowClassic {
			t.Fatalf("expected removed arrow style %q to fallback to ArrowClassic, got %q", legacy, got.ArrowStyle)
		}
	}
}

func TestLoadFromInvalidModeFallsBackToBoth(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"display_mode":"bogus"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFrom(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.DisplayMode != ModeBoth {
		t.Fatalf("expected fallback ModeBoth, got %q", cfg.DisplayMode)
	}
}

func TestLoadFromCorruptJSONReturnsDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{not-json`), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFrom(path)
	if err == nil {
		t.Fatal("expected error for corrupt JSON, got nil")
	}
	if cfg.DisplayMode != ModeBoth {
		t.Fatalf("expected fallback ModeBoth, got %q", cfg.DisplayMode)
	}
}

func TestConfigPathUsesAppName(t *testing.T) {
	p, err := ConfigPath()
	if err != nil {
		t.Fatalf("ConfigPath failed: %v", err)
	}
	if !strings.HasSuffix(p, filepath.Join(AppName, "config.json")) {
		t.Fatalf("unexpected config path %q", p)
	}
}

func TestFormatAutoStartCommand(t *testing.T) {
	got := FormatAutoStartCommand(`C:\Program Files\WhatsMySpeed\WhatsMySpeed.exe`)
	want := `"C:\Program Files\WhatsMySpeed\WhatsMySpeed.exe" --tray`
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestAppAuthorMetadata(t *testing.T) {
	if AppAuthor != "Shubham Bhamare" {
		t.Fatalf("AppAuthor = %q, want %q", AppAuthor, "Shubham Bhamare")
	}
}

func TestLoadFromStripsUTF8BOM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bom_config.json")
	bomJSON := append([]byte{0xEF, 0xBB, 0xBF}, []byte(`{"theme":"dark","speed_unit":"bits","start_with_windows":true}`)...)
	if err := os.WriteFile(path, bomJSON, 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadFrom(path)
	if err != nil {
		t.Fatalf("LoadFrom(BOM) failed: %v", err)
	}
	if cfg.Theme != ThemeDark || cfg.SpeedUnit != UnitBits || !cfg.StartWithWindows {
		t.Fatalf("unexpected BOM config %+v", cfg)
	}
}

func TestLoadAndSyncStartupInitializesAndUpgradesConfig(t *testing.T) {
	origQuery, origApply := queryAutoStart, applyAutoStart
	defer func() {
		queryAutoStart, applyAutoStart = origQuery, origApply
	}()

	regState := false
	appliedCalls := 0
	queryAutoStart = func() (bool, error) { return regState, nil }
	applyAutoStart = func(enabled bool) error {
		appliedCalls++
		regState = enabled
		return nil
	}

	dir := t.TempDir()
	// 1. Missing config creates full JSON with default StartWithWindows=true and enables autostart.
	missingPath := filepath.Join(dir, "fresh", "config.json")
	cfg, err := LoadAndSyncStartup(missingPath)
	if err != nil {
		t.Fatalf("LoadAndSyncStartup(missing) failed: %v", err)
	}
	if !cfg.StartWithWindows || !regState {
		t.Fatalf("expected StartWithWindows=true and regState=true by default (got cfg=%v reg=%v)", cfg.StartWithWindows, regState)
	}
	if _, statErr := os.Stat(missingPath); statErr != nil {
		t.Fatalf("expected initial config file to be written: %v", statErr)
	}

	// 2. Legacy 5-field config upgrades with default StartWithWindows=true.
	legacyPath := filepath.Join(dir, "legacy.json")
	if err := os.WriteFile(legacyPath, []byte(`{"display_mode":"download","theme":"dark"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	regState = false
	upCfg, err := LoadAndSyncStartup(legacyPath)
	if err != nil {
		t.Fatalf("LoadAndSyncStartup(legacy) failed: %v", err)
	}
	if upCfg.DisplayMode != ModeDownload || upCfg.Theme != ThemeDark || !upCfg.StartWithWindows || !regState {
		t.Fatalf("unexpected upgraded config %+v regState=%v", upCfg, regState)
	}

	// 3. Explicit start_with_windows=false in config applies false to registry.
	regState = true
	explicitPath := filepath.Join(dir, "explicit.json")
	wantExplicit := Default()
	wantExplicit.DisplayMode = ModeUpload
	wantExplicit.SpeedUnit = UnitBits
	wantExplicit.LabelStyle = LabelWords
	wantExplicit.Layout = LayoutInline
	wantExplicit.Theme = ThemeLight
	wantExplicit.StartWithWindows = false
	if err := SaveTo(explicitPath, wantExplicit); err != nil {
		t.Fatal(err)
	}
	gotExplicit, err := LoadAndSyncStartup(explicitPath)
	if err != nil {
		t.Fatalf("LoadAndSyncStartup(explicit) failed: %v", err)
	}
	if gotExplicit != wantExplicit || regState || appliedCalls == 0 {
		t.Fatalf("got=%+v regState=%v appliedCalls=%d, want=%+v false >0", gotExplicit, regState, appliedCalls, wantExplicit)
	}
}

func TestSpeedScaleAndDecimalsDefaultsAndValidation(t *testing.T) {
	def := Default()
	if def.SpeedScale != ScaleAuto || def.SpeedDecimals != DecimalsAuto {
		t.Fatalf("expected auto defaults, got scale=%q dec=%q", def.SpeedScale, def.SpeedDecimals)
	}

	dir := t.TempDir()
	// Legacy config omitting new fields must load as auto/auto (not zero/empty).
	legacyPath := filepath.Join(dir, "legacy_v200.json")
	if err := os.WriteFile(legacyPath, []byte(`{"display_mode":"both","speed_unit":"bits"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	legacy, err := LoadFrom(legacyPath)
	if err != nil {
		t.Fatalf("LoadFrom(legacy) failed: %v", err)
	}
	if legacy.SpeedUnit != UnitBits || legacy.SpeedScale != ScaleAuto || legacy.SpeedDecimals != DecimalsAuto {
		t.Fatalf("unexpected legacy load: %+v", legacy)
	}

	// Valid round-trip.
	customPath := filepath.Join(dir, "custom.json")
	want := Default()
	want.SpeedUnit = UnitBits
	want.SpeedScale = ScaleMega
	want.SpeedDecimals = Decimals2
	if err := SaveTo(customPath, want); err != nil {
		t.Fatalf("SaveTo failed: %v", err)
	}
	got, err := LoadFrom(customPath)
	if err != nil {
		t.Fatalf("LoadFrom(custom) failed: %v", err)
	}
	if got.SpeedScale != ScaleMega || got.SpeedDecimals != Decimals2 {
		t.Fatalf("round-trip mismatch: got scale=%q dec=%q", got.SpeedScale, got.SpeedDecimals)
	}

	// Invalid values normalize back to auto.
	bad := Default()
	bad.SpeedScale = SpeedScale("tb")
	bad.SpeedDecimals = SpeedDecimals("9")
	norm := Normalize(bad)
	if norm.SpeedScale != ScaleAuto || norm.SpeedDecimals != DecimalsAuto {
		t.Fatalf("expected invalid fields to normalize to auto, got scale=%q dec=%q", norm.SpeedScale, norm.SpeedDecimals)
	}
}

func TestNetworkAdapterDefaultsAndNormalization(t *testing.T) {
	def := Default()
	if def.NetworkAdapter != "" || def.NetworkAdapterName != "" {
		t.Fatalf("expected empty default adapter, got guid=%q name=%q", def.NetworkAdapter, def.NetworkAdapterName)
	}

	dir := t.TempDir()
	// Legacy JSON without network_adapter loads as Auto.
	legacyPath := filepath.Join(dir, "legacy.json")
	if err := os.WriteFile(legacyPath, []byte(`{"display_mode":"both"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	legacy, err := LoadFrom(legacyPath)
	if err != nil {
		t.Fatal(err)
	}
	if legacy.NetworkAdapter != "" || legacy.NetworkAdapterName != "" {
		t.Fatalf("expected Auto for legacy config, got %+v", legacy)
	}

	// Lowercase GUID normalizes uppercase and preserves name.
	customPath := filepath.Join(dir, "adapter.json")
	want := Default()
	want.NetworkAdapter = "{12345678-aaaa-bbbb-cccc-1234567890ab}"
	want.NetworkAdapterName = "  Ethernet  "
	if err := SaveTo(customPath, want); err != nil {
		t.Fatal(err)
	}
	got, err := LoadFrom(customPath)
	if err != nil {
		t.Fatal(err)
	}
	if got.NetworkAdapter != "{12345678-AAAA-BBBB-CCCC-1234567890AB}" || got.NetworkAdapterName != "Ethernet" {
		t.Fatalf("unexpected normalized adapter: guid=%q name=%q", got.NetworkAdapter, got.NetworkAdapterName)
	}

	// "auto" clears adapter name too.
	autoCfg := Default()
	autoCfg.NetworkAdapter = "auto"
	autoCfg.NetworkAdapterName = "Old NIC"
	norm := Normalize(autoCfg)
	if norm.NetworkAdapter != "" || norm.NetworkAdapterName != "" {
		t.Fatalf("expected auto to clear adapter name, got guid=%q name=%q", norm.NetworkAdapter, norm.NetworkAdapterName)
	}
}

func TestSampleRateAndValueAnimationDefaultsAndMigration(t *testing.T) {
	def := Default()
	if def.SampleRateSec != 1 || def.ValueAnimation != ValueAnimOff {
		t.Fatalf("expected defaults SampleRateSec=1 ValueAnimation=off, got rate=%d anim=%q", def.SampleRateSec, def.ValueAnimation)
	}

	dir := t.TempDir()
	// Legacy JSON omitting new fields keeps safe defaults.
	legacyPath := filepath.Join(dir, "legacy_v210.json")
	if err := os.WriteFile(legacyPath, []byte(`{"display_mode":"both","speed_unit":"bytes"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	legacy, err := LoadFrom(legacyPath)
	if err != nil {
		t.Fatal(err)
	}
	if legacy.SampleRateSec != 1 || legacy.ValueAnimation != ValueAnimOff {
		t.Fatalf("unexpected legacy defaults: rate=%d anim=%q", legacy.SampleRateSec, legacy.ValueAnimation)
	}

	// Legacy smooth_value_fade=true migrates cleanly to ValueAnimFade when value_animation is absent.
	migPath := filepath.Join(dir, "legacy_fade.json")
	if err := os.WriteFile(migPath, []byte(`{"display_mode":"both","smooth_value_fade":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	migrated, err := LoadFrom(migPath)
	if err != nil {
		t.Fatal(err)
	}
	if migrated.ValueAnimation != ValueAnimFade {
		t.Fatalf("expected smooth_value_fade=true to migrate to fade, got %q", migrated.ValueAnimation)
	}

	// Valid round-trip for every supported sample rate and animation mode.
	anims := []ValueAnimation{
		ValueAnimOff, ValueAnimFade, ValueAnimSlideUp, ValueAnimSlideDown, ValueAnimSmart, ValueAnimRoll,
		ValueAnimWave, ValueAnimCascade, ValueAnimShutter, ValueAnimGlow, ValueAnimScramble,
	}
	rates := []int{1, 2, 3, 5}
	for i, anim := range anims {
		rate := rates[i%len(rates)]
		p := filepath.Join(dir, "anim.json")
		want := Default()
		want.SampleRateSec = rate
		want.ValueAnimation = anim
		if err := SaveTo(p, want); err != nil {
			t.Fatalf("SaveTo(rate=%d, anim=%q) failed: %v", rate, anim, err)
		}
		got, err := LoadFrom(p)
		if err != nil {
			t.Fatalf("LoadFrom(rate=%d, anim=%q) failed: %v", rate, anim, err)
		}
		if got.SampleRateSec != rate || got.ValueAnimation != anim {
			t.Fatalf("round-trip mismatch: got rate=%d anim=%q, want rate=%d anim=%q", got.SampleRateSec, got.ValueAnimation, rate, anim)
		}
	}

	// Unsupported values normalize safely back to 1s / off.
	for _, bad := range []int{-5, 0, 4, 10, 60} {
		cfg := Default()
		cfg.SampleRateSec = bad
		if norm := Normalize(cfg); norm.SampleRateSec != 1 {
			t.Fatalf("expected invalid SampleRateSec=%d to normalize to 1, got %d", bad, norm.SampleRateSec)
		}
	}
	for _, badAnim := range []ValueAnimation{"", "bounce", "spin"} {
		cfg := Default()
		cfg.ValueAnimation = badAnim
		if norm := Normalize(cfg); norm.ValueAnimation != ValueAnimOff {
			t.Fatalf("expected invalid ValueAnimation=%q to normalize to off, got %q", badAnim, norm.ValueAnimation)
		}
	}
}
