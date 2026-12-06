package ui

import (
	"strconv"
	"strings"
	"unsafe"

	"github.com/WhatsMySpeed/WhatsMySpeed/internal/config"
	"golang.org/x/sys/windows/registry"
)

const (
	personalizeKeyPath = `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`
	dwmKeyPath         = `Software\Microsoft\Windows\DWM`
)

// ThemeColors defines ARGB colors matched to Windows 11 Light, Dark, Accent, or High Contrast styling.
type ThemeColors struct {
	IsLight         bool
	TextARGB        uint32
	DownValueARGB   uint32
	UpValueARGB     uint32
	IconARGB        uint32
	DownARGB        uint32
	UpARGB          uint32
	TrayIconARGB    uint32
	HoverFillARGB   uint32
	HoverBorderARGB uint32
}

func colorrefToARGB(cr uint32) uint32 {
	r := cr & 0xFF
	g := (cr >> 8) & 0xFF
	b := (cr >> 16) & 0xFF
	return 0xFF000000 | (r << 16) | (g << 8) | b
}

func perceivedLuminance(argb uint32) uint32 {
	r := (argb >> 16) & 0xFF
	g := (argb >> 8) & 0xFF
	b := argb & 0xFF
	return (r*299 + g*587 + b*114) / 1000
}

func resolveTaskbarIsLightFromSettings(sysLight *uint64, appLight *uint64, colorPrevalence *uint64, accentABGR *uint64) bool {
	if colorPrevalence != nil && *colorPrevalence != 0 && accentABGR != nil {
		return perceivedLuminance(colorrefToARGB(uint32(*accentABGR))) >= 145
	}
	if sysLight != nil {
		return *sysLight != 0
	}
	if appLight != nil {
		return *appLight != 0
	}
	return false
}

// DetectHighContrast reports whether Windows High Contrast mode is active and returns
// its window background and foreground text colors in ARGB format.
func DetectHighContrast() (active bool, bgARGB, textARGB uint32) {
	if procSystemParametersInfoW.Find() != nil || procGetSysColor.Find() != nil {
		return false, 0, 0
	}
	var hc highContrastW
	hc.CbSize = uint32(unsafe.Sizeof(hc))
	ok, _, _ := procSystemParametersInfoW.Call(spiGetHighContrast, uintptr(hc.CbSize), uintptr(unsafe.Pointer(&hc)), 0)
	if ok == 0 || (hc.DwFlags&hcfHighContrastOn) == 0 {
		return false, 0, 0
	}
	bgCR, _, _ := procGetSysColor.Call(colorWindow)
	txtCR, _, _ := procGetSysColor.Call(colorWindowText)
	return true, colorrefToARGB(uint32(bgCR)), colorrefToARGB(uint32(txtCR))
}

// DetectTaskbarColors resolves the best foreground/hover palette for the Windows taskbar,
// accounting for Dark/Light themes, "Show accent color on taskbar", and High Contrast themes.
func DetectTaskbarColors() ThemeColors {
	if active, bgARGB, txtARGB := DetectHighContrast(); active {
		isLight := perceivedLuminance(bgARGB) >= 145
		base := ColorsForTheme(isLight)
		base.TextARGB = txtARGB
		base.DownValueARGB = txtARGB
		base.UpValueARGB = txtARGB
		base.IconARGB = txtARGB
		base.DownARGB = txtARGB
		base.UpARGB = txtARGB
		base.TrayIconARGB = txtARGB
		return base
	}

	var sysLightPtr, appLightPtr, prevPtr, accentPtr *uint64
	if key, err := registry.OpenKey(registry.CURRENT_USER, personalizeKeyPath, registry.QUERY_VALUE); err == nil {
		if v, _, err := key.GetIntegerValue("SystemUsesLightTheme"); err == nil {
			sysLightPtr = &v
		}
		if v, _, err := key.GetIntegerValue("AppsUseLightTheme"); err == nil {
			appLightPtr = &v
		}
		if v, _, err := key.GetIntegerValue("ColorPrevalence"); err == nil {
			prevPtr = &v
		}
		key.Close()
	}

	if prevPtr != nil && *prevPtr != 0 {
		if dwmKey, err := registry.OpenKey(registry.CURRENT_USER, dwmKeyPath, registry.QUERY_VALUE); err == nil {
			if v, _, err := dwmKey.GetIntegerValue("AccentColor"); err == nil {
				accentPtr = &v
			} else if v, _, err := dwmKey.GetIntegerValue("ColorizationColor"); err == nil {
				// ColorizationColor is 0xAARRGGBB in registry; convert to ABGR only when AccentColor is absent.
				abgr := (v & 0xFF00FF00) | ((v & 0x00FF0000) >> 16) | ((v & 0x000000FF) << 16)
				accentPtr = &abgr
			}
			dwmKey.Close()
		}
	}

	return ColorsForTheme(resolveTaskbarIsLightFromSettings(sysLightPtr, appLightPtr, prevPtr, accentPtr))
}

