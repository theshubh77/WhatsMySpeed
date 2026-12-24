package ui

import (
	"math"
	"strings"

	"github.com/WhatsMySpeed/WhatsMySpeed/internal/config"
)

const (
	timerDashTooltipID = 11
	dashTooltipDelayMs = 380
)

func colorSwatchTooltip(direction, raw string) string {
	norm := config.NormalizeColorValue(raw)
	if norm == "auto" {
		return direction + " color: match taskbar theme"
	}
	for _, p := range widgetColorPresets {
		if strings.EqualFold(norm, p.hexDark) || strings.EqualFold(norm, p.hexLite) {
			return direction + " color: " + p.label
		}
	}
	return direction + " color: " + norm
}

func controlTooltipText(act controlAction, dataStr string, cfg config.Config, running, historyExpanded bool) string {
	if tip := themeTooltipText(act); tip != "" {
		return tip
	}

	switch act {
	// Top navigation tabs
	case actTabGeneral:
		return "Speed test and usage history"
	case actTabCustomize:
		return "Change taskbar widget style, layout, font, and colors"
	case actTabPosition:
		return "Adjust taskbar placement, offset, and drag lock"
	case actTabAbout:
		return "About WhatsMySpeed, support, rating, and updates"

	// Home tab
	case actSpeedTestToggle:
		if running {
			return "Stop the running speed test"
		}
		return "Measure ping, download, and upload speed"
	case actHistoryToggle:
		if cfg.HistoryEnabled {
			return "Pause recording traffic and speed tests"
		}
		return "Resume recording traffic and speed tests"
	case actHistModeHourly:
		return "Usage and peak speed by hour (last 72 hours)"
	case actHistModeDaily:
		return "Daily data totals and peaks (last 90 days)"
	case actHistModeTests:
		return "Saved speed test results (last 50 runs)"
	case actHistClear:
		return "Delete all saved usage and speed test history"
	case actHistShowMore:
		if historyExpanded {
			return "Collapse history table to 6 rows"
		}
		return "Show all saved history rows"

	// Customize tab: preview and top action
	case actResetCustom:
		return "Restore all Customize options to defaults"
	case actPreviewDarkBg:
		return "Preview widget on a dark taskbar background"
	case actPreviewLightBg:
		return "Preview widget on a light taskbar background"

	// Customize tab: content and layout
	case actModeBoth:
		return "Show both upload and download speeds"
	case actModeDownload:
		return "Show only download speed on the taskbar"
	case actModeUpload:
		return "Show only upload speed on the taskbar"
	case actModeHide:
		return "Hide taskbar meter while keeping the tray icon"
	case actLayoutStackU:
		return "Two rows: upload on top, download below"
	case actLayoutStackD:
		return "Two rows: download on top, upload below"
	case actLayoutInline:
		return "Single row: speeds side by side"
	case actLayoutCompact:
		return "Two tighter rows with a smaller font"
	case actLabelDropdown:
		return "Choose arrow style or U/D and Up/Down labels"
	case actUnitBytes:
		return "Display speeds in B/s, KB/s, MB/s, GB/s"
	case actUnitBits:
		return "Display speeds in bps, Kbps, Mbps, Gbps"
	case actCustomizeAdvancedToggle:
		return "Show or hide unit lock, decimals, adapter, refresh rate, and animation"
	case actScaleAuto:
		return "Automatically switch speed units as speed changes"
	case actScaleKilo:
		return "Keep live speed locked to " + unitTierLabel(cfg.SpeedUnit, config.ScaleKilo)
	case actScaleMega:
		return "Keep live speed locked to " + unitTierLabel(cfg.SpeedUnit, config.ScaleMega)
	case actScaleGiga:
		return "Keep live speed locked to " + unitTierLabel(cfg.SpeedUnit, config.ScaleGiga)
	case actDecAuto:
		return "Adjust decimal digits automatically for readability"
	case actDec0:
		return "Show whole numbers only (for example, 12)"
	case actDec1:
		return "Show one decimal digit (for example, 12.3)"
	case actDec2:
		return "Show two decimal digits (for example, 12.34)"
	case actAdapterDropdown:
		return "Monitor all active connections or lock to one adapter"
	case actSampleRate1:
		return "Update and average live speeds every 1 second (default)"
	case actSampleRate2:
		return "Update and average live speeds every 2 seconds"
	case actSampleRate3:
		return "Update and average live speeds every 3 seconds"
	case actSampleRate5:
		return "Update and average live speeds every 5 seconds for calmer readings"
	case actValueAnimDropdown:
		return "Choose how speed values animate when they change (Off by default)"

	// Customize tab: typography and surface
	case actFontDropdown:
		return "Pick the font family for the taskbar widget"
	case actWeightRegular:
		return "Lighter regular font weight (400)"
	case actWeightMedium:
		return "Balanced medium font weight (600)"
	case actWeightBold:
		return "High-contrast bold font weight (700)"
	case actFontItalic:
		return "Toggle italic slant on taskbar speeds"
	case actSliderFontSize:
		return "Drag to adjust taskbar text size"
	case actFontSizeReset:
		return "Use automatic font size for taskbar DPI"
	case actSliderOpacity:
		return "Adjust taskbar widget transparency"
	case actPillToggle:
		return "Toggle frosted pill backdrop behind speeds"

	// Customize tab: spacing
	case actSliderItemSpacing:
		return "Adjust space between upload and download"
	case actItemSpacingReset:
		return "Use automatic item spacing"
	case actSliderLabelGap:
		return "Adjust gap between arrow/label and speed value"
	case actLabelGapReset:
		return "Use automatic label gap"

	// Customize tab: colors
	case actColorTargetIcon:
		return "Color only arrows or U/D and Up/Down labels"
	case actColorTargetValue:
		return "Color only speed numbers and units"
	case actColorTargetBoth:
		return "Color both arrows/labels and speed values"
	case actDownloadColorOption:
		return colorSwatchTooltip("Download", dataStr)
	case actDownloadColorPicker:
		return "Pick a custom download color"
	case actUploadColorOption:
		return colorSwatchTooltip("Upload", dataStr)
	case actUploadColorPicker:
		return "Pick a custom upload color"

	// Position tab
	case actResetPosition:
		return "Restore placement, offset, and drag lock to defaults"
	case actPosTray:
		return "Anchor next to the system tray (avoids icons)"
	case actPosLeft:
		return "Anchor on the left side of the taskbar"
	case actPosCustom:
		return "Place at a saved position or drag on taskbar"
	case actOffsetMinus:
		return "Shift widget 8 px left"
	case actOffsetPlus:
		return "Shift widget 8 px right"
	case actOffsetReset:
		return "Reset horizontal offset to 0 px"
	case actLockPosition:
		return "Prevent accidental dragging on the taskbar"

	// About tab
	case actAboutCoffee:
		return "Support on Buy Me a Coffee (buymeacoffee.com/theshubh77)"
	case actAboutRate:
		return "Rate WhatsMySpeed on the Microsoft Store"
	case actAboutCheckUpdate:
		return "Check GitHub for a newer release"
	case actAboutChangelog:
		return "View what changed in each version"
	case actAboutPrivacy:
		return "Read the local-only privacy policy"

	// Shared footer
	case actAutoStart:
		return "Launch WhatsMySpeed automatically at sign-in"
	case actSupportBMC:
		return "Support on Buy Me a Coffee (buymeacoffee.com/theshubh77)"
	case actGitHub:
		return "Open source repository on GitHub"
	case actSponsor:
		return "Support WhatsMySpeed on GitHub Sponsors"
	case actLinkedIn:
		return "Visit author profile on LinkedIn"
	default:
		return ""
	}
}

