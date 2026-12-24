package ui

import (
	"fmt"
	"math"
	"strings"

	"github.com/WhatsMySpeed/WhatsMySpeed/internal/config"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/network"
)

type colorPresetDot struct {
	label   string
	hexDark string
	hexLite string
}

var widgetColorPresets = []colorPresetDot{
	{label: "Cyan", hexDark: "#22D3EE", hexLite: "#0E7490"},
	{label: "Blue", hexDark: "#60A5FA", hexLite: "#1D4ED8"},
	{label: "Lime", hexDark: "#A3E635", hexLite: "#4D7C0F"},
	{label: "Mint", hexDark: "#5EEAD4", hexLite: "#0F766E"},
	{label: "Amber", hexDark: "#FBBF24", hexLite: "#B45309"},
	{label: "Rose", hexDark: "#FB7185", hexLite: "#BE123C"},
}

var (
	downChevronGlyphPoly = []gpPointI{
		{X: 12, Y: 28},
		{X: 50, Y: 68},
		{X: 88, Y: 28},
		{X: 96, Y: 38},
		{X: 50, Y: 86},
		{X: 4, Y: 38},
	}
	checkMarkGlyphPoly = []gpPointI{
		{X: 14, Y: 54},
		{X: 24, Y: 44},
		{X: 42, Y: 62},
		{X: 78, Y: 24},
		{X: 88, Y: 34},
		{X: 42, Y: 82},
	}
)

type labelPickerItem struct {
	style      config.LabelStyle
	arrowStyle config.ArrowStyle
	title      string
	shortText  string
}

func allLabelPickerItems() []labelPickerItem {
	arrows := AllArrowStyleSpecs()
	items := make([]labelPickerItem, 0, len(arrows)+2)
	for _, spec := range arrows {
		items = append(items, labelPickerItem{
			style:      config.LabelArrows,
			arrowStyle: spec.Style,
			title:      spec.Label,
		})
	}
	items = append(items,
		labelPickerItem{style: config.LabelUD, arrowStyle: config.ArrowClassic, title: "Short Letters", shortText: "U / D"},
		labelPickerItem{style: config.LabelWords, arrowStyle: config.ArrowClassic, title: "Full Words", shortText: "Up / Down"},
	)
	return items
}

func formatActiveLabelSummary(cfg config.Config) string {
	switch cfg.LabelStyle {
	case config.LabelUD:
		return "U / D Letters"
	case config.LabelWords:
		return "Up / Down Words"
	default:
		for _, spec := range AllArrowStyleSpecs() {
			if spec.Style == cfg.ArrowStyle {
				return spec.Label
			}
		}
		return "Line Arrows"
	}
}

func formatFontDropdownLabel(family string) string {
	norm := config.NormalizeFontFamily(family)
	if norm == "" {
		return "Auto (System)"
	}
	return norm
}

func formatOpacityLabel(opacity int) string {
	return fmt.Sprintf("%d%%", config.NormalizeWidgetOpacity(opacity))
}

func unitTierLabel(unit config.SpeedUnit, scale config.SpeedScale) string {
	switch scale {
	case config.ScaleKilo:
		if unit == config.UnitBits {
			return "Kbps"
		}
		return "KB/s"
	case config.ScaleMega:
		if unit == config.UnitBits {
			return "Mbps"
		}
		return "MB/s"
	case config.ScaleGiga:
		if unit == config.UnitBits {
			return "Gbps"
		}
		return "GB/s"
	default:
		return "Auto"
	}
}

func shortAdapterBadgeLabel(cfg config.Config) string {
	if cfg.NetworkAdapter == "" {
		return ""
	}
	name := strings.TrimSpace(cfg.NetworkAdapterName)
	if name == "" {
		return "Custom"
	}
	runes := []rune(name)
	if len(runes) > 16 {
		return strings.TrimSpace(string(runes[:14])) + "..."
	}
	return name
}

func adapterDisplayLabel(cfg config.Config, adapters []network.AdapterInfo) string {
	if cfg.NetworkAdapter == "" {
		return "Auto (All Active)"
	}
	if len(adapters) == 0 {
		if cfg.NetworkAdapterName != "" {
			return cfg.NetworkAdapterName
		}
		return "Saved Adapter"
	}
	for _, a := range adapters {
		if strings.EqualFold(a.GUID, cfg.NetworkAdapter) {
			name := a.DisplayName()
			if !a.Connected {
				return name + " (Offline)"
			}
			return name
		}
	}
	if cfg.NetworkAdapterName != "" {
		return cfg.NetworkAdapterName + " (Offline)"
	}
	return "Saved Adapter (Offline)"
}

func buildAdapterPickerChoices(cfg config.Config, adapters []network.AdapterInfo) []network.AdapterInfo {
	out := make([]network.AdapterInfo, 0, len(adapters)+2)
	out = append(out, network.AdapterInfo{
		GUID:      "",
		Alias:     "Auto (All Active)",
		Connected: true,
	})
	foundSaved := cfg.NetworkAdapter == ""
	for _, a := range adapters {
		if strings.EqualFold(a.GUID, cfg.NetworkAdapter) {
			foundSaved = true
		}
		out = append(out, a)
	}
	if !foundSaved {
		name := cfg.NetworkAdapterName
		if name == "" {
			name = cfg.NetworkAdapter
		}
		out = append(out, network.AdapterInfo{
			GUID:      cfg.NetworkAdapter,
			Alias:     name,
			Connected: false,
		})
	}
	return out
}

func (w *SettingsWindow) scrollAdapterPickerByDelta(delta float64) {
	maxScroll := float64(fontPickerMaxScroll(w.adapterPickerTotal, w.adapterPickerVisible))
	if maxScroll <= 0 {
		w.adapterPickerScroll = 0
		w.adapterScrollAnim.snap(0)
		return
	}
	target := w.adapterScrollAnim.target + delta
	prevTarget := w.adapterScrollAnim.target
	w.adapterScrollAnim.setTarget(target, maxScroll, w.isVisible())
	w.adapterPickerScroll = int(math.Round(w.adapterScrollAnim.target))
	if w.adapterScrollAnim.target != prevTarget {
		w.hoveredAdapterIdx = -1
	}
	if w.adapterScrollAnim.animating {
		w.startAnimTimer()
	}
	w.invalidate()
}

func (w *SettingsWindow) stepAdapterPickerScroll(delta int) {
	w.scrollAdapterPickerByDelta(float64(delta))
}

func computeStablePopoverPlacement(
	trigger rect,
	popW, popH, winW, winH, marginX, padY, gap int32,
	sideLocked bool, openAbove bool,
) (popX, popY int32, resolvedAbove bool, availH int32) {
	popX = trigger.Left
	if popX+popW > winW-marginX {
		popX = winW - marginX - popW
	}
	if popX < marginX {
		popX = marginX
	}

	belowSpace := winH - padY - (trigger.Bottom + gap)
	aboveSpace := (trigger.Top - gap) - padY
	if !sideLocked {
		switch {
		case belowSpace >= popH:
			resolvedAbove = false
		case aboveSpace >= popH:
			resolvedAbove = true
		default:
			resolvedAbove = aboveSpace > belowSpace
		}
	} else {
		resolvedAbove = openAbove
	}

	if resolvedAbove {
		availH = aboveSpace
		if availH < popH && availH > 0 {
			popH = availH
		}
		popY = trigger.Top - gap - popH
	} else {
		availH = belowSpace
		if availH < popH && availH > 0 {
			popH = availH
		}
		popY = trigger.Bottom + gap
	}
	if popY+popH > winH-padY {
		popY = winH - padY - popH
	}
	if popY < padY {
		popY = padY
	}
	return popX, popY, resolvedAbove, popH
}

func (w *SettingsWindow) appendPopoverRowControl(c uiControl, clip rect) {
	if clip.Empty() || c.bounds.Bottom <= clip.Top || c.bounds.Top >= clip.Bottom ||
		c.bounds.Right <= clip.Left || c.bounds.Left >= clip.Right {
		return
	}
	if c.bounds.Top < clip.Top {
		c.bounds.Top = clip.Top
	}
	if c.bounds.Bottom > clip.Bottom {
		c.bounds.Bottom = clip.Bottom
	}
	w.controls = append(w.controls, c)
}

type valueAnimSpec struct {
	anim        config.ValueAnimation
	label       string
	description string
}

func allValueAnimSpecs() []valueAnimSpec {
	return []valueAnimSpec{
		{anim: config.ValueAnimOff, label: "Off (Instant)", description: "Instant updates with zero animation overhead (default)"},
		{anim: config.ValueAnimFade, label: "Crossfade", description: "Smooth overlapping dissolve between old and new values"},
		{anim: config.ValueAnimSlideUp, label: "Slide Up", description: "Old value rises out while the new value glides up"},
		{anim: config.ValueAnimSlideDown, label: "Slide Down", description: "Old value drops out while the new value glides down"},
		{anim: config.ValueAnimSmart, label: "Smart Flip", description: "Slides up when speed rises and down when speed drops"},
		{anim: config.ValueAnimRoll, label: "Count Roll", description: "Smoothly counts up or down between speed readings"},
		{anim: config.ValueAnimWave, label: "Wave Reveal", description: "Sweeps left-to-right with a soft accent shimmer"},
		{anim: config.ValueAnimCascade, label: "Digit Ripple", description: "Changed digits glide in sequentially left-to-right"},
		{anim: config.ValueAnimShutter, label: "Split Shutter", description: "Parts from center to reveal the updated reading"},
		{anim: config.ValueAnimGlow, label: "Glow Pulse", description: "Crossfades with a soft luminous color pulse"},
		{anim: config.ValueAnimScramble, label: "Scramble", description: "Briefly cycles changed digits before locking on"},
	}
}

func valueAnimDisplayLabel(anim config.ValueAnimation) string {
	norm := config.NormalizeValueAnimation(anim)
	for _, spec := range allValueAnimSpecs() {
		if spec.anim == norm {
			return spec.label
		}
	}
	return "Off (Instant)"
}

func formatAdvancedUnitSummary(cfg config.Config) string {
	parts := make([]string, 0, 5)
	if cfg.SpeedScale != config.ScaleAuto {
		parts = append(parts, unitTierLabel(cfg.SpeedUnit, cfg.SpeedScale))
	}
	switch cfg.SpeedDecimals {
	case config.Decimals0:
		parts = append(parts, "0")
	case config.Decimals1:
		parts = append(parts, "0.1")
	case config.Decimals2:
		parts = append(parts, "0.12")
	}
	if rate := config.NormalizeSampleRateSec(cfg.SampleRateSec); rate != config.DefaultSampleRateSec {
		parts = append(parts, fmt.Sprintf("%ds", rate))
	}
	if anim := config.NormalizeValueAnimation(cfg.ValueAnimation); anim != config.ValueAnimOff {
		parts = append(parts, valueAnimDisplayLabel(anim))
	}
	if cfg.NetworkAdapter != "" {
		parts = append(parts, shortAdapterBadgeLabel(cfg))
	}
	if len(parts) == 0 {
		return "Auto"
	}
	return strings.Join(parts, ", ")
}

func formatSpacingLabel(val int) string {
	if val < 0 {
		return "Auto"
	}
	return fmt.Sprintf("%d px", val)
}

