package ui

import (
	"math"
	"time"
	"unsafe"

	"github.com/WhatsMySpeed/WhatsMySpeed/assets"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/config"
)

const (
	timerSupportPromptID  = 12
	supportPromptDelayMs  = 7000
	supportPromptRetryMs  = 2000
	supportPromptAnimDur  = 0.18
	bmcButtonSrcWidth     = 1090.0
	bmcButtonSrcHeight    = 306.0
	supportPromptTitle    = "Finding WhatsMySpeed useful?"
	supportPromptBody     = "WhatsMySpeed is completely free, open source, and always will be. If you find it useful, buying me a coffee is the easiest way to say thanks. Your support helps keep it maintained and improving."
	supportPromptDontShow = "Don't show again for 90 days"
)

var (
	closeCrossGlyphPoly = []gpPointI{
		{28, 22}, {50, 44}, {72, 22}, {78, 28},
		{56, 50}, {78, 72}, {72, 78}, {50, 56},
		{28, 78}, {22, 72}, {44, 50}, {22, 28},
	}
	supportOpenURL = openExternalURL
)

func (w *SettingsWindow) isSpeedTestRunning() bool {
	w.stMu.Lock()
	running := w.stRunning
	w.stMu.Unlock()
	return running
}

func (w *SettingsWindow) isMinimized() bool {
	if w.hwnd == 0 {
		return false
	}
	iconic, _, _ := procIsIconic.Call(w.hwnd)
	return iconic != 0
}

func (w *SettingsWindow) isSupportPromptBlocked() bool {
	return w.isMinimized() ||
		w.pendingConfirm != confirmNone ||
		w.fontPickerOpen ||
		w.labelPickerOpen ||
		w.adapterPickerOpen ||
		w.valueAnimPickerOpen ||
		w.activeSlider != actNone ||
		w.fontScrollDragging ||
		w.adapterScrollDragging ||
		w.valueAnimScrollDragging ||
		w.pageScrollDragging ||
		w.isSpeedTestRunning()
}

func (w *SettingsWindow) armSupportPromptTimer(delayMs uint32) {
	if w.hwnd == 0 {
		return
	}
	_, _, _ = procKillTimer.Call(w.hwnd, timerSupportPromptID)
	_, _, _ = procSetTimer.Call(w.hwnd, timerSupportPromptID, uintptr(delayMs), 0)
	w.supportPromptTimerOn = true
}

func (w *SettingsWindow) stopSupportPromptTimer() {
	if w.hwnd != 0 && w.supportPromptTimerOn {
		_, _, _ = procKillTimer.Call(w.hwnd, timerSupportPromptID)
	}
	w.supportPromptTimerOn = false
}

func (w *SettingsWindow) scheduleSupportPrompt() {
	if w.app == nil || w.hwnd == 0 || w.supportPromptOpen || w.supportPromptTimerOn {
		return
	}
	if !config.ShouldShowSupportPrompt(w.app.cfg, time.Now()) {
		return
	}
	w.armSupportPromptTimer(supportPromptDelayMs)
}

func (w *SettingsWindow) onSupportPromptTimer() {
	w.stopSupportPromptTimer()
	if w.app == nil || !w.isVisible() || w.supportPromptOpen {
		return
	}
	if !config.ShouldShowSupportPrompt(w.app.cfg, time.Now()) {
		return
	}
	if w.isSupportPromptBlocked() {
		w.armSupportPromptTimer(supportPromptRetryMs)
		return
	}
	w.openSupportPrompt(true)
}

func (w *SettingsWindow) openSupportPrompt(animate bool) {
	w.resetTooltipHover()
	w.closeFontPicker(false)
	w.closeLabelPicker()
	w.closeAdapterPicker()
	w.closeValueAnimPicker()
	w.setPressedTarget(actNone, "")
	w.hoveredAct = actNone
	w.hoveredDataStr = ""
	w.hoveredBounds = rect{}
	w.hoveredFontIdx = -1
	w.hoveredLabelIdx = -1
	w.hoveredAdapterIdx = -1
	w.hoveredValueAnimIdx = -1
	w.supportPromptOpen = true
	w.supportPromptDontShow = false
	if animate && w.isVisible() {
		w.supportPromptAnim.snap(0.0)
		w.supportPromptAnim.setTarget(1.0, supportPromptAnimDur, true)
		w.startAnimTimer()
	} else {
		w.supportPromptAnim.snap(1.0)
	}
	w.invalidate()
}