func (w *SettingsWindow) stopTooltipTimer() {
	if w.hwnd != 0 {
		_, _, _ = procKillTimer.Call(w.hwnd, timerDashTooltipID)
	}
}

func (w *SettingsWindow) resetTooltipHover() {
	w.stopTooltipTimer()
	wasReady := w.tooltipReady
	w.tooltipReady = false
	if w.tooltipSuppressed() || !w.isVisible() {
		w.tooltipAnim.snap(0.0)
		w.lastTipText = ""
		w.lastTipAnchor = rect{}
		return
	}
	if wasReady || w.tooltipAnim.pos > 0.005 {
		w.tooltipAnim.setTarget(0.0, tooltipCloseDuration, true)
		w.startAnimTimer()
	}
}

func (w *SettingsWindow) activateTooltip(act controlAction, dataStr string, bounds rect) {
	if w.app == nil || w.tooltipSuppressed() {
		return
	}
	w.stMu.Lock()
	running := w.stRunning
	w.stMu.Unlock()
	tipText := controlTooltipText(act, dataStr, w.app.cfg, running, w.historyExpanded)
	if tipText == "" {
		return
	}
	w.tooltipReady = true
	w.lastTipText = tipText
	if !bounds.Empty() {
		w.lastTipAnchor = bounds
	} else if a, ok := w.resolveTooltipAnchor(act, dataStr); ok {
		w.lastTipAnchor = a
	}
	if !w.isVisible() {
		w.tooltipAnim.snap(1.0)
		return
	}
	w.tooltipAnim.setTarget(1.0, tooltipOpenDuration, true)
	w.startAnimTimer()
}

