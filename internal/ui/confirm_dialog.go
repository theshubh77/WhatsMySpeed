package ui

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

type confirmKind int

const (
	confirmNone confirmKind = iota
	confirmClearHistory
	confirmResetCustom
	confirmResetPosition
)

type confirmSpec struct {
	title        string
	message      string
	confirmLabel string
	confirmW     int32
}

func confirmSpecFor(kind confirmKind) (confirmSpec, bool) {
	switch kind {
	case confirmClearHistory:
		return confirmSpec{
			title:        "Clear History?",
			message:      "This permanently deletes all saved hourly, daily, and speed test records.",
			confirmLabel: "Clear History",
			confirmW:     144,
		}, true
	case confirmResetCustom:
		return confirmSpec{
			title:        "Reset Customize Settings?",
			message:      "All widget display, layout, font, spacing, and color settings will return to defaults.",
			confirmLabel: "Reset",
			confirmW:     108,
		}, true
	case confirmResetPosition:
		return confirmSpec{
			title:        "Reset Position Settings?",
			message:      "Widget placement, offset, saved custom position, and drag lock will return to defaults.",
			confirmLabel: "Reset",
			confirmW:     108,
		}, true
	default:
		return confirmSpec{}, false
	}
}

func confirmActionNative(hwnd uintptr, title, message string) bool {
	if procMessageBoxW.Find() != nil {
		return false
	}
	titlePtr, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return false
	}
	msgPtr, err := windows.UTF16PtrFromString(message)
	if err != nil {
		return false
	}
	flags := uintptr(mbYesNo | mbIconWarning | mbDefButton2 | mbSetForeground)
	ret, _, _ := procMessageBoxW.Call(
		hwnd,
		uintptr(unsafe.Pointer(msgPtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		flags,
	)
	return ret == idYes
}

func (w *SettingsWindow) drawConfirmModal(
	gfx uintptr,
	pal dashboardPalette,
	width, height int32,
	dpi uint32,
	bBorder, bCard, bPill, bPillHover, bText, bMuted, fmtNear, fmtCenter uintptr,
) {
	spec, ok := confirmSpecFor(w.pendingConfirm)
	if !ok {
		return
	}
	s := func(px int32) int32 { return scaleDPIInt(px, dpi) }

	// Replace active hit controls so nothing behind the modal can be clicked or hovered.
	w.controls = w.controls[:0]

	scrimARGB := uint32(0xA605080F)
	shadowARGB := uint32(0x38000000)
	dangerBG := uint32(0xFFFB7185)
	dangerHoverBG := uint32(0xFFFDA4AF)
	dangerTxt := uint32(0xFF07131A)
	if pal.isLight {
		scrimARGB = 0x780F172A
		shadowARGB = 0x220F172A
		dangerBG = 0xFFBE123C
		dangerHoverBG = 0xFF9F1239
		dangerTxt = 0xFFFFFFFF
	}

	bScrim, _ := gpCreateSolidBrush(scrimARGB)
	bShadow, _ := gpCreateSolidBrush(shadowARGB)
	bDanger, _ := gpCreateSolidBrush(dangerBG)
	bDangerHover, _ := gpCreateSolidBrush(dangerHoverBG)
	bDangerTxt, _ := gpCreateSolidBrush(dangerTxt)
	defer func() {
		for _, b := range []uintptr{bScrim, bShadow, bDanger, bDangerHover, bDangerTxt} {
			if b != 0 {
				_, _, _ = procGdipDeleteBrush.Call(b)
			}
		}
	}()

	if bScrim != 0 {
		gpFillRoundedRect(gfx, bScrim, 0, 0, width, height, 0)
	}
	w.controls = append(w.controls, uiControl{
		action: actConfirmDismiss,
		bounds: rect{Left: 0, Top: 0, Right: width, Bottom: height},
	})

	cardW := s(432)
	if maxW := width - s(36); cardW > maxW && maxW > s(220) {
		cardW = maxW
	}
	cardH := s(206)
	cardX := (width - cardW) / 2
	cardY := (height - cardH) / 2
	cardR := s(16)

	if bShadow != 0 {
		gpFillRoundedRect(gfx, bShadow, cardX-s(2), cardY+s(4), cardW+s(4), cardH+s(4), cardR+s(2))
		gpFillRoundedRect(gfx, bShadow, cardX, cardY+s(2), cardW, cardH+s(2), cardR)
	}
	gpFillRoundedRect(gfx, bBorder, cardX, cardY, cardW, cardH, cardR)
	gpFillRoundedRect(gfx, bCard, cardX+1, cardY+1, cardW-2, cardH-2, cardR-1)

	// Blocker hit region keeps clicks on empty modal padding from dismissing the dialog.
	w.controls = append(w.controls, uiControl{
		action: actNone,
		bounds: rect{Left: cardX, Top: cardY, Right: cardX + cardW, Bottom: cardY + cardH},
	})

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
	if f, err := gpCreateFontPx(screenDC, fam, scaleDPIInt(16, dpi), 500); err == nil && f != 0 {
		bodyFont = f
		defer func() {
			_, _, _ = procGdipDeleteFont.Call(f)
		}()
	}

	pad := s(24)
	contentW := cardW - pad*2

	gpDrawString(gfx, titleFont, fmtNear, bText, spec.title, gpRectF{
		X:      float32(cardX + pad),
		Y:      float32(cardY + pad),
		Width:  float32(contentW),
		Height: float32(s(28)),
	})

	// Create wrapping string format so confirmation body flows naturally across lines.
	var fmtWrap uintptr
	if st, _, _ := procGdipCreateStringFormat.Call(0, 0, uintptr(unsafe.Pointer(&fmtWrap))); st == 0 && fmtWrap != 0 {
		_, _, _ = procGdipSetStringFormatAlign.Call(fmtWrap, uintptr(gpStringAlignmentNear))
		_, _, _ = procGdipSetStringFormatLineAlign.Call(fmtWrap, uintptr(gpStringAlignmentNear))
		defer func() {
			_, _, _ = procGdipDeleteStringFormat.Call(fmtWrap)
		}()
	} else {
		fmtWrap = fmtNear
	}
	gpDrawString(gfx, bodyFont, fmtWrap, bMuted, spec.message, gpRectF{
		X:      float32(cardX + pad),
		Y:      float32(cardY + pad + s(38)),
		Width:  float32(contentW),
		Height: float32(s(64)),
	})

	btnH := s(40)
	btnGap := s(10)
	btnY := cardY + cardH - pad - btnH
	confirmW := s(spec.confirmW)
	cancelW := s(104)

	confirmX := cardX + cardW - pad - confirmW
	cancelX := confirmX - btnGap - cancelW

	cancelCtrl := uiControl{
		action: actConfirmNo,
		bounds: rect{Left: cancelX, Top: btnY, Right: cancelX + cancelW, Bottom: btnY + btnH},
		label:  "Cancel",
	}
	confirmCtrl := uiControl{
		action: actConfirmYes,
		bounds: rect{Left: confirmX, Top: btnY, Right: confirmX + confirmW, Bottom: btnY + btnH},
		label:  spec.confirmLabel,
	}
	w.controls = append(w.controls, cancelCtrl, confirmCtrl)

	cancelBrush := bPill
	if w.hoveredAct == actConfirmNo {
		cancelBrush = bPillHover
	}
	gpFillRoundedRect(gfx, cancelBrush, cancelCtrl.bounds.Left, cancelCtrl.bounds.Top, cancelCtrl.bounds.Width(), btnH, btnH/2)
	gpDrawString(gfx, w.fontBody, fmtCenter, bText, cancelCtrl.label, gpRectF{
		X:      float32(cancelCtrl.bounds.Left),
		Y:      float32(cancelCtrl.bounds.Top),
		Width:  float32(cancelCtrl.bounds.Width()),
		Height: float32(btnH),
	})

	confirmBrush := bDanger
	if w.hoveredAct == actConfirmYes {
		confirmBrush = bDangerHover
	}
	gpFillRoundedRect(gfx, confirmBrush, confirmCtrl.bounds.Left, confirmCtrl.bounds.Top, confirmCtrl.bounds.Width(), btnH, btnH/2)
	gpDrawString(gfx, w.fontBody, fmtCenter, bDangerTxt, confirmCtrl.label, gpRectF{
		X:      float32(confirmCtrl.bounds.Left),
		Y:      float32(confirmCtrl.bounds.Top),
		Width:  float32(confirmCtrl.bounds.Width()),
		Height: float32(btnH),
	})
}
