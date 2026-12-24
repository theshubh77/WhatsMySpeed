// Package config manages persistent settings and Windows startup registration for WhatsMySpeed.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	AppName    = "WhatsMySpeed"
	AppVersion = "2.2.0"
	AppAuthor  = "Shubham Bhamare"
)

// DisplayMode controls how speeds are shown on the Windows taskbar.
type DisplayMode string

const (
	ModeBoth     DisplayMode = "both"
	ModeDownload DisplayMode = "download"
	ModeUpload   DisplayMode = "upload"
	ModeHide     DisplayMode = "hide"
)

// SpeedUnit controls whether rates are displayed in Bytes/s or Bits/s.
type SpeedUnit string

const (
	UnitBytes SpeedUnit = "bytes"
	UnitBits  SpeedUnit = "bits"
)

// SpeedScale locks live speed readouts to a fixed magnitude tier or lets them auto-scale.
type SpeedScale string

const (
	ScaleAuto SpeedScale = "auto"
	ScaleKilo SpeedScale = "kb"
	ScaleMega SpeedScale = "mb"
	ScaleGiga SpeedScale = "gb"
)

// SpeedDecimals controls decimal digits for live speed readouts.
type SpeedDecimals string

const (
	DecimalsAuto SpeedDecimals = "auto"
	Decimals0    SpeedDecimals = "0"
	Decimals1    SpeedDecimals = "1"
	Decimals2    SpeedDecimals = "2"
)

// ValueAnimation controls how taskbar speed values transition when they change.
type ValueAnimation string

const (
	ValueAnimOff       ValueAnimation = "off"
	ValueAnimFade      ValueAnimation = "fade"
	ValueAnimSlideUp   ValueAnimation = "slide_up"
	ValueAnimSlideDown ValueAnimation = "slide_down"
	ValueAnimSmart     ValueAnimation = "smart"
	ValueAnimRoll      ValueAnimation = "roll"
	ValueAnimWave      ValueAnimation = "wave"
	ValueAnimCascade   ValueAnimation = "cascade"
	ValueAnimShutter   ValueAnimation = "shutter"
	ValueAnimGlow      ValueAnimation = "glow"
	ValueAnimScramble  ValueAnimation = "scramble"
)

// LabelStyle controls how upload and download indicators are rendered on the taskbar.
type LabelStyle string

const (
	LabelArrows LabelStyle = "arrows" // Phosphor up/down arrow icons
	LabelUD     LabelStyle = "ud"     // Compact U / D letters
	LabelWords  LabelStyle = "words"  // Full Up / Down labels
)

// OverlayLayout controls how speeds are arranged inside the taskbar overlay.
type OverlayLayout string

const (
	LayoutStackedUp   OverlayLayout = "stacked_up"   // 2 rows: Upload on top, Download on bottom
	LayoutStackedDown OverlayLayout = "stacked_down" // 2 rows: Download on top, Upload on bottom
	LayoutInline      OverlayLayout = "inline"       // 1 row: side-by-side
	LayoutCompact     OverlayLayout = "compact"      // 2 rows: tighter spacing & compact font
)

// ThemeMode controls the WhatsMySpeed window theme preference.
type ThemeMode string

const (
	ThemeSystem ThemeMode = "system"
	ThemeDark   ThemeMode = "dark"
	ThemeLight  ThemeMode = "light"
)

// WidgetPosition controls where the speed overlay docks along the taskbar.
type WidgetPosition string

const (
	PositionNearTray WidgetPosition = "tray"   // Auto-dock next to the system tray (avoiding third-party widgets)
	PositionLeft     WidgetPosition = "left"   // Dock on the left edge of the taskbar
	PositionCustom   WidgetPosition = "custom" // Free user-dragged position along the taskbar
)

// FontWeight controls the taskbar overlay font weight.
type FontWeight string

const (
	WeightRegular FontWeight = "regular" // Matches Windows taskbar clock lighter weight (400)
	WeightMedium  FontWeight = "medium"  // Semibold / Medium weight
	WeightBold    FontWeight = "bold"    // Default high-visibility bold weight (700)
)

// WidgetPadding controls horizontal/vertical breathing room inside the taskbar widget.
type WidgetPadding string