// DetectTaskbarLightTheme checks Windows taskbar appearance (including dark/light mode,
// taskbar accent color brightness, and High Contrast mode).
func DetectTaskbarLightTheme() bool {
	return DetectTaskbarColors().IsLight
}

// DetectAppsLightTheme checks Windows app theme preference (AppsUseLightTheme / High Contrast),
// matching Windows Custom mode where taskbar is Dark while app windows are Light.
func DetectAppsLightTheme() bool {
	if active, bgARGB, _ := DetectHighContrast(); active {
		return perceivedLuminance(bgARGB) >= 145
	}
	key, err := registry.OpenKey(registry.CURRENT_USER, personalizeKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()

	if val, _, err := key.GetIntegerValue("AppsUseLightTheme"); err == nil {
		return val != 0
	}
	if val, _, err := key.GetIntegerValue("SystemUsesLightTheme"); err == nil {
		return val != 0
	}
	return false
}

// ColorsForTheme returns native Windows taskbar colors for light or dark mode.
func ColorsForTheme(isLight bool) ThemeColors {
	if isLight {
		return ThemeColors{
			IsLight:         true,
			TextARGB:        0xFF1A1A1A,
			DownValueARGB:   0xFF1A1A1A,
			UpValueARGB:     0xFF1A1A1A,
			IconARGB:        0xFF1A1A1A,
			DownARGB:        0xFF1A1A1A,
			UpARGB:          0xFF1A1A1A,
			TrayIconARGB:    0xFF1A1A1A,
			HoverFillARGB:   0x12000000,
			HoverBorderARGB: 0x1A000000,
		}
	}
	return ThemeColors{
		IsLight:         false,
		TextARGB:        0xFFFFFFFF,
		DownValueARGB:   0xFFFFFFFF,
		UpValueARGB:     0xFFFFFFFF,
		IconARGB:        0xFFFFFFFF,
		DownARGB:        0xFFFFFFFF,
		UpARGB:          0xFFFFFFFF,
		TrayIconARGB:    0xFFFFFFFF,
		HoverFillARGB:   0x1AFFFFFF,
		HoverBorderARGB: 0x24FFFFFF,
	}
}

func scaleARGBAlpha(argb uint32, scale float64) uint32 {
	a := (argb >> 24) & 0xFF
	scaled := uint32(float64(a)*scale + 0.5)
	if scaled > 255 {
		scaled = 255
	}
	return (scaled << 24) | (argb & 0x00FFFFFF)
}

// ParseHexColorARGB converts a config color string ("#RRGGBB" or "auto") into 0xFFRRGGBB.
func ParseHexColorARGB(raw string) (uint32, bool) {
	norm := config.NormalizeColorValue(raw)
	if norm == "auto" {
		return 0, false
	}
	v, err := strconv.ParseUint(strings.TrimPrefix(norm, "#"), 16, 32)
	if err != nil {
		return 0, false
	}
	return 0xFF000000 | uint32(v), true
}

// WidgetColorSwatchARGB returns accessible Light/Dark swatch colors for color selection pills.
func WidgetColorSwatchARGB(color config.WidgetColor, isLight bool) (primary, secondary uint32) {
	switch color {
	case config.ColorBrand:
		if isLight {
			return 0xFF0E7490, 0xFF4D7C0F
		}
		return 0xFF22D3EE, 0xFFA3E635
	case config.ColorCyan:
		if isLight {
			return 0xFF0E7490, 0xFF0E7490
		}
		return 0xFF22D3EE, 0xFF22D3EE
	case config.ColorLime:
		if isLight {
			return 0xFF4D7C0F, 0xFF4D7C0F
		}
		return 0xFFA3E635, 0xFFA3E635
	case config.ColorAmber:
		if isLight {
			return 0xFFB45309, 0xFFB45309
		}
		return 0xFFFBBF24, 0xFFFBBF24
	case config.ColorRose:
		if isLight {
			return 0xFFBE123C, 0xFFBE123C
		}
		return 0xFFFB7185, 0xFFFB7185
	default:
		if isLight {
			return 0xFF1A1A1A, 0xFF1A1A1A
		}
		return 0xFFF8FAFC, 0xFFF8FAFC
	}
}

// ApplyWidgetStyleColors adapts foreground and pill tones for the configured WidgetStyle.
func ApplyWidgetStyleColors(base ThemeColors, style config.WidgetStyle, highContrast bool) ThemeColors {
	return ApplyWidgetAppearanceColors(base, style, config.ColorAuto, config.DefaultWidgetOpacity, highContrast)
}

// ApplyWidgetAppearanceColors applies surface style, legacy tint preset, and opacity while respecting High Contrast.
func ApplyWidgetAppearanceColors(base ThemeColors, style config.WidgetStyle, color config.WidgetColor, opacity int, highContrast bool) ThemeColors {
	return ApplyWidgetAppearanceColorsEx(base, style, color, "auto", "auto", config.ColorTargetBoth, opacity, highContrast)
}

// ApplyWidgetAppearanceColorsEx applies separate Download/Upload colors (icon + optional value),
// surface style, and master opacity while respecting High Contrast accessibility.
func ApplyWidgetAppearanceColorsEx(
	base ThemeColors,
	style config.WidgetStyle,
	legacyColor config.WidgetColor,
	downloadColor, uploadColor string,
	target config.ColorTarget,
	opacity int,
	highContrast bool,
) ThemeColors {
	if base.DownARGB == 0 {
		base.DownARGB = base.IconARGB
	}
	if base.UpARGB == 0 {
		base.UpARGB = base.IconARGB
	}
	if base.DownValueARGB == 0 {
		base.DownValueARGB = base.TextARGB
	}
	if base.UpValueARGB == 0 {
		base.UpValueARGB = base.TextARGB
	}
	if !highContrast {
		dlARGB, hasDL := ParseHexColorARGB(downloadColor)
		ulARGB, hasUL := ParseHexColorARGB(uploadColor)
		if !hasDL && !hasUL && legacyColor != config.ColorAuto && legacyColor != "" {
			primary, secondary := WidgetColorSwatchARGB(legacyColor, base.IsLight)
			switch legacyColor {
			case config.ColorBrand:
				base.DownARGB = primary
				base.UpARGB = secondary
			case config.ColorCyan, config.ColorLime, config.ColorAmber, config.ColorRose:
				base.TextARGB = primary
				base.DownValueARGB = primary
				base.UpValueARGB = primary
				base.IconARGB = primary
				base.DownARGB = primary
				base.UpARGB = primary
			}
		} else {
			if hasDL {
				if target == config.ColorTargetBoth || target == config.ColorTargetIcon {
					base.DownARGB = dlARGB
				}
				if target == config.ColorTargetBoth || target == config.ColorTargetValue {
					base.DownValueARGB = dlARGB
				}
			}
			if hasUL {
				if target == config.ColorTargetBoth || target == config.ColorTargetIcon {
					base.UpARGB = ulARGB
				}
				if target == config.ColorTargetBoth || target == config.ColorTargetValue {
					base.UpValueARGB = ulARGB
				}
			}
		}

		if style == config.StyleSoft {
			base.TextARGB = scaleARGBAlpha(base.TextARGB, 0.80)
			base.DownValueARGB = scaleARGBAlpha(base.DownValueARGB, 0.80)
			base.UpValueARGB = scaleARGBAlpha(base.UpValueARGB, 0.80)
			base.IconARGB = scaleARGBAlpha(base.IconARGB, 0.80)
			base.DownARGB = scaleARGBAlpha(base.DownARGB, 0.80)
			base.UpARGB = scaleARGBAlpha(base.UpARGB, 0.80)
		}
	}

	op := config.NormalizeWidgetOpacity(opacity)
	if op < config.MaxWidgetOpacity {
		scale := float64(op) / 100.0
		base.TextARGB = scaleARGBAlpha(base.TextARGB, scale)
		base.DownValueARGB = scaleARGBAlpha(base.DownValueARGB, scale)
		base.UpValueARGB = scaleARGBAlpha(base.UpValueARGB, scale)
		base.IconARGB = scaleARGBAlpha(base.IconARGB, scale)
		base.DownARGB = scaleARGBAlpha(base.DownARGB, scale)
		base.UpARGB = scaleARGBAlpha(base.UpARGB, scale)
		base.HoverFillARGB = scaleARGBAlpha(base.HoverFillARGB, scale)
		base.HoverBorderARGB = scaleARGBAlpha(base.HoverBorderARGB, scale)
	}
	return base
}

func resolveThemeIsLight(mode config.ThemeMode) bool {
	switch mode {
	case config.ThemeLight:
		return true
	case config.ThemeDark:
		return false
	default:
		return DetectAppsLightTheme()
	}
}

type tooltipPalette struct {
	bg         uint32
	border     uint32
	titleColor uint32
	textColor  uint32
	downArrow  uint32
	upArrow    uint32
}

func resolveTooltipPalette(isLight bool) tooltipPalette {
	if active, _, _ := DetectHighContrast(); active && procGetSysColor.Find() == nil {
		winCR, _, _ := procGetSysColor.Call(colorWindow)
		txtCR, _, _ := procGetSysColor.Call(colorWindowText)
		hiCR, _, _ := procGetSysColor.Call(colorHighlight)
		bg := colorrefToARGB(uint32(winCR))
		txt := colorrefToARGB(uint32(txtCR))
		accent := colorrefToARGB(uint32(hiCR))
		return tooltipPalette{
			bg:         bg,
			border:     txt,
			titleColor: txt,
			textColor:  txt,
			downArrow:  accent,
			upArrow:    txt,
		}
	}
	if isLight {
		return tooltipPalette{
			bg:         0xFAFFFFFF,
			border:     0xFFCBD5E1,
			titleColor: 0xFF475569,
			textColor:  0xFF0F172A,
			downArrow:  0xFF0E7490,
			upArrow:    0xFF4D7C0F,
		}
	}
	return tooltipPalette{
		bg:         0xF7161D2C,
		border:     0xFF334155,
		titleColor: 0xFF94A3B8,
		textColor:  0xFFF8FAFC,
		downArrow:  0xFF22D3EE,
		upArrow:    0xFFA3E635,
	}
}

func resolveTooltipPaletteForMode(mode config.ThemeMode) tooltipPalette {
	return resolveTooltipPalette(resolveThemeIsLight(mode))
}