func (w *SettingsWindow) tooltipSuppressed() bool {
	return w.pendingConfirm != confirmNone ||
		w.supportPromptOpen ||
		w.fontPickerOpen ||
		w.labelPickerOpen ||
		w.adapterPickerOpen ||
		w.valueAnimPickerOpen ||
		w.activeSlider != actNone ||
		w.fontScrollDragging ||
		w.adapterScrollDragging ||
		w.valueAnimScrollDragging ||
		w.pageScrollDragging
}

func (w *SettingsWindow) scheduleTooltipForHover(act controlAction, dataStr string, bounds rect) {
	w.stopTooltipTimer()
	w.tooltipReady = false
	w.hoveredBounds = bounds

	if act == actNone || w.tooltipSuppressed() || w.app == nil {
		if w.tooltipSuppressed() || !w.isVisible() {
			w.tooltipAnim.snap(0.0)
			w.lastTipText = ""
			w.lastTipAnchor = rect{}
		} else if w.tooltipAnim.pos > 0.005 {
			w.tooltipAnim.setTarget(0.0, tooltipCloseDuration, true)
			w.startAnimTimer()
		}
		return
	}
	if themeTooltipText(act) != "" {
		w.activateTooltip(act, dataStr, bounds)
		return
	}
	if w.tooltipAnim.pos > 0.005 && w.isVisible() {
		w.tooltipAnim.setTarget(0.0, tooltipCloseDuration, true)
		w.startAnimTimer()
	}
	w.stMu.Lock()
	running := w.stRunning
	w.stMu.Unlock()
	if controlTooltipText(act, dataStr, w.app.cfg, running, w.historyExpanded) == "" {
		return
	}
	if w.hwnd != 0 {
		_, _, _ = procSetTimer.Call(w.hwnd, timerDashTooltipID, dashTooltipDelayMs, 0)
	}
}

func (w *SettingsWindow) resolveTooltipAnchor(act controlAction, dataStr string) (rect, bool) {
	if !w.hoveredBounds.Empty() {
		return w.hoveredBounds, true
	}
	for _, c := range w.controls {
		if c.action == act && (dataStr == "" || strings.EqualFold(c.dataStr, dataStr)) {
			return c.bounds, true
		}
	}
	return rect{}, false
}

func computeDashboardTooltipRect(anchor rect, tipW, tipH, winW, winH, marginX, gap int32, edgePad int32) rect {
	tipX := anchor.Left + (anchor.Width()-tipW)/2
	if tipX+tipW > winW-marginX {
		tipX = winW - marginX - tipW
	}
	if tipX < marginX {
		tipX = marginX
	}

	tipY := anchor.Bottom + gap
	if tipY+tipH > winH-edgePad {
		aboveY := anchor.Top - tipH - gap
		if aboveY >= edgePad {
			tipY = aboveY
		} else {
			tipY = winH - edgePad - tipH
		}
	}
	if tipY < edgePad {
		tipY = edgePad
	}
	return rect{Left: tipX, Top: tipY, Right: tipX + tipW, Bottom: tipY + tipH}
}