const (
	PaddingTight  WidgetPadding = "tight"
	PaddingNormal WidgetPadding = "normal"
	PaddingWide   WidgetPadding = "wide"
)

// WidgetStyle controls background blending and contrast of the taskbar widget.
type WidgetStyle string

const (
	StyleSeamless WidgetStyle = "seamless" // Transparent background with full foreground contrast
	StyleSoft     WidgetStyle = "soft"     // Softened contrast blending gently with taskbar glyphs
	StylePill     WidgetStyle = "pill"     // Subtle frosted pill backdrop at rest
)

// WidgetColor controls legacy preset tint modes (migrated cleanly into DownloadColor/UploadColor).
type WidgetColor string

const (
	ColorAuto  WidgetColor = "auto"  // OS-matched white/dark taskbar glyphs
	ColorBrand WidgetColor = "brand" // Cyan download + Lime upload accents
	ColorCyan  WidgetColor = "cyan"  // High-contrast Cyan tint
	ColorLime  WidgetColor = "lime"  // High-contrast Lime tint
	ColorAmber WidgetColor = "amber" // Warm Amber tint
	ColorRose  WidgetColor = "rose"  // Coral Rose tint
)

// ArrowStyle controls which Phosphor directional icon pair renders when LabelStyle == LabelArrows.
type ArrowStyle string

const (
	ArrowClassic  ArrowStyle = "classic"  // Phosphor bold line arrows
	ArrowCaret    ArrowStyle = "caret"    // Phosphor bold chevrons
	ArrowTriangle ArrowStyle = "triangle" // Phosphor filled solid triangles
	ArrowFatFill  ArrowStyle = "fat_fill" // Phosphor solid bold arrows
)

// ColorTarget controls whether custom Download/Upload colors apply to labels/icons, speed values, or both.
type ColorTarget string

const (
	ColorTargetBoth  ColorTarget = "both"  // Colorize both direction label/icon and speed text
	ColorTargetIcon  ColorTarget = "icon"  // Colorize direction label/icon only (Arrows, U/D, Up/Down)
	ColorTargetValue ColorTarget = "value" // Colorize speed value text only
)

const (
	MinPositionOffsetX   = -4000
	MaxPositionOffsetX   = 8000
	MinFontSize          = 9
	MaxFontSize          = 22
	MaxFontFamilyLen     = 31
	MinWidgetOpacity     = 20
	MaxWidgetOpacity     = 100
	DefaultWidgetOpacity = 100
	DefaultSampleRateSec = 1
	AutoSpacing          = -1
	MaxItemSpacing       = 24
	MaxLabelGap               = 16
	SupportPromptInitialDelay = 7 * 24 * time.Hour
	SupportPromptRepeatDelay  = 14 * 24 * time.Hour
	SupportPromptSnoozeDelay  = 90 * 24 * time.Hour
	SupportPromptMaxFuture    = 95 * 24 * time.Hour
)

// Config holds persisted user preferences.
type Config struct {
	DisplayMode        DisplayMode    `json:"display_mode"`
	SpeedUnit          SpeedUnit      `json:"speed_unit"`
	SpeedScale         SpeedScale     `json:"speed_scale"`
	SpeedDecimals      SpeedDecimals  `json:"speed_decimals"`
	SampleRateSec      int            `json:"sample_rate_sec"`
	ValueAnimation     ValueAnimation `json:"value_animation"`
	NetworkAdapter     string         `json:"network_adapter"`
	NetworkAdapterName string         `json:"network_adapter_name"`
	LabelStyle         LabelStyle     `json:"label_style"`
	ArrowStyle       ArrowStyle     `json:"arrow_style"`
	Layout           OverlayLayout  `json:"layout"`
	Theme            ThemeMode      `json:"theme"`
	StartWithWindows bool           `json:"start_with_windows"`
	WidgetPosition   WidgetPosition `json:"widget_position"`
	PositionOffsetX  int            `json:"position_offset_x"`
	LockPosition     bool           `json:"lock_position"`
	FontFamily       string         `json:"font_family"`
	FontWeight       FontWeight     `json:"font_weight"`
	FontItalic       bool           `json:"font_italic"`
	FontSize         int            `json:"font_size"`
	WidgetPadding    WidgetPadding  `json:"widget_padding"`
	ItemSpacing      int            `json:"item_spacing"`
	LabelGap         int            `json:"label_gap"`
	WidgetStyle      WidgetStyle    `json:"widget_style"`
	WidgetOpacity    int            `json:"widget_opacity"`
	WidgetColor      WidgetColor    `json:"widget_color"`
	DownloadColor    string         `json:"download_color"`
	UploadColor      string         `json:"upload_color"`
	ColorTarget      ColorTarget    `json:"color_target"`
	HistoryEnabled           bool           `json:"history_enabled"`
	SupportPromptInstalledAt int64          `json:"support_prompt_installed_at"`
	SupportPromptNextAt      int64          `json:"support_prompt_next_at"`
}