func fitTextToWidth(gfx, font, strFmt uintptr, text string, maxW float32) string {
	if text == "" || maxW <= 0 || gfx == 0 || font == 0 || strFmt == 0 {
		return text
	}
	if w, _ := gpMeasureString(gfx, font, strFmt, text); w <= maxW {
		return text
	}
	runes := []rune(text)
	lo, hi := 0, len(runes)
	best := "..."
	for lo <= hi {
		mid := (lo + hi) / 2
		cand := string(runes[:mid]) + "..."
		w, _ := gpMeasureString(gfx, font, strFmt, cand)
		if w <= maxW {
			best = cand
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return best
}

func sliderValueFromX(b rect, knobR int32, minVal, maxVal int, x int32) int {
	if maxVal <= minVal {
		return minVal
	}
	left := b.Left + knobR
	right := b.Right - knobR
	if right <= left {
		return minVal
	}
	t := float64(x-left) / float64(right-left)
	if t <= 0 {
		return minVal
	}
	if t >= 1 {
		return maxVal
	}
	return minVal + int(math.Round(t*float64(maxVal-minVal)))
}

func sliderThumbX(b rect, knobR int32, minVal, maxVal, val int) int32 {
	left := b.Left + knobR
	right := b.Right - knobR
	if right <= left || maxVal <= minVal {
		return left
	}
	t := float64(val-minVal) / float64(maxVal-minVal)
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return left + int32(math.Round(t*float64(right-left)))
}

func (w *SettingsWindow) appendControlInView(c uiControl, clip *rect) {
	if clip != nil && !clip.Empty() {
		if c.bounds.Bottom <= clip.Top || c.bounds.Top >= clip.Bottom ||
			c.bounds.Right <= clip.Left || c.bounds.Left >= clip.Right {
			return
		}
		if c.bounds.Top < clip.Top {
			c.bounds.Top = clip.Top
		}
		if c.bounds.Bottom > clip.Bottom {
			c.bounds.Bottom = clip.Bottom
		}
	}
	w.controls = append(w.controls, c)
}

func drawSliderControl(
	gfx uintptr,
	bounds rect,
	dpi uint32,
	minVal, maxVal, val int,
	dimmedAuto, disabled, highlighted bool,
	pal dashboardPalette,
	bTrack, bCyan, bKnob uintptr,
) {
	s := func(px int32) int32 { return scaleDPIInt(px, dpi) }
	knobR := s(9)
	cy := bounds.Top + bounds.Height()/2
	trackH := s(6)
	if trackH < 4 {
		trackH = 4
	}
	trackLeft := bounds.Left + knobR
	trackRight := bounds.Right - knobR
	trackW := trackRight - trackLeft
	if trackW < 8 {
		return
	}

	gpFillRoundedRect(gfx, bTrack, trackLeft, cy-trackH/2, trackW, trackH, trackH/2)

	if disabled {
		thumbX := sliderThumbX(bounds, knobR, minVal, maxVal, val)
		outerD := s(14)
		if bDis, err := gpCreateSolidBrush(scaleARGBAlpha(pal.textMuted, 0.35)); err == nil {
			_, _, _ = procGdipFillEllipseI.Call(gfx, bDis, uintptr(thumbX-outerD/2), uintptr(cy-outerD/2), uintptr(outerD), uintptr(outerD))
			_, _, _ = procGdipDeleteBrush.Call(bDis)
		}
		return
	}

	thumbX := sliderThumbX(bounds, knobR, minVal, maxVal, val)
	fillW := thumbX - trackLeft
	if fillW > 0 {
		if dimmedAuto {
			if bSoft, err := gpCreateSolidBrush(scaleARGBAlpha(pal.brandCyan, 0.45)); err == nil {
				gpFillRoundedRect(gfx, bSoft, trackLeft, cy-trackH/2, fillW, trackH, trackH/2)
				_, _, _ = procGdipDeleteBrush.Call(bSoft)
			}
		} else {
			gpFillRoundedRect(gfx, bCyan, trackLeft, cy-trackH/2, fillW, trackH, trackH/2)
		}
	}

	if highlighted {
		haloD := s(22)
		if bHalo, err := gpCreateSolidBrush(scaleARGBAlpha(pal.brandCyan, 0.24)); err == nil {
			_, _, _ = procGdipFillEllipseI.Call(
				gfx, bHalo,
				uintptr(thumbX-haloD/2), uintptr(cy-haloD/2),
				uintptr(haloD), uintptr(haloD),
			)
			_, _, _ = procGdipDeleteBrush.Call(bHalo)
		}
	}

	outerD := s(16)
	innerD := s(10)
	_, _, _ = procGdipFillEllipseI.Call(
		gfx, bCyan,
		uintptr(thumbX-outerD/2), uintptr(cy-outerD/2),
		uintptr(outerD), uintptr(outerD),
	)
	_, _, _ = procGdipFillEllipseI.Call(
		gfx, bKnob,
		uintptr(thumbX-innerD/2), uintptr(cy-innerD/2),
		uintptr(innerD), uintptr(innerD),
	)
}

func (w *SettingsWindow) previewSurfaceIsLight(dashboardIsLight bool) bool {
	switch w.previewBgOverride {
	case 1:
		return false
	case 2:
		return true
	default:
		if w.app != nil && w.app.hostHWND != 0 {
			return w.app.isLightTheme
		}
		return dashboardIsLight
	}
}

// drawCustomizePreviewCard renders ONLY the styled widget centered inside its chosen
// light or dark background surface without chrome from the rest of the Windows taskbar.
func (w *SettingsWindow) drawCustomizePreviewCard(
	gfx uintptr,
	pal dashboardPalette,
	dpi uint32,
	marginX, cardY, cardW, cardH int32,
	cfg config.Config,
	bBorder, bPill, bPillHover, bCyan, bText, bMuted, bAccentTxt, fmtNear, fmtCenter, fmtTypo uintptr,
) {
	s := func(px int32) int32 { return scaleDPIInt(px, dpi) }
	gpDrawString(gfx, w.fontCaps, fmtNear, bMuted, "LIVE PREVIEW", gpRectF{
		X: float32(marginX + s(16)), Y: float32(cardY + s(10)), Width: float32(s(128)), Height: float32(s(22)),
	})

	prevLight := w.previewSurfaceIsLight(pal.isLight)
	drawBGCheck := func(rightX int32, act controlAction, lbl string, checked bool) int32 {
		twF, _ := gpMeasureString(gfx, w.fontSmall, fmtTypo, lbl)
		tw := int32(math.Ceil(float64(twF)))
		boxSz := s(16)
		gap := s(7)
		leftX := rightX - (boxSz + gap + tw)
		ctrlRect := rect{Left: leftX - s(4), Top: cardY + s(7), Right: rightX + s(4), Bottom: cardY + s(32)}
		w.controls = append(w.controls, uiControl{action: act, bounds: ctrlRect, label: lbl, selected: checked})

		boxX := leftX
		boxY := cardY + s(19) - boxSz/2
		rad := s(4)
		if checked {
			gpFillRoundedRect(gfx, bCyan, boxX, boxY, boxSz, boxSz, rad)
			gpFillScaledPolygon(gfx, bAccentTxt, checkMarkGlyphPoly, 100, boxX+s(2), boxY+s(2), boxSz-s(4), boxSz-s(4))
		} else {
			boxCol := w.mixButtonFill(pal.pillBG, pal.pillHoverBG, pal.isLight, act, "")
			gpFillRoundedRect(gfx, bBorder, boxX, boxY, boxSz, boxSz, rad)
			if br, err := gpCreateSolidBrush(boxCol); err == nil {
				gpFillRoundedRect(gfx, br, boxX+1, boxY+1, boxSz-2, boxSz-2, rad-1)
				_, _, _ = procGdipDeleteBrush.Call(br)
			} else {
				gpFillRoundedRect(gfx, bPill, boxX+1, boxY+1, boxSz-2, boxSz-2, rad-1)
			}
		}
		txtBr := bMuted
		if checked || w.hoveredAct == act {
			txtBr = bText
		}
		gpDrawString(gfx, w.fontSmall, fmtTypo, txtBr, lbl, gpRectF{
			X: float32(boxX + boxSz + gap), Y: float32(cardY + s(9)), Width: float32(tw + s(4)), Height: float32(s(20)),
		})
		return leftX - s(16)
	}
	nextRight := drawBGCheck(marginX+cardW-s(16), actPreviewLightBg, "Show on Light BG", prevLight)
	_ = drawBGCheck(nextRight, actPreviewDarkBg, "Show on Dark BG", !prevLight)
	_ = fmtCenter

	stageX := marginX + s(16)
	stageY := cardY + s(38)
	stageW := cardW - s(32)
	stageH := cardH - s(50)

	stageBG := uint32(0xFF171E2C)
	stageBorder := uint32(0xFF28344A)
	emptyTextARGB := uint32(0x99CBD5E1)
	if prevLight {
		stageBG = 0xFFE9EFF6
		stageBorder = 0xFFCBD5E1
		emptyTextARGB = 0x99334155
	}
	if bSB, err := gpCreateSolidBrush(stageBorder); err == nil {
		gpFillRoundedRect(gfx, bSB, stageX, stageY, stageW, stageH, s(12))
		_, _, _ = procGdipDeleteBrush.Call(bSB)
	}
	if bS, err := gpCreateSolidBrush(stageBG); err == nil {
		gpFillRoundedRect(gfx, bS, stageX+1, stageY+1, stageW-2, stageH-2, s(11))
		_, _, _ = procGdipDeleteBrush.Call(bS)
	}

	if cfg.DisplayMode == config.ModeHide {
		if bMsg, err := gpCreateSolidBrush(emptyTextARGB); err == nil {
			gpDrawString(gfx, w.fontSmall, fmtCenter, bMsg, "Widget hidden on taskbar", gpRectF{
				X: float32(stageX), Y: float32(stageY), Width: float32(stageW), Height: float32(stageH),
			})
			_, _, _ = procGdipDeleteBrush.Call(bMsg)
		}
		return
	}

	screenDC, _, _ := procGetDC.Call(0)
	if screenDC != 0 {
		defer procReleaseDC.Call(0, screenDC)
	}

	isInline := cfg.Layout == config.LayoutInline && cfg.DisplayMode == config.ModeBoth
	isCompact := cfg.Layout == config.LayoutCompact

	basePt := 13
	if isCompact && cfg.DisplayMode == config.ModeBoth {
		basePt = 11
	} else if isInline || cfg.DisplayMode != config.ModeBoth {
		basePt = 16
	}
	if cfg.FontSize > 0 {
		basePt = cfg.FontSize
		if isInline || cfg.DisplayMode != config.ModeBoth {
			basePt += 2
		} else if isCompact {
			basePt -= 2
			if basePt < 9 {
				basePt = 9
			}
		}
	}
	fontPx := scaleDPIInt(int32(basePt), dpi)
	rowH := fontPx + scaleDPIInt(3, dpi)
	rowGap := int32(1)
	if isCompact {
		rowGap = 0
	}
	if isInline || cfg.DisplayMode != config.ModeBoth {
		rowH = fontPx + scaleDPIInt(8, dpi)
		rowGap = 0
	}
	if cfg.ItemSpacing >= 0 && cfg.DisplayMode == config.ModeBoth && !isInline {
		rowGap = scaleDPIInt(int32(cfg.ItemSpacing), dpi)
	}

	maxContentH := stageH - s(8)
	if !isInline && cfg.DisplayMode == config.ModeBoth {
		totalH := rowH*2 + rowGap + s(4)
		if totalH > maxContentH && maxContentH > s(24) {
			if rowGap > maxContentH/3 {
				rowGap = maxContentH / 3
			}
			scaleF := float64(maxContentH-s(4)-rowGap) / float64(rowH*2)
			fontPx = int32(math.Floor(float64(fontPx) * scaleF))
			if fontPx < s(9) {
				fontPx = s(9)
			}
			rowH = fontPx + s(2)
		}
	} else if rowH > maxContentH {
		fontPx = maxContentH - s(4)
		if fontPx < s(10) {
			fontPx = s(10)
		}
		rowH = maxContentH
	}

	fontFace, fontWeight := ResolveOverlayFontSpec(cfg.FontFamily, cfg.FontWeight)
	prevFont, fErr := gpCreateFontPxStyled(screenDC, fontFace, fontPx, fontWeight, cfg.FontItalic)
	if fErr != nil || prevFont == 0 {
		prevFont, _ = gpCreateFontPxStyled(screenDC, "Segoe UI", fontPx, fontWeight, cfg.FontItalic)
	}
	if prevFont == 0 {
		return
	}
	defer procGdipDeleteFont.Call(prevFont)

	dlBps := 24_800_000.0
	ulBps := 6_400_000.0
	if w.app != nil && (w.app.currentSample.DownloadBytesPerSec > 0 || w.app.currentSample.UploadBytesPerSec > 0) {
		dlBps = w.app.currentSample.DownloadBytesPerSec
		ulBps = w.app.currentSample.UploadBytesPerSec
	}
	dlRate := w.app.formatRate(dlBps)
	ulRate := w.app.formatRate(ulBps)
	prevDlBps, prevUlBps := dlBps, ulBps
	prevDlRate, prevUlRate := dlRate, ulRate
	previewAnimating := w.previewAnimActive &&
		w.previewAnimType != config.ValueAnimOff &&
		w.previewAnimType == config.NormalizeValueAnimation(cfg.ValueAnimation) &&
		w.previewLastScale == cfg.SpeedScale &&
		w.previewLastDec == cfg.SpeedDecimals &&
		w.previewLastUnit == cfg.SpeedUnit
	if previewAnimating {
		dlBps, ulBps = w.previewNextDnBps, w.previewNextUpBps
		dlRate, ulRate = w.previewNextDnFmt, w.previewNextUpFmt
		prevDlBps, prevUlBps = w.previewPrevDnBps, w.previewPrevUpBps
		prevDlRate, prevUlRate = w.previewPrevDnFmt, w.previewPrevUpFmt
	}

	padX := s(8)
	iconGap := s(2)
	inlineGap := s(12)
	if isCompact || cfg.WidgetPadding == config.PaddingTight {
		iconGap = s(1)
	}
	if isCompact {
		padX = s(6)
	}
	if cfg.WidgetPadding == config.PaddingTight {
		padX = s(4)
	} else if cfg.WidgetPadding == config.PaddingWide {
		padX = s(12)
		if !isCompact {
			iconGap = s(3)
		}
	}
	if cfg.LabelGap >= 0 {
		iconGap = scaleDPIInt(int32(cfg.LabelGap), dpi)
	}
	if cfg.ItemSpacing >= 0 && isInline {
		inlineGap = scaleDPIInt(int32(cfg.ItemSpacing), dpi)
	}

	iconSz := fontPx + s(1)
	if iconSz > rowH {
		iconSz = rowH
	}
	arrowTrim := cachedArrowTrimMetrics(cfg.ArrowStyle, iconSz)

	fmtPrev, _ := gpCreateTypographicStringFormat(gpStringAlignmentNear, gpStringAlignmentCenter)
	if fmtPrev == 0 {
		return
	}
	defer procGdipDeleteStringFormat.Call(fmtPrev)

	measureItem := func(isUpload bool, text string) (indW, txtW int32) {
		twF, _ := gpMeasureString(gfx, prevFont, fmtPrev, text)
		txtW = int32(math.Ceil(float64(twF))) + s(2)
		switch cfg.LabelStyle {
		case config.LabelUD:
			lbl := "D"
			if isUpload {
				lbl = "U"
			}
			iwF, _ := gpMeasureString(gfx, prevFont, fmtPrev, lbl)
			indW = int32(math.Ceil(float64(iwF))) + s(1)
		case config.LabelWords:
			iwF, _ := gpMeasureString(gfx, prevFont, fmtPrev, "Down")
			indW = int32(math.Ceil(float64(iwF))) + s(1)
		default:
			indW = arrowTrim.tightW
			if indW <= 0 {
				indW = iconSz
			}
		}
		return indW, txtW
	}

	dlText := dlRate.Value + " " + dlRate.Unit
	ulText := ulRate.Value + " " + ulRate.Unit
	dlIndW, dlTxtW := measureItem(false, dlText)
	ulIndW, ulTxtW := measureItem(true, ulText)
	if previewAnimating {
		if _, wPrev := measureItem(false, prevDlRate.Value+" "+prevDlRate.Unit); wPrev > dlTxtW {
			dlTxtW = wPrev
		}
		if _, wPrev := measureItem(true, prevUlRate.Value+" "+prevUlRate.Unit); wPrev > ulTxtW {
			ulTxtW = wPrev
		}
	}
	indColW := dlIndW
	if ulIndW > indColW {
		indColW = ulIndW
	}
	valColW := dlTxtW
	if ulTxtW > valColW {
		valColW = ulTxtW
	}
	spaceWF, _ := gpMeasureString(gfx, prevFont, fmtPrev, " ")
	prevUnitGap := int32(math.Ceil(float64(spaceWF)))
	if prevUnitGap < s(2) {
		prevUnitGap = s(2)
	}
	itemW := indColW + iconGap + valColW

	widgetW := padX*2 + itemW
	widgetH := rowH + s(6)
	if isInline {
		widgetW = padX*2 + itemW*2 + inlineGap
	} else if cfg.DisplayMode == config.ModeBoth {
		widgetH = rowH*2 + rowGap + s(6)
	}
	if widgetH > stageH-s(4) {
		widgetH = stageH - s(4)
	}
	if widgetW > stageW-s(8) {
		widgetW = stageW - s(8)
	}

	wx := stageX + (stageW-widgetW)/2
	wy := stageY + (stageH-widgetH)/2

	prevColors := ApplyWidgetAppearanceColorsEx(
		ColorsForTheme(prevLight),
		cfg.WidgetStyle,
		cfg.WidgetColor,
		cfg.DownloadColor,
		cfg.UploadColor,
		cfg.ColorTarget,
		cfg.WidgetOpacity,
		false,
	)

	if cfg.WidgetStyle == config.StylePill {
		if bPB, err := gpCreateSolidBrush(prevColors.HoverBorderARGB); err == nil {
			gpFillRoundedRect(gfx, bPB, wx, wy, widgetW, widgetH, s(6))
			_, _, _ = procGdipDeleteBrush.Call(bPB)
		}
		if bPF, err := gpCreateSolidBrush(scaleARGBAlpha(prevColors.HoverFillARGB, 0.72)); err == nil {
			gpFillRoundedRect(gfx, bPF, wx+1, wy+1, widgetW-2, widgetH-2, s(5))
			_, _, _ = procGdipDeleteBrush.Call(bPF)
		}
	}

	upAsset, downAsset := PhosphorArrowAssetPaths(cfg.ArrowStyle)
	upBmp, _, _ := RasterizeSVGToBitmap(upAsset, iconSz, iconSz, prevColors.UpARGB)
	if upBmp != 0 {
		defer procGdipDisposeImage.Call(upBmp)
	}
	downBmp, _, _ := RasterizeSVGToBitmap(downAsset, iconSz, iconSz, prevColors.DownARGB)
	if downBmp != 0 {
		defer procGdipDisposeImage.Call(downBmp)
	}

	bPrevDownVal, _ := gpCreateSolidBrush(prevColors.DownValueARGB)
	bPrevUpVal, _ := gpCreateSolidBrush(prevColors.UpValueARGB)
	bPrevDownInd, _ := gpCreateSolidBrush(prevColors.DownARGB)
	bPrevUpInd, _ := gpCreateSolidBrush(prevColors.UpARGB)
	defer func() {
		for _, br := range []uintptr{bPrevDownVal, bPrevUpVal, bPrevDownInd, bPrevUpInd} {
			if br != 0 {
				_, _, _ = procGdipDeleteBrush.Call(br)
			}
		}
	}()

	drawItem := func(ix, iy int32, isUpload bool, prevSpeed, speed network.FormattedSpeed, prevBps, nextBps float64) {
		indBrush := bPrevDownInd
		valBrush := bPrevDownVal
		bmp := downBmp
		wordLbl := "Down"
		udLbl := "D"
		baseARGB := prevColors.DownValueARGB
		indARGB := prevColors.DownARGB
		if isUpload {
			indBrush = bPrevUpInd
			valBrush = bPrevUpVal
			bmp = upBmp
			wordLbl = "Up"
			udLbl = "U"
			baseARGB = prevColors.UpValueARGB
			indARGB = prevColors.UpARGB
		}
		if baseARGB == 0 {
			baseARGB = prevColors.TextARGB
		}
		if cfg.LabelStyle == config.LabelArrows && bmp != 0 {
			iyBox := iy + (rowH-iconSz)/2
			trimL := arrowTrim.downTrimL
			visW := arrowTrim.downVisW
			if isUpload {
				trimL = arrowTrim.upTrimL
				visW = arrowTrim.upVisW
			}
			ixBox := ix - trimL + (indColW-visW)/2
			_, _, _ = procGdipDrawImageRectI.Call(gfx, bmp, uintptr(ixBox), uintptr(iyBox), uintptr(iconSz), uintptr(iconSz))
		} else {
			lbl := wordLbl
			if cfg.LabelStyle == config.LabelUD {
				lbl = udLbl
			}
			gpDrawString(gfx, prevFont, fmtPrev, indBrush, lbl, gpRectF{
				X: float32(ix), Y: float32(iy), Width: float32(indColW + s(2)), Height: float32(rowH),
			})
		}
		valX := float32(ix + indColW + iconGap)
		rowF := float32(iy)
		rowHF := float32(rowH)
		ctx := valueTransitionCtx{
			anim:       w.previewAnimType,
			u:          w.previewAnimPos,
			font:       prevFont,
			fmtNear:    fmtPrev,
			fmtCenter:  fmtCenter,
			rowHeight:  rowH,
			itemWidth:  indColW + iconGap + valColW,
			valueWidth: valColW,
			unitGap:    prevUnitGap,
			unitWidth:  s(40),
			accentARGB: valueAnimFallbackAccent(isUpload, prevLight, indARGB, baseARGB),
			formatRate: w.app.formatRate,
			clipRight:  stageX + stageW - s(4),
		}
		if !previewAnimating || prevSpeed == speed {
			measW := float32(0)
			if mw, _ := gpMeasureString(gfx, prevFont, fmtPrev, speed.Value); mw > 0 {
				measW = float32(math.Ceil(float64(mw)))
			}
			gpDrawString(gfx, prevFont, fmtPrev, valBrush, speed.Value, gpRectF{
				X: valX, Y: rowF, Width: float32(valColW + s(4)), Height: rowHF,
			})
			drawUnitOnly(gfx, ctx, ix, valX, iy, rowF, rowHF, speed.Unit, measW, valBrush)
			return
		}
		drawAnimatedSpeedValue(gfx, ctx, ix, valX, iy, rowF, rowHF, prevSpeed, speed, prevBps, nextBps, baseARGB, valBrush)
	}

	stageClip := rect{Left: stageX + 2, Top: stageY + 2, Right: stageX + stageW - 2, Bottom: stageY + stageH - 2}
	if !stageClip.Empty() {
		gpSetClipRect(gfx, stageClip)
	}
	switch cfg.DisplayMode {
	case config.ModeDownload:
		drawItem(wx+padX, wy+(widgetH-rowH)/2, false, prevDlRate, dlRate, prevDlBps, dlBps)
	case config.ModeUpload:
		drawItem(wx+padX, wy+(widgetH-rowH)/2, true, prevUlRate, ulRate, prevUlBps, ulBps)
	default:
		switch {
		case isInline:
			ry := wy + (widgetH-rowH)/2
			drawItem(wx+padX, ry, true, prevUlRate, ulRate, prevUlBps, ulBps)
			drawItem(wx+padX+itemW+inlineGap, ry, false, prevDlRate, dlRate, prevDlBps, dlBps)
		case cfg.Layout == config.LayoutStackedDown:
			topY := wy + (widgetH-(rowH*2+rowGap))/2
			drawItem(wx+padX, topY, false, prevDlRate, dlRate, prevDlBps, dlBps)
			drawItem(wx+padX, topY+rowH+rowGap, true, prevUlRate, ulRate, prevUlBps, ulBps)
		default:
			topY := wy + (widgetH-(rowH*2+rowGap))/2
			drawItem(wx+padX, topY, true, prevUlRate, ulRate, prevUlBps, ulBps)
			drawItem(wx+padX, topY+rowH+rowGap, false, prevDlRate, dlRate, prevDlBps, dlBps)
		}
	}
	if !stageClip.Empty() {
		gpResetClip(gfx)
	}
}

func (w *SettingsWindow) drawCustomizeScrollableContent(
	gfx uintptr,
	pal dashboardPalette,
	dpi uint32,
	marginX, cardW, startY int32,
	scrollClip rect,
	cfg config.Config,
	bBorder, bCard, bPill, bPillHover, bCyan, bTrack, bSwitchOff, bKnob, bText, bMuted, bAccentTxt, fmtNear, fmtCenter, fmtTypo uintptr,
) int32 {
	s := func(px int32) int32 { return scaleDPIInt(px, dpi) }
	drawCard := func(x, y, cw, ch, r int32) {
		gpFillRoundedRect(gfx, bBorder, x, y, cw, ch, r)
		gpFillRoundedRect(gfx, bCard, x+1, y+1, cw-2, ch-2, r-1)
	}
	drawPillInView := func(c uiControl, disabled bool) {
		r := c.bounds.Height() / 2
		if !disabled {
			w.appendControlInView(c, &scrollClip)
		}
		txtBrush := bText
		dy := int32(0)
		if disabled {
			txtBrush = bMuted
			gpFillRoundedRect(gfx, bPill, c.bounds.Left, c.bounds.Top, c.bounds.Width(), c.bounds.Height(), r)
		} else if c.selected {
			dy = w.fillAnimatedRoundedRect(gfx, bCyan, pal.brandCyan, pal.brandCyan, pal.isLight, c.action, c.dataStr, dpi, c.bounds.Left, c.bounds.Top, c.bounds.Width(), c.bounds.Height(), r)
			txtBrush = bAccentTxt
		} else {
			dy = w.fillAnimatedRoundedRect(gfx, bPill, pal.pillBG, pal.pillHoverBG, pal.isLight, c.action, c.dataStr, dpi, c.bounds.Left, c.bounds.Top, c.bounds.Width(), c.bounds.Height(), r)
		}
		gpDrawString(gfx, w.fontSmall, fmtCenter, txtBrush, fitTextToWidth(gfx, w.fontSmall, fmtTypo, c.label, float32(c.bounds.Width()-s(10))), gpRectF{
			X: float32(c.bounds.Left), Y: float32(c.bounds.Top + dy),
			Width: float32(c.bounds.Width()), Height: float32(c.bounds.Height()),
		})
	}

	labelColW := s(86)
	ctrlX := marginX + s(16) + labelColW
	ctrlW := cardW - s(32) - labelColW
	rowH := s(36)
	rowStep := s(48)

	drawRowLabel := func(y int32, title string, disabled bool) {
		br := bMuted
		if disabled {
			if bDim, err := gpCreateSolidBrush(scaleARGBAlpha(pal.textMuted, 0.5)); err == nil {
				gpDrawString(gfx, w.fontSmall, fmtNear, bDim, title, gpRectF{
					X: float32(marginX + s(16)), Y: float32(y), Width: float32(labelColW - s(4)), Height: float32(rowH),
				})
				_, _, _ = procGdipDeleteBrush.Call(bDim)
				return
			}
		}
		gpDrawString(gfx, w.fontSmall, fmtNear, br, title, gpRectF{
			X: float32(marginX + s(16)), Y: float32(y), Width: float32(labelColW - s(4)), Height: float32(rowH),
		})
	}
	drawEqualPillsRow := func(y int32, title string, disabled bool, items []uiControl) {
		drawRowLabel(y, title, disabled)
		gap := s(8)
		n := int32(len(items))
		pw := (ctrlW - gap*(n-1)) / n
		cur := ctrlX
		for i := range items {
			cw := pw
			if i == len(items)-1 {
				cw = ctrlX + ctrlW - cur
			}
			items[i].bounds = rect{Left: cur, Top: y, Right: cur + cw, Bottom: y + rowH}
			drawPillInView(items[i], disabled)
			cur += cw + gap
		}
	}

	drawDropdownTrigger := func(act controlAction, bounds rect, open bool, text string, previewUp, previewDown uintptr) rect {
		ctrl := uiControl{action: act, bounds: bounds, label: text}
		w.appendControlInView(ctrl, &scrollClip)
		if open {
			gpFillRoundedRect(gfx, bCyan, bounds.Left, bounds.Top, bounds.Width(), bounds.Height(), rowH/2)
			gpFillRoundedRect(gfx, bCard, bounds.Left+1, bounds.Top+1, bounds.Width()-2, bounds.Height()-2, rowH/2-1)
		} else if w.hoveredAct == act {
			gpFillRoundedRect(gfx, bPillHover, bounds.Left, bounds.Top, bounds.Width(), bounds.Height(), rowH/2)
		} else {
			gpFillRoundedRect(gfx, bPill, bounds.Left, bounds.Top, bounds.Width(), bounds.Height(), rowH/2)
		}
		tx := bounds.Left + s(14)
		if previewDown != 0 && previewUp != 0 {
			isz := s(14)
			iy := bounds.Top + (rowH-isz)/2
			_, _, _ = procGdipDrawImageRectI.Call(gfx, previewDown, uintptr(tx), uintptr(iy), uintptr(isz), uintptr(isz))
			_, _, _ = procGdipDrawImageRectI.Call(gfx, previewUp, uintptr(tx+isz+s(3)), uintptr(iy), uintptr(isz), uintptr(isz))
			tx += isz*2 + s(10)
		}
		chevW := s(10)
		chevH := s(6)
		chevX := bounds.Right - s(13) - chevW
		chevY := bounds.Top + (rowH-chevH)/2
		chevBr := bMuted
		if open {
			chevBr = bCyan
		}
		gpFillScaledPolygon(gfx, chevBr, downChevronGlyphPoly, 100, chevX, chevY, chevW, chevH)
		maxTW := float32(chevX - tx - s(8))
		gpDrawString(gfx, w.fontSmall, fmtNear, bText, fitTextToWidth(gfx, w.fontSmall, fmtTypo, text, maxTW), gpRectF{
			X: float32(tx), Y: float32(bounds.Top), Width: maxTW, Height: float32(rowH),
		})
		return bounds
	}

	curY := startY

	// Card 1: Display, Layout, Label (Phosphor icon dropdown), Unit, collapsible Advanced options
	advP := w.advancedAnimProgress()
	advSubH := s(240)
	advExtraH := int32(math.Round(float64(advSubH) * advP))
	c1H := s(272) + advExtraH
	drawCard(marginX, curY, cardW, c1H, s(16))
	gpDrawString(gfx, w.fontCaps, fmtNear, bMuted, "CONTENT & LAYOUT", gpRectF{
		X: float32(marginX + s(16)), Y: float32(curY + s(10)), Width: float32(s(180)), Height: float32(s(16)),
	})
	y := curY + s(32)

	drawEqualPillsRow(y, "Show", false, []uiControl{
		{action: actModeBoth, label: "Both", selected: cfg.DisplayMode == config.ModeBoth},
		{action: actModeDownload, label: "Download", selected: cfg.DisplayMode == config.ModeDownload},
		{action: actModeUpload, label: "Upload", selected: cfg.DisplayMode == config.ModeUpload},
		{action: actModeHide, label: "Hide", selected: cfg.DisplayMode == config.ModeHide},
	})
	y += rowStep
	drawEqualPillsRow(y, "Layout", false, []uiControl{
		{action: actLayoutStackU, label: "Up / Down", selected: cfg.Layout == config.LayoutStackedUp},
		{action: actLayoutStackD, label: "Down / Up", selected: cfg.Layout == config.LayoutStackedDown},
		{action: actLayoutInline, label: "Inline", selected: cfg.Layout == config.LayoutInline},
		{action: actLayoutCompact, label: "Compact", selected: cfg.Layout == config.LayoutCompact},
	})
	y += rowStep
	drawRowLabel(y, "Label", false)
	var prevUp, prevDown uintptr
	if cfg.LabelStyle == config.LabelArrows {
		for _, pair := range w.labelArrowCache {
			if pair.style == cfg.ArrowStyle {
				prevUp, prevDown = pair.upBmp, pair.downBmp
				break
			}
		}
	}
	w.labelTriggerBounds = drawDropdownTrigger(actLabelDropdown, rect{Left: ctrlX, Top: y, Right: ctrlX + ctrlW, Bottom: y + rowH}, w.labelPickerOpen, formatActiveLabelSummary(cfg), prevUp, prevDown)

	y += rowStep
	drawEqualPillsRow(y, "Unit", false, []uiControl{
		{action: actUnitBytes, label: "Bytes/s (MB/s)", selected: cfg.SpeedUnit == config.UnitBytes},
		{action: actUnitBits, label: "Bits/s (Mbps)", selected: cfg.SpeedUnit == config.UnitBits},
	})

	y += rowStep
	advBarH := rowH
	advR := advBarH / 2
	advBounds := rect{Left: marginX + s(16), Top: y, Right: marginX + cardW - s(16), Bottom: y + advBarH}
	w.appendControlInView(uiControl{
		action:   actCustomizeAdvancedToggle,
		bounds:   advBounds,
		label:    "Advanced",
		selected: w.customizeAdvancedOpen,
	}, &scrollClip)
	advSummary := formatAdvancedUnitSummary(cfg)
	advCustom := cfg.SpeedScale != config.ScaleAuto ||
		cfg.SpeedDecimals != config.DecimalsAuto ||
		cfg.NetworkAdapter != "" ||
		config.NormalizeSampleRateSec(cfg.SampleRateSec) != config.DefaultSampleRateSec ||
		config.NormalizeValueAnimation(cfg.ValueAnimation) != config.ValueAnimOff
	borderMix := advP
	if advCustom && borderMix < 0.5 {
		borderMix = 0.5
	}
	advBorderCol := lerpARGB(pal.cardBorder, pal.brandCyan, borderMix)
	if bAB, err := gpCreateSolidBrush(advBorderCol); err == nil {
		gpFillRoundedRect(gfx, bAB, advBounds.Left, advBounds.Top, advBounds.Width(), advBounds.Height(), advR)
		_, _, _ = procGdipDeleteBrush.Call(bAB)
	}
	advBaseFill := lerpARGB(pal.pillBG, pal.cardBG, advP*0.55)
	advHoverFill := lerpARGB(pal.pillHoverBG, pal.pillBG, advP*0.30)
	advDy := w.fillAnimatedRoundedRect(gfx, bPill, advBaseFill, advHoverFill, pal.isLight, actCustomizeAdvancedToggle, "", dpi, advBounds.Left+1, advBounds.Top+1, advBounds.Width()-2, advBounds.Height()-2, advR-1)

	advTitleBr := bMuted
	if w.customizeAdvancedOpen || advCustom || w.hoveredAct == actCustomizeAdvancedToggle {
		advTitleBr = bText
	}
	gpDrawString(gfx, w.fontSmall, fmtNear, advTitleBr, "Advanced", gpRectF{
		X: float32(advBounds.Left + s(15)), Y: float32(advBounds.Top + advDy), Width: float32(s(120)), Height: float32(advBarH),
	})

	chevSz := s(11)
	chevX := advBounds.Right - s(14) - chevSz
	chevY := advBounds.Top + advDy + (advBarH-chevSz)/2
	chevMix := advP
	if advCustom && chevMix < 0.7 {
		chevMix = 0.7
	}
	chevCol := lerpARGB(pal.textMuted, pal.brandCyan, chevMix)
	if bChev, err := gpCreateSolidBrush(chevCol); err == nil {
		drawRotatingChevron(gfx, bChev, chevX, chevY, chevSz, advP)
		_, _, _ = procGdipDeleteBrush.Call(bChev)
	}

	advSumBr := bMuted
	if advCustom {
		advSumBr = bCyan
	}
	if fmtRight, err := gpCreateTypographicStringFormat(gpStringAlignmentFar, gpStringAlignmentCenter); err == nil && fmtRight != 0 {
		sumRight := chevX - s(8)
		sumLeft := advBounds.Left + s(130)
		sumW := float32(sumRight - sumLeft)
		if sumW > float32(s(24)) {
			gpDrawString(gfx, w.fontCaption, fmtRight, advSumBr, fitTextToWidth(gfx, w.fontCaption, fmtTypo, advSummary, sumW), gpRectF{
				X: float32(sumLeft), Y: float32(advBounds.Top + advDy), Width: sumW, Height: float32(advBarH),
			})
		}
		_, _, _ = procGdipDeleteStringFormat.Call(fmtRight)
	}

	if advP > 0.01 && advExtraH > s(2) {
		subClip := rect{
			Left:   marginX + s(12),
			Top:    advBounds.Bottom + s(1),
			Right:  marginX + cardW - s(12),
			Bottom: advBounds.Bottom + advExtraH,
		}
		if subClip.Left < scrollClip.Left {
			subClip.Left = scrollClip.Left
		}
		if subClip.Top < scrollClip.Top {
			subClip.Top = scrollClip.Top
		}
		if subClip.Right > scrollClip.Right {
			subClip.Right = scrollClip.Right
		}
		if subClip.Bottom > scrollClip.Bottom {
			subClip.Bottom = scrollClip.Bottom
		}
		if !subClip.Empty() {
			gpSetClipRect(gfx, subClip)
			slideY := int32(math.Round(float64(-s(8)) * (1.0 - advP)))
			drawAdvRow := func(ry int32, title string, items []uiControl) {
				if bLbl, err := gpCreateSolidBrush(scaleARGBAlpha(pal.textMuted, advP)); err == nil {
					gpDrawString(gfx, w.fontSmall, fmtNear, bLbl, fitTextToWidth(gfx, w.fontSmall, fmtTypo, title, float32(labelColW-s(4))), gpRectF{
						X: float32(marginX + s(16)), Y: float32(ry), Width: float32(labelColW - s(4)), Height: float32(rowH),
					})
					_, _, _ = procGdipDeleteBrush.Call(bLbl)
				}
				gap := s(8)
				n := int32(len(items))
				pw := (ctrlW - gap*(n-1)) / n
				cur := ctrlX
				for i := range items {
					cw := pw
					if i == len(items)-1 {
						cw = ctrlX + ctrlW - cur
					}
					items[i].bounds = rect{Left: cur, Top: ry, Right: cur + cw, Bottom: ry + rowH}
					if w.customizeAdvancedOpen {
						w.appendControlInView(items[i], &subClip)
					}
					r := rowH / 2
					baseCol := pal.pillBG
					hovCol := pal.pillHoverBG
					txtCol := pal.textPrimary
					if items[i].selected {
						baseCol = pal.brandCyan
						hovCol = pal.brandCyan
						txtCol = pal.accentText
					}
					dy := w.fillAnimatedRoundedRect(gfx, 0, scaleARGBAlpha(baseCol, advP), scaleARGBAlpha(hovCol, advP), pal.isLight, items[i].action, items[i].dataStr, dpi, items[i].bounds.Left, items[i].bounds.Top, items[i].bounds.Width(), items[i].bounds.Height(), r)
					if bTxt, err := gpCreateSolidBrush(scaleARGBAlpha(txtCol, advP)); err == nil {
						gpDrawString(gfx, w.fontSmall, fmtCenter, bTxt, fitTextToWidth(gfx, w.fontSmall, fmtTypo, items[i].label, float32(cw-s(10))), gpRectF{
							X: float32(items[i].bounds.Left), Y: float32(items[i].bounds.Top + dy), Width: float32(cw), Height: float32(rowH),
						})
						_, _, _ = procGdipDeleteBrush.Call(bTxt)
					}
					cur += cw + gap
				}
			}

			ry := advBounds.Bottom + s(12) + slideY
			drawAdvRow(ry, "Lock Unit", []uiControl{
				{action: actScaleAuto, label: "Auto", selected: cfg.SpeedScale == config.ScaleAuto},
				{action: actScaleKilo, label: unitTierLabel(cfg.SpeedUnit, config.ScaleKilo), selected: cfg.SpeedScale == config.ScaleKilo},
				{action: actScaleMega, label: unitTierLabel(cfg.SpeedUnit, config.ScaleMega), selected: cfg.SpeedScale == config.ScaleMega},
				{action: actScaleGiga, label: unitTierLabel(cfg.SpeedUnit, config.ScaleGiga), selected: cfg.SpeedScale == config.ScaleGiga},
			})
			ry += rowStep
			drawAdvRow(ry, "Decimals", []uiControl{
				{action: actDecAuto, label: "Auto", selected: cfg.SpeedDecimals == config.DecimalsAuto},
				{action: actDec0, label: "0", selected: cfg.SpeedDecimals == config.Decimals0},
				{action: actDec1, label: "0.1", selected: cfg.SpeedDecimals == config.Decimals1},
				{action: actDec2, label: "0.12", selected: cfg.SpeedDecimals == config.Decimals2},
			})
			ry += rowStep
			effRate := config.NormalizeSampleRateSec(cfg.SampleRateSec)
			drawAdvRow(ry, "Refresh", []uiControl{
				{action: actSampleRate1, label: "1s", selected: effRate == 1},
				{action: actSampleRate2, label: "2s", selected: effRate == 2},
				{action: actSampleRate3, label: "3s", selected: effRate == 3},
				{action: actSampleRate5, label: "5s", selected: effRate == 5},
			})
			ry += rowStep
			trigR := rowH / 2
			if bLbl, err := gpCreateSolidBrush(scaleARGBAlpha(pal.textMuted, advP)); err == nil {
				gpDrawString(gfx, w.fontSmall, fmtNear, bLbl, fitTextToWidth(gfx, w.fontSmall, fmtTypo, "Animation", float32(labelColW-s(4))), gpRectF{
					X: float32(marginX + s(16)), Y: float32(ry), Width: float32(labelColW - s(4)), Height: float32(rowH),
				})
				_, _, _ = procGdipDeleteBrush.Call(bLbl)
			}
			animTrigRect := rect{Left: ctrlX, Top: ry, Right: ctrlX + ctrlW, Bottom: ry + rowH}
			w.valueAnimTriggerBounds = animTrigRect
			animTrigText := valueAnimDisplayLabel(cfg.ValueAnimation)
			if w.customizeAdvancedOpen {
				w.appendControlInView(uiControl{
					action: actValueAnimDropdown,
					bounds: animTrigRect,
					label:  animTrigText,
				}, &subClip)
			}
			animTrigBase := pal.pillBG
			animTrigHov := pal.pillHoverBG
			animTrigBorder := pal.cardBorder
			if w.valueAnimPickerOpen {
				animTrigBase = pal.cardBG
				animTrigBorder = pal.brandCyan
			}
			if bTB, err := gpCreateSolidBrush(scaleARGBAlpha(animTrigBorder, advP)); err == nil {
				gpFillRoundedRect(gfx, bTB, animTrigRect.Left, animTrigRect.Top, animTrigRect.Width(), animTrigRect.Height(), trigR)
				_, _, _ = procGdipDeleteBrush.Call(bTB)
			}
			animTrigDy := w.fillAnimatedRoundedRect(gfx, 0, scaleARGBAlpha(animTrigBase, advP), scaleARGBAlpha(animTrigHov, advP), pal.isLight, actValueAnimDropdown, "", dpi, animTrigRect.Left+1, animTrigRect.Top+1, animTrigRect.Width()-2, animTrigRect.Height()-2, trigR-1)
			chevSzV := s(11)
			chevXV := animTrigRect.Right - s(13) - chevSzV
			chevYV := animTrigRect.Top + animTrigDy + (rowH-chevSzV)/2
			chevColV := pal.textMuted
			chevProgV := 0.0
			if w.valueAnimPickerOpen {
				chevColV = pal.brandCyan
				chevProgV = 1.0
			}
			if bChevV, err := gpCreateSolidBrush(scaleARGBAlpha(chevColV, advP)); err == nil {
				drawRotatingChevron(gfx, bChevV, chevXV, chevYV, chevSzV, chevProgV)
				_, _, _ = procGdipDeleteBrush.Call(bChevV)
			}
			maxVTW := float32(chevXV - (animTrigRect.Left + s(14)) - s(8))
			if bVT, err := gpCreateSolidBrush(scaleARGBAlpha(pal.textPrimary, advP)); err == nil {
				gpDrawString(gfx, w.fontSmall, fmtNear, bVT, fitTextToWidth(gfx, w.fontSmall, fmtTypo, animTrigText, maxVTW), gpRectF{
					X: float32(animTrigRect.Left + s(14)), Y: float32(animTrigRect.Top + animTrigDy), Width: maxVTW, Height: float32(rowH),
				})
				_, _, _ = procGdipDeleteBrush.Call(bVT)
			}
			ry += rowStep
			if bLbl, err := gpCreateSolidBrush(scaleARGBAlpha(pal.textMuted, advP)); err == nil {
				gpDrawString(gfx, w.fontSmall, fmtNear, bLbl, fitTextToWidth(gfx, w.fontSmall, fmtTypo, "Adapter", float32(labelColW-s(4))), gpRectF{
					X: float32(marginX + s(16)), Y: float32(ry), Width: float32(labelColW - s(4)), Height: float32(rowH),
				})
				_, _, _ = procGdipDeleteBrush.Call(bLbl)
			}
			trigRect := rect{Left: ctrlX, Top: ry, Right: ctrlX + ctrlW, Bottom: ry + rowH}
			w.adapterTriggerBounds = trigRect
			if w.customizeAdvancedOpen {
				w.appendControlInView(uiControl{
					action: actAdapterDropdown,
					bounds: trigRect,
					label:  adapterDisplayLabel(cfg, w.adapterChoices),
				}, &subClip)
			}
			trigBase := pal.pillBG
			trigHov := pal.pillHoverBG
			trigBorder := pal.cardBorder
			if w.adapterPickerOpen {
				trigBase = pal.cardBG
				trigBorder = pal.brandCyan
			}
			if bTB, err := gpCreateSolidBrush(scaleARGBAlpha(trigBorder, advP)); err == nil {
				gpFillRoundedRect(gfx, bTB, trigRect.Left, trigRect.Top, trigRect.Width(), trigRect.Height(), trigR)
				_, _, _ = procGdipDeleteBrush.Call(bTB)
			}
			trigDy := w.fillAnimatedRoundedRect(gfx, 0, scaleARGBAlpha(trigBase, advP), scaleARGBAlpha(trigHov, advP), pal.isLight, actAdapterDropdown, "", dpi, trigRect.Left+1, trigRect.Top+1, trigRect.Width()-2, trigRect.Height()-2, trigR-1)
			chevSzA := s(11)
			chevXA := trigRect.Right - s(13) - chevSzA
			chevYA := trigRect.Top + trigDy + (rowH-chevSzA)/2
			chevColA := pal.textMuted
			chevProgA := 0.0
			if w.adapterPickerOpen {
				chevColA = pal.brandCyan
				chevProgA = 1.0
			}
			if bChevA, err := gpCreateSolidBrush(scaleARGBAlpha(chevColA, advP)); err == nil {
				drawRotatingChevron(gfx, bChevA, chevXA, chevYA, chevSzA, chevProgA)
				_, _, _ = procGdipDeleteBrush.Call(bChevA)
			}
			trigText := adapterDisplayLabel(cfg, w.adapterChoices)
			maxATW := float32(chevXA - (trigRect.Left + s(14)) - s(8))
			if bAT, err := gpCreateSolidBrush(scaleARGBAlpha(pal.textPrimary, advP)); err == nil {
				gpDrawString(gfx, w.fontSmall, fmtNear, bAT, fitTextToWidth(gfx, w.fontSmall, fmtTypo, trigText, maxATW), gpRectF{
					X: float32(trigRect.Left + s(14)), Y: float32(trigRect.Top + trigDy), Width: maxATW, Height: float32(rowH),
				})
				_, _, _ = procGdipDeleteBrush.Call(bAT)
			}
			gpSetClipRect(gfx, scrollClip)
		}
	}

	curY += c1H + s(12)

	// Card 2: Typography & Surface (Font, Weight, Italic, Size Slider, Opacity Slider, Pill BG On/Off)
	c2H := s(274)
	drawCard(marginX, curY, cardW, c2H, s(16))
	gpDrawString(gfx, w.fontCaps, fmtNear, bMuted, "TYPOGRAPHY & SURFACE", gpRectF{
		X: float32(marginX + s(16)), Y: float32(curY + s(10)), Width: float32(s(220)), Height: float32(s(16)),
	})
	y = curY + s(32)

	drawRowLabel(y, "Font", false)
	w.fontTriggerBounds = drawDropdownTrigger(actFontDropdown, rect{Left: ctrlX, Top: y, Right: ctrlX + ctrlW, Bottom: y + rowH}, w.fontPickerOpen, formatFontDropdownLabel(cfg.FontFamily), 0, 0)

	y += rowStep
	drawRowLabel(y, "Style", false)
	italicW := s(84)
	italicX := ctrlX + ctrlW - italicW
	weightW := italicX - ctrlX - s(8)
	weightItems := []uiControl{
		{action: actWeightRegular, label: "Regular", selected: cfg.FontWeight == config.WeightRegular},
		{action: actWeightMedium, label: "Medium", selected: cfg.FontWeight == config.WeightMedium},
		{action: actWeightBold, label: "Bold", selected: cfg.FontWeight == config.WeightBold},
	}
	wGap := s(6)
	wItemW := (weightW - wGap*2) / 3
	for i := range weightItems {
		wx := ctrlX + int32(i)*(wItemW+wGap)
		if i == len(weightItems)-1 {
			wItemW = weightW - (wx - ctrlX)
		}
		weightItems[i].bounds = rect{Left: wx, Top: y, Right: wx + wItemW, Bottom: y + rowH}
		drawPillInView(weightItems[i], false)
	}
	drawPillInView(uiControl{
		action:   actFontItalic,
		bounds:   rect{Left: italicX, Top: y, Right: italicX + italicW, Bottom: y + rowH},
		label:    "Italic",
		selected: cfg.FontItalic,
	}, false)

	drawSliderRow := func(rowY int32, label string, sliderAct, resetAct controlAction, minVal, maxVal, effVal int, isAuto, disabled bool, valText string) {
		drawRowLabel(rowY, label, disabled)
		autoW := s(58)
		valW := s(64)
		hasReset := resetAct != actNone
		trackW := ctrlW - valW - s(8)
		if hasReset {
			trackW -= autoW + s(8)
		}
		trackBounds := rect{Left: ctrlX, Top: rowY, Right: ctrlX + trackW, Bottom: rowY + rowH}
		if !disabled {
			w.appendControlInView(uiControl{action: sliderAct, bounds: trackBounds}, &scrollClip)
		}
		highlighted := !disabled && (w.hoveredAct == sliderAct || w.activeSlider == sliderAct)
		drawSliderControl(gfx, trackBounds, dpi, minVal, maxVal, effVal, isAuto, disabled, highlighted, pal, bTrack, bCyan, bKnob)

		nextX := trackBounds.Right + s(8)
		if hasReset {
			autoCtrl := uiControl{
				action:   resetAct,
				bounds:   rect{Left: nextX, Top: rowY + s(2), Right: nextX + autoW, Bottom: rowY + rowH - s(2)},
				label:    "Auto",
				selected: isAuto && !disabled,
			}
			drawPillInView(autoCtrl, disabled)
			nextX += autoW + s(8)
		}
		valBr := bText
		if isAuto || disabled {
			valBr = bMuted
		}
		gpDrawString(gfx, w.fontSmall, fmtCenter, valBr, valText, gpRectF{
			X: float32(nextX), Y: float32(rowY), Width: float32(valW), Height: float32(rowH),
		})
	}

	y += rowStep
	effFontSz := cfg.FontSize
	isAutoFontSz := effFontSz <= 0
	if isAutoFontSz {
		effFontSz = 14
	}
	drawSliderRow(y, "Size", actSliderFontSize, actFontSizeReset, config.MinFontSize, config.MaxFontSize, effFontSz, isAutoFontSz, false, fmt.Sprintf("%d px", effFontSz))

	y += rowStep
	drawSliderRow(y, "Opacity", actSliderOpacity, actNone, config.MinWidgetOpacity, config.MaxWidgetOpacity, config.NormalizeWidgetOpacity(cfg.WidgetOpacity), false, false, formatOpacityLabel(cfg.WidgetOpacity))

	y += rowStep
	drawRowLabel(y, "Pill BG", false)
	pillOn := cfg.WidgetStyle == config.StylePill
	swW, swH, _ := toggleSwitchGeometry(dpi)
	swX := ctrlX
	swY := y + (rowH-swH)/2
	w.appendControlInView(uiControl{
		action:   actPillToggle,
		bounds:   rect{Left: swX, Top: y, Right: swX + swW + s(70), Bottom: y + rowH},
		isSwitch: true,
		selected: pillOn,
	}, &scrollClip)
	w.drawToggleSwitch(gfx, pal, dpi, swX, swY, pillOn, w.hoveredAct == actPillToggle, w.pillSwitchAnim.animating, w.pillSwitchAnim.pos, bCyan, bPillHover, bSwitchOff, bKnob)
	pillStateTxt := "Off (Transparent)"
	if pillOn {
		pillStateTxt = "On (Frosted Pill)"
	}
	gpDrawString(gfx, w.fontSmall, fmtNear, bText, pillStateTxt, gpRectF{
		X: float32(swX + swW + s(12)), Y: float32(y), Width: float32(ctrlW - swW - s(14)), Height: float32(rowH),
	})

	curY += c2H + s(12)

	// Card 3: Spacing (Between Upload & Download + Between Icon/Label & Value)
	c3H := s(130)
	drawCard(marginX, curY, cardW, c3H, s(16))
	gpDrawString(gfx, w.fontCaps, fmtNear, bMuted, "SPACING", gpRectF{
		X: float32(marginX + s(16)), Y: float32(curY + s(10)), Width: float32(s(180)), Height: float32(s(16)),
	})
	y = curY + s(32)

	itemSpacingDisabled := cfg.DisplayMode != config.ModeBoth
	itemTitle := "Gap (V)"
	if cfg.Layout == config.LayoutInline {
		itemTitle = "Gap (H)"
	}
	effItemGap := cfg.ItemSpacing
	isAutoItemGap := effItemGap < 0
	if isAutoItemGap {
		effItemGap = 1
		if cfg.Layout == config.LayoutInline {
			effItemGap = 12
		}
	}
	itemGapValStr := formatSpacingLabel(cfg.ItemSpacing)
	if itemSpacingDisabled {
		itemGapValStr = "Single"
	}
	drawSliderRow(y, itemTitle, actSliderItemSpacing, actItemSpacingReset, 0, config.MaxItemSpacing, effItemGap, isAutoItemGap, itemSpacingDisabled, itemGapValStr)

	y += rowStep
	labelGapDisabled := cfg.DisplayMode == config.ModeHide
	effLblGap := cfg.LabelGap
	isAutoLblGap := effLblGap < 0
	if isAutoLblGap {
		effLblGap = 5
	}
	drawSliderRow(y, "Label Gap", actSliderLabelGap, actLabelGapReset, 0, config.MaxLabelGap, effLblGap, isAutoLblGap, labelGapDisabled, formatSpacingLabel(cfg.LabelGap))

	curY += c3H + s(12)

	// Card 4: Colors (Apply To + Separate Download Color & Upload Color)
	c4H := s(178)
	drawCard(marginX, curY, cardW, c4H, s(16))
	gpDrawString(gfx, w.fontCaps, fmtNear, bMuted, "COLORS (DOWNLOAD & UPLOAD)", gpRectF{
		X: float32(marginX + s(16)), Y: float32(curY + s(10)), Width: float32(s(260)), Height: float32(s(16)),
	})
	y = curY + s(32)

	applyToDisabled := cfg.DisplayMode == config.ModeHide
	drawEqualPillsRow(y, "Apply To", applyToDisabled, []uiControl{
		{action: actColorTargetIcon, label: "Icons / Labels", selected: cfg.ColorTarget == config.ColorTargetIcon},
		{action: actColorTargetValue, label: "Value", selected: cfg.ColorTarget == config.ColorTargetValue},
		{action: actColorTargetBoth, label: "Both", selected: cfg.ColorTarget != config.ColorTargetIcon && cfg.ColorTarget != config.ColorTargetValue},
	})

	drawStreamColorRow := func(rowY int32, title string, curHex string, optAct, pickAct controlAction, disabled bool) {
		drawRowLabel(rowY, title, disabled)
		autoW := s(58)
		pickW := s(98)
		dotsStartX := ctrlX + autoW + s(8)
		dotsEndX := ctrlX + ctrlW - pickW - s(8)
		dotsAreaW := dotsEndX - dotsStartX

		autoSelected := !disabled && config.NormalizeColorValue(curHex) == "auto"
		autoCtrl := uiControl{
			action:   optAct,
			bounds:   rect{Left: ctrlX, Top: rowY + s(1), Right: ctrlX + autoW, Bottom: rowY + rowH - s(1)},
			label:    "Auto",
			dataStr:  "auto",
			selected: autoSelected,
		}
		drawPillInView(autoCtrl, disabled)

		dotCount := int32(len(widgetColorPresets))
		slotW := dotsAreaW / dotCount
		dotD := s(22)
		if slotW-s(4) < dotD {
			dotD = slotW - s(4)
		}

		normCur := config.NormalizeColorValue(curHex)
		matchedPreset := false
		for i, p := range widgetColorPresets {
			hex := p.hexDark
			if pal.isLight {
				hex = p.hexLite
			}
			cx := dotsStartX + int32(i)*slotW + slotW/2
			cy := rowY + rowH/2
			bDot := rect{Left: cx - dotD/2 - s(3), Top: cy - dotD/2 - s(3), Right: cx + dotD/2 + s(3), Bottom: cy + dotD/2 + s(3)}
			isSel := !disabled && strings.EqualFold(normCur, hex)
			if isSel {
				matchedPreset = true
			}
			if !disabled {
				w.appendControlInView(uiControl{action: optAct, bounds: bDot, label: p.label, dataStr: hex, selected: isSel}, &scrollClip)
			}
			if isSel {
				ringD := dotD + s(6)
				_, _, _ = procGdipFillEllipseI.Call(gfx, bCyan, uintptr(cx-ringD/2), uintptr(cy-ringD/2), uintptr(ringD), uintptr(ringD))
				_, _, _ = procGdipFillEllipseI.Call(gfx, bCard, uintptr(cx-(dotD+s(2))/2), uintptr(cy-(dotD+s(2))/2), uintptr(dotD+s(2)), uintptr(dotD+s(2)))
			}
			argb, ok := ParseHexColorARGB(hex)
			if ok {
				if disabled {
					argb = scaleARGBAlpha(argb, 0.30)
				}
				if bCircle, err := gpCreateSolidBrush(argb); err == nil {
					_, _, _ = procGdipFillEllipseI.Call(gfx, bCircle, uintptr(cx-dotD/2), uintptr(cy-dotD/2), uintptr(dotD), uintptr(dotD))
					_, _, _ = procGdipDeleteBrush.Call(bCircle)
				}
			}
		}

		// Custom native Color Chooser button (+ preview dot if non-preset hex)
		pickBounds := rect{Left: dotsEndX + s(8), Top: rowY + s(1), Right: ctrlX + ctrlW, Bottom: rowY + rowH - s(1)}
		customSel := !disabled && normCur != "auto" && !matchedPreset
		if !disabled {
			w.appendControlInView(uiControl{action: pickAct, bounds: pickBounds, label: "Custom", selected: customSel}, &scrollClip)
		}
		if customSel {
			gpFillRoundedRect(gfx, bCyan, pickBounds.Left, pickBounds.Top, pickBounds.Width(), pickBounds.Height(), pickBounds.Height()/2)
			gpFillRoundedRect(gfx, bPillHover, pickBounds.Left+2, pickBounds.Top+2, pickBounds.Width()-4, pickBounds.Height()-4, pickBounds.Height()/2-2)
		} else if !disabled && w.hoveredAct == pickAct {
			gpFillRoundedRect(gfx, bPillHover, pickBounds.Left, pickBounds.Top, pickBounds.Width(), pickBounds.Height(), pickBounds.Height()/2)
		} else {
			gpFillRoundedRect(gfx, bPill, pickBounds.Left, pickBounds.Top, pickBounds.Width(), pickBounds.Height(), pickBounds.Height()/2)
		}
		swatchD := s(10)
		swatchX := pickBounds.Left + s(10)
		swatchY := pickBounds.Top + (pickBounds.Height()-swatchD)/2
		if argb, ok := ParseHexColorARGB(normCur); ok && customSel {
			if bSw, err := gpCreateSolidBrush(argb); err == nil {
				_, _, _ = procGdipFillEllipseI.Call(gfx, bSw, uintptr(swatchX), uintptr(swatchY), uintptr(swatchD), uintptr(swatchD))
				_, _, _ = procGdipDeleteBrush.Call(bSw)
			}
		} else {
			gpDrawString(gfx, w.fontSmall, fmtCenter, bMuted, "+", gpRectF{
				X: float32(pickBounds.Left + s(8)), Y: float32(pickBounds.Top), Width: float32(s(14)), Height: float32(pickBounds.Height()),
			})
		}
		lblBr := bText
		if disabled {
			lblBr = bMuted
		}
		gpDrawString(gfx, w.fontSmall, fmtTypo, lblBr, "Custom", gpRectF{
			X: float32(pickBounds.Left + s(25)), Y: float32(pickBounds.Top), Width: float32(pickBounds.Width() - s(28)), Height: float32(pickBounds.Height()),
		})
	}

	y += rowStep
	dlDisabled := cfg.DisplayMode == config.ModeUpload || cfg.DisplayMode == config.ModeHide
	drawStreamColorRow(y, "Download", cfg.DownloadColor, actDownloadColorOption, actDownloadColorPicker, dlDisabled)

	y += rowStep
	ulDisabled := cfg.DisplayMode == config.ModeDownload || cfg.DisplayMode == config.ModeHide
	drawStreamColorRow(y, "Upload", cfg.UploadColor, actUploadColorOption, actUploadColorPicker, ulDisabled)

	return curY + c4H
}

func (w *SettingsWindow) drawPositionScrollableContent(
	gfx uintptr,
	pal dashboardPalette,
	dpi uint32,
	marginX, cardW, startY int32,
	scrollClip rect,
	cfg config.Config,
	bBorder, bCard, bPill, bPillHover, bCyan, bSwitchOff, bKnob, bText, bMuted, bAccentTxt, fmtNear, fmtCenter, fmtTypo uintptr,
) int32 {
	s := func(px int32) int32 { return scaleDPIInt(px, dpi) }
	posCardH := s(228)
	gpFillRoundedRect(gfx, bBorder, marginX, startY, cardW, posCardH, s(16))
	gpFillRoundedRect(gfx, bCard, marginX+1, startY+1, cardW-2, posCardH-2, s(15))

	gpDrawString(gfx, w.fontCaps, fmtNear, bMuted, "TASKBAR PLACEMENT", gpRectF{
		X: float32(marginX + s(16)), Y: float32(startY + s(14)), Width: float32(s(220)), Height: float32(s(18)),
	})

	labelColW := s(86)
	ctrlX := marginX + s(16) + labelColW
	ctrlW := cardW - s(32) - labelColW
	rowH := s(36)
	rowStep := s(48)
	y := startY + s(40)

	drawPillInView := func(c uiControl) {
		r := c.bounds.Height() / 2
		w.appendControlInView(c, &scrollClip)
		txtBrush := bText
		var dy int32
		if c.selected {
			dy = w.fillAnimatedRoundedRect(gfx, bCyan, pal.brandCyan, pal.brandCyan, pal.isLight, c.action, c.dataStr, dpi, c.bounds.Left, c.bounds.Top, c.bounds.Width(), c.bounds.Height(), r)
			txtBrush = bAccentTxt
		} else {
			dy = w.fillAnimatedRoundedRect(gfx, bPill, pal.pillBG, pal.pillHoverBG, pal.isLight, c.action, c.dataStr, dpi, c.bounds.Left, c.bounds.Top, c.bounds.Width(), c.bounds.Height(), r)
		}
		if c.iconBmp != 0 {
			isz := c.iconSize
			if isz <= 0 {
				isz = s(16)
			}
			ix := c.bounds.Left + (c.bounds.Width()-isz)/2
			iy := c.bounds.Top + dy + (c.bounds.Height()-isz)/2
			_, _, _ = procGdipDrawImageRectI.Call(gfx, c.iconBmp, uintptr(ix), uintptr(iy), uintptr(isz), uintptr(isz))
			return
		}
		gpDrawString(gfx, w.fontSmall, fmtCenter, txtBrush, c.label, gpRectF{
			X: float32(c.bounds.Left), Y: float32(c.bounds.Top + dy),
			Width: float32(c.bounds.Width()), Height: float32(c.bounds.Height()),
		})
	}

	// Row 1: Anchor
	gpDrawString(gfx, w.fontSmall, fmtNear, bMuted, "Place", gpRectF{
		X: float32(marginX + s(16)), Y: float32(y), Width: float32(labelColW - s(4)), Height: float32(rowH),
	})
	placeItems := []uiControl{
		{action: actPosTray, label: "Near Tray", selected: cfg.WidgetPosition == config.PositionNearTray},
		{action: actPosLeft, label: "Left Side", selected: cfg.WidgetPosition == config.PositionLeft},
		{action: actPosCustom, label: "Custom", selected: cfg.WidgetPosition == config.PositionCustom},
	}
	gap := s(8)
	pw := (ctrlW - gap*2) / 3
	cur := ctrlX
	for i := range placeItems {
		cw := pw
		if i == len(placeItems)-1 {
			cw = ctrlX + ctrlW - cur
		}
		placeItems[i].bounds = rect{Left: cur, Top: y, Right: cur + cw, Bottom: y + rowH}
		drawPillInView(placeItems[i])
		cur += cw + gap
	}

	// Row 2: Offset
	y += rowStep
	gpDrawString(gfx, w.fontSmall, fmtNear, bMuted, "Offset", gpRectF{
		X: float32(marginX + s(16)), Y: float32(y), Width: float32(labelColW - s(4)), Height: float32(rowH),
	})
	stepW := s(54)
	resetW := s(90)
	midW := ctrlW - stepW*2 - resetW - s(24)
	offMinus := uiControl{action: actOffsetMinus, iconBmp: w.caretLeftBmp, iconSize: s(16), label: "<", bounds: rect{Left: ctrlX, Top: y, Right: ctrlX + stepW, Bottom: y + rowH}}
	offVal := uiControl{action: actOffsetReset, label: formatOffsetLabel(cfg.PositionOffsetX), bounds: rect{Left: ctrlX + stepW + s(8), Top: y, Right: ctrlX + stepW + s(8) + midW, Bottom: y + rowH}}
	offPlus := uiControl{action: actOffsetPlus, iconBmp: w.caretRightBmp, iconSize: s(16), label: ">", bounds: rect{Left: offVal.bounds.Right + s(8), Top: y, Right: offVal.bounds.Right + s(8) + stepW, Bottom: y + rowH}}
	offZero := uiControl{action: actOffsetReset, label: "Zero", bounds: rect{Left: offPlus.bounds.Right + s(8), Top: y, Right: ctrlX + ctrlW, Bottom: y + rowH}}
	drawPillInView(offMinus)
	drawPillInView(offVal)
	drawPillInView(offPlus)
	drawPillInView(offZero)

	// Row 3: Lock Drag Switch
	y += rowStep
	gpDrawString(gfx, w.fontSmall, fmtNear, bMuted, "Lock Drag", gpRectF{
		X: float32(marginX + s(16)), Y: float32(y), Width: float32(labelColW - s(4)), Height: float32(rowH),
	})
	swW, swH, _ := toggleSwitchGeometry(dpi)
	swX := ctrlX
	swY := y + (rowH-swH)/2
	w.appendControlInView(uiControl{
		action:   actLockPosition,
		bounds:   rect{Left: swX, Top: y, Right: ctrlX + ctrlW, Bottom: y + rowH},
		isSwitch: true,
		selected: cfg.LockPosition,
	}, &scrollClip)
	w.drawToggleSwitch(gfx, pal, dpi, swX, swY, cfg.LockPosition, w.hoveredAct == actLockPosition, w.lockSwitchAnim.animating, w.lockSwitchAnim.pos, bCyan, bPillHover, bSwitchOff, bKnob)

	lockDesc := "Unlocked - drag widget directly on taskbar"
	if cfg.LockPosition {
		lockDesc = "Locked - taskbar dragging disabled"
	}
	gpDrawString(gfx, w.fontSmall, fmtNear, bText, fitTextToWidth(gfx, w.fontSmall, fmtTypo, lockDesc, float32(ctrlW-swW-s(14))), gpRectF{
		X: float32(swX + swW + s(12)), Y: float32(y), Width: float32(ctrlW - swW - s(14)), Height: float32(rowH),
	})

	// Hint line at bottom of card
	hintY := startY + s(186)
	gpDrawString(gfx, w.fontCaption, fmtNear, bMuted, fitTextToWidth(gfx, w.fontCaption, fmtTypo, "Tip: Switch Place to Near Tray to auto-avoid other taskbar icons.", float32(cardW-s(32))), gpRectF{
		X: float32(marginX + s(16)), Y: float32(hintY), Width: float32(cardW - s(32)), Height: float32(s(28)),
	})

	return startY + posCardH
}

func (w *SettingsWindow) drawLabelPickerPopover(
	gfx uintptr,
	pal dashboardPalette,
	winW, winH int32,
	dpi uint32,
	cfg config.Config,
	bCard, bCyan, bBorder, bPillHover, bText, bAccentTxt, fmtNear, fmtTypo uintptr,
) {
	s := func(px int32) int32 { return scaleDPIInt(px, dpi) }
	w.controls = append(w.controls, uiControl{
		action: actLabelDropdownDismiss,
		bounds: rect{Left: 0, Top: 0, Right: winW, Bottom: winH},
	})

	items := allLabelPickerItems()
	rowH := s(34)
	pad := s(8)
	popW := w.labelTriggerBounds.Width()
	if popW < s(280) {
		popW = s(280)
	}
	desiredH := int32(len(items))*rowH + pad*2
	popX, popY, above, popH := computeStablePopoverPlacement(
		w.labelTriggerBounds, popW, desiredH, winW, winH, s(14), s(12), s(6),
		w.labelSideLocked, w.labelOpenAbove,
	)
	if !w.labelSideLocked {
		w.labelSideLocked = true
		w.labelOpenAbove = above
	}

	popRect := rect{Left: popX, Top: popY, Right: popX + popW, Bottom: popY + popH}
	w.controls = append(w.controls, uiControl{action: actFontSearchFocus, bounds: popRect})

	if bShadow, err := gpCreateSolidBrush(0x38000000); err == nil {
		gpFillRoundedRect(gfx, bShadow, popX-s(2), popY+s(2), popW+s(4), popH+s(4), s(14))
		_, _, _ = procGdipDeleteBrush.Call(bShadow)
	}
	gpFillRoundedRect(gfx, bBorder, popX, popY, popW, popH, s(12))
	gpFillRoundedRect(gfx, bCard, popX+1, popY+1, popW-2, popH-2, s(11))

	listTop := popY + pad
	listBottom := popY + popH - pad
	listH := listBottom - listTop
	visibleRows := int(listH / rowH)
	if visibleRows < 1 {
		visibleRows = 1
	}
	if visibleRows > len(items) {
		visibleRows = len(items)
	}
	w.labelPickerTotal = len(items)
	w.labelPickerVisible = visibleRows
	maxScroll := fontPickerMaxScroll(len(items), visibleRows)
	w.labelPickerScroll = clampFontPickerScroll(w.labelPickerScroll, len(items), visibleRows)
	w.labelScrollAnim.clamp(float64(maxScroll))
	scrollPos := w.labelScrollAnim.pos
	scrollPx := scrollPos * float64(rowH)

	needsScroll := len(items) > visibleRows
	scrollW := int32(0)
	if needsScroll {
		scrollW = s(8)
	}
	rowLeft := popX + pad
	rowRight := popX + popW - pad - scrollW
	if needsScroll {
		rowRight -= s(4)
	}

	listClip := rect{Left: popX + 2, Top: listTop, Right: popX + popW - 2, Bottom: listBottom}
	if !listClip.Empty() {
		gpSetClipRect(gfx, listClip)
		firstIdx := int(math.Floor(scrollPos))
		if firstIdx < 0 {
			firstIdx = 0
		}
		lastIdx := int(math.Ceil(scrollPos + float64(visibleRows)))
		if lastIdx >= len(items) {
			lastIdx = len(items) - 1
		}

		for idx := firstIdx; idx <= lastIdx; idx++ {
			it := items[idx]
			ry := listTop + int32(math.Round(float64(idx)*float64(rowH)-scrollPx))
			rowRect := rect{Left: rowLeft, Top: ry, Right: rowRight, Bottom: ry + rowH - s(2)}
			isSelected := cfg.LabelStyle == it.style && (it.style != config.LabelArrows || cfg.ArrowStyle == it.arrowStyle)

			w.appendPopoverRowControl(uiControl{
				action:   actLabelOption,
				bounds:   rowRect,
				label:    it.title,
				dataStr:  string(it.style) + ":" + string(it.arrowStyle),
				dataInt:  idx,
				selected: isSelected,
			}, listClip)

			rowBrush := uintptr(0)
			labelBrush := bText
			if isSelected {
				rowBrush = bCyan
				labelBrush = bAccentTxt
			} else if idx == w.hoveredLabelIdx {
				rowBrush = bPillHover
			}
			if rowBrush != 0 {
				gpFillRoundedRect(gfx, rowBrush, rowRect.Left, rowRect.Top, rowRect.Width(), rowRect.Height(), s(8))
			}

			txtX := rowRect.Left + s(12)
			badgeColW := s(78)
			if it.style == config.LabelArrows {
				isz := s(16)
				iy := rowRect.Top + (rowRect.Height()-isz)/2
				var upBmp, downBmp uintptr
				for _, pair := range w.labelArrowCache {
					if pair.style == it.arrowStyle {
						if isSelected {
							upBmp, downBmp = pair.selUpBmp, pair.selDownBmp
						} else {
							upBmp, downBmp = pair.upBmp, pair.downBmp
						}
						break
					}
				}
				if downBmp != 0 {
					_, _, _ = procGdipDrawImageRectI.Call(gfx, downBmp, uintptr(txtX), uintptr(iy), uintptr(isz), uintptr(isz))
				}
				if upBmp != 0 {
					_, _, _ = procGdipDrawImageRectI.Call(gfx, upBmp, uintptr(txtX+isz+s(5)), uintptr(iy), uintptr(isz), uintptr(isz))
				}
			} else {
				gpDrawString(gfx, w.fontSmall, fmtTypo, labelBrush, it.shortText, gpRectF{
					X: float32(txtX), Y: float32(rowRect.Top), Width: float32(badgeColW), Height: float32(rowRect.Height()),
				})
			}
			txtX += badgeColW + s(8)

			maxTW := float32(rowRect.Right - txtX - s(10))
			gpDrawString(gfx, w.fontSmall, fmtNear, labelBrush, fitTextToWidth(gfx, w.fontSmall, fmtTypo, it.title, maxTW), gpRectF{
				X: float32(txtX), Y: float32(rowRect.Top), Width: maxTW, Height: float32(rowRect.Height()),
			})
		}
		gpResetClip(gfx)
	}

	if needsScroll && maxScroll > 0 {
		trackRect := rect{
			Left:   rowRight + s(4),
			Top:    listTop,
			Right:  popX + popW - pad,
			Bottom: listBottom - s(2),
		}
		if bTrack, err := gpCreateSolidBrush(pal.badgeBG); err == nil {
			gpFillRoundedRect(gfx, bTrack, trackRect.Left, trackRect.Top, trackRect.Width(), trackRect.Height(), trackRect.Width()/2)
			_, _, _ = procGdipDeleteBrush.Call(bTrack)
		}
		thumbH := trackRect.Height() * int32(visibleRows) / int32(len(items))
		if thumbH < s(20) {
			thumbH = s(20)
		}
		thumbTravel := trackRect.Height() - thumbH
		thumbY := trackRect.Top + int32(math.Round(float64(thumbTravel)*scrollPos/float64(maxScroll)))
		if bThumb, err := gpCreateSolidBrush(pal.textMuted); err == nil {
			gpFillRoundedRect(gfx, bThumb, trackRect.Left, thumbY, trackRect.Width(), thumbH, trackRect.Width()/2)
			_, _, _ = procGdipDeleteBrush.Call(bThumb)
		}
	}
}

func (w *SettingsWindow) drawValueAnimPickerPopover(
	gfx uintptr,
	pal dashboardPalette,
	winW, winH int32,
	dpi uint32,
	cfg config.Config,
	bCard, bCyan, bBorder, bPillHover, bText, bMuted, bAccentTxt, fmtNear, fmtTypo uintptr,
) {
	s := func(px int32) int32 { return scaleDPIInt(px, dpi) }
	w.controls = append(w.controls, uiControl{
		action: actValueAnimDropdownDismiss,
		bounds: rect{Left: 0, Top: 0, Right: winW, Bottom: winH},
	})

	specs := allValueAnimSpecs()
	normCur := config.NormalizeValueAnimation(cfg.ValueAnimation)
	rowH := s(34)
	pad := s(8)
	hintH := s(26)
	popW := w.valueAnimTriggerBounds.Width()
	if popW < s(300) {
		popW = s(300)
	}
	visibleCap := len(specs)
	if visibleCap > 7 {
		visibleCap = 7
	}
	desiredH := int32(visibleCap)*rowH + pad*2 + hintH
	popX, popY, above, popH := computeStablePopoverPlacement(
		w.valueAnimTriggerBounds, popW, desiredH, winW, winH, s(14), s(12), s(6),
		w.valueAnimSideLocked, w.valueAnimOpenAbove,
	)
	if !w.valueAnimSideLocked {
		w.valueAnimSideLocked = true
		w.valueAnimOpenAbove = above
	}

	popRect := rect{Left: popX, Top: popY, Right: popX + popW, Bottom: popY + popH}
	w.controls = append(w.controls, uiControl{action: actFontSearchFocus, bounds: popRect})

	if bShadow, err := gpCreateSolidBrush(0x38000000); err == nil {
		gpFillRoundedRect(gfx, bShadow, popX-s(2), popY+s(2), popW+s(4), popH+s(4), s(14))
		_, _, _ = procGdipDeleteBrush.Call(bShadow)
	}
	gpFillRoundedRect(gfx, bBorder, popX, popY, popW, popH, s(12))
	gpFillRoundedRect(gfx, bCard, popX+1, popY+1, popW-2, popH-2, s(11))

	listTop := popY + pad
	listBottom := popY + popH - pad - hintH
	if listBottom < listTop {
		listBottom = listTop
	}
	listH := listBottom - listTop
	visibleRows := int(listH / rowH)
	if visibleRows < 1 {
		visibleRows = 1
	}
	if visibleRows > len(specs) {
		visibleRows = len(specs)
	}
	w.valueAnimPickerTotal = len(specs)
	w.valueAnimPickerVisible = visibleRows
	maxScroll := fontPickerMaxScroll(len(specs), visibleRows)
	w.valueAnimPickerScroll = clampFontPickerScroll(w.valueAnimPickerScroll, len(specs), visibleRows)
	w.valueAnimScrollAnim.clamp(float64(maxScroll))
	scrollPos := w.valueAnimScrollAnim.pos
	scrollPx := scrollPos * float64(rowH)

	needsScroll := len(specs) > visibleRows
	scrollW := int32(0)
	if needsScroll {
		scrollW = s(8)
	}
	rowLeft := popX + pad
	rowRight := popX + popW - pad - scrollW
	if needsScroll {
		rowRight -= s(4)
	}

	listClip := rect{Left: popX + 2, Top: listTop, Right: popX + popW - 2, Bottom: listBottom}
	if !listClip.Empty() {
		gpSetClipRect(gfx, listClip)
		firstIdx := int(math.Floor(scrollPos))
		if firstIdx < 0 {
			firstIdx = 0
		}
		lastIdx := int(math.Ceil(scrollPos + float64(visibleRows)))
		if lastIdx >= len(specs) {
			lastIdx = len(specs) - 1
		}

		for idx := firstIdx; idx <= lastIdx; idx++ {
			sp := specs[idx]
			ry := listTop + int32(math.Round(float64(idx)*float64(rowH)-scrollPx))
			rowRect := rect{Left: rowLeft, Top: ry, Right: rowRight, Bottom: ry + rowH - s(2)}
			isSelected := normCur == sp.anim

			w.appendPopoverRowControl(uiControl{
				action:   actValueAnimOption,
				bounds:   rowRect,
				label:    sp.label,
				dataStr:  string(sp.anim),
				dataInt:  idx,
				selected: isSelected,
			}, listClip)

			rowBrush := uintptr(0)
			labelBrush := bText
			if isSelected {
				rowBrush = bCyan
				labelBrush = bAccentTxt
			} else if idx == w.hoveredValueAnimIdx {
				rowBrush = bPillHover
			}
			if rowBrush != 0 {
				gpFillRoundedRect(gfx, rowBrush, rowRect.Left, rowRect.Top, rowRect.Width(), rowRect.Height(), s(8))
			}

			txtX := rowRect.Left + s(12)
			maxTW := float32(rowRect.Right - txtX - s(10))
			if isSelected {
				chkSz := s(12)
				chkX := rowRect.Right - s(12) - chkSz
				chkY := rowRect.Top + (rowRect.Height()-chkSz)/2
				gpFillScaledPolygon(gfx, bAccentTxt, checkMarkGlyphPoly, 100, chkX, chkY, chkSz, chkSz)
				maxTW = float32(chkX - txtX - s(8))
			}
			gpDrawString(gfx, w.fontSmall, fmtNear, labelBrush, fitTextToWidth(gfx, w.fontSmall, fmtTypo, sp.label, maxTW), gpRectF{
				X: float32(txtX), Y: float32(rowRect.Top), Width: maxTW, Height: float32(rowRect.Height()),
			})
		}
		gpResetClip(gfx)
	}

	if needsScroll && maxScroll > 0 {
		trackRect := rect{
			Left:   rowRight + s(4),
			Top:    listTop,
			Right:  popX + popW - pad,
			Bottom: listBottom - s(2),
		}
		w.valueAnimScrollTrack = trackRect
		w.controls = append(w.controls, uiControl{action: actValueAnimScrollbar, bounds: trackRect})
		if bTrack, err := gpCreateSolidBrush(pal.badgeBG); err == nil {
			gpFillRoundedRect(gfx, bTrack, trackRect.Left, trackRect.Top, trackRect.Width(), trackRect.Height(), trackRect.Width()/2)
			_, _, _ = procGdipDeleteBrush.Call(bTrack)
		}
		thumbH := trackRect.Height() * int32(visibleRows) / int32(len(specs))
		if thumbH < s(20) {
			thumbH = s(20)
		}
		thumbTravel := trackRect.Height() - thumbH
		thumbY := trackRect.Top + int32(math.Round(float64(thumbTravel)*scrollPos/float64(maxScroll)))
		if bThumb, err := gpCreateSolidBrush(pal.textMuted); err == nil {
			gpFillRoundedRect(gfx, bThumb, trackRect.Left, thumbY, trackRect.Width(), thumbH, trackRect.Width()/2)
			_, _, _ = procGdipDeleteBrush.Call(bThumb)
		}
	} else {
		w.valueAnimScrollTrack = rect{}
	}

	// Constant reserved hint footer prevents height/position flicker across hover changes.
	hintText := ""
	if w.hoveredValueAnimIdx >= 0 && w.hoveredValueAnimIdx < len(specs) {
		hintText = specs[w.hoveredValueAnimIdx].description
	} else {
		for _, sp := range specs {
			if sp.anim == normCur {
				hintText = sp.description
				break
			}
		}
	}
	if hintText != "" && popH > hintH+pad {
		sepY := popY + popH - hintH - s(3)
		if bSep, err := gpCreateSolidBrush(pal.cardBorder); err == nil {
			gpFillRoundedRect(gfx, bSep, popX+pad, sepY, popW-pad*2, 1, 0)
			_, _, _ = procGdipDeleteBrush.Call(bSep)
		}
		hintRect := gpRectF{
			X:      float32(popX + pad + s(4)),
			Y:      float32(popY + popH - hintH - s(1)),
			Width:  float32(popW - pad*2 - s(8)),
			Height: float32(hintH - s(2)),
		}
		gpDrawString(gfx, w.fontCaption, fmtNear, bMuted, fitTextToWidth(gfx, w.fontCaption, fmtTypo, hintText, hintRect.Width), hintRect)
	}
}

func (w *SettingsWindow) drawFontPickerPopover(
	gfx uintptr,
	pal dashboardPalette,
	winW, winH int32,
	dpi uint32,
	bCard, bCyan, bBorder, bBadge, bPillHover, bText, bMuted, bAccentTxt, fmtNear, fmtCenter, fmtTypo uintptr,
) {
	s := func(px int32) int32 { return scaleDPIInt(px, dpi) }
	w.controls = append(w.controls, uiControl{
		action: actFontDropdownDismiss,
		bounds: rect{Left: 0, Top: 0, Right: winW, Bottom: winH},
	})

	popW := w.fontTriggerBounds.Width()
	if popW < s(340) {
		popW = s(340)
	}
	desiredH := s(296)
	popX, popY, above, popH := computeStablePopoverPlacement(
		w.fontTriggerBounds, popW, desiredH, winW, winH, s(16), s(12), s(6),
		w.fontSideLocked, w.fontOpenAbove,
	)
	if !w.fontSideLocked {
		w.fontSideLocked = true
		w.fontOpenAbove = above
	}

	popRect := rect{Left: popX, Top: popY, Right: popX + popW, Bottom: popY + popH}
	w.controls = append(w.controls, uiControl{action: actFontSearchFocus, bounds: popRect})

	if bShadow, err := gpCreateSolidBrush(0x38000000); err == nil {
		gpFillRoundedRect(gfx, bShadow, popX-s(2), popY+s(2), popW+s(4), popH+s(4), s(16))
		_, _, _ = procGdipDeleteBrush.Call(bShadow)
	}
	gpFillRoundedRect(gfx, bBorder, popX, popY, popW, popH, s(14))
	gpFillRoundedRect(gfx, bCard, popX+1, popY+1, popW-2, popH-2, s(13))

	searchH := s(34)
	searchPad := s(10)
	searchRect := rect{
		Left:   popX + searchPad,
		Top:    popY + searchPad,
		Right:  popX + popW - searchPad,
		Bottom: popY + searchPad + searchH,
	}
	gpFillRoundedRect(gfx, bBadge, searchRect.Left, searchRect.Top, searchRect.Width(), searchRect.Height(), s(9))

	allFonts := w.cachedFontFamilies()
	filtered := OrderedFontPickerChoices(allFonts, w.fontSearch)

	searchRightX := searchRect.Right - s(8)
	if w.fontSearch != "" {
		clrW := s(22)
		clrBounds := rect{Left: searchRect.Right - s(6) - clrW, Top: searchRect.Top + s(6), Right: searchRect.Right - s(6), Bottom: searchRect.Bottom - s(6)}
		w.controls = append(w.controls, uiControl{action: actFontSearchClear, bounds: clrBounds, label: "x"})
		gpFillRoundedRect(gfx, bPillHover, clrBounds.Left, clrBounds.Top, clrBounds.Width(), clrBounds.Height(), clrBounds.Height()/2)
		gpDrawString(gfx, w.fontSmall, fmtCenter, bText, "x", gpRectF{
			X: float32(clrBounds.Left), Y: float32(clrBounds.Top), Width: float32(clrBounds.Width()), Height: float32(clrBounds.Height()),
		})
		searchRightX = clrBounds.Left - s(6)
	} else {
		cntText := fmt.Sprintf("%d", len(filtered)-1)
		if len(filtered) <= 1 {
			cntText = fmt.Sprintf("%d", len(filtered))
		}
		cntW := s(42)
		gpDrawString(gfx, w.fontCaption, fmtCenter, bMuted, cntText, gpRectF{
			X: float32(searchRect.Right - cntW - s(6)), Y: float32(searchRect.Top), Width: float32(cntW), Height: float32(searchH),
		})
		searchRightX = searchRect.Right - cntW - s(8)
	}

	searchLabel := w.fontSearch + "|"
	searchBrush := bText
	if w.fontSearch == "" {
		searchLabel = "Type to search installed fonts..."
		searchBrush = bMuted
	}
	gpDrawString(gfx, w.fontSmall, fmtNear, searchBrush, fitTextToWidth(gfx, w.fontSmall, fmtTypo, searchLabel, float32(searchRightX-searchRect.Left-s(12))), gpRectF{
		X: float32(searchRect.Left + s(12)), Y: float32(searchRect.Top),
		Width: float32(searchRightX - searchRect.Left - s(12)), Height: float32(searchH),
	})

	listTop := searchRect.Bottom + s(8)
	listBottom := popY + popH - s(10)
	listH := listBottom - listTop
	rowH := s(34)
	visibleRows := int(listH / rowH)
	if visibleRows < 1 {
		visibleRows = 1
	}

	w.fontPickerTotal = len(filtered)
	w.fontPickerVisible = visibleRows
	maxScroll := fontPickerMaxScroll(len(filtered), visibleRows)
	w.fontPickerScroll = clampFontPickerScroll(w.fontPickerScroll, len(filtered), visibleRows)
	w.fontScrollAnim.clamp(float64(maxScroll))
	scrollPos := w.fontScrollAnim.pos
	scrollPx := scrollPos * float64(rowH)

	if len(filtered) == 0 {
		w.fontScrollTrack = rect{}
		gpDrawString(gfx, w.fontSmall, fmtCenter, bMuted, "No matching installed fonts", gpRectF{
			X: float32(popX + s(12)), Y: float32(listTop), Width: float32(popW - s(24)), Height: float32(listH),
		})
		return
	}

	needsScroll := len(filtered) > visibleRows
	scrollW := int32(0)
	if needsScroll {
		scrollW = s(10)
	}
	rowLeft := popX + searchPad
	rowRight := popX + popW - searchPad - scrollW
	if needsScroll {
		rowRight -= s(4)
	}

	screenDC, _, _ := procGetDC.Call(0)
	if screenDC != 0 {
		defer procReleaseDC.Call(0, screenDC)
	}

	curFamily := config.NormalizeFontFamily(w.app.cfg.FontFamily)
	listClip := rect{Left: popX + 2, Top: listTop, Right: popX + popW - 2, Bottom: listBottom}
	if !listClip.Empty() {
		gpSetClipRect(gfx, listClip)

		firstIdx := int(math.Floor(scrollPos))
		if firstIdx < 0 {
			firstIdx = 0
		}
		lastIdx := int(math.Ceil(scrollPos + float64(visibleRows)))
		if lastIdx >= len(filtered) {
			lastIdx = len(filtered) - 1
		}

		for idx := firstIdx; idx <= lastIdx; idx++ {
			ry := listTop + int32(math.Round(float64(idx)*float64(rowH)-scrollPx))
			rowRect := rect{Left: rowLeft, Top: ry, Right: rowRight, Bottom: ry + rowH - s(2)}
			fam := filtered[idx]
			normFam := config.NormalizeFontFamily(fam)
			isSelected := strings.EqualFold(curFamily, normFam)

			ctrl := uiControl{
				action:   actFontOption,
				bounds:   rowRect,
				label:    fam,
				dataStr:  fam,
				dataInt:  idx,
				selected: isSelected,
			}
			w.appendPopoverRowControl(ctrl, listClip)

			rowBrush := uintptr(0)
			labelBrush := bText
			if isSelected {
				rowBrush = bCyan
				labelBrush = bAccentTxt
			} else if idx == w.hoveredFontIdx {
				rowBrush = bPillHover
			}
			if rowBrush != 0 {
				gpFillRoundedRect(gfx, rowBrush, rowRect.Left, rowRect.Top, rowRect.Width(), rowRect.Height(), s(8))
			}

			dispName := fam
			sampleFace := fam
			if strings.EqualFold(fam, "Auto") {
				dispName = "Auto (System Default)"
				sampleFace = ResolveTaskbarFontName()
			}

			sampleW := s(64)
			nameMaxW := float32(rowRect.Width() - sampleW - s(20))
			gpDrawString(gfx, w.fontSmall, fmtNear, labelBrush, fitTextToWidth(gfx, w.fontSmall, fmtTypo, dispName, nameMaxW), gpRectF{
				X: float32(rowRect.Left + s(12)), Y: float32(rowRect.Top),
				Width: nameMaxW + float32(s(4)), Height: float32(rowRect.Height()),
			})

			sampleBrush := bMuted
			if isSelected {
				sampleBrush = bAccentTxt
			}
			if sampleFont, sErr := gpCreateFontPx(screenDC, sampleFace, s(13), 500); sErr == nil && sampleFont != 0 {
				gpDrawString(gfx, sampleFont, fmtCenter, sampleBrush, "Aa 42", gpRectF{
					X: float32(rowRect.Right - sampleW - s(6)), Y: float32(rowRect.Top),
					Width: float32(sampleW), Height: float32(rowRect.Height()),
				})
				_, _, _ = procGdipDeleteFont.Call(sampleFont)
			}
		}
		gpResetClip(gfx)
	}

	if needsScroll {
		trackRect := rect{
			Left:   rowRight + s(4),
			Top:    listTop,
			Right:  popX + popW - s(8),
			Bottom: listTop + int32(visibleRows)*rowH - s(2),
		}
		w.fontScrollTrack = trackRect
		w.controls = append(w.controls, uiControl{action: actFontScrollbar, bounds: trackRect})
		gpFillRoundedRect(gfx, bBadge, trackRect.Left, trackRect.Top, trackRect.Width(), trackRect.Height(), trackRect.Width()/2)

		thumbH := trackRect.Height() * int32(visibleRows) / int32(len(filtered))
		if thumbH < s(24) {
			thumbH = s(24)
		}
		thumbTravel := trackRect.Height() - thumbH
		thumbY := trackRect.Top
		if maxScroll > 0 && thumbTravel > 0 {
			thumbY += int32(math.Round(float64(thumbTravel) * scrollPos / float64(maxScroll)))
		}
		thumbBrush := bMuted
		if w.fontScrollDragging || w.hoveredAct == actFontScrollbar {
			thumbBrush = bCyan
		}
		gpFillRoundedRect(gfx, thumbBrush, trackRect.Left, thumbY, trackRect.Width(), thumbH, trackRect.Width()/2)
	} else {
		w.fontScrollTrack = rect{}
	}
}

func (w *SettingsWindow) drawAdapterPickerPopover(
	gfx uintptr,
	pal dashboardPalette,
	winW, winH int32,
	dpi uint32,
	cfg config.Config,
	bCard, bCyan, bBorder, bBadge, bPillHover, bText, bMuted, bAccentTxt, fmtNear, fmtCenter, fmtTypo uintptr,
) {
	s := func(px int32) int32 { return scaleDPIInt(px, dpi) }
	w.controls = append(w.controls, uiControl{
		action: actAdapterDropdownDismiss,
		bounds: rect{Left: 0, Top: 0, Right: winW, Bottom: winH},
	})

	choices := buildAdapterPickerChoices(cfg, w.adapterChoices)
	rowH := s(36)
	pad := s(8)
	maxVisible := 7
	visibleRows := len(choices)
	if visibleRows > maxVisible {
		visibleRows = maxVisible
	}
	if visibleRows < 1 {
		visibleRows = 1
	}

	// Always reserve the footer description bar when any adapter provides a driver description
	// so popover height never shifts on hover (which previously flipped placement and flickered).
	hasAnyDesc := false
	for _, ch := range choices {
		if ch.GUID != "" && ch.Description != "" && !strings.EqualFold(ch.Description, ch.Alias) {
			hasAnyDesc = true
			break
		}
	}
	hintH := int32(0)
	if hasAnyDesc {
		hintH = s(26)
	}

	popW := w.adapterTriggerBounds.Width()
	if popW < s(320) {
		popW = s(320)
	}
	desiredH := int32(visibleRows)*rowH + pad*2 + hintH
	popX, popY, above, popH := computeStablePopoverPlacement(
		w.adapterTriggerBounds, popW, desiredH, winW, winH, s(14), s(12), s(6),
		w.adapterSideLocked, w.adapterOpenAbove,
	)
	if !w.adapterSideLocked {
		w.adapterSideLocked = true
		w.adapterOpenAbove = above
	}

	listTop := popY + pad
	listBottom := popY + popH - pad - hintH
	if fitRows := int((listBottom - listTop) / rowH); fitRows < visibleRows {
		if fitRows < 1 {
			fitRows = 1
		}
		visibleRows = fitRows
	}

	w.adapterPickerTotal = len(choices)
	w.adapterPickerVisible = visibleRows
	maxScroll := fontPickerMaxScroll(len(choices), visibleRows)
	w.adapterPickerScroll = clampFontPickerScroll(w.adapterPickerScroll, len(choices), visibleRows)
	w.adapterScrollAnim.clamp(float64(maxScroll))
	scrollPos := w.adapterScrollAnim.pos
	scrollPx := scrollPos * float64(rowH)

	popRect := rect{Left: popX, Top: popY, Right: popX + popW, Bottom: popY + popH}
	w.controls = append(w.controls, uiControl{action: actFontSearchFocus, bounds: popRect})

	if bShadow, err := gpCreateSolidBrush(0x38000000); err == nil {
		gpFillRoundedRect(gfx, bShadow, popX-s(2), popY+s(2), popW+s(4), popH+s(4), s(14))
		_, _, _ = procGdipDeleteBrush.Call(bShadow)
	}
	gpFillRoundedRect(gfx, bBorder, popX, popY, popW, popH, s(12))
	gpFillRoundedRect(gfx, bCard, popX+1, popY+1, popW-2, popH-2, s(11))

	needsScroll := len(choices) > visibleRows
	scrollW := int32(0)
	if needsScroll {
		scrollW = s(8)
	}
	rowLeft := popX + pad
	rowRight := popX + popW - pad - scrollW
	if needsScroll {
		rowRight -= s(4)
	}

	listClip := rect{Left: popX + 2, Top: listTop, Right: popX + popW - 2, Bottom: listBottom}
	if !listClip.Empty() {
		gpSetClipRect(gfx, listClip)

		firstIdx := int(math.Floor(scrollPos))
		if firstIdx < 0 {
			firstIdx = 0
		}
		lastIdx := int(math.Ceil(scrollPos + float64(visibleRows)))
		if lastIdx >= len(choices) {
			lastIdx = len(choices) - 1
		}

		for idx := firstIdx; idx <= lastIdx; idx++ {
			item := choices[idx]
			ry := listTop + int32(math.Round(float64(idx)*float64(rowH)-scrollPx))
			rowRect := rect{Left: rowLeft, Top: ry, Right: rowRight, Bottom: ry + rowH - s(2)}
			isSelected := (item.GUID == "" && cfg.NetworkAdapter == "") ||
				(item.GUID != "" && strings.EqualFold(item.GUID, cfg.NetworkAdapter))

			w.appendPopoverRowControl(uiControl{
				action:   actAdapterOption,
				bounds:   rowRect,
				label:    item.DisplayName(),
				dataStr:  item.GUID,
				dataInt:  idx,
				selected: isSelected,
			}, listClip)

			rowBrush := uintptr(0)
			labelBrush := bText
			if !item.Connected && !isSelected {
				labelBrush = bMuted
			}
			if isSelected {
				rowBrush = bCyan
				labelBrush = bAccentTxt
			} else if idx == w.hoveredAdapterIdx {
				rowBrush = bPillHover
			}
			if rowBrush != 0 {
				gpFillRoundedRect(gfx, rowBrush, rowRect.Left, rowRect.Top, rowRect.Width(), rowRect.Height(), s(8))
			}

			// Tiny connection dot for quick visual scan.
			dotD := s(7)
			dotX := rowRect.Left + s(11)
			dotY := rowRect.Top + (rowRect.Height()-dotD)/2
			dotCol := pal.brandLime
			if !item.Connected {
				dotCol = scaleARGBAlpha(pal.textMuted, 0.45)
			} else if item.GUID == "" {
				dotCol = pal.brandCyan
			}
			if isSelected {
				dotCol = pal.accentText
			}
			if bDot, err := gpCreateSolidBrush(dotCol); err == nil {
				_, _, _ = procGdipFillEllipseI.Call(gfx, bDot, uintptr(dotX), uintptr(dotY), uintptr(dotD), uintptr(dotD))
				_, _, _ = procGdipDeleteBrush.Call(bDot)
			}

			tag := ""
			if item.GUID != "" {
				if !item.Connected {
					tag = "Offline"
				} else if item.IsVirtualOrVPN {
					tag = "VPN/Virtual"
				}
			}
			tagW := int32(0)
			if tag != "" {
				twF, _ := gpMeasureString(gfx, w.fontCaption, fmtTypo, tag)
				tagW = int32(math.Ceil(float64(twF))) + s(16)
				tagBr := bMuted
				if isSelected {
					tagBr = bAccentTxt
				}
				gpDrawString(gfx, w.fontCaption, fmtCenter, tagBr, tag, gpRectF{
					X: float32(rowRect.Right - tagW - s(4)), Y: float32(rowRect.Top), Width: float32(tagW), Height: float32(rowRect.Height()),
				})
			}

			txtX := dotX + dotD + s(9)
			maxTW := float32(rowRect.Right - txtX - tagW - s(10))
			gpDrawString(gfx, w.fontSmall, fmtNear, labelBrush, fitTextToWidth(gfx, w.fontSmall, fmtTypo, item.DisplayName(), maxTW), gpRectF{
				X: float32(txtX), Y: float32(rowRect.Top), Width: maxTW, Height: float32(rowRect.Height()),
			})
		}
		gpResetClip(gfx)
	}

	if needsScroll {
		trackRect := rect{
			Left:   rowRight + s(4),
			Top:    listTop,
			Right:  popX + popW - pad,
			Bottom: listTop + int32(visibleRows)*rowH - s(2),
		}
		w.adapterScrollTrack = trackRect
		w.controls = append(w.controls, uiControl{action: actAdapterScrollbar, bounds: trackRect})
		gpFillRoundedRect(gfx, bBadge, trackRect.Left, trackRect.Top, trackRect.Width(), trackRect.Height(), trackRect.Width()/2)
		thumbH := trackRect.Height() * int32(visibleRows) / int32(len(choices))
		if thumbH < s(20) {
			thumbH = s(20)
		}
		thumbTravel := trackRect.Height() - thumbH
		thumbY := trackRect.Top
		if maxScroll > 0 && thumbTravel > 0 {
			thumbY += int32(math.Round(float64(thumbTravel) * scrollPos / float64(maxScroll)))
		}
		thumbBrush := bMuted
		if w.adapterScrollDragging || w.hoveredAct == actAdapterScrollbar {
			thumbBrush = bCyan
		}
		gpFillRoundedRect(gfx, thumbBrush, trackRect.Left, thumbY, trackRect.Width(), thumbH, trackRect.Width()/2)
	} else {
		w.adapterScrollTrack = rect{}
	}

	if hasAnyDesc && hintH > 0 {
		footerText := "Hover an adapter to see driver details"
		if w.hoveredAdapterIdx >= 0 && w.hoveredAdapterIdx < len(choices) {
			ch := choices[w.hoveredAdapterIdx]
			if ch.GUID == "" {
				footerText = "Tracks all active physical connections"
			} else if ch.Description != "" && !strings.EqualFold(ch.Description, ch.Alias) {
				footerText = ch.Description
			} else {
				footerText = ch.DisplayName()
			}
		} else {
			for _, ch := range choices {
				if (ch.GUID == "" && cfg.NetworkAdapter == "") || (ch.GUID != "" && strings.EqualFold(ch.GUID, cfg.NetworkAdapter)) {
					if ch.GUID == "" {
						footerText = "Tracks all active physical connections"
					} else if ch.Description != "" && !strings.EqualFold(ch.Description, ch.Alias) {
						footerText = ch.Description
					}
					break
				}
			}
		}
		divY := popY + popH - hintH
		gpFillRoundedRect(gfx, bBadge, popX+pad, divY, popW-pad*2, 1, 0)
		gpDrawString(gfx, w.fontCaption, fmtNear, bMuted, fitTextToWidth(gfx, w.fontCaption, fmtTypo, footerText, float32(popW-pad*2-s(8))), gpRectF{
			X: float32(popX + pad + s(4)), Y: float32(divY + 1), Width: float32(popW - pad*2 - s(8)), Height: float32(hintH - s(3)),
		})
	}
}