func (w *SettingsWindow) drawDashboardTooltip(
	gfx uintptr,
	width, height int32,
	dpi uint32,
	marginX int32,
	isLight bool,
	fmtCenter, fmtTypo uintptr,
) {
	if w.tooltipSuppressed() || w.app == nil {
		return
	}

	tipText := ""
	anchor := rect{}
	alpha := 0.0

	activeReady := w.hoveredAct != actNone && (themeTooltipText(w.hoveredAct) != "" || w.tooltipReady)
	if activeReady {
		w.stMu.Lock()
		running := w.stRunning
		w.stMu.Unlock()
		tipText = controlTooltipText(w.hoveredAct, w.hoveredDataStr, w.app.cfg, running, w.historyExpanded)
		if tipText == "" {
			return
		}
		var ok bool
		anchor, ok = w.resolveTooltipAnchor(w.hoveredAct, w.hoveredDataStr)
		if !ok {
			return
		}
		w.lastTipText = tipText
		w.lastTipAnchor = anchor
		if w.tooltipAnim.animating || w.tooltipAnim.pos > 0.005 {
			alpha = clamp01(w.tooltipAnim.pos)
		} else {
			// Direct render without hover timer (e.g., preview tests setting tooltipReady directly).
			alpha = 1.0
		}
	} else if w.tooltipAnim.animating && w.tooltipAnim.pos > 0.005 && w.lastTipText != "" && !w.lastTipAnchor.Empty() {
		tipText = w.lastTipText
		anchor = w.lastTipAnchor
		alpha = clamp01(w.tooltipAnim.pos)
	} else {
		return
	}
	if alpha <= 0.005 {
		return
	}

	s := func(px int32) int32 { return scaleDPIInt(px, dpi) }
	maxTipW := width - marginX*2
	if maxTipW < s(80) {
		return
	}
	padX := s(22)
	drawText := fitTextToWidth(gfx, w.fontSmall, fmtTypo, tipText, float32(maxTipW-padX))
	tipTextW, _ := gpMeasureString(gfx, w.fontSmall, fmtTypo, drawText)
	tipW := int32(math.Ceil(float64(tipTextW))) + padX
	if tipW > maxTipW {
		tipW = maxTipW
	}
	tipH := s(30)
	tipRect := computeDashboardTooltipRect(anchor, tipW, tipH, width, height, marginX, s(6), s(10))

	slide := int32(math.Round(float64(s(4)) * (1.0 - alpha)))
	if tipRect.Bottom <= anchor.Top {
		tipRect.Top += slide
		tipRect.Bottom += slide
	} else {
		tipRect.Top -= slide
		tipRect.Bottom -= slide
	}

	tipPal := resolveTooltipPalette(isLight)
	shadowARGB := uint32(0x30000000)
	if isLight {
		shadowARGB = 0x1A0F172A
	}

	bShadow, _ := gpCreateSolidBrush(scaleARGBAlpha(shadowARGB, alpha))
	bTipBorder, _ := gpCreateSolidBrush(scaleARGBAlpha(tipPal.border, alpha))
	bTipBG, _ := gpCreateSolidBrush(scaleARGBAlpha(tipPal.bg, alpha))
	bTipTxt, _ := gpCreateSolidBrush(scaleARGBAlpha(tipPal.textColor, alpha))
	defer func() {
		for _, b := range []uintptr{bShadow, bTipBorder, bTipBG, bTipTxt} {
			if b != 0 {
				_, _, _ = procGdipDeleteBrush.Call(b)
			}
		}
	}()

	if bShadow != 0 {
		gpFillRoundedRect(gfx, bShadow, tipRect.Left, tipRect.Top+s(2), tipW, tipH, s(8))
	}
	if bTipBorder != 0 {
		gpFillRoundedRect(gfx, bTipBorder, tipRect.Left, tipRect.Top, tipW, tipH, s(8))
	}
	if bTipBG != 0 {
		gpFillRoundedRect(gfx, bTipBG, tipRect.Left+1, tipRect.Top+1, tipW-2, tipH-2, s(7))
	}
	if bTipTxt != 0 {
		gpDrawString(gfx, w.fontSmall, fmtCenter, bTipTxt, drawText, gpRectF{
			X:      float32(tipRect.Left),
			Y:      float32(tipRect.Top),
			Width:  float32(tipW),
			Height: float32(tipH),
		})
	}
}