// Default returns the default configuration.
func Default() Config {
	return Config{
		DisplayMode:      ModeBoth,
		SpeedUnit:        UnitBytes,
		SpeedScale:       ScaleAuto,
		SpeedDecimals:    DecimalsAuto,
		SampleRateSec:    DefaultSampleRateSec,
		ValueAnimation:   ValueAnimOff,
		LabelStyle:       LabelArrows,
		ArrowStyle:       ArrowClassic,
		Layout:           LayoutStackedUp,
		Theme:            ThemeSystem,
		StartWithWindows: true,
		WidgetPosition:   PositionNearTray,
		PositionOffsetX:  0,
		FontFamily:       "",
		FontWeight:       WeightBold,
		FontItalic:       false,
		FontSize:         0,
		WidgetPadding:    PaddingNormal,
		ItemSpacing:      AutoSpacing,
		LabelGap:         AutoSpacing,
		WidgetStyle:      StyleSeamless,
		WidgetOpacity:    DefaultWidgetOpacity,
		WidgetColor:      ColorAuto,
		DownloadColor:    "auto",
		UploadColor:      "auto",
		ColorTarget:      ColorTargetBoth,
		HistoryEnabled:   true,
	}
}

// ValidDisplayMode reports whether mode is one of the supported display modes.
func ValidDisplayMode(mode DisplayMode) bool {
	switch mode {
	case ModeBoth, ModeDownload, ModeUpload, ModeHide:
		return true
	default:
		return false
	}
}

// ValidSpeedUnit reports whether unit is one of the supported speed unit modes.
func ValidSpeedUnit(unit SpeedUnit) bool {
	switch unit {
	case UnitBytes, UnitBits:
		return true
	default:
		return false
	}
}

// ValidSpeedScale reports whether scale is one of the supported fixed-unit scale tiers.
func ValidSpeedScale(scale SpeedScale) bool {
	switch scale {
	case ScaleAuto, ScaleKilo, ScaleMega, ScaleGiga:
		return true
	default:
		return false
	}
}

// ValidSpeedDecimals reports whether dec is one of the supported decimal precision settings.
func ValidSpeedDecimals(dec SpeedDecimals) bool {
	switch dec {
	case DecimalsAuto, Decimals0, Decimals1, Decimals2:
		return true
	default:
		return false
	}
}

// ValidSampleRateSec reports whether sec is one of the supported sampling intervals in seconds.
func ValidSampleRateSec(sec int) bool {
	switch sec {
	case 1, 2, 3, 5:
		return true
	default:
		return false
	}
}

// NormalizeSampleRateSec returns a supported sample interval in seconds, defaulting to 1.
func NormalizeSampleRateSec(sec int) int {
	if ValidSampleRateSec(sec) {
		return sec
	}
	return DefaultSampleRateSec
}

// ValidValueAnimation reports whether anim is one of the supported taskbar value transition modes.
func ValidValueAnimation(anim ValueAnimation) bool {
	switch anim {
	case ValueAnimOff, ValueAnimFade, ValueAnimSlideUp, ValueAnimSlideDown, ValueAnimSmart, ValueAnimRoll,
		ValueAnimWave, ValueAnimCascade, ValueAnimShutter, ValueAnimGlow, ValueAnimScramble:
		return true
	default:
		return false
	}
}