func (w *SettingsWindow) dismissSupportPrompt(openBMC bool) {
	if !w.supportPromptOpen {
		return
	}
	dontShow := w.supportPromptDontShow
	w.supportPromptOpen = false
	w.supportPromptDontShow = false
	w.supportPromptAnim.snap(0.0)
	w.setPressedTarget(actNone, "")
	w.hoveredAct = actNone
	w.hoveredDataStr = ""
	w.hoveredBounds = rect{}
	w.releaseSupportBMCBitmap()
	if w.app != nil {
		next := config.RecordSupportPromptDismissed(w.app.cfg, dontShow, time.Now())
		w.app.saveSupportPromptSchedule(next)
	}
	if openBMC && supportOpenURL != nil {
		supportOpenURL(w.hwnd, buyMeACoffeeURL)
	}
	w.invalidate()
}

func (w *SettingsWindow) ensureSupportBMCBitmap(dpi uint32) (bmp uintptr, bw, bh int32) {
	bh = scaleDPIInt(54, dpi)
	bw = int32(math.Round(float64(bh) * bmcButtonSrcWidth / bmcButtonSrcHeight))
	if w.bmcBtnBmp != 0 && w.bmcBtnW == bw && w.bmcBtnH == bh && w.bmcBtnDPI == dpi {
		return w.bmcBtnBmp, w.bmcBtnW, w.bmcBtnH
	}
	w.releaseSupportBMCBitmap()
	b, buf, _ := DecodePNGToBitmap(assets.BMCButtonPNG, bw, bh)
	if b != 0 {
		w.bmcBtnBmp = b
		w.bmcBtnBuf = buf
		w.bmcBtnW = bw
		w.bmcBtnH = bh
		w.bmcBtnDPI = dpi
	}
	return w.bmcBtnBmp, bw, bh
}

func (w *SettingsWindow) releaseSupportBMCBitmap() {
	if w.bmcBtnBmp != 0 {
		_, _, _ = procGdipDisposeImage.Call(w.bmcBtnBmp)
		w.bmcBtnBmp = 0
	}
	w.bmcBtnBuf = nil
	w.bmcBtnW = 0
	w.bmcBtnH = 0
	w.bmcBtnDPI = 0
}