// NormalizeValueAnimation returns a supported value transition mode, defaulting to Off.
func NormalizeValueAnimation(anim ValueAnimation) ValueAnimation {
	norm := ValueAnimation(strings.ToLower(strings.TrimSpace(string(anim))))
	if ValidValueAnimation(norm) {
		return norm
	}
	return ValueAnimOff
}

// ValidLabelStyle reports whether style is one of the supported direction label styles.
func ValidLabelStyle(style LabelStyle) bool {
	switch style {
	case LabelArrows, LabelUD, LabelWords:
		return true
	default:
		return false
	}
}

// ValidLayout reports whether layout is one of the supported taskbar overlay layouts.
func ValidLayout(layout OverlayLayout) bool {
	switch layout {
	case LayoutStackedUp, LayoutStackedDown, LayoutInline, LayoutCompact:
		return true
	default:
		return false
	}
}

// ValidThemeMode reports whether theme is one of the supported window themes.
func ValidThemeMode(theme ThemeMode) bool {
	switch theme {
	case ThemeSystem, ThemeDark, ThemeLight:
		return true
	default:
		return false
	}
}

// ValidWidgetPosition reports whether pos is one of the supported taskbar placement anchors.
func ValidWidgetPosition(pos WidgetPosition) bool {
	switch pos {
	case PositionNearTray, PositionLeft, PositionCustom:
		return true
	default:
		return false
	}
}

// ValidFontWeight reports whether w is one of the supported taskbar font weights.
func ValidFontWeight(w FontWeight) bool {
	switch w {
	case WeightRegular, WeightMedium, WeightBold:
		return true
	default:
		return false
	}
}

// ValidWidgetPadding reports whether p is one of the supported padding presets.
func ValidWidgetPadding(p WidgetPadding) bool {
	switch p {
	case PaddingTight, PaddingNormal, PaddingWide:
		return true
	default:
		return false
	}
}

// ValidWidgetStyle reports whether s is one of the supported appearance styles.
func ValidWidgetStyle(s WidgetStyle) bool {
	switch s {
	case StyleSeamless, StyleSoft, StylePill:
		return true
	default:
		return false
	}
}

// ValidWidgetColor reports whether c is one of the supported widget tint modes.
func ValidWidgetColor(c WidgetColor) bool {
	switch c {
	case ColorAuto, ColorBrand, ColorCyan, ColorLime, ColorAmber, ColorRose:
		return true
	default:
		return false
	}
}

// ValidArrowStyle reports whether s is one of the supported Phosphor arrow icon styles.
func ValidArrowStyle(s ArrowStyle) bool {
	switch s {
	case ArrowClassic, ArrowCaret, ArrowTriangle, ArrowFatFill:
		return true
	default:
		return false
	}
}

// ValidColorTarget reports whether t is a valid custom color application scope.
func ValidColorTarget(t ColorTarget) bool {
	switch t {
	case ColorTargetBoth, ColorTargetIcon, ColorTargetValue:
		return true
	default:
		return false
	}
}

// NormalizeSpacing bounds logical spacing values, treating negative numbers as Auto (-1).
func NormalizeSpacing(val, maxVal int) int {
	if val < 0 {
		return AutoSpacing
	}
	if val > maxVal {
		return maxVal
	}
	return val
}

// NormalizeColorValue normalizes a color string into "auto" or an uppercase "#RRGGBB" hex string.
func NormalizeColorValue(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" || strings.EqualFold(s, "auto") {
		return "auto"
	}
	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		return "auto"
	}
	for i := 0; i < 6; i++ {
		c := s[i]
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
		if !isHex {
			return "auto"
		}
	}
	return "#" + strings.ToUpper(s)
}

// NormalizeWidgetOpacity bounds widget opacity percentage to [20, 100], defaulting non-positive values to 100.
func NormalizeWidgetOpacity(opacity int) int {
	if opacity <= 0 {
		return DefaultWidgetOpacity
	}
	if opacity < MinWidgetOpacity {
		return MinWidgetOpacity
	}
	if opacity > MaxWidgetOpacity {
		return MaxWidgetOpacity
	}
	return opacity
}

// ClampPositionOffsetX bounds a logical horizontal taskbar offset to [-4000, 8000].
func ClampPositionOffsetX(offset int) int {
	if offset < MinPositionOffsetX {
		return MinPositionOffsetX
	}
	if offset > MaxPositionOffsetX {
		return MaxPositionOffsetX
	}
	return offset
}

// NormalizeFontSize returns 0 (Auto) for non-positive values or clamps custom font sizes to [9, 22].
func NormalizeFontSize(sz int) int {
	if sz <= 0 {
		return 0
	}
	if sz < MinFontSize {
		return MinFontSize
	}
	if sz > MaxFontSize {
		return MaxFontSize
	}
	return sz
}

// NormalizeFontFamily trims and normalizes an overlay font family name (empty means Auto).
func NormalizeFontFamily(family string) string {
	trimmed := strings.TrimSpace(family)
	if trimmed == "" || strings.EqualFold(trimmed, "auto") {
		return ""
	}
	runes := []rune(trimmed)
	if len(runes) > MaxFontFamilyLen {
		return strings.TrimSpace(string(runes[:MaxFontFamilyLen]))
	}
	return trimmed
}

// NormalizeAdapterGUID trims and normalizes an adapter GUID string, returning "" for Auto mode.
func NormalizeAdapterGUID(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" || strings.EqualFold(s, "auto") {
		return ""
	}
	return strings.ToUpper(s)
}

// NormalizeAdapterName trims and caps a saved friendly adapter label.
func NormalizeAdapterName(raw string) string {
	s := strings.TrimSpace(raw)
	runes := []rune(s)
	if len(runes) > 80 {
		return strings.TrimSpace(string(runes[:80]))
	}
	return s
}

// Normalize applies defaults and safe bounds to all configuration fields.
func Normalize(cfg Config) Config {
	if !ValidDisplayMode(cfg.DisplayMode) {
		cfg.DisplayMode = ModeBoth
	}
	if !ValidSpeedUnit(cfg.SpeedUnit) {
		cfg.SpeedUnit = UnitBytes
	}
	if !ValidSpeedScale(cfg.SpeedScale) {
		cfg.SpeedScale = ScaleAuto
	}
	if !ValidSpeedDecimals(cfg.SpeedDecimals) {
		cfg.SpeedDecimals = DecimalsAuto
	}
	cfg.SampleRateSec = NormalizeSampleRateSec(cfg.SampleRateSec)
	cfg.ValueAnimation = NormalizeValueAnimation(cfg.ValueAnimation)
	cfg.NetworkAdapter = NormalizeAdapterGUID(cfg.NetworkAdapter)
	if cfg.NetworkAdapter == "" {
		cfg.NetworkAdapterName = ""
	} else {
		cfg.NetworkAdapterName = NormalizeAdapterName(cfg.NetworkAdapterName)
	}
	if !ValidLabelStyle(cfg.LabelStyle) {
		cfg.LabelStyle = LabelArrows
	}
	if !ValidArrowStyle(cfg.ArrowStyle) {
		cfg.ArrowStyle = ArrowClassic
	}
	if !ValidLayout(cfg.Layout) {
		cfg.Layout = LayoutStackedUp
	}
	if !ValidThemeMode(cfg.Theme) {
		cfg.Theme = ThemeSystem
	}
	if !ValidWidgetPosition(cfg.WidgetPosition) {
		cfg.WidgetPosition = PositionNearTray
	}
	cfg.PositionOffsetX = ClampPositionOffsetX(cfg.PositionOffsetX)
	cfg.FontFamily = NormalizeFontFamily(cfg.FontFamily)
	if !ValidFontWeight(cfg.FontWeight) {
		cfg.FontWeight = WeightBold
	}
	cfg.FontSize = NormalizeFontSize(cfg.FontSize)
	if !ValidWidgetPadding(cfg.WidgetPadding) {
		cfg.WidgetPadding = PaddingNormal
	}
	cfg.ItemSpacing = NormalizeSpacing(cfg.ItemSpacing, MaxItemSpacing)
	cfg.LabelGap = NormalizeSpacing(cfg.LabelGap, MaxLabelGap)
	if !ValidWidgetStyle(cfg.WidgetStyle) {
		cfg.WidgetStyle = StyleSeamless
	}
	cfg.WidgetOpacity = NormalizeWidgetOpacity(cfg.WidgetOpacity)
	if !ValidWidgetColor(cfg.WidgetColor) {
		cfg.WidgetColor = ColorAuto
	}
	cfg.DownloadColor = NormalizeColorValue(cfg.DownloadColor)
	cfg.UploadColor = NormalizeColorValue(cfg.UploadColor)
	if !ValidColorTarget(cfg.ColorTarget) {
		cfg.ColorTarget = ColorTargetBoth
	}
	if cfg.SupportPromptInstalledAt < 0 {
		cfg.SupportPromptInstalledAt = 0
	}
	if cfg.SupportPromptNextAt < 0 {
		cfg.SupportPromptNextAt = 0
	}
	return cfg
}