func (w *SettingsWindow) drawSupportModal(
	gfx uintptr,
	pal dashboardPalette,
	width, height int32,
	dpi uint32,
	bBorder, bFaintBorder, bCard, bPill, bPillHover, bCyan, bText, bMuted, bAccentTxt, fmtCenter, fmtTypo uintptr,
) {
	if !w.supportPromptOpen {
		return
	}
	if dpi == 0 {
		dpi = 96
	}
	s := func(px int32) int32 { return scaleDPIInt(px, dpi) }

	// Replace active hit controls so nothing behind the modal can be clicked or hovered.
	w.controls = w.controls[:0]

	alpha := 1.0
	if w.supportPromptAnim.animating || w.supportPromptAnim.pos < 1.0 {
		alpha = clamp01(w.supportPromptAnim.pos)
	}
	slideY := int32(math.Round(float64(s(10)) * (1.0 - alpha)))

	scrimARGB := uint32(0xA605080F)
	shadowARGB := uint32(0x42000000)
	haloARGB := uint32(0x1C22D3EE)
	bmcGlowARGB := uint32(0x3CFFDD00)
	bmcShadowARGB := uint32(0x40000000)
	if pal.isLight {
		scrimARGB = 0x780F172A
		shadowARGB = 0x260F172A
		haloARGB = 0x160E7490
		bmcGlowARGB = 0x55EAB308
		bmcShadowARGB = 0x240F172A
	}

	bScrim, _ := gpCreateSolidBrush(scaleARGBAlpha(scrimARGB, alpha))
	bShadow, _ := gpCreateSolidBrush(shadowARGB)
	bHalo, _ := gpCreateSolidBrush(haloARGB)
	bBMCGlow, _ := gpCreateSolidBrush(bmcGlowARGB)
	bBMCShadow, _ := gpCreateSolidBrush(bmcShadowARGB)
	defer func() {
		for _, b := range []uintptr{bScrim, bShadow, bHalo, bBMCGlow, bBMCShadow} {
			if b != 0 {
				_, _, _ = procGdipDeleteBrush.Call(b)
			}
		}
	}()

	if bScrim != 0 {
		gpFillRoundedRect(gfx, bScrim, 0, 0, width, height, 0)
	}
	w.controls = append(w.controls, uiControl{
		action: actSupportDismiss,
		bounds: rect{Left: 0, Top: 0, Right: width, Bottom: height},
	})

	cardW := s(480)
	if maxW := width - s(36); cardW > maxW && maxW > s(240) {
		cardW = maxW
	}
	cardH := s(360)
	cardX := (width - cardW) / 2
	cardY := (height-cardH)/2 + slideY
	cardR := s(16)

	if bShadow != 0 {
		gpFillRoundedRect(gfx, bShadow, cardX-s(3), cardY+s(6), cardW+s(6), cardH+s(6), cardR+s(3))
		gpFillRoundedRect(gfx, bShadow, cardX, cardY+s(2), cardW, cardH+s(2), cardR)
	}
	gpFillRoundedRect(gfx, bBorder, cardX, cardY, cardW, cardH, cardR)
	gpFillRoundedRect(gfx, bCard, cardX+1, cardY+1, cardW-2, cardH-2, cardR-1)

	// Blocker hit region prevents empty card padding clicks from dismissing the modal.
	w.controls = append(w.controls, uiControl{
		action: actNone,
		bounds: rect{Left: cardX, Top: cardY, Right: cardX + cardW, Bottom: cardY + cardH},
	})

	// Subtle top-right close (X) icon button.
	closeIconSz := s(30)
	closeIconX := cardX + cardW - s(14) - closeIconSz
	closeIconY := cardY + s(14)
	closeIconCtrl := uiControl{
		action: actSupportClose,
		bounds: rect{Left: closeIconX, Top: closeIconY, Right: closeIconX + closeIconSz, Bottom: closeIconY + closeIconSz},
		label:  "Close",
	}
	w.controls = append(w.controls, closeIconCtrl)
	xHover := w.hoveredAct == actSupportClose && w.hoveredBounds == closeIconCtrl.bounds
	xHf := 0.0
	xDy := int32(0)
	if xHover {
		xHf = w.controlHoverFactor(actSupportClose, "")
		xDy = w.buttonPressOffsetY(dpi, actSupportClose, "")
	}
	if xHf > 0.001 {
		xBG := w.mixButtonFill(pal.cardBG, pal.pillHoverBG, pal.isLight, actSupportClose, "")
		if br, err := gpCreateSolidBrush(xBG); err == nil {
			gpFillRoundedRect(gfx, br, closeIconX, closeIconY+xDy, closeIconSz, closeIconSz, closeIconSz/2)
			_, _, _ = procGdipDeleteBrush.Call(br)
		}
	}
	xGlyphSz := s(16)
	xGlyphBr := bMuted
	if xHover && xHf > 0.35 {
		xGlyphBr = bText
	}
	gpFillScaledPolygon(
		gfx, xGlyphBr, closeCrossGlyphPoly, 100,
		closeIconX+(closeIconSz-xGlyphSz)/2,
		closeIconY+xDy+(closeIconSz-xGlyphSz)/2,
		xGlyphSz, xGlyphSz,
	)

	// App logo centered inside a soft brand halo.
	haloSz := s(56)
	haloX := cardX + (cardW-haloSz)/2
	haloY := cardY + s(24)
	if bHalo != 0 {
		gpFillRoundedRect(gfx, bHalo, haloX, haloY, haloSz, haloSz, haloSz/2)
	}
	logoSz := s(40)
	logoBmp := w.aboutLogoBmp
	if logoBmp == 0 {
		logoBmp = w.logoBmp
	}
	if logoBmp != 0 {
		_, _, _ = procGdipDrawImageRectI.Call(
			gfx, logoBmp,
			uintptr(cardX+(cardW-logoSz)/2),
			uintptr(haloY+(haloSz-logoSz)/2),
			uintptr(logoSz), uintptr(logoSz),
		)
	}

	fam := ""
	if w.app != nil {
		fam = w.app.fontFamily
	}
	if fam == "" {
		fam = ResolveTaskbarFontName()
	}
	screenDC, _, _ := procGetDC.Call(0)
	if screenDC != 0 {
		defer procReleaseDC.Call(0, screenDC)
	}
	titleFont := w.fontBody
	if f, err := gpCreateFontPx(screenDC, fam, scaleDPIInt(19, dpi), 700); err == nil && f != 0 {
		titleFont = f
		defer func() {
			_, _, _ = procGdipDeleteFont.Call(f)
		}()
	}
	bodyFont := w.fontCaption
	if f, err := gpCreateFontPx(screenDC, fam, scaleDPIInt(15, dpi), 500); err == nil && f != 0 {
		bodyFont = f
		defer func() {
			_, _, _ = procGdipDeleteFont.Call(f)
		}()
	}

	// Heading.
	gpDrawString(gfx, titleFont, fmtCenter, bText, supportPromptTitle, gpRectF{
		X:      float32(cardX + s(24)),
		Y:      float32(cardY + s(88)),
		Width:  float32(cardW - s(48)),
		Height: float32(s(28)),
	})

	// Wrapped centered body message.
	var fmtWrapCenter uintptr
	if st, _, _ := procGdipCreateStringFormat.Call(0, 0, uintptr(unsafe.Pointer(&fmtWrapCenter))); st == 0 && fmtWrapCenter != 0 {
		_, _, _ = procGdipSetStringFormatAlign.Call(fmtWrapCenter, uintptr(gpStringAlignmentCenter))
		_, _, _ = procGdipSetStringFormatLineAlign.Call(fmtWrapCenter, uintptr(gpStringAlignmentNear))
		defer func() {
			_, _, _ = procGdipDeleteStringFormat.Call(fmtWrapCenter)
		}()
	} else {
		fmtWrapCenter = fmtCenter
	}
	gpDrawString(gfx, bodyFont, fmtWrapCenter, bMuted, supportPromptBody, gpRectF{
		X:      float32(cardX + s(26)),
		Y:      float32(cardY + s(120)),
		Width:  float32(cardW - s(52)),
		Height: float32(s(92)),
	})

	// Buy Me a Coffee button using the official SVG rendered as a crisp transparent RGBA PNG.
	bmcBmp, bmcW, bmcH := w.ensureSupportBMCBitmap(dpi)
	bmcX := cardX + (cardW-bmcW)/2
	bmcY := cardY + s(222)
	bmcCtrl := uiControl{
		action: actSupportBMC,
		bounds: rect{Left: bmcX, Top: bmcY, Right: bmcX + bmcW, Bottom: bmcY + bmcH},
		label:  "Buy me a coffee",
	}
	w.controls = append(w.controls, bmcCtrl)

	bmcHf := w.controlHoverFactor(actSupportBMC, "")
	bmcDy := w.buttonPressOffsetY(dpi, actSupportBMC, "")
	if bmcHf > 0.35 && bmcDy == 0 {
		bmcDy = -s(1)
	}
	bmcR := int32(math.Round(float64(bmcH) * 24.48 / 153.0))
	if bmcHf > 0.05 && bBMCGlow != 0 {
		gpFillRoundedRect(gfx, bBMCGlow, bmcX-s(3), bmcY+bmcDy-s(3), bmcW+s(6), bmcH+s(6), bmcR+s(3))
	}
	if bBMCShadow != 0 {
		gpFillRoundedRect(gfx, bBMCShadow, bmcX, bmcY+bmcDy+s(3), bmcW, bmcH, bmcR)
	}
	if bmcBmp != 0 {
		_, _, _ = procGdipDrawImageRectI.Call(gfx, bmcBmp, uintptr(bmcX), uintptr(bmcY+bmcDy), uintptr(bmcW), uintptr(bmcH))
	} else {
		if bYellow, err := gpCreateSolidBrush(0xFFFFDD00); err == nil {
			gpFillRoundedRect(gfx, bYellow, bmcX, bmcY+bmcDy, bmcW, bmcH, bmcR)
			_, _, _ = procGdipDeleteBrush.Call(bYellow)
		}
		if bDark, err := gpCreateSolidBrush(0xFF0D0C23); err == nil {
			gpDrawString(gfx, w.fontBody, fmtCenter, bDark, "Buy me a coffee", gpRectF{
				X: float32(bmcX), Y: float32(bmcY + bmcDy), Width: float32(bmcW), Height: float32(bmcH),
			})
			_, _, _ = procGdipDeleteBrush.Call(bDark)
		}
	}

	// Footer divider.
	divY := cardY + cardH - s(60)
	gpFillRoundedRect(gfx, bFaintBorder, cardX+s(20), divY, cardW-s(40), 1, 0)

	footerMidY := divY + s(30)
	padX := s(22)

	// Footer right: Close pill button (measured first so checkbox label never overlaps on narrow viewports).
	btnW := s(96)
	btnH := s(34)
	btnX := cardX + cardW - padX - btnW
	btnY := footerMidY - btnH/2

	// Footer left: checkbox "Don't show again for 90 days".
	boxSz := s(16)
	gap := s(8)
	chkX := cardX + padX
	chkY := footerMidY - boxSz/2
	maxChkTextW := btnX - s(12) - (chkX + boxSz + gap)
	if maxChkTextW < s(40) {
		maxChkTextW = s(40)
	}
	chkLabel := fitTextToWidth(gfx, w.fontSmall, fmtTypo, supportPromptDontShow, float32(maxChkTextW))
	chkTextWFloat, _ := gpMeasureString(gfx, w.fontSmall, fmtTypo, chkLabel)
	chkTextW := int32(math.Ceil(float64(chkTextWFloat)))
	if chkTextW > maxChkTextW {
		chkTextW = maxChkTextW
	}
	chkCtrl := uiControl{
		action:   actSupportDontShowToggle,
		bounds:   rect{Left: chkX - s(4), Top: divY + s(8), Right: chkX + boxSz + gap + chkTextW + s(6), Bottom: cardY + cardH - s(8)},
		label:    supportPromptDontShow,
		selected: w.supportPromptDontShow,
	}
	w.controls = append(w.controls, chkCtrl)

	chkR := s(4)
	if w.supportPromptDontShow {
		gpFillRoundedRect(gfx, bCyan, chkX, chkY, boxSz, boxSz, chkR)
		gpFillScaledPolygon(gfx, bAccentTxt, checkMarkGlyphPoly, 100, chkX+s(2), chkY+s(2), boxSz-s(4), boxSz-s(4))
	} else {
		chkCol := w.mixButtonFill(pal.pillBG, pal.pillHoverBG, pal.isLight, actSupportDontShowToggle, "")
		if brBdr, err := gpCreateSolidBrush(pal.tickColor); err == nil {
			gpFillRoundedRect(gfx, brBdr, chkX, chkY, boxSz, boxSz, chkR)
			_, _, _ = procGdipDeleteBrush.Call(brBdr)
		} else {
			gpFillRoundedRect(gfx, bBorder, chkX, chkY, boxSz, boxSz, chkR)
		}
		if br, err := gpCreateSolidBrush(chkCol); err == nil {
			gpFillRoundedRect(gfx, br, chkX+1, chkY+1, boxSz-2, boxSz-2, chkR-1)
			_, _, _ = procGdipDeleteBrush.Call(br)
		} else {
			gpFillRoundedRect(gfx, bPill, chkX+1, chkY+1, boxSz-2, boxSz-2, chkR-1)
		}
	}
	chkTxtBr := bMuted
	if w.supportPromptDontShow || controlMatches(w.hoveredAct, w.hoveredDataStr, actSupportDontShowToggle, "") {
		chkTxtBr = bText
	}
	gpDrawString(gfx, w.fontSmall, fmtTypo, chkTxtBr, chkLabel, gpRectF{
		X:      float32(chkX + boxSz + gap),
		Y:      float32(footerMidY - s(10)),
		Width:  float32(chkTextW + s(4)),
		Height: float32(s(20)),
	})

	closeBtnCtrl := uiControl{
		action: actSupportClose,
		bounds: rect{Left: btnX, Top: btnY, Right: btnX + btnW, Bottom: btnY + btnH},
		label:  "Close",
	}
	w.controls = append(w.controls, closeBtnCtrl)

	closeBtnHover := w.hoveredAct == actSupportClose && w.hoveredBounds == closeBtnCtrl.bounds
	closeBtnBase := pal.pillBG
	closeBtnHoverBG := pal.pillHoverBG
	closeBtnDy := int32(0)
	if closeBtnHover {
		closeBtnDy = w.buttonPressOffsetY(dpi, actSupportClose, "")
		if br, err := gpCreateSolidBrush(w.mixButtonFill(closeBtnBase, closeBtnHoverBG, pal.isLight, actSupportClose, "")); err == nil {
			gpFillRoundedRect(gfx, br, btnX, btnY+closeBtnDy, btnW, btnH, btnH/2)
			_, _, _ = procGdipDeleteBrush.Call(br)
		} else {
			gpFillRoundedRect(gfx, bPillHover, btnX, btnY+closeBtnDy, btnW, btnH, btnH/2)
		}
	} else {
		gpFillRoundedRect(gfx, bPill, btnX, btnY, btnW, btnH, btnH/2)
	}
	gpDrawString(gfx, w.fontBody, fmtCenter, bText, "Close", gpRectF{
		X:      float32(btnX),
		Y:      float32(btnY + closeBtnDy),
		Width:  float32(btnW),
		Height: float32(btnH),
	})
}