// EnsureSupportPromptSchedule initializes first-run support prompt timestamps and
// clamps far-future timestamps caused by system clock jumps. It returns changed=true
// when the caller should persist the updated config.
func EnsureSupportPromptSchedule(cfg Config, now time.Time) (Config, bool) {
	cfg = Normalize(cfg)
	changed := false
	nowUnix := now.Unix()
	if cfg.SupportPromptInstalledAt <= 0 {
		cfg.SupportPromptInstalledAt = nowUnix
		changed = true
	}
	if cfg.SupportPromptNextAt <= 0 {
		cfg.SupportPromptNextAt = now.Add(SupportPromptInitialDelay).Unix()
		changed = true
	} else if maxNext := now.Add(SupportPromptMaxFuture).Unix(); cfg.SupportPromptNextAt > maxNext {
		cfg.SupportPromptNextAt = now.Add(SupportPromptSnoozeDelay).Unix()
		changed = true
	}
	return cfg, changed
}

// ShouldShowSupportPrompt reports whether the support prompt schedule is due at now.
// Uninitialized configs (SupportPromptNextAt <= 0) never trigger immediately.
func ShouldShowSupportPrompt(cfg Config, now time.Time) bool {
	if cfg.SupportPromptNextAt <= 0 {
		return false
	}
	return now.Unix() >= cfg.SupportPromptNextAt
}

// RecordSupportPromptDismissed schedules the next support prompt after closing the popup
// or clicking the Buy Me a Coffee button. Checking "Don't show again for 90 days" defers
// the next prompt by 90 days; otherwise it returns in 14 days.
func RecordSupportPromptDismissed(cfg Config, dontShow90Days bool, now time.Time) Config {
	cfg = Normalize(cfg)
	if cfg.SupportPromptInstalledAt <= 0 {
		cfg.SupportPromptInstalledAt = now.Unix()
	}
	delay := SupportPromptRepeatDelay
	if dontShow90Days {
		delay = SupportPromptSnoozeDelay
	}
	cfg.SupportPromptNextAt = now.Add(delay).Unix()
	return Normalize(cfg)
}

func normalizeConfig(cfg Config) Config {
	return Normalize(cfg)
}

// ConfigPath returns the JSON config file path inside %APPDATA%\WhatsMySpeed\config.json.
func ConfigPath() (string, error) {
	baseDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir: %w", err)
	}
	return filepath.Join(baseDir, AppName, "config.json"), nil
}

// Load reads the persisted configuration from the default path, falling back to Default()
// if the file does not exist or contains invalid data.
func Load() (Config, error) {
	path, err := ConfigPath()
	if err != nil {
		return Default(), err
	}
	return LoadFrom(path)
}

// LoadFrom reads the configuration from path, returning Default() when the file is missing.
func LoadFrom(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), nil
		}
		return Default(), fmt.Errorf("read config %q: %w", path, err)
	}

	cfg := Default()
	cleanData := bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if err := json.Unmarshal(cleanData, &cfg); err != nil {
		return Default(), fmt.Errorf("parse config %q: %w", path, err)
	}
	// Migrate legacy smooth_value_fade boolean into ValueAnimation when value_animation is absent.
	var legacy struct {
		ValueAnimation  *string `json:"value_animation"`
		SmoothValueFade bool    `json:"smooth_value_fade"`
	}
	if err := json.Unmarshal(cleanData, &legacy); err == nil && legacy.ValueAnimation == nil && legacy.SmoothValueFade {
		cfg.ValueAnimation = ValueAnimFade
	}
	return normalizeConfig(cfg), nil
}

// Save writes cfg to the default %APPDATA%\WhatsMySpeed\config.json path.
func Save(cfg Config) error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}
	return SaveTo(path, cfg)
}

// SaveTo atomically writes cfg as indented JSON to path.
func SaveTo(path string, cfg Config) error {
	cfg = normalizeConfig(cfg)

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create config dir %q: %w", dir, err)
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	data = append(data, '\n')

	tmpFile, err := os.CreateTemp(dir, "config-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp config: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("write temp config: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("close temp config: %w", err)
	}

	var renameErr error
	for attempt := 0; attempt < 8; attempt++ {
		renameErr = os.Rename(tmpPath, path)
		if renameErr == nil {
			cleanup = false
			return nil
		}
		time.Sleep(time.Duration(attempt+1) * 15 * time.Millisecond)
	}
	return fmt.Errorf("replace config %q: %w", path, renameErr)
}

var (
	queryAutoStart = IsAutoStartEnabled
	applyAutoStart = SetAutoStart
)

func hasAllConfigKeys(raw map[string]json.RawMessage) bool {
	if raw == nil {
		return false
	}
	for _, k := range []string{"display_mode", "speed_unit", "label_style", "layout", "theme", "start_with_windows"} {
		if _, ok := raw[k]; !ok {
			return false
		}
	}
	return true
}

// LoadAndSyncStartup loads preferences from path (or the default %APPDATA%\WhatsMySpeed\config.json
// when empty), creates/upgrades missing config fields while preserving any pre-existing Windows Run
// entry on upgrade, and keeps HKCU\...\Run synchronized with start_with_windows.
func LoadAndSyncStartup(path string) (Config, error) {
	if path == "" {
		resolved, err := ConfigPath()
		if err != nil {
			cfg := Default()
			if enabled, rErr := queryAutoStart(); rErr == nil {
				cfg.StartWithWindows = enabled
			}
			return cfg, err
		}
		path = resolved
	}

	data, readErr := os.ReadFile(path)
	if readErr != nil {
		cfg := Default()
		if errors.Is(readErr, os.ErrNotExist) {
			if sErr := applyAutoStart(cfg.StartWithWindows); sErr != nil {
				if enabled, rErr := queryAutoStart(); rErr == nil {
					cfg.StartWithWindows = enabled
				}
			}
			_ = SaveTo(path, cfg)
			return cfg, nil
		}
		if enabled, rErr := queryAutoStart(); rErr == nil {
			cfg.StartWithWindows = enabled
		}
		return cfg, fmt.Errorf("read config %q: %w", path, readErr)
	}

	parsed := Default()
	cleanData := bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if err := json.Unmarshal(cleanData, &parsed); err != nil {
		fallback := Default()
		if enabled, rErr := queryAutoStart(); rErr == nil {
			fallback.StartWithWindows = enabled
		}
		return fallback, fmt.Errorf("parse config %q: %w", path, err)
	}

	cfg := normalizeConfig(parsed)

	var raw map[string]json.RawMessage
	_ = json.Unmarshal(cleanData, &raw)
	_, hasAutoStartKey := raw["start_with_windows"]

	if !hasAutoStartKey {
		if sErr := applyAutoStart(cfg.StartWithWindows); sErr != nil {
			if enabled, rErr := queryAutoStart(); rErr == nil {
				cfg.StartWithWindows = enabled
			}
		}
		_ = SaveTo(path, cfg)
		return cfg, nil
	}

	regEnabled, rErr := queryAutoStart()
	if rErr != nil || regEnabled != cfg.StartWithWindows || (!IsPackaged() && cfg.StartWithWindows) {
		if sErr := applyAutoStart(cfg.StartWithWindows); sErr != nil && rErr == nil {
			cfg.StartWithWindows = regEnabled
		}
	}

	if !hasAllConfigKeys(raw) || cfg != parsed {
		_ = SaveTo(path, cfg)
	}
	return cfg, nil
}
