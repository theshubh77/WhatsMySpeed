package ui

import (
	"context"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/WhatsMySpeed/WhatsMySpeed/assets"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/config"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/speedtest"
	"golang.org/x/sys/windows"
)

const (
	settingsClassName = "WhatsMySpeedDashboardWindow"
	sponsorURL        = "https://github.com/sponsors/theshubh77"
	repoURL           = "https://github.com/theshubh77/WhatsMySpeed"
	linkedinURL       = "https://www.linkedin.com/in/theshubh77"

	baseWindowW        = 656
	baseWindowH        = 804
	timerAnimID        = 10
	animIntervalMs     = 16
	switchAnimDuration = 0.16
)

type settingsTab int

const (
	tabGeneral settingsTab = iota
	tabCustomize
)

type controlAction int

const (
	actNone controlAction = iota
	actSpeedTestToggle
	actTabGeneral
	actTabCustomize
	actThemeLight
	actThemeDark
	actThemeSystem
	actModeBoth
	actModeDownload
	actModeUpload
	actModeHide
	actLabelArrows
	actLabelUD
	actLabelWords
	actLayoutStackU
	actLayoutStackD
	actLayoutInline
	actLayoutCompact
	actUnitBytes
	actUnitBits
	actPosTray
	actPosLeft
	actPosCustom
	actLockPosition
	actOffsetMinus
	actOffsetReset
	actOffsetPlus
	actFontPrev
	actFontNext
	actFontDropdown
	actFontOption
	actFontDropdownDismiss
	actFontSearchFocus
	actFontSearchClear
	actFontScrollbar
	actFontSizeMinus
	actFontSizeReset
	actFontSizePlus
	actSliderFontSize
	actSliderOpacity
	actWeightRegular
	actWeightMedium
	actWeightBold
	actPadTight
	actPadNormal
	actPadWide
	actStyleSeamless
	actStyleSoft
	actStylePill
	actColorAuto
	actColorBrand
	actColorCyan
	actColorLime
	actColorAmber
	actColorRose
	actResetCustom
	actAutoStart
	actGitHub
	actSponsor
	actLinkedIn
)

type uiControl struct {
	action   controlAction
	bounds   rect
	label    string
	dataStr  string
	dataInt  int
	selected bool
	isSwitch bool
	isButton bool
	iconBmp  uintptr
	iconSize int32
}

type dashboardPalette struct {
	isLight     bool
	windowBG    uint32
	cardBG      uint32
	cardBorder  uint32
	faintBorder uint32
	pillBG      uint32
	pillHoverBG uint32
	brandCyan   uint32
	brandLime   uint32
	brandMint   uint32
	heartPink   uint32
	accentText  uint32
	textPrimary uint32
	textMuted   uint32
	trackBG     uint32
	tickColor   uint32
	switchOffBG uint32
	knobARGB    uint32
	badgeBG     uint32
}

func getDashboardPalette(isLight bool) dashboardPalette {
	if isLight {
		return dashboardPalette{
			isLight:     true,
			windowBG:    0xFFF4F7FA,
			cardBG:      0xFFFFFFFF,
			cardBorder:  0xFFE2E8F0,
			faintBorder: 0x180F172A,
			pillBG:      0xFFEDF2F7,
			pillHoverBG: 0xFFE2E8F0,
			brandCyan:   0xFF0E7490,
			brandLime:   0xFF4D7C0F,
			brandMint:   0xFF0F766E,
			heartPink:   0xFFBE185D,
			accentText:  0xFFFFFFFF,
			textPrimary: 0xFF0F172A,
			textMuted:   0xFF475569,
			trackBG:     0xFFE2E8F0,
			tickColor:   0xFFCBD5E1,
			switchOffBG: 0xFFCBD5E1,
			knobARGB:    0xFFFFFFFF,
			badgeBG:     0xFFEDF2F7,
		}
	}
	// Brand palette derived directly from WhatsMySpeed logo (#0B0F19, #22D3EE, #A3E635).
	return dashboardPalette{
		isLight:     false,
		windowBG:    0xFF0B0F19,
		cardBG:      0xFF121826,
		cardBorder:  0xFF1E293B,
		faintBorder: 0x16FFFFFF,
		pillBG:      0xFF1A2233,
		pillHoverBG: 0xFF232E45,
		brandCyan:   0xFF22D3EE,
		brandLime:   0xFFA3E635,
		brandMint:   0xFF5EEAD4,
		heartPink:   0xFFF472B6,
		accentText:  0xFF07131A,
		textPrimary: 0xFFF8FAFC,
		textMuted:   0xFF94A3B8,
		trackBG:     0xFF1D273B,
		tickColor:   0xFF2E3D59,
		switchOffBG: 0xFF28354D,
		knobARGB:    0xFFFFFFFF,
		badgeBG:     0xFF131A29,
	}
}

// SettingsWindow implements the minimal, brand-styled WhatsMySpeed window with
// a speedometer gauge, theme switcher, GitHub link, and taskbar configuration pills.
type SettingsWindow struct {
	app          *App
	hwnd         uintptr
	classReg     bool
	hIconSmall   uintptr
	hIconBig     uintptr
	dpi          uint32
	clientW      int32
	clientH      int32
	hoveredAct   controlAction
	tracking     bool
	activeTab    settingsTab
	fontFamilies []string
	controls     []uiControl

	activeSlider       controlAction
	activeSliderBounds rect
	fontPickerOpen     bool
	fontSearch         string
	fontPickerScroll   int
	hoveredFontIdx     int
	fontTriggerBounds  rect
	fontScrollTrack    rect
	fontScrollDragging bool
	fontPickerVisible  int
	fontPickerTotal    int

	// Offscreen DIB for flicker-free WM_PAINT.
	memDC     uintptr
	hBitmap   uintptr
	oldBitmap uintptr
	pBits     unsafe.Pointer
	gpBitmap  uintptr
	dibW      int32
	dibH      int32

	// Cached fonts & vector icons.
	fontTitle         uintptr
	fontBody          uintptr
	fontSmall         uintptr
	fontCaption       uintptr
	fontCaps          uintptr
	fontGaugeHero     uintptr
	fontGaugeUnit     uintptr
	fontPillMetric    uintptr
	logoBmp           uintptr
	logoBuf           []byte
	sunBmp            uintptr
	sunBuf            []byte
	sunSelBmp         uintptr
	sunSelBuf         []byte
	moonBmp           uintptr
	moonBuf           []byte
	moonSelBmp        uintptr
	moonSelBuf        []byte
	monBmp            uintptr
	monBuf            []byte
	monSelBmp         uintptr
	monSelBuf         []byte
	githubBmp         uintptr
	githubBuf         []byte
	heartBmp          uintptr
	heartBuf          []byte
	madeHeartBmp      uintptr
	madeHeartBuf      []byte
	dlSmallBmp        uintptr
	dlSmallBuf        []byte
	ulSmallBmp        uintptr
	ulSmallBuf        []byte
	dlMetricBmp       uintptr
	dlMetricBuf       []byte
	ulMetricBmp       uintptr
	ulMetricBuf       []byte
	switchOnBmp       uintptr
	switchOnBuf       []byte
	switchOffBmp      uintptr
	switchOffBuf      []byte
	switchOffHoverBmp uintptr
	switchOffHoverBuf []byte
	switchAnimBuf     []byte
	themeSlideBuf     []byte
	themeIconBlendBuf []byte
	thIconPx          int32
	resDPI            uint32
	resLight          bool

	// Speed test runtime state & 60fps UI/gauge smoothing.
	stMu            sync.Mutex
	stRunning       bool
	stCancel        context.CancelFunc
	stProgress      speedtest.Progress
	stGaugeScaleMax float64
	animTimerOn     bool
	animLastTick    time.Time
	animGaugeFrac   float64
	animDisplay     float64
	switchPos       float64
	switchFrom      float64
	switchTarget    float64
	switchElapsed   float64
	switchDur       float64
	switchAnimating bool
	themePos        float64
	themeFrom       float64
	themeTarget     float64
	themeElapsed    float64
	themeDur        float64
	themeAnimating  bool
}

// NewSettingsWindow creates a SettingsWindow bound to app.
func NewSettingsWindow(app *App) *SettingsWindow {
	initPos := 0.0
	initTheme := 2.0
	if app != nil {
		if app.cfg.StartWithWindows {
			initPos = 1.0
		}
		initTheme = themeIdxFromMode(app.cfg.Theme)
	}
	return &SettingsWindow{
		app: app,
		stProgress: speedtest.Progress{
			Phase: speedtest.PhaseIdle,
		},
		hoveredFontIdx:  -1,
		stGaugeScaleMax: 1000,
		switchPos:       initPos,
		switchFrom:      initPos,
		switchTarget:    initPos,
		themePos:        initTheme,
		themeFrom:       initTheme,
		themeTarget:     initTheme,
	}
}

func (w *SettingsWindow) isWindowLightTheme() bool {
	return resolveThemeIsLight(w.app.cfg.Theme)
}

// Show displays and focuses the WhatsMySpeed window.
func (w *SettingsWindow) Show(startSpeedTest bool) {
	w.showWithTab(startSpeedTest, w.activeTab)
}

// ShowCustomize opens and focuses the WhatsMySpeed window directly on the Customize tab.
func (w *SettingsWindow) ShowCustomize() {
	w.showWithTab(false, tabCustomize)
}

func (w *SettingsWindow) showWithTab(startSpeedTest bool, tab settingsTab) {
	w.activeTab = tab
	if w.hwnd == 0 {
		if err := w.create(); err != nil {
			return
		}
	}

	if !startSpeedTest {
		w.stMu.Lock()
		if !w.stRunning && (w.stProgress.Phase == speedtest.PhaseCancelled || w.stProgress.Phase == speedtest.PhaseError) {
			w.stProgress = speedtest.Progress{Phase: speedtest.PhaseIdle}
			w.animGaugeFrac = 0
			w.animDisplay = 0
		}
		w.stMu.Unlock()
	}

	w.syncSwitchState(false)
	w.syncThemeState(false)
	w.applyTitleBarTheme()
	w.ensureOnScreen()
	if iconic, _, _ := procIsIconic.Call(w.hwnd); iconic != 0 {
		_, _, _ = procShowWindow.Call(w.hwnd, swRestore)
	} else {
		_, _, _ = procShowWindow.Call(w.hwnd, swShowNormal)
	}
	_, _, _ = procSetWindowPos.Call(w.hwnd, hwndTop, 0, 0, 0, 0, swpNoMove|swpNoSize|swpShowWindow)
	_, _, _ = procSetForegroundWindow.Call(w.hwnd)
	w.invalidate()

	if startSpeedTest {
		w.startSpeedTest()
	}
}

func (w *SettingsWindow) isVisible() bool {
	if w.hwnd == 0 {
		return false
	}
	vis, _, _ := procIsWindowVisible.Call(w.hwnd)
	return vis != 0
}

// RefreshAppearance forces a repaint and syncs title bar theme.
func (w *SettingsWindow) RefreshAppearance() {
	if w.hwnd == 0 {
		return
	}
	w.syncSwitchState(true)
	w.syncThemeState(true)
	w.applyTitleBarTheme()
	if w.isVisible() {
		w.invalidate()
	}
}

// NotifySampleUpdated refreshes the live header readout when the window is visible.
func (w *SettingsWindow) NotifySampleUpdated() {
	if w.isVisible() {
		w.invalidate()
	}
}

// CancelSpeedTest stops any active background speed test.
func (w *SettingsWindow) CancelSpeedTest() {
	w.stMu.Lock()
	cancel := w.stCancel
	w.stMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// Destroy releases window handles and GDI/GDI+ resources.
func (w *SettingsWindow) Destroy() {
	w.stopAnimTimer()
	w.CancelSpeedTest()
	w.releaseDrawResources()
	if w.hwnd != 0 {
		_, _, _ = procDestroyWindow.Call(w.hwnd)
		w.hwnd = 0
	}
	if w.hIconSmall != 0 {
		_, _, _ = procDestroyIcon.Call(w.hIconSmall)
		w.hIconSmall = 0
	}
	if w.hIconBig != 0 {
		_, _, _ = procDestroyIcon.Call(w.hIconBig)
		w.hIconBig = 0
	}
}

func (w *SettingsWindow) create() error {
	hInst := getModuleHandle()
	clsPtr, err := windows.UTF16PtrFromString(settingsClassName)
	if err != nil {
		return err
	}
	titlePtr, err := windows.UTF16PtrFromString(config.AppName)
	if err != nil {
		return err
	}

	if !w.classReg {
		hCursor, _, _ := procLoadCursorW.Call(0, idcArrow)
		wcx := wndClassExW{
			CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			Style:         csHRedraw | csVRedraw,
			LpfnWndProc:   windows.NewCallback(settingsWndProc),
			HInstance:     hInst,
			HCursor:       hCursor,
			LpszClassName: clsPtr,
		}
		_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wcx)))
		w.classReg = true
	}

	dpi := w.app.currentDPI
	if dpi == 0 {
		dpi = getSystemDPI()
	}
	w.dpi = dpi

	style := uintptr(wsOverlapped | wsCaption | wsSysMenu | wsMinimizeBox)
	work, _ := w.targetWorkArea()
	winW, winH, posX, posY := w.fitAndCenterInWorkArea(work, dpi, style)

	hwnd, _, callErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(clsPtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		style,
		uintptr(posX),
		uintptr(posY),
		uintptr(winW),
		uintptr(winH),
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW(settings) failed: %w", callErr)
	}
	w.hwnd = hwnd

	w.hIconSmall, _ = CreatePNGHICON(assets.AppLogoPNG, scaleDPIInt(16, dpi), scaleDPIInt(16, dpi))
	w.hIconBig, _ = CreatePNGHICON(assets.AppLogoPNG, scaleDPIInt(32, dpi), scaleDPIInt(32, dpi))
	if w.hIconSmall == 0 {
		w.hIconSmall, _ = CreateSizedHICON(assets.IconGaugeBold, scaleDPIInt(16, dpi), scaleDPIInt(16, dpi), 0xFF22D3EE)
	}
	if w.hIconBig == 0 {
		w.hIconBig, _ = CreateSizedHICON(assets.IconGaugeBold, scaleDPIInt(32, dpi), scaleDPIInt(32, dpi), 0xFF22D3EE)
	}
	if w.hIconSmall != 0 {
		_, _, _ = procSendMessageW.Call(w.hwnd, wmSetIcon, iconSmall, w.hIconSmall)
	}
	if w.hIconBig != 0 {
		_, _, _ = procSendMessageW.Call(w.hwnd, wmSetIcon, iconBig, w.hIconBig)
	}

	var cr rect
	_, _, _ = procGetClientRect.Call(w.hwnd, uintptr(unsafe.Pointer(&cr)))
	w.clientW = cr.Width()
	w.clientH = cr.Height()
	w.applyTitleBarTheme()
	return nil
}

func (w *SettingsWindow) calcWindowSizeForClient(baseClientW, baseClientH int32, dpi uint32, style uintptr) (int32, int32) {
	cw := scaleDPIInt(baseClientW, dpi)
	ch := scaleDPIInt(baseClientH, dpi)
	rc := rect{Left: 0, Top: 0, Right: cw, Bottom: ch}
	if procAdjustWindowRectExForDpi.Find() == nil {
		_, _, _ = procAdjustWindowRectExForDpi.Call(uintptr(unsafe.Pointer(&rc)), style, 0, 0, uintptr(dpi))
	} else {
		_, _, _ = procAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&rc)), style, 0, 0)
	}
	return rc.Width(), rc.Height()
}

func (w *SettingsWindow) targetWorkArea() (rect, bool) {
	if w.app != nil && w.app.taskbarHWND != 0 {
		if r, ok := monitorWorkAreaForWindow(w.app.taskbarHWND); ok {
			return r, true
		}
	}
	var pt point
	if ok, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt))); ok != 0 {
		if r, mOK := monitorWorkAreaForPoint(pt); mOK {
			return r, true
		}
	}
	sw, _, _ := procGetSystemMetrics.Call(smCxScreen)
	sh, _, _ := procGetSystemMetrics.Call(smCyScreen)
	if sw > 0 && sh > 0 {
		return rect{Left: 0, Top: 0, Right: int32(sw), Bottom: int32(sh)}, true
	}
	return rect{}, false
}

func fitClientDimensionsForWorkArea(baseClientW, baseClientH int32, work rect, dpi uint32, style uintptr, winW, winH int32) (int32, int32) {
	if work.Empty() {
		return winW, winH
	}
	margin := scaleDPIInt(16, dpi)
	maxW := work.Width() - margin
	maxH := work.Height() - margin
	if maxW < 320 {
		maxW = work.Width()
	}
	if maxH < 360 {
		maxH = work.Height()
	}
	if winW <= maxW && winH <= maxH {
		return winW, winH
	}

	rawCW := scaleDPIInt(baseClientW, dpi)
	rawCH := scaleDPIInt(baseClientH, dpi)
	chromeW := winW - rawCW
	chromeH := winH - rawCH
	if chromeW < 0 {
		chromeW = 0
	}
	if chromeH < 0 {
		chromeH = 0
	}

	availCW := maxW - chromeW
	availCH := maxH - chromeH
	if availCW <= 0 || availCH <= 0 || rawCW <= 0 || rawCH <= 0 {
		return winW, winH
	}
	scaleX := float64(availCW) / float64(rawCW)
	scaleY := float64(availCH) / float64(rawCH)
	scale := scaleX
	if scaleY < scale {
		scale = scaleY
	}
	if scale > 1.0 {
		scale = 1.0
	}
	if scale < 0.55 {
		scale = 0.55
	}
	fitW := int32(math.Floor(float64(rawCW)*scale)) + chromeW
	fitH := int32(math.Floor(float64(rawCH)*scale)) + chromeH
	if fitW > work.Width() {
		fitW = work.Width()
	}
	if fitH > work.Height() {
		fitH = work.Height()
	}
	return fitW, fitH
}

func (w *SettingsWindow) fitAndCenterInWorkArea(work rect, dpi uint32, style uintptr) (winW, winH, posX, posY int32) {
	winW, winH = w.calcWindowSizeForClient(baseWindowW, baseWindowH, dpi, style)
	winW, winH = fitClientDimensionsForWorkArea(baseWindowW, baseWindowH, work, dpi, style, winW, winH)
	if !work.Empty() {
		posX = work.Left + (work.Width()-winW)/2
		posY = work.Top + (work.Height()-winH)/2
		if posX < work.Left {
			posX = work.Left
		}
		if posY < work.Top {
			posY = work.Top
		}
		return winW, winH, posX, posY
	}
	return winW, winH, 20, 20
}

func (w *SettingsWindow) ensureOnScreen() {
	if w.hwnd == 0 {
		return
	}
	cur, ok := getWindowRect(w.hwnd)
	if !ok || cur.Empty() {
		return
	}
	work, wOK := monitorWorkAreaForWindow(w.hwnd)
	if !wOK || work.Empty() {
		work, wOK = w.targetWorkArea()
	}
	if !wOK || work.Empty() {
		return
	}
	style := uintptr(wsOverlapped | wsCaption | wsSysMenu | wsMinimizeBox)
	winW, winH := fitClientDimensionsForWorkArea(baseWindowW, baseWindowH, work, w.dpi, style, cur.Width(), cur.Height())
	x, y := cur.Left, cur.Top
	if x+winW > work.Right {
		x = work.Right - winW
	}
	if y+winH > work.Bottom {
		y = work.Bottom - winH
	}
	if x < work.Left {
		x = work.Left
	}
	if y < work.Top {
		y = work.Top
	}
	if x != cur.Left || y != cur.Top || winW != cur.Width() || winH != cur.Height() {
		_, _, _ = procSetWindowPos.Call(w.hwnd, 0, uintptr(x), uintptr(y), uintptr(winW), uintptr(winH), swpNoZOrder|swpNoActivate)
	}
}

func (w *SettingsWindow) applyTitleBarTheme() {
	if w.hwnd == 0 || procDwmSetWindowAttribute.Find() != nil {
		return
	}
	var useDark uint32
	if !w.isWindowLightTheme() {
		useDark = 1
	}
	_, _, _ = procDwmSetWindowAttribute.Call(
		w.hwnd,
		dwmwaUseImmersiveDarkMode,
		uintptr(unsafe.Pointer(&useDark)),
		4,
	)
}

func (w *SettingsWindow) invalidate() {
	if w.hwnd != 0 {
		_, _, _ = procInvalidateRect.Call(w.hwnd, 0, 0)
	}
}

func settingsWndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	activeAppMu.Lock()
	app := activeApp
	activeAppMu.Unlock()

	if app == nil || app.settings == nil || app.settings.hwnd != hwnd {
		ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
		return ret
	}
	return app.settings.handleMessage(message, wParam, lParam)
}

func (w *SettingsWindow) handleMessage(message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmEraseBkgnd:
		return 1

	case wmSize:
		w.clientW = int32(loWord(lParam))
		w.clientH = int32(int16((lParam >> 16) & 0xFFFF))
		w.invalidate()
		return 0

	case wmDpiChanged:
		newDPI := uint32(loWord(wParam))
		if newDPI > 0 {
			w.dpi = newDPI
			style := uintptr(wsOverlapped | wsCaption | wsSysMenu | wsMinimizeBox)
			winW, winH := w.calcWindowSizeForClient(baseWindowW, baseWindowH, newDPI, style)
			work, wOK := monitorWorkAreaForWindow(w.hwnd)
			if wOK {
				winW, winH = fitClientDimensionsForWorkArea(baseWindowW, baseWindowH, work, newDPI, style, winW, winH)
			}
			if suggested, sOK := copyRectFromLParam(lParam); sOK {
				x, y := suggested.Left, suggested.Top
				if wOK && !work.Empty() {
					if x+winW > work.Right {
						x = work.Right - winW
					}
					if y+winH > work.Bottom {
						y = work.Bottom - winH
					}
					if x < work.Left {
						x = work.Left
					}
					if y < work.Top {
						y = work.Top
					}
				}
				_, _, _ = procSetWindowPos.Call(
					w.hwnd, 0,
					uintptr(x), uintptr(y),
					uintptr(winW), uintptr(winH),
					swpNoZOrder|swpNoActivate,
				)
			} else {
				_, _, _ = procSetWindowPos.Call(
					w.hwnd, 0, 0, 0,
					uintptr(winW), uintptr(winH),
					swpNoMove|swpNoZOrder|swpNoActivate,
				)
			}
		}
		w.invalidate()
		return 0

	case wmMouseMove:
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		if w.activeSlider != actNone {
			w.applySliderAtX(w.activeSlider, w.activeSliderBounds, x, false)
			return 0
		}
		if w.fontScrollDragging {
			w.scrollFontPickerToY(y)
			return 0
		}
		ctrl := w.hitTestControl(x, y)
		act := actNone
		hoverFontIdx := -1
		if ctrl != nil {
			act = ctrl.action
			if act == actFontOption {
				hoverFontIdx = ctrl.dataInt
			}
		}
		if act != w.hoveredAct || hoverFontIdx != w.hoveredFontIdx {
			w.hoveredAct = act
			w.hoveredFontIdx = hoverFontIdx
			w.invalidate()
		}
		if !w.tracking {
			tme := trackMouseEventStruct{
				CbSize:    uint32(unsafe.Sizeof(trackMouseEventStruct{})),
				DwFlags:   tmeLeave,
				HwndTrack: w.hwnd,
			}
			ok, _, _ := procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			w.tracking = ok != 0
		}
		return 0

	case wmMouseLeave:
		w.tracking = false
		if w.hoveredAct != actNone || w.hoveredFontIdx != -1 {
			w.hoveredAct = actNone
			w.hoveredFontIdx = -1
			w.invalidate()
		}
		return 0

	case wmSetCursor:
		if loWord(lParam) == 1 && (w.hoveredAct != actNone || w.activeSlider != actNone || w.fontScrollDragging) {
			hHand, _, _ := procLoadCursorW.Call(0, idcHand)
			if hHand != 0 {
				_, _, _ = procSetCursor.Call(hHand)
				return 1
			}
		}

	case wmLButtonDown:
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		if ctrl := w.hitTestControl(x, y); ctrl != nil {
			if ctrl.action == actSliderFontSize || ctrl.action == actSliderOpacity {
				w.activeSlider = ctrl.action
				w.activeSliderBounds = ctrl.bounds
				_, _, _ = procSetCapture.Call(w.hwnd)
				w.applySliderAtX(ctrl.action, ctrl.bounds, x, false)
				return 0
			}
			if ctrl.action == actFontScrollbar {
				w.fontScrollDragging = true
				w.fontScrollTrack = ctrl.bounds
				_, _, _ = procSetCapture.Call(w.hwnd)
				w.scrollFontPickerToY(y)
				return 0
			}
		}
		return 0

	case wmLButtonUp:
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		if w.activeSlider != actNone {
			act := w.activeSlider
			bounds := w.activeSliderBounds
			w.activeSlider = actNone
			_, _, _ = procReleaseCapture.Call()
			w.applySliderAtX(act, bounds, x, true)
			return 0
		}
		if w.fontScrollDragging {
			w.fontScrollDragging = false
			_, _, _ = procReleaseCapture.Call()
			return 0
		}
		if ctrl := w.hitTestControl(x, y); ctrl != nil {
			w.handleControlAction(ctrl)
		}
		return 0

	case wmCaptureChanged, wmCancelMode:
		if w.activeSlider != actNone {
			w.activeSlider = actNone
			if w.app != nil {
				w.app.ApplyConfig(w.app.cfg)
			}
		}
		w.fontScrollDragging = false
		return 0

	case wmMouseWheel:
		delta := int16((wParam >> 16) & 0xFFFF)
		if delta != 0 && w.activeTab == tabCustomize {
			step := 1
			if delta < 0 {
				step = -1
			}
			if w.fontPickerOpen {
				w.stepFontPickerScroll(-step * 2)
				return 0
			}
			if w.hoveredAct == actSliderFontSize && w.app != nil {
				next := w.app.cfg
				next.FontSize = stepOverlayFontSize(next.FontSize, step)
				w.app.ApplyConfig(next)
				return 0
			}
			if w.hoveredAct == actSliderOpacity && w.app != nil {
				next := w.app.cfg
				next.WidgetOpacity = config.NormalizeWidgetOpacity(next.WidgetOpacity + step*5)
				w.app.ApplyConfig(next)
				return 0
			}
		}

	case wmKeyDown:
		if w.fontPickerOpen {
			switch uint32(wParam) {
			case vkEscape:
				w.fontPickerOpen = false
				w.invalidate()
				return 0
			case vkBack:
				if len(w.fontSearch) > 0 {
					runes := []rune(w.fontSearch)
					w.fontSearch = string(runes[:len(runes)-1])
					w.fontPickerScroll = 0
					w.invalidate()
				}
				return 0
			case vkDown:
				w.stepFontPickerScroll(1)
				return 0
			case vkUp:
				w.stepFontPickerScroll(-1)
				return 0
			}
		}

	case wmChar:
		if w.fontPickerOpen {
			ch := rune(wParam)
			if ch >= 32 && ch != 127 {
				if len([]rune(w.fontSearch)) < 32 {
					w.fontSearch += string(ch)
					w.fontPickerScroll = 0
					w.invalidate()
				}
				return 0
			}
		}

	case wmSpeedTestUpdate:
		if !w.isVisible() {
			w.stMu.Lock()
			p := w.stProgress
			running := w.stRunning
			scaleMax := w.syncGaugeScaleLocked(p)
			w.stMu.Unlock()
			if !running && !w.switchAnimating && !w.themeAnimating {
				w.animGaugeFrac, w.animDisplay = targetGaugeStateScaled(p, scaleMax)
				w.stopAnimTimer()
			}
			return 0
		}
		w.startAnimTimer()
		w.invalidate()
		return 0

	case wmTimer:
		if wParam == timerAnimID {
			w.stepAnimation()
		}
		return 0

	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(w.hwnd, uintptr(unsafe.Pointer(&ps)))
		if hdc != 0 {
			w.paintClient(hdc)
			_, _, _ = procEndPaint.Call(w.hwnd, uintptr(unsafe.Pointer(&ps)))
		}
		return 0

	case wmClose:
		w.hoveredAct = actNone
		w.tracking = false
		w.activeSlider = actNone
		w.fontPickerOpen = false
		w.fontSearch = ""
		w.fontScrollDragging = false
		w.syncSwitchState(false)
		w.syncThemeState(false)
		w.stopAnimTimer()
		w.CancelSpeedTest()
		_, _, _ = procShowWindow.Call(w.hwnd, swHide)
		w.releaseDrawResources()
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(w.hwnd, uintptr(message), wParam, lParam)
	return ret
}

func themeTooltipText(act controlAction) string {
	switch act {
	case actThemeLight:
		return "Light Theme"
	case actThemeDark:
		return "Dark Theme"
	case actThemeSystem:
		return "System Theme"
	default:
		return ""
	}
}

func (w *SettingsWindow) hitTestControl(x, y int32) *uiControl {
	// Reverse scan ensures topmost floating popovers win hit-testing over underlying card controls.
	for i := len(w.controls) - 1; i >= 0; i-- {
		if w.controls[i].bounds.Contains(x, y) {
			return &w.controls[i]
		}
	}
	return nil
}

func (w *SettingsWindow) hitTest(x, y int32) controlAction {
	if c := w.hitTestControl(x, y); c != nil {
		return c.action
	}
	return actNone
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

func (w *SettingsWindow) applySliderAtX(act controlAction, b rect, x int32, save bool) {
	if w.app == nil {
		return
	}
	dpi := layoutDPIForClient(w.clientW, w.clientH, w.dpi)
	knobR := scaleDPIInt(9, dpi)
	next := w.app.cfg
	switch act {
	case actSliderFontSize:
		next.FontSize = sliderValueFromX(b, knobR, config.MinFontSize, config.MaxFontSize, x)
	case actSliderOpacity:
		next.WidgetOpacity = sliderValueFromX(b, knobR, config.MinWidgetOpacity, config.MaxWidgetOpacity, x)
	default:
		return
	}
	if save {
		w.app.ApplyConfig(next)
	} else {
		w.app.ApplyConfigPreview(next)
		w.invalidate()
	}
}

func (w *SettingsWindow) stepFontPickerScroll(delta int) {
	maxScroll := fontPickerMaxScroll(w.fontPickerTotal, w.fontPickerVisible)
	next := clampFontPickerScroll(w.fontPickerScroll+delta, w.fontPickerTotal, w.fontPickerVisible)
	if next != w.fontPickerScroll || next > maxScroll {
		w.fontPickerScroll = next
		w.invalidate()
	}
}

func (w *SettingsWindow) scrollFontPickerToY(y int32) {
	if w.fontScrollTrack.Empty() {
		return
	}
	maxScroll := fontPickerMaxScroll(w.fontPickerTotal, w.fontPickerVisible)
	if maxScroll <= 0 {
		return
	}
	t := float64(y-w.fontScrollTrack.Top) / float64(w.fontScrollTrack.Height())
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	next := clampFontPickerScroll(int(math.Round(t*float64(maxScroll))), w.fontPickerTotal, w.fontPickerVisible)
	if next != w.fontPickerScroll {
		w.fontPickerScroll = next
		w.invalidate()
	}
}

func fontPickerMaxScroll(totalRows, visibleRows int) int {
	if visibleRows <= 0 || totalRows <= visibleRows {
		return 0
	}
	return totalRows - visibleRows
}

func clampFontPickerScroll(scroll, totalRows, visibleRows int) int {
	maxScroll := fontPickerMaxScroll(totalRows, visibleRows)
	if scroll < 0 {
		return 0
	}
	if scroll > maxScroll {
		return maxScroll
	}
	return scroll
}

func (w *SettingsWindow) handleControlAction(c *uiControl) {
	if c == nil {
		return
	}
	if c.action == actFontOption && w.app != nil {
		cfg := w.app.cfg
		cfg.FontFamily = config.NormalizeFontFamily(c.dataStr)
		w.fontPickerOpen = false
		w.fontSearch = ""
		w.app.ApplyConfig(cfg)
		w.invalidate()
		return
	}
	w.handleAction(c.action)
}

func (w *SettingsWindow) handleAction(act controlAction) {
	cfg := w.app.cfg
	switch act {
	case actTabGeneral:
		w.fontPickerOpen = false
		if w.activeTab != tabGeneral {
			w.activeTab = tabGeneral
			w.invalidate()
		}
		return
	case actTabCustomize:
		if w.activeTab != tabCustomize {
			w.activeTab = tabCustomize
			w.invalidate()
		}
		return
	case actFontDropdown:
		w.fontPickerOpen = !w.fontPickerOpen
		if w.fontPickerOpen {
			w.fontFamilies = AvailableOverlayFontFamilies()
			w.fontSearch = ""
			w.fontPickerScroll = 0
			normCur := config.NormalizeFontFamily(cfg.FontFamily)
			if normCur != "" {
				choices := OrderedFontPickerChoices(w.fontFamilies, "")
				for idx, f := range choices {
					if strings.EqualFold(f, normCur) && idx > 3 {
						w.fontPickerScroll = idx - 2
						break
					}
				}
			}
		}
		w.invalidate()
		return
	case actFontDropdownDismiss:
		if w.fontPickerOpen {
			w.fontPickerOpen = false
			w.fontSearch = ""
			w.invalidate()
		}
		return
	case actFontSearchFocus:
		return
	case actFontSearchClear:
		w.fontSearch = ""
		w.fontPickerScroll = 0
		w.invalidate()
		return
	case actSpeedTestToggle:
		w.stMu.Lock()
		running := w.stRunning
		w.stMu.Unlock()
		if running {
			w.CancelSpeedTest()
		} else {
			w.startSpeedTest()
		}
		return
	case actThemeLight:
		cfg.Theme = config.ThemeLight
	case actThemeDark:
		cfg.Theme = config.ThemeDark
	case actThemeSystem:
		cfg.Theme = config.ThemeSystem
	case actModeBoth:
		cfg.DisplayMode = config.ModeBoth
	case actModeDownload:
		cfg.DisplayMode = config.ModeDownload
	case actModeUpload:
		cfg.DisplayMode = config.ModeUpload
	case actModeHide:
		cfg.DisplayMode = config.ModeHide
	case actLabelArrows:
		cfg.LabelStyle = config.LabelArrows
	case actLabelUD:
		cfg.LabelStyle = config.LabelUD
	case actLabelWords:
		cfg.LabelStyle = config.LabelWords
	case actLayoutStackU:
		cfg.Layout = config.LayoutStackedUp
	case actLayoutStackD:
		cfg.Layout = config.LayoutStackedDown
	case actLayoutInline:
		cfg.Layout = config.LayoutInline
	case actLayoutCompact:
		cfg.Layout = config.LayoutCompact
	case actUnitBytes:
		cfg.SpeedUnit = config.UnitBytes
	case actUnitBits:
		cfg.SpeedUnit = config.UnitBits
	case actPosTray:
		if cfg.WidgetPosition == config.PositionCustom {
			cfg.PositionOffsetX = 0
		}
		cfg.WidgetPosition = config.PositionNearTray
	case actPosLeft:
		if cfg.WidgetPosition == config.PositionCustom {
			cfg.PositionOffsetX = 0
		}
		cfg.WidgetPosition = config.PositionLeft
	case actPosCustom:
		if cfg.WidgetPosition != config.PositionCustom {
			cfg.PositionOffsetX = w.app.captureCurrentCustomOffset()
		}
		cfg.WidgetPosition = config.PositionCustom
	case actLockPosition:
		cfg.LockPosition = !cfg.LockPosition
	case actOffsetMinus:
		cfg.PositionOffsetX = config.ClampPositionOffsetX(cfg.PositionOffsetX - 8)
	case actOffsetPlus:
		cfg.PositionOffsetX = config.ClampPositionOffsetX(cfg.PositionOffsetX + 8)
	case actOffsetReset:
		cfg.PositionOffsetX = 0
	case actFontPrev:
		cfg.FontFamily = cycleFontFamily(w.cachedFontFamilies(), cfg.FontFamily, -1)
	case actFontNext:
		cfg.FontFamily = cycleFontFamily(w.cachedFontFamilies(), cfg.FontFamily, 1)
	case actFontSizeMinus:
		cfg.FontSize = stepOverlayFontSize(cfg.FontSize, -1)
	case actFontSizePlus:
		cfg.FontSize = stepOverlayFontSize(cfg.FontSize, 1)
	case actFontSizeReset:
		cfg.FontSize = 0
	case actWeightRegular:
		cfg.FontWeight = config.WeightRegular
	case actWeightMedium:
		cfg.FontWeight = config.WeightMedium
	case actWeightBold:
		cfg.FontWeight = config.WeightBold
	case actPadTight:
		cfg.WidgetPadding = config.PaddingTight
	case actPadNormal:
		cfg.WidgetPadding = config.PaddingNormal
	case actPadWide:
		cfg.WidgetPadding = config.PaddingWide
	case actStyleSeamless:
		cfg.WidgetStyle = config.StyleSeamless
	case actStyleSoft:
		cfg.WidgetStyle = config.StyleSoft
	case actStylePill:
		cfg.WidgetStyle = config.StylePill
	case actColorAuto:
		cfg.WidgetColor = config.ColorAuto
	case actColorBrand:
		cfg.WidgetColor = config.ColorBrand
	case actColorCyan:
		cfg.WidgetColor = config.ColorCyan
	case actColorLime:
		cfg.WidgetColor = config.ColorLime
	case actColorAmber:
		cfg.WidgetColor = config.ColorAmber
	case actColorRose:
		cfg.WidgetColor = config.ColorRose
	case actResetCustom:
		def := config.Default()
		cfg.WidgetPosition = def.WidgetPosition
		cfg.LockPosition = def.LockPosition
		cfg.PositionOffsetX = def.PositionOffsetX
		cfg.FontFamily = def.FontFamily
		cfg.FontWeight = def.FontWeight
		cfg.FontSize = def.FontSize
		cfg.WidgetPadding = def.WidgetPadding
		cfg.WidgetStyle = def.WidgetStyle
		cfg.WidgetOpacity = def.WidgetOpacity
		cfg.WidgetColor = def.WidgetColor
		w.fontPickerOpen = false
		w.fontSearch = ""
	case actAutoStart:
		cfg.StartWithWindows = !cfg.StartWithWindows
	case actGitHub:
		openExternalURL(w.hwnd, repoURL)
		return
	case actSponsor:
		openExternalURL(w.hwnd, sponsorURL)
		return
	case actLinkedIn:
		openExternalURL(w.hwnd, linkedinURL)
		return
	default:
		return
	}
	w.app.ApplyConfig(cfg)
}

func (w *SettingsWindow) cachedFontFamilies() []string {
	if len(w.fontFamilies) == 0 {
		w.fontFamilies = AvailableOverlayFontFamilies()
	}
	return w.fontFamilies
}

func cycleFontFamily(families []string, current string, delta int) string {
	if len(families) == 0 {
		return ""
	}
	normCur := config.NormalizeFontFamily(current)
	curIdx := 0
	if normCur != "" {
		for i, f := range families {
			if strings.EqualFold(f, normCur) {
				curIdx = i
				break
			}
		}
	}
	nextIdx := (curIdx + delta) % len(families)
	if nextIdx < 0 {
		nextIdx += len(families)
	}
	return config.NormalizeFontFamily(families[nextIdx])
}

func stepOverlayFontSize(cur int, delta int) int {
	base := cur
	if base <= 0 {
		base = 14
	}
	next := base + delta
	if next < config.MinFontSize {
		return config.MinFontSize
	}
	if next > config.MaxFontSize {
		return config.MaxFontSize
	}
	return next
}

func formatOffsetLabel(offset int) string {
	if offset == 0 {
		return "0 px"
	}
	if offset > 0 {
		return fmt.Sprintf("+%d px", offset)
	}
	return fmt.Sprintf("%d px", offset)
}

func formatFontFamilyLabel(family string) string {
	norm := config.NormalizeFontFamily(family)
	if norm == "" {
		return "Auto"
	}
	if norm == "Segoe UI Variable Text" {
		return "Segoe UI Var"
	}
	return norm
}

func formatFontSizeLabel(sz int) string {
	if sz <= 0 {
		return "Auto"
	}
	return fmt.Sprintf("%d px", sz)
}

func openExternalURL(hwnd uintptr, rawURL string) {
	verbPtr, _ := windows.UTF16PtrFromString("open")
	urlPtr, _ := windows.UTF16PtrFromString(rawURL)
	_, _, _ = procShellExecuteW.Call(
		hwnd,
		uintptr(unsafe.Pointer(verbPtr)),
		uintptr(unsafe.Pointer(urlPtr)),
		0, 0, swShowNormal,
	)
}

func (w *SettingsWindow) startAnimTimer() {
	if w.hwnd == 0 {
		return
	}
	if !w.animTimerOn {
		w.animLastTick = time.Now()
		w.animTimerOn = true
		_, _, _ = procSetTimer.Call(w.hwnd, timerAnimID, animIntervalMs, 0)
	}
}

func (w *SettingsWindow) stopAnimTimer() {
	if w.animTimerOn {
		if w.hwnd != 0 {
			_, _, _ = procKillTimer.Call(w.hwnd, timerAnimID)
		}
		w.animTimerOn = false
	}
}

func targetGaugeState(p speedtest.Progress) (frac float64, val float64) {
	return targetGaugeStateScaled(p, 1000)
}

func targetGaugeStateScaled(p speedtest.Progress, scaleMax float64) (frac float64, val float64) {
	switch p.Phase {
	case speedtest.PhasePing:
		t := float64(p.Percent) / 10.0
		if t < 0 {
			t = 0
		} else if t > 1 {
			t = 1
		}
		return 0.06 + t*0.14, p.PingMs
	case speedtest.PhasePause:
		switch p.CompletedPhase {
		case speedtest.PhasePing:
			return 0, p.PingMs
		case speedtest.PhaseDownload:
			return 0, 0
		case speedtest.PhaseUpload:
			return speedToGaugeFractionForMax(p.UploadMbps, scaleMax), p.UploadMbps
		default:
			return 0, 0
		}
	case speedtest.PhaseDownload:
		return speedToGaugeFractionForMax(p.DownloadMbps, scaleMax), p.DownloadMbps
	case speedtest.PhaseUpload:
		return speedToGaugeFractionForMax(p.UploadMbps, scaleMax), p.UploadMbps
	case speedtest.PhaseDone:
		return 0, 0
	default:
		return 0, 0
	}
}

func togglePosFromBool(on bool) float64 {
	if on {
		return 1.0
	}
	return 0.0
}

func themeIdxFromMode(mode config.ThemeMode) float64 {
	switch mode {
	case config.ThemeLight:
		return 0.0
	case config.ThemeDark:
		return 1.0
	default:
		return 2.0
	}
}

// syncThemeState updates the segmented theme switcher target from app.cfg.Theme and,
// when animate is true on a visible window, glides smoothly from the current indicator slot.
func (w *SettingsWindow) syncThemeState(animate bool) {
	want := 2.0
	if w.app != nil {
		want = themeIdxFromMode(w.app.cfg.Theme)
	}
	if !animate || !w.isVisible() {
		w.themePos = want
		w.themeFrom = want
		w.themeTarget = want
		w.themeElapsed = 0
		w.themeDur = 0
		w.themeAnimating = false
		return
	}
	if want == w.themeTarget {
		return
	}
	w.themeFrom = w.themePos
	w.themeTarget = want
	w.themeElapsed = 0
	dist := math.Abs(w.themeTarget - w.themeFrom)
	dur := switchAnimDuration
	if dist > 1.2 {
		dur = switchAnimDuration * 1.25
	} else if dist < 0.45 {
		dur = switchAnimDuration * 0.45
	} else if dist < 1.0 {
		dur = switchAnimDuration * dist
	}
	w.themeDur = dur
	w.themeAnimating = true
	w.startAnimTimer()
}

// syncSwitchState updates the toggle switch target from app.cfg.StartWithWindows and, when
// animate is true on a visible window, starts a smooth glide from the current knob position.
func (w *SettingsWindow) syncSwitchState(animate bool) {
	want := togglePosFromBool(w.app != nil && w.app.cfg.StartWithWindows)
	if !animate || !w.isVisible() {
		w.switchPos = want
		w.switchFrom = want
		w.switchTarget = want
		w.switchElapsed = 0
		w.switchDur = 0
		w.switchAnimating = false
		return
	}
	if want == w.switchTarget {
		return
	}
	w.switchFrom = w.switchPos
	w.switchTarget = want
	w.switchElapsed = 0
	scale := math.Abs(w.switchTarget - w.switchFrom)
	if scale < 0.45 {
		scale = 0.45
	}
	w.switchDur = switchAnimDuration * scale
	w.switchAnimating = true
	w.startAnimTimer()
}

// cubicBezierEase evaluates CSS-style cubic-bezier(x1, y1, x2, y2) for u in [0..1].
func cubicBezierEase(u, x1, y1, x2, y2 float64) float64 {
	if u <= 0 {
		return 0
	}
	if u >= 1 {
		return 1
	}
	sample := func(t, a, b float64) float64 {
		mt := 1.0 - t
		return 3.0*mt*mt*t*a + 3.0*mt*t*t*b + t*t*t
	}
	slope := func(t, a, b float64) float64 {
		mt := 1.0 - t
		return 3.0*mt*mt*a + 6.0*mt*t*(b-a) + 3.0*t*t*(1.0-b)
	}
	t := u
	lo, hi := 0.0, 1.0
	for i := 0; i < 8; i++ {
		x := sample(t, x1, x2) - u
		if math.Abs(x) < 1e-6 {
			break
		}
		if x < 0 {
			lo = t
		} else {
			hi = t
		}
		dx := slope(t, x1, x2)
		if math.Abs(dx) > 1e-6 {
			next := t - x/dx
			if next > lo && next < hi {
				t = next
				continue
			}
		}
		t = 0.5 * (lo + hi)
	}
	return sample(t, y1, y2)
}

func (w *SettingsWindow) stepAnimation() {
	now := time.Now()
	dt := now.Sub(w.animLastTick).Seconds()
	if dt < 0.004 {
		dt = 0.004
	} else if dt > 0.05 {
		dt = 0.05
	}
	w.animLastTick = now

	w.stMu.Lock()
	p := w.stProgress
	running := w.stRunning
	scaleMax := w.syncGaugeScaleLocked(p)
	w.stMu.Unlock()

	targetFrac, targetVal := targetGaugeStateScaled(p, scaleMax)
	tau := 0.10
	if p.Phase == speedtest.PhasePause {
		tau = 0.13
	}
	alpha := 1.0 - math.Exp(-dt/tau)
	w.animGaugeFrac += (targetFrac - w.animGaugeFrac) * alpha
	w.animDisplay += (targetVal - w.animDisplay) * alpha

	switchDone := true
	if w.switchAnimating {
		w.switchElapsed += dt
		dur := w.switchDur
		if dur <= 0 {
			dur = switchAnimDuration
		}
		u := w.switchElapsed / dur
		if u >= 1.0 {
			w.switchPos = w.switchTarget
			w.switchFrom = w.switchTarget
			w.switchAnimating = false
		} else {
			eased := cubicBezierEase(u, 0.2, 0.0, 0.0, 1.0)
			w.switchPos = w.switchFrom + (w.switchTarget-w.switchFrom)*eased
			switchDone = false
		}
	}

	themeDone := true
	if w.themeAnimating {
		w.themeElapsed += dt
		dur := w.themeDur
		if dur <= 0 {
			dur = switchAnimDuration
		}
		u := w.themeElapsed / dur
		if u >= 1.0 {
			w.themePos = w.themeTarget
			w.themeFrom = w.themeTarget
			w.themeAnimating = false
		} else {
			eased := cubicBezierEase(u, 0.2, 0.0, 0.0, 1.0)
			w.themePos = w.themeFrom + (w.themeTarget-w.themeFrom)*eased
			themeDone = false
		}
	}

	if !w.isVisible() {
		if w.switchAnimating {
			w.switchPos = w.switchTarget
			w.switchFrom = w.switchTarget
			w.switchAnimating = false
		}
		if w.themeAnimating {
			w.themePos = w.themeTarget
			w.themeFrom = w.themeTarget
			w.themeAnimating = false
		}
		if !running {
			w.animGaugeFrac = targetFrac
			w.animDisplay = targetVal
			w.stopAnimTimer()
		}
		return
	}

	gaugeDone := !running && math.Abs(targetFrac-w.animGaugeFrac) < 0.002 && math.Abs(targetVal-w.animDisplay) < 0.05
	if gaugeDone {
		w.animGaugeFrac = targetFrac
		w.animDisplay = targetVal
	}
	if gaugeDone && switchDone && themeDone {
		w.stopAnimTimer()
	}
	w.invalidate()
}

func (w *SettingsWindow) startSpeedTest() {
	w.stMu.Lock()
	if w.stRunning {
		w.stMu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	w.stRunning = true
	w.stCancel = cancel
	w.stProgress = speedtest.Progress{
		Phase:   speedtest.PhasePing,
		Percent: 2,
	}
	w.stGaugeScaleMax = 1000
	w.stMu.Unlock()
	w.animGaugeFrac = 0
	w.animDisplay = 0
	w.startAnimTimer()
	w.invalidate()

	go func() {
		res := speedtest.Run(ctx, speedtest.DefaultOptions(), func(p speedtest.Progress) {
			w.stMu.Lock()
			w.stProgress = p
			w.stMu.Unlock()
			if w.hwnd != 0 {
				_, _, _ = procPostMessageW.Call(w.hwnd, wmSpeedTestUpdate, 0, 0)
			}
		})

		w.stMu.Lock()
		w.stRunning = false
		w.stCancel = nil
		w.stProgress = res
		w.stMu.Unlock()
		if w.hwnd != 0 {
			_, _, _ = procPostMessageW.Call(w.hwnd, wmSpeedTestUpdate, 0, 0)
		}
	}()
}

func (w *SettingsWindow) ensureDrawResources(dpi uint32, isLight bool) {
	if dpi == 0 {
		dpi = 96
	}
	if w.fontTitle == 0 || w.resDPI != dpi || w.resLight != isLight {
		w.releaseFontAndIconResources()
		screenDC, _, _ := procGetDC.Call(0)
		if screenDC != 0 {
			defer procReleaseDC.Call(0, screenDC)
		}

		fam := w.app.fontFamily
		if fam == "" {
			fam = ResolveTaskbarFontName()
		}
		w.fontTitle, _ = gpCreateFontPx(screenDC, fam, scaleDPIInt(24, dpi), 700)
		w.fontBody, _ = gpCreateFontPx(screenDC, fam, scaleDPIInt(15, dpi), 600)
		w.fontSmall, _ = gpCreateFontPx(screenDC, fam, scaleDPIInt(14, dpi), 600)
		w.fontCaption, _ = gpCreateFontPx(screenDC, fam, scaleDPIInt(15, dpi), 500)
		w.fontCaps, _ = gpCreateFontPx(screenDC, fam, scaleDPIInt(13, dpi), 700)
		w.fontGaugeHero, _ = gpCreateFontPx(screenDC, fam, scaleDPIInt(52, dpi), 700)
		w.fontGaugeUnit, _ = gpCreateFontPx(screenDC, fam, scaleDPIInt(16, dpi), 600)
		w.fontPillMetric, _ = gpCreateFontPx(screenDC, fam, scaleDPIInt(15, dpi), 700)

		pal := getDashboardPalette(isLight)

		logoPx := scaleDPIInt(42, dpi)
		w.logoBmp, w.logoBuf, _ = DecodePNGToBitmap(assets.AppLogoPNG, logoPx, logoPx)
		if w.logoBmp == 0 {
			w.logoBmp, w.logoBuf, _ = RasterizeSVGToBitmap(assets.IconGaugeBold, logoPx, logoPx, pal.brandCyan)
		}

		thPx := scaleDPIInt(18, dpi)
		w.thIconPx = thPx
		w.sunBmp, w.sunBuf, _ = RasterizeSVGToBitmap(assets.IconSunBold, thPx, thPx, pal.textMuted)
		w.sunSelBmp, w.sunSelBuf, _ = RasterizeSVGToBitmap(assets.IconSunBold, thPx, thPx, pal.accentText)
		w.moonBmp, w.moonBuf, _ = RasterizeSVGToBitmap(assets.IconMoonBold, thPx, thPx, pal.textMuted)
		w.moonSelBmp, w.moonSelBuf, _ = RasterizeSVGToBitmap(assets.IconMoonBold, thPx, thPx, pal.accentText)
		w.monBmp, w.monBuf, _ = RasterizeSVGToBitmap(assets.IconMonitorBold, thPx, thPx, pal.textMuted)
		w.monSelBmp, w.monSelBuf, _ = RasterizeSVGToBitmap(assets.IconMonitorBold, thPx, thPx, pal.accentText)

		ghPx := scaleDPIInt(18, dpi)
		w.githubBmp, w.githubBuf, _ = RasterizeSVGToBitmap(assets.IconGitHubLogoBold, ghPx, ghPx, pal.textPrimary)
		htPx := scaleDPIInt(17, dpi)
		w.heartBmp, w.heartBuf, _ = RasterizeSVGToBitmap(assets.IconHeartBold, htPx, htPx, pal.heartPink)
		mhPx := scaleDPIInt(19, dpi)
		w.madeHeartBmp, w.madeHeartBuf, _ = RasterizeSVGToGradientBitmap(assets.IconHeartFill, mhPx, mhPx, pal.brandCyan, pal.brandLime)

		smallArrowPx := scaleDPIInt(15, dpi)
		w.dlSmallBmp, w.dlSmallBuf, _ = RasterizeSVGToBitmap(assets.IconArrowDownBold, smallArrowPx, smallArrowPx, pal.brandCyan)
		w.ulSmallBmp, w.ulSmallBuf, _ = RasterizeSVGToBitmap(assets.IconArrowUpBold, smallArrowPx, smallArrowPx, pal.brandLime)

		metricArrowPx := scaleDPIInt(18, dpi)
		w.dlMetricBmp, w.dlMetricBuf, _ = RasterizeSVGToBitmap(assets.IconArrowDownBold, metricArrowPx, metricArrowPx, pal.brandCyan)
		w.ulMetricBmp, w.ulMetricBuf, _ = RasterizeSVGToBitmap(assets.IconArrowUpBold, metricArrowPx, metricArrowPx, pal.brandLime)

		swW, swH, swPad := toggleSwitchGeometry(dpi)
		w.switchOnBmp, w.switchOnBuf, _ = renderToggleSwitchBitmap(swW, swH, swPad, pal.brandCyan, pal.knobARGB, true)
		w.switchOffBmp, w.switchOffBuf, _ = renderToggleSwitchBitmap(swW, swH, swPad, pal.switchOffBG, pal.knobARGB, false)
		w.switchOffHoverBmp, w.switchOffHoverBuf, _ = renderToggleSwitchBitmap(swW, swH, swPad, pal.pillHoverBG, pal.knobARGB, false)

		w.resDPI = dpi
		w.resLight = isLight
	}

	if w.clientW > 0 && w.clientH > 0 && (w.memDC == 0 || w.dibW != w.clientW || w.dibH != w.clientH) {
		w.releaseDIB()
		screenDC, _, _ := procGetDC.Call(0)
		if screenDC == 0 {
			return
		}
		defer procReleaseDC.Call(0, screenDC)

		memDC, _, _ := procCreateCompatibleDC.Call(screenDC)
		if memDC == 0 {
			return
		}
		bmi := bitmapInfo{
			BmiHeader: bitmapInfoHeader{
				BiSize:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
				BiWidth:       w.clientW,
				BiHeight:      -w.clientH,
				BiPlanes:      1,
				BiBitCount:    32,
				BiCompression: biRGB,
			},
		}
		var pBits unsafe.Pointer
		hBmp, _, _ := procCreateDIBSection.Call(screenDC, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&pBits)), 0, 0)
		if hBmp == 0 || pBits == nil {
			_, _, _ = procDeleteDC.Call(memDC)
			return
		}
		oldObj, _, _ := procSelectObject.Call(memDC, hBmp)
		var gpBmp uintptr
		st, _, _ := procGdipCreateBitmapFromScan0.Call(
			uintptr(w.clientW), uintptr(w.clientH), uintptr(w.clientW*4),
			gpPixelFormat32bppPARGB, uintptr(pBits), uintptr(unsafe.Pointer(&gpBmp)),
		)
		if st != 0 || gpBmp == 0 {
			_, _, _ = procSelectObject.Call(memDC, oldObj)
			_, _, _ = procDeleteObject.Call(hBmp)
			_, _, _ = procDeleteDC.Call(memDC)
			return
		}
		w.memDC = memDC
		w.hBitmap = hBmp
		w.oldBitmap = oldObj
		w.pBits = pBits
		w.gpBitmap = gpBmp
		w.dibW = w.clientW
		w.dibH = w.clientH
	}
}

func layoutDPIForClient(clientW, clientH int32, fallbackDPI uint32) uint32 {
	if clientW > 0 && clientH > 0 {
		sx := float64(clientW) * 96.0 / float64(baseWindowW)
		sy := float64(clientH) * 96.0 / float64(baseWindowH)
		d := sx
		if sy < d {
			d = sy
		}
		if d < 52 {
			d = 52
		}
		return uint32(math.Round(d))
	}
	if fallbackDPI > 0 {
		return fallbackDPI
	}
	return 96
}

func friendlySpeedtestError(errMsg string) string {
	low := strings.ToLower(errMsg)
	switch {
	case strings.Contains(low, "no such host"),
		strings.Contains(low, "dial tcp"),
		strings.Contains(low, "network is unreachable"),
		strings.Contains(low, "connection refused"):
		return "Check internet"
	case strings.Contains(low, "timeout"),
		strings.Contains(low, "deadline exceeded"):
		return "Timed out"
	case strings.Contains(low, "429"),
		strings.Contains(low, "503"):
		return "Server busy"
	default:
		return "Connection error"
	}
}

func (w *SettingsWindow) paintClient(hdc uintptr) {
	if w.clientW <= 0 || w.clientH <= 0 {
		return
	}
	dpi := layoutDPIForClient(w.clientW, w.clientH, w.dpi)
	isLight := w.isWindowLightTheme()
	w.ensureDrawResources(dpi, isLight)
	if w.gpBitmap == 0 || w.memDC == 0 {
		return
	}

	var gfx uintptr
	st, _, _ := procGdipGetImageGraphicsContext.Call(w.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
	if st != 0 || gfx == 0 {
		return
	}

	w.renderScene(gfx, w.clientW, w.clientH, dpi, isLight)
	_, _, _ = procGdipDeleteGraphics.Call(gfx)

	_, _, _ = procBitBlt.Call(
		hdc, 0, 0, uintptr(w.clientW), uintptr(w.clientH),
		w.memDC, 0, 0, srcCopy,
	)
}

type gaugeStop struct {
	mbps float64
	frac float64
}

var (
	gaugeStops1G = []gaugeStop{
		{0, 0.00},
		{5, 0.16},
		{15, 0.34},
		{30, 0.50},
		{60, 0.65},
		{120, 0.78},
		{250, 0.88},
		{500, 0.95},
		{1000, 1.00},
	}
	gaugeStops2_5G = []gaugeStop{
		{0, 0.00},
		{10, 0.14},
		{35, 0.30},
		{100, 0.46},
		{250, 0.62},
		{500, 0.75},
		{1000, 0.86},
		{2500, 1.00},
	}
	gaugeStops5G = []gaugeStop{
		{0, 0.00},
		{25, 0.14},
		{100, 0.30},
		{250, 0.44},
		{500, 0.58},
		{1000, 0.72},
		{2500, 0.87},
		{5000, 1.00},
	}
	gaugeStops10G = []gaugeStop{
		{0, 0.00},
		{50, 0.14},
		{150, 0.30},
		{500, 0.46},
		{1000, 0.60},
		{2500, 0.75},
		{5000, 0.88},
		{10000, 1.00},
	}
)

func gaugeScaleCeilingMbps(peakMbps float64) float64 {
	switch {
	case peakMbps > 5000:
		return 10000
	case peakMbps > 2500:
		return 5000
	case peakMbps > 1000:
		return 2500
	default:
		return 1000
	}
}

func (w *SettingsWindow) syncGaugeScaleLocked(p speedtest.Progress) float64 {
	if w.stGaugeScaleMax < 1000 {
		w.stGaugeScaleMax = 1000
	}
	peak := math.Max(p.DownloadMbps, p.UploadMbps)
	if need := gaugeScaleCeilingMbps(peak); need > w.stGaugeScaleMax {
		w.stGaugeScaleMax = need
	}
	return w.stGaugeScaleMax
}

// speedToGaugeFraction maps Mbps onto a Speedtest-style non-linear 1 Gbps gauge scale [0..1].
func speedToGaugeFraction(mbps float64) float64 {
	return speedToGaugeFractionForMax(mbps, 1000)
}

func speedToGaugeFractionForMax(mbps, scaleMax float64) float64 {
	if mbps <= 0 {
		return 0
	}
	stops := gaugeStops1G
	switch {
	case scaleMax > 5000:
		stops = gaugeStops10G
	case scaleMax > 2500:
		stops = gaugeStops5G
	case scaleMax > 1000:
		stops = gaugeStops2_5G
	}
	if mbps >= stops[len(stops)-1].mbps {
		return 1.0
	}
	for i := 1; i < len(stops); i++ {
		if mbps <= stops[i].mbps {
			span := stops[i].mbps - stops[i-1].mbps
			t := (mbps - stops[i-1].mbps) / span
			return stops[i-1].frac + t*(stops[i].frac-stops[i-1].frac)
		}
	}
	return 1.0
}

// formatSpeedtestRate scales SI Mbps into Gbps at the industry-standard 1000 Mbps boundary.
func formatSpeedtestRate(mbps float64) (value, unit string) {
	if math.IsNaN(mbps) || math.IsInf(mbps, 0) || mbps <= 0 {
		return "0.0", "Mbps"
	}
	if mbps < 999.95 {
		return fmt.Sprintf("%.1f", mbps), "Mbps"
	}
	gbps := mbps / 1000.0
	switch {
	case gbps < 9.995:
		return fmt.Sprintf("%.2f", gbps), "Gbps"
	case gbps < 99.95:
		return fmt.Sprintf("%.1f", gbps), "Gbps"
	default:
		return fmt.Sprintf("%.0f", gbps), "Gbps"
	}
}

func formatSpeedtestMetric(mbps float64) string {
	val, unit := formatSpeedtestRate(mbps)
	return val + " " + unit
}

// buildGaugeArcPath constructs a closed rounded-cap ring arc around (cx, cy) using pure integer Beziers.
func buildGaugeArcPath(cx, cy, rOuter, rInner, startDeg, sweepDeg float64) (uintptr, error) {
	if sweepDeg <= 0 {
		return 0, nil
	}
	if sweepDeg > 359.5 {
		sweepDeg = 359.5
	}

	var gpPath uintptr
	st, _, _ := procGdipCreatePath.Call(gpFillModeWinding, uintptr(unsafe.Pointer(&gpPath)))
	if st != 0 || gpPath == 0 {
		return 0, fmt.Errorf("GdipCreatePath failed with status %d", st)
	}

	const scale = 64.0
	sc := func(v float64) int32 { return int32(math.Round(v * scale)) }

	addArcBeziers := func(acx, acy, r, aStartDeg, aEndDeg float64) {
		total := aEndDeg - aStartDeg
		segs := int(math.Ceil(math.Abs(total) / 45.0))
		if segs < 1 {
			segs = 1
		}
		step := total / float64(segs)
		for i := 0; i < segs; i++ {
			a0 := (aStartDeg + float64(i)*step) * math.Pi / 180.0
			a1 := (aStartDeg + float64(i+1)*step) * math.Pi / 180.0
			d := a1 - a0
			k := (4.0 / 3.0) * math.Tan(d/4.0)

			p0x, p0y := acx+r*math.Cos(a0), acy+r*math.Sin(a0)
			c1x, c1y := p0x-k*r*math.Sin(a0), p0y+k*r*math.Cos(a0)
			p3x, p3y := acx+r*math.Cos(a1), acy+r*math.Sin(a1)
			c2x, c2y := p3x+k*r*math.Sin(a1), p3y-k*r*math.Cos(a1)

			pts := [4]gpPointI{
				{sc(p0x), sc(p0y)},
				{sc(c1x), sc(c1y)},
				{sc(c2x), sc(c2y)},
				{sc(p3x), sc(p3y)},
			}
			_, _, _ = procGdipAddPathBeziersI.Call(gpPath, uintptr(unsafe.Pointer(&pts[0])), 4)
		}
	}

	endDeg := startDeg + sweepDeg
	rMid := (rOuter + rInner) / 2.0
	rCap := (rOuter - rInner) / 2.0

	_, _, _ = procGdipStartPathFigure.Call(gpPath)
	addArcBeziers(cx, cy, rOuter, startDeg, endDeg)
	endRad := endDeg * math.Pi / 180.0
	addArcBeziers(cx+rMid*math.Cos(endRad), cy+rMid*math.Sin(endRad), rCap, endDeg, endDeg+180.0)
	addArcBeziers(cx, cy, rInner, endDeg, startDeg)
	startRad := startDeg * math.Pi / 180.0
	addArcBeziers(cx+rMid*math.Cos(startRad), cy+rMid*math.Sin(startRad), rCap, startDeg+180.0, startDeg+360.0)
	_, _, _ = procGdipClosePathFigure.Call(gpPath)

	boundW := int32(math.Ceil(cx+rOuter)) + 16
	boundH := int32(math.Ceil(cy+rOuter)) + 16
	srcRect := gpRectI{X: 0, Y: 0, Width: boundW * int32(scale), Height: boundH * int32(scale)}
	dstPlg := [3]gpPointI{
		{X: 0, Y: 0},
		{X: boundW, Y: 0},
		{X: 0, Y: boundH},
	}
	var matrix uintptr
	st, _, _ = procGdipCreateMatrix3I.Call(
		uintptr(unsafe.Pointer(&srcRect)),
		uintptr(unsafe.Pointer(&dstPlg[0])),
		uintptr(unsafe.Pointer(&matrix)),
	)
	if st == 0 && matrix != 0 {
		_, _, _ = procGdipTransformPath.Call(gpPath, matrix)
		_, _, _ = procGdipDeleteMatrix.Call(matrix)
	}
	return gpPath, nil
}

// renderScene draws the minimal brand-colored dashboard onto gfx and populates interactive controls.
func (w *SettingsWindow) renderScene(gfx uintptr, width, height int32, dpi uint32, isLight bool) {
	pal := getDashboardPalette(isLight)
	s := func(px int32) int32 { return scaleDPIInt(px, dpi) }

	_, _, _ = procGdipSetSmoothingMode.Call(gfx, gpSmoothingModeHighQuality)
	_, _, _ = procGdipSetTextRenderingHint.Call(gfx, gpTextRenderingHintAntiAliasGridFit)
	_, _, _ = procGdipGraphicsClear.Call(gfx, uintptr(pal.windowBG))

	w.controls = w.controls[:0]

	fmtNear, _ := gpCreateStringFormat(gpStringAlignmentNear, gpStringAlignmentCenter)
	fmtCenter, _ := gpCreateStringFormat(gpStringAlignmentCenter, gpStringAlignmentCenter)
	fmtTypo, _ := gpCreateTypographicStringFormat(gpStringAlignmentNear, gpStringAlignmentCenter)
	defer func() {
		if fmtNear != 0 {
			_, _, _ = procGdipDeleteStringFormat.Call(fmtNear)
		}
		if fmtCenter != 0 {
			_, _, _ = procGdipDeleteStringFormat.Call(fmtCenter)
		}
		if fmtTypo != 0 {
			_, _, _ = procGdipDeleteStringFormat.Call(fmtTypo)
		}
	}()

	bCard, _ := gpCreateSolidBrush(pal.cardBG)
	bBorder, _ := gpCreateSolidBrush(pal.cardBorder)
	bFaintBorder, _ := gpCreateSolidBrush(pal.faintBorder)
	bPill, _ := gpCreateSolidBrush(pal.pillBG)
	bPillHover, _ := gpCreateSolidBrush(pal.pillHoverBG)
	bCyan, _ := gpCreateSolidBrush(pal.brandCyan)
	bLime, _ := gpCreateSolidBrush(pal.brandLime)
	bMint, _ := gpCreateSolidBrush(pal.brandMint)
	bText, _ := gpCreateSolidBrush(pal.textPrimary)
	bMuted, _ := gpCreateSolidBrush(pal.textMuted)
	bAccentTxt, _ := gpCreateSolidBrush(pal.accentText)
	bTrack, _ := gpCreateSolidBrush(pal.trackBG)
	bTick, _ := gpCreateSolidBrush(pal.tickColor)
	bBadge, _ := gpCreateSolidBrush(pal.badgeBG)
	bSwitchOff, _ := gpCreateSolidBrush(pal.switchOffBG)
	bKnob, _ := gpCreateSolidBrush(pal.knobARGB)
	defer func() {
		for _, b := range []uintptr{bCard, bBorder, bFaintBorder, bPill, bPillHover, bCyan, bLime, bMint, bText, bMuted, bAccentTxt, bTrack, bTick, bBadge, bSwitchOff, bKnob} {
			if b != 0 {
				_, _, _ = procGdipDeleteBrush.Call(b)
			}
		}
	}()

	drawCard := func(x, y, cw, ch, r int32) {
		gpFillRoundedRect(gfx, bBorder, x, y, cw, ch, r)
		gpFillRoundedRect(gfx, bCard, x+1, y+1, cw-2, ch-2, r-1)
	}

	// All buttons and option controls render as full capsule pills (radius = height/2).
	drawPill := func(c uiControl) {
		r := c.bounds.Height() / 2
		if c.selected && c.isButton {
			gradBrush, err := gpCreateLinearBrushI(
				c.bounds.Left, c.bounds.Top,
				c.bounds.Right, c.bounds.Bottom,
				pal.brandCyan, pal.brandLime,
			)
			if err == nil {
				gpFillRoundedRect(gfx, gradBrush, c.bounds.Left, c.bounds.Top, c.bounds.Width(), c.bounds.Height(), r)
				_, _, _ = procGdipDeleteBrush.Call(gradBrush)
			} else {
				gpFillRoundedRect(gfx, bCyan, c.bounds.Left, c.bounds.Top, c.bounds.Width(), c.bounds.Height(), r)
			}
			gpDrawString(gfx, w.fontBody, fmtCenter, bAccentTxt, c.label, gpRectF{
				X: float32(c.bounds.Left), Y: float32(c.bounds.Top),
				Width: float32(c.bounds.Width()), Height: float32(c.bounds.Height()),
			})
			return
		}

		brush := bPill
		txtBrush := bText
		if c.selected {
			brush = bCyan
			txtBrush = bAccentTxt
		} else if w.hoveredAct == c.action {
			brush = bPillHover
		}
		gpFillRoundedRect(gfx, brush, c.bounds.Left, c.bounds.Top, c.bounds.Width(), c.bounds.Height(), r)

		if c.iconBmp != 0 && c.label != "" {
			// Icon + text capsule (e.g. GitHub, Sponsor)
			iconSz := c.iconSize
			gap := s(8)
			totalIconArea := iconSz + gap
			startX := c.bounds.Left + s(16)
			iconY := c.bounds.Top + (c.bounds.Height()-iconSz)/2
			_, _, _ = procGdipDrawImageRectI.Call(gfx, c.iconBmp, uintptr(startX), uintptr(iconY), uintptr(iconSz), uintptr(iconSz))
			gpDrawString(gfx, w.fontSmall, fmtNear, txtBrush, c.label, gpRectF{
				X: float32(startX + totalIconArea), Y: float32(c.bounds.Top),
				Width: float32(c.bounds.Width() - s(24) - totalIconArea), Height: float32(c.bounds.Height()),
			})
			return
		}

		if c.iconBmp != 0 {
			iconSz := c.iconSize
			ix := c.bounds.Left + (c.bounds.Width()-iconSz)/2
			iy := c.bounds.Top + (c.bounds.Height()-iconSz)/2
			_, _, _ = procGdipDrawImageRectI.Call(gfx, c.iconBmp, uintptr(ix), uintptr(iy), uintptr(iconSz), uintptr(iconSz))
			return
		}

		gpDrawString(gfx, w.fontSmall, fmtCenter, txtBrush, c.label, gpRectF{
			X: float32(c.bounds.Left), Y: float32(c.bounds.Top),
			Width: float32(c.bounds.Width()), Height: float32(c.bounds.Height()),
		})
	}

	fitLabel := func(font uintptr, text string, maxW float32) string {
		return fitTextToWidth(gfx, font, fmtTypo, text, maxW)
	}

	marginX := s(18)
	cardW := width - marginX*2

	// 1. Minimal Header (Big Logo + App Name + Live Speed Pill + Light/Dark/System Theme Capsule)
	hdrY := s(14)
	iconSz := s(42)
	if w.logoBmp != 0 {
		_, _, _ = procGdipDrawImageRectI.Call(gfx, w.logoBmp, uintptr(marginX), uintptr(hdrY), uintptr(iconSz), uintptr(iconSz))
	}
	gpDrawString(gfx, w.fontTitle, fmtNear, bText, config.AppName, gpRectF{
		X: float32(marginX + iconSz + s(12)), Y: float32(hdrY), Width: float32(s(190)), Height: float32(iconSz),
	})

	// Theme 3-icon capsule on far right
	themeSegW := s(34)
	themeCapPad := s(4)
	themeCapW := themeSegW*3 + themeCapPad*2
	themeCapH := s(38)
	themeCapX := width - marginX - themeCapW
	themeCapY := hdrY + (iconSz-themeCapH)/2
	gpFillRoundedRect(gfx, bBadge, themeCapX, themeCapY, themeCapW, themeCapH, themeCapH/2)

	thIconSz := s(18)
	themeItems := []struct {
		mode   config.ThemeMode
		action controlAction
		bmp    uintptr
		selBmp uintptr
		buf    []byte
		selBuf []byte
	}{
		{config.ThemeLight, actThemeLight, w.sunBmp, w.sunSelBmp, w.sunBuf, w.sunSelBuf},
		{config.ThemeDark, actThemeDark, w.moonBmp, w.moonSelBmp, w.moonBuf, w.moonSelBuf},
		{config.ThemeSystem, actThemeSystem, w.monBmp, w.monSelBmp, w.monBuf, w.monSelBuf},
	}

	activeThemePos := themeIdxFromMode(w.app.cfg.Theme)
	themeGlide := 0.0
	if w.themeAnimating {
		activeThemePos = w.themePos
		if activeThemePos < 0 {
			activeThemePos = 0
		} else if activeThemePos > 2 {
			activeThemePos = 2
		}
		if span := math.Abs(w.themeTarget - w.themeFrom); span > 0.001 {
			prog := math.Abs(w.themePos-w.themeFrom) / span
			themeGlide = math.Sin(math.Pi * prog)
		}
	}

	sh := (themeCapH - s(6)) &^ 1
	if sh < 12 {
		sh = 12
	}
	sy := themeCapY + (themeCapH-sh)/2
	hoverIdx := -1
	for i, ti := range themeItems {
		sx := themeCapX + themeCapPad + int32(i)*themeSegW
		selected := w.app.cfg.Theme == ti.mode
		if !selected && w.hoveredAct == ti.action {
			hoverIdx = i
		}
		bmp := ti.bmp
		if selected {
			bmp = ti.selBmp
		}
		w.controls = append(w.controls, uiControl{
			action:   ti.action,
			bounds:   rect{Left: sx, Top: sy, Right: sx + themeSegW, Bottom: sy + sh},
			selected: selected,
			iconBmp:  bmp,
			iconSize: thIconSz,
		})
	}

	areaW := themeSegW * 3
	needSlideBytes := int(areaW) * int(sh) * 4
	if len(w.themeSlideBuf) != needSlideBytes {
		w.themeSlideBuf = make([]byte, needSlideBytes)
	}
	renderThemeSlidePixels(w.themeSlideBuf, areaW, sh, themeSegW, hoverIdx, pal.pillHoverBG, pal.brandCyan, activeThemePos, themeGlide)
	var slideBmp uintptr
	if st, _, _ := procGdipCreateBitmapFromScan0.Call(
		uintptr(areaW), uintptr(sh), uintptr(areaW*4),
		gpPixelFormat32bppPARGB, uintptr(unsafe.Pointer(&w.themeSlideBuf[0])), uintptr(unsafe.Pointer(&slideBmp)),
	); st == 0 && slideBmp != 0 {
		_, _, _ = procGdipDrawImageRectI.Call(gfx, slideBmp, uintptr(themeCapX+themeCapPad), uintptr(sy), uintptr(areaW), uintptr(sh))
		_, _, _ = procGdipDisposeImage.Call(slideBmp)
	}

	for i, ti := range themeItems {
		sx := themeCapX + themeCapPad + int32(i)*themeSegW
		ix := sx + (themeSegW-thIconSz)/2
		iy := sy + (sh-thIconSz)/2

		overlap := 1.0 - math.Abs(activeThemePos-float64(i))
		if overlap < 0 {
			overlap = 0
		} else if overlap > 1 {
			overlap = 1
		}
		if overlap <= 0.001 && ti.bmp != 0 {
			_, _, _ = procGdipDrawImageRectI.Call(gfx, ti.bmp, uintptr(ix), uintptr(iy), uintptr(thIconSz), uintptr(thIconSz))
			continue
		}
		if overlap >= 0.999 && ti.selBmp != 0 {
			_, _, _ = procGdipDrawImageRectI.Call(gfx, ti.selBmp, uintptr(ix), uintptr(iy), uintptr(thIconSz), uintptr(thIconSz))
			continue
		}
		if w.thIconPx == thIconSz && len(ti.buf) > 0 && len(ti.buf) == len(ti.selBuf) {
			if len(w.themeIconBlendBuf) != len(ti.buf) {
				w.themeIconBlendBuf = make([]byte, len(ti.buf))
			}
			blendPARGBBuffers(w.themeIconBlendBuf, ti.buf, ti.selBuf, overlap)
			var iconBmp uintptr
			if st, _, _ := procGdipCreateBitmapFromScan0.Call(
				uintptr(thIconSz), uintptr(thIconSz), uintptr(thIconSz*4),
				gpPixelFormat32bppPARGB, uintptr(unsafe.Pointer(&w.themeIconBlendBuf[0])), uintptr(unsafe.Pointer(&iconBmp)),
			); st == 0 && iconBmp != 0 {
				_, _, _ = procGdipDrawImageRectI.Call(gfx, iconBmp, uintptr(ix), uintptr(iy), uintptr(thIconSz), uintptr(thIconSz))
				_, _, _ = procGdipDisposeImage.Call(iconBmp)
			}
		} else if ti.bmp != 0 {
			_, _, _ = procGdipDrawImageRectI.Call(gfx, ti.bmp, uintptr(ix), uintptr(iy), uintptr(thIconSz), uintptr(thIconSz))
		}
	}

	// Live speed pill immediately left of the theme switcher
	drawCenteredIconText := func(bx, by, bw, bh int32, iconBmp uintptr, iconSz, gap int32, font, brush uintptr, text string) {
		tw, _ := gpMeasureString(gfx, font, fmtTypo, text)
		textW := int32(math.Ceil(float64(tw)))
		totalW := textW
		if iconBmp != 0 {
			totalW += iconSz + gap
		}
		startX := bx + (bw-totalW)/2
		if startX < bx+s(4) {
			startX = bx + s(4)
		}
		if iconBmp != 0 {
			iy := by + (bh-iconSz)/2
			_, _, _ = procGdipDrawImageRectI.Call(gfx, iconBmp, uintptr(startX), uintptr(iy), uintptr(iconSz), uintptr(iconSz))
			startX += iconSz + gap
		}
		gpDrawString(gfx, font, fmtTypo, brush, text, gpRectF{
			X: float32(startX), Y: float32(by), Width: float32(textW + s(4)), Height: float32(bh),
		})
	}

	liveBadgeW := s(228)
	liveBadgeH := s(38)
	liveBadgeX := themeCapX - s(10) - liveBadgeW
	liveBadgeY := themeCapY
	gpFillRoundedRect(gfx, bBadge, liveBadgeX, liveBadgeY, liveBadgeW, liveBadgeH, liveBadgeH/2)

	dlLive := w.app.formatRate(w.app.currentSample.DownloadBytesPerSec).String()
	ulLive := w.app.formatRate(w.app.currentSample.UploadBytesPerSec).String()
	halfBadgeW := (liveBadgeW - s(12)) / 2
	smallArrowSz := s(15)
	drawCenteredIconText(liveBadgeX+s(6), liveBadgeY, halfBadgeW, liveBadgeH, w.dlSmallBmp, smallArrowSz, s(4), w.fontSmall, bCyan, dlLive)
	drawCenteredIconText(liveBadgeX+s(6)+halfBadgeW, liveBadgeY, halfBadgeW, liveBadgeH, w.ulSmallBmp, smallArrowSz, s(4), w.fontSmall, bLime, ulLive)

	w.stMu.Lock()
	stProg := w.stProgress
	stRunning := w.stRunning
	stScaleMax := w.syncGaugeScaleLocked(stProg)
	w.stMu.Unlock()

	cfg := w.app.cfg

	// 2. Minimal Top Navigation Capsule ([General | Customize] + right-aligned Customize actions)
	navY := s(64)
	navH := s(36)
	navCapPad := s(3)
	navTabW := s(108)
	navTabGap := s(4)
	navCapW := navTabW*2 + navTabGap + navCapPad*2
	gpFillRoundedRect(gfx, bBadge, marginX, navY, navCapW, navH, navH/2)

	navTabH := navH - navCapPad*2
	navTabs := []uiControl{
		{action: actTabGeneral, label: "General", selected: w.activeTab == tabGeneral},
		{action: actTabCustomize, label: "Customize", selected: w.activeTab == tabCustomize},
	}
	for i := range navTabs {
		tx := marginX + navCapPad + int32(i)*(navTabW+navTabGap)
		navTabs[i].bounds = rect{Left: tx, Top: navY + navCapPad, Right: tx + navTabW, Bottom: navY + navCapPad + navTabH}
		w.controls = append(w.controls, navTabs[i])
		drawPill(navTabs[i])
	}
	if stRunning && w.activeTab != tabGeneral {
		dotSz := s(6)
		dotX := marginX + navCapPad + navTabW - s(16)
		dotY := navY + (navH-dotSz)/2
		gpFillRoundedRect(gfx, bCyan, dotX, dotY, dotSz, dotSz, dotSz/2)
	}

	if w.activeTab == tabCustomize {
		actH := s(32)
		actY := navY + (navH-actH)/2
		resetW := s(82)
		resetX := marginX + cardW - resetW
		resetCtrl := uiControl{
			action: actResetCustom,
			bounds: rect{Left: resetX, Top: actY, Right: resetX + resetW, Bottom: actY + actH},
			label:  "Reset",
		}
		lockW := s(106)
		lockX := resetX - s(8) - lockW
		lockCtrl := uiControl{
			action:   actLockPosition,
			bounds:   rect{Left: lockX, Top: actY, Right: lockX + lockW, Bottom: actY + actH},
			label:    "Lock Drag",
			selected: cfg.LockPosition,
		}
		w.controls = append(w.controls, lockCtrl, resetCtrl)
		drawPill(lockCtrl)
		drawPill(resetCtrl)
	}

	contentY := s(108)
	var bottomCardEnd int32

	if w.activeTab == tabCustomize {
		// Tab 2: Dedicated Minimal Taskbar Widget Studio
		prevY := contentY
		prevH := s(112)
		drawCard(marginX, prevY, cardW, prevH, s(16))
		w.drawTaskbarPreviewCard(gfx, pal, dpi, marginX, prevY, cardW, prevH, cfg, bMuted, fmtNear, fmtTypo)

		styleY := prevY + prevH + s(12)
		styleH := s(342)
		drawCard(marginX, styleY, cardW, styleH, s(16))

		labelColW := s(72)
		ctrlX := marginX + s(16) + labelColW
		ctrlW := cardW - s(32) - labelColW
		rowH := s(36)
		rowStep := s(49)
		rowY := styleY + s(20)

		drawRowLabel := func(y int32, title string) {
			gpDrawString(gfx, w.fontSmall, fmtNear, bMuted, title, gpRectF{
				X: float32(marginX + s(16)), Y: float32(y), Width: float32(labelColW - s(4)), Height: float32(rowH),
			})
		}

		// Row 0: Font (Installed Picker Trigger) + Weight Segmented Control
		drawRowLabel(rowY, "Font")
		dropW := ctrlW * 53 / 100
		dropBounds := rect{Left: ctrlX, Top: rowY, Right: ctrlX + dropW, Bottom: rowY + rowH}
		w.fontTriggerBounds = dropBounds
		dropCtrl := uiControl{action: actFontDropdown, bounds: dropBounds, label: formatFontDropdownLabel(cfg.FontFamily)}
		w.controls = append(w.controls, dropCtrl)

		dropBG := bPill
		if w.fontPickerOpen || w.hoveredAct == actFontDropdown {
			dropBG = bPillHover
		}
		if w.fontPickerOpen {
			gpFillRoundedRect(gfx, bCyan, dropBounds.Left, dropBounds.Top, dropBounds.Width(), dropBounds.Height(), rowH/2)
			gpFillRoundedRect(gfx, bCard, dropBounds.Left+1, dropBounds.Top+1, dropBounds.Width()-2, dropBounds.Height()-2, rowH/2-1)
		} else {
			gpFillRoundedRect(gfx, dropBG, dropBounds.Left, dropBounds.Top, dropBounds.Width(), dropBounds.Height(), rowH/2)
		}
		chevBoxW := s(28)
		textAvailW := float32(dropBounds.Width() - s(16) - chevBoxW)
		fontTxt := fitLabel(w.fontSmall, dropCtrl.label, textAvailW)
		gpDrawString(gfx, w.fontSmall, fmtNear, bText, fontTxt, gpRectF{
			X: float32(dropBounds.Left + s(14)), Y: float32(dropBounds.Top),
			Width: textAvailW, Height: float32(rowH),
		})
		chevW := s(10)
		chevH := s(6)
		chevX := dropBounds.Right - s(13) - chevW
		chevY := dropBounds.Top + (rowH-chevH)/2
		chevBrush := bMuted
		if w.fontPickerOpen {
			chevBrush = bCyan
		}
		gpFillScaledPolygon(gfx, chevBrush, downChevronGlyphPoly, 100, chevX, chevY, chevW, chevH)

		weightX := ctrlX + dropW + s(10)
		weightW := ctrlW - dropW - s(10)
		weightItems := []uiControl{
			{action: actWeightRegular, label: "Regular", selected: cfg.FontWeight == config.WeightRegular},
			{action: actWeightMedium, label: "Medium", selected: cfg.FontWeight == config.WeightMedium},
			{action: actWeightBold, label: "Bold", selected: cfg.FontWeight == config.WeightBold},
		}
		wGap := s(6)
		wItemW := (weightW - wGap*2) / 3
		for i := range weightItems {
			wx := weightX + int32(i)*(wItemW+wGap)
			if i == len(weightItems)-1 {
				wItemW = weightX + weightW - wx
			}
			weightItems[i].bounds = rect{Left: wx, Top: rowY, Right: wx + wItemW, Bottom: rowY + rowH}
			w.controls = append(w.controls, weightItems[i])
			drawPill(weightItems[i])
		}

		// Row 1: Font Size Slider + Auto Chip
		rowY += rowStep
		drawRowLabel(rowY, "Size")
		autoW := s(56)
		valW := s(58)
		sizeTrackW := ctrlW - autoW - valW - s(16)
		sizeBounds := rect{Left: ctrlX, Top: rowY, Right: ctrlX + sizeTrackW, Bottom: rowY + rowH}
		w.controls = append(w.controls, uiControl{action: actSliderFontSize, bounds: sizeBounds})

		effSize := cfg.FontSize
		isAutoSize := effSize <= 0
		if isAutoSize {
			effSize = 14
		}
		drawSliderControl(gfx, sizeBounds, dpi, config.MinFontSize, config.MaxFontSize, effSize, isAutoSize, w.hoveredAct == actSliderFontSize || w.activeSlider == actSliderFontSize, pal, bTrack, bCyan, bKnob)

		autoX := sizeBounds.Right + s(8)
		autoCtrl := uiControl{
			action:   actFontSizeReset,
			bounds:   rect{Left: autoX, Top: rowY + s(2), Right: autoX + autoW, Bottom: rowY + rowH - s(2)},
			label:    "Auto",
			selected: isAutoSize,
		}
		w.controls = append(w.controls, autoCtrl)
		drawPill(autoCtrl)

		sizeValBrush := bText
		if isAutoSize {
			sizeValBrush = bMuted
		}
		gpDrawString(gfx, w.fontSmall, fmtCenter, sizeValBrush, fmt.Sprintf("%d px", effSize), gpRectF{
			X: float32(autoX + autoW + s(8)), Y: float32(rowY), Width: float32(valW), Height: float32(rowH),
		})

		// Row 2: Opacity Slider
		rowY += rowStep
		drawRowLabel(rowY, "Opacity")
		opTrackW := ctrlW - valW - s(8)
		opBounds := rect{Left: ctrlX, Top: rowY, Right: ctrlX + opTrackW, Bottom: rowY + rowH}
		w.controls = append(w.controls, uiControl{action: actSliderOpacity, bounds: opBounds})
		drawSliderControl(gfx, opBounds, dpi, config.MinWidgetOpacity, config.MaxWidgetOpacity, config.NormalizeWidgetOpacity(cfg.WidgetOpacity), false, w.hoveredAct == actSliderOpacity || w.activeSlider == actSliderOpacity, pal, bTrack, bCyan, bKnob)
		gpDrawString(gfx, w.fontSmall, fmtCenter, bText, formatOpacityLabel(cfg.WidgetOpacity), gpRectF{
			X: float32(opBounds.Right + s(8)), Y: float32(rowY), Width: float32(valW), Height: float32(rowH),
		})

		drawCustomEqualPills := func(y int32, title string, items []uiControl) {
			drawRowLabel(y, title)
			gap := s(8)
			n := int32(len(items))
			pw := (ctrlW - gap*(n-1)) / n
			cur := ctrlX
			for i := range items {
				wItem := pw
				if i == len(items)-1 {
					wItem = ctrlX + ctrlW - cur
				}
				items[i].bounds = rect{Left: cur, Top: y, Right: cur + wItem, Bottom: y + rowH}
				w.controls = append(w.controls, items[i])
				drawPill(items[i])
				cur += wItem + gap
			}
		}

		// Row 3: Surface Style
		rowY += rowStep
		drawCustomEqualPills(rowY, "Style", []uiControl{
			{action: actStyleSeamless, label: "Seamless", selected: cfg.WidgetStyle == config.StyleSeamless},
			{action: actStyleSoft, label: "Soft", selected: cfg.WidgetStyle == config.StyleSoft},
			{action: actStylePill, label: "Pill BG", selected: cfg.WidgetStyle == config.StylePill},
		})

		// Row 4: Spacing
		rowY += rowStep
		drawCustomEqualPills(rowY, "Space", []uiControl{
			{action: actPadTight, label: "Tight", selected: cfg.WidgetPadding == config.PaddingTight},
			{action: actPadNormal, label: "Normal", selected: cfg.WidgetPadding == config.PaddingNormal},
			{action: actPadWide, label: "Wide", selected: cfg.WidgetPadding == config.PaddingWide},
		})

		// Row 5: Color Tint Swatches
		rowY += rowStep
		drawRowLabel(rowY, "Color")
		colorItems := []struct {
			act   controlAction
			color config.WidgetColor
			label string
		}{
			{actColorAuto, config.ColorAuto, "Auto"},
			{actColorBrand, config.ColorBrand, "Brand"},
			{actColorCyan, config.ColorCyan, "Cyan"},
			{actColorLime, config.ColorLime, "Lime"},
			{actColorAmber, config.ColorAmber, "Amber"},
			{actColorRose, config.ColorRose, "Rose"},
		}
		cGap := s(5)
		cCount := int32(len(colorItems))
		cBaseW := (ctrlW - cGap*(cCount-1)) / cCount
		cxCur := ctrlX
		for i, ci := range colorItems {
			cw := cBaseW
			if i == len(colorItems)-1 {
				cw = ctrlX + ctrlW - cxCur
			}
			cb := rect{Left: cxCur, Top: rowY, Right: cxCur + cw, Bottom: rowY + rowH}
			sel := cfg.WidgetColor == ci.color
			w.controls = append(w.controls, uiControl{action: ci.act, bounds: cb, label: ci.label, selected: sel})
			w.drawColorSwatchPill(gfx, cb, dpi, ci.color, ci.label, sel, w.hoveredAct == ci.act, pal, bPill, bPillHover, bCyan, bText, bAccentTxt, fmtTypo)
			cxCur += cw + cGap
		}

		// Card C: Position & Fine Offset
		posY := styleY + styleH + s(12)
		posH := s(106)
		drawCard(marginX, posY, cardW, posH, s(16))

		posY0 := posY + s(13)
		posStep := s(42)
		drawCustomEqualPills(posY0, "Place", []uiControl{
			{action: actPosTray, label: "Near Tray", selected: cfg.WidgetPosition == config.PositionNearTray},
			{action: actPosLeft, label: "Left", selected: cfg.WidgetPosition == config.PositionLeft},
			{action: actPosCustom, label: "Custom", selected: cfg.WidgetPosition == config.PositionCustom},
		})

		offY := posY0 + posStep
		drawRowLabel(offY, "Offset")
		stepW := s(44)
		offValW := s(112)
		offGap := s(6)
		offMinus := uiControl{action: actOffsetMinus, label: "<", bounds: rect{Left: ctrlX, Top: offY, Right: ctrlX + stepW, Bottom: offY + rowH}}
		offReset := uiControl{action: actOffsetReset, label: formatOffsetLabel(cfg.PositionOffsetX), bounds: rect{Left: ctrlX + stepW + offGap, Top: offY, Right: ctrlX + stepW + offGap + offValW, Bottom: offY + rowH}}
		offPlus := uiControl{action: actOffsetPlus, label: ">", bounds: rect{Left: ctrlX + stepW + offGap + offValW + offGap, Top: offY, Right: ctrlX + stepW*2 + offGap*2 + offValW, Bottom: offY + rowH}}
		w.controls = append(w.controls, offMinus, offReset, offPlus)
		drawPill(offMinus)
		drawPill(offReset)
		drawPill(offPlus)

		hintX := offPlus.bounds.Right + s(14)
		hintW := ctrlX + ctrlW - hintX
		if hintW > s(40) {
			dragHint := "or drag widget on taskbar"
			if cfg.LockPosition {
				dragHint = "Dragging locked"
			}
			gpDrawString(gfx, w.fontSmall, fmtNear, bMuted, fitLabel(w.fontSmall, dragHint, float32(hintW)), gpRectF{
				X: float32(hintX), Y: float32(offY), Width: float32(hintW), Height: float32(rowH),
			})
		}

		bottomCardEnd = posY + posH
	} else {
		// Tab 1: Big Speedometer Gauge Card + Quick Settings Card
		stCardY := contentY
		stCardH := s(332)
		drawCard(marginX, stCardY, cardW, stCardH, s(16))

		gaugeCX := float64(width) / 2.0
		gaugeCY := float64(stCardY + s(118))
		rOuter := float64(s(106))
		rInner := float64(s(89))

		if trackPath, err := buildGaugeArcPath(gaugeCX, gaugeCY, rOuter, rInner, 135.0, 270.0); err == nil && trackPath != 0 {
			_, _, _ = procGdipFillPath.Call(gfx, bTrack, trackPath)
			_, _, _ = procGdipDeletePath.Call(trackPath)
		}

		tickR := rInner - float64(s(10))
		tickSize := s(4)
		for i := 0; i <= 8; i++ {
			ang := (135.0 + float64(i)*270.0/8.0) * math.Pi / 180.0
			tx := int32(math.Round(gaugeCX+tickR*math.Cos(ang))) - tickSize/2
			ty := int32(math.Round(gaugeCY+tickR*math.Sin(ang))) - tickSize/2
			gpFillRoundedRect(gfx, bTick, tx, ty, tickSize, tickSize, tickSize/2)
		}

		rawFrac, rawVal := targetGaugeStateScaled(stProg, stScaleMax)
		gaugeFrac := rawFrac
		displayVal := rawVal
		if w.animTimerOn {
			gaugeFrac = w.animGaugeFrac
			displayVal = w.animDisplay
		}
		if gaugeFrac < 0 {
			gaugeFrac = 0
		} else if gaugeFrac > 1 {
			gaugeFrac = 1
		}

		phaseLabel := "READY"
		heroValue := "--"
		heroUnit := "Mbps"

		switch stProg.Phase {
		case speedtest.PhasePing:
			phaseLabel = "PING"
			if displayVal > 0 {
				heroValue = fmt.Sprintf("%.0f", displayVal)
			}
			heroUnit = "ms"
		case speedtest.PhasePause:
			switch stProg.CompletedPhase {
			case speedtest.PhasePing:
				phaseLabel = "PING"
				if displayVal > 0 {
					heroValue = fmt.Sprintf("%.0f", displayVal)
				}
				heroUnit = "ms"
			case speedtest.PhaseDownload:
				phaseLabel = "PREPARING"
				heroValue = "--"
				heroUnit = "Mbps"
			case speedtest.PhaseUpload:
				phaseLabel = "UPLOAD"
				heroValue, heroUnit = formatSpeedtestRate(displayVal)
			default:
				phaseLabel = "PREPARING"
			}
		case speedtest.PhaseDownload:
			phaseLabel = "DOWNLOAD"
			heroValue, heroUnit = formatSpeedtestRate(displayVal)
		case speedtest.PhaseUpload:
			phaseLabel = "UPLOAD"
			heroValue, heroUnit = formatSpeedtestRate(displayVal)
		case speedtest.PhaseDone:
			phaseLabel = "COMPLETED"
			heroValue = "--"
			heroUnit = "Mbps"
		case speedtest.PhaseCancelled:
			phaseLabel = "CANCELLED"
			heroUnit = ""
		case speedtest.PhaseError:
			phaseLabel = "FAILED"
			heroUnit = friendlySpeedtestError(stProg.Error)
		}

		if gaugeFrac > 0.002 {
			if activePath, err := buildGaugeArcPath(gaugeCX, gaugeCY, rOuter, rInner, 135.0, gaugeFrac*270.0); err == nil && activePath != 0 {
				x0 := int32(math.Round(gaugeCX - rOuter))
				y0 := int32(math.Round(gaugeCY - rOuter))
				x1 := int32(math.Round(gaugeCX + rOuter))
				y1 := int32(math.Round(gaugeCY + rOuter))
				gradBrush, gErr := gpCreateLinearBrushI(x0, y0, x1, y1, pal.brandCyan, pal.brandLime)
				if gErr == nil {
					_, _, _ = procGdipFillPath.Call(gfx, gradBrush, activePath)
					_, _, _ = procGdipDeleteBrush.Call(gradBrush)
				} else {
					_, _, _ = procGdipFillPath.Call(gfx, bCyan, activePath)
				}
				_, _, _ = procGdipDeletePath.Call(activePath)
			}
		}

		gpDrawString(gfx, w.fontCaps, fmtCenter, bMuted, phaseLabel, gpRectF{
			X: float32(gaugeCX) - float32(s(80)), Y: float32(gaugeCY) - float32(s(54)),
			Width: float32(s(160)), Height: float32(s(20)),
		})
		gpDrawString(gfx, w.fontGaugeHero, fmtCenter, bText, heroValue, gpRectF{
			X: float32(gaugeCX) - float32(s(100)), Y: float32(gaugeCY) - float32(s(28)),
			Width: float32(s(200)), Height: float32(s(56)),
		})
		if heroUnit != "" {
			gpDrawString(gfx, w.fontGaugeUnit, fmtCenter, bMuted, heroUnit, gpRectF{
				X: float32(gaugeCX) - float32(s(92)), Y: float32(gaugeCY) + float32(s(30)),
				Width: float32(s(184)), Height: float32(s(22)),
			})
		}

		metricY := stCardY + s(220)
		metricH := s(38)
		metricGap := s(10)
		metricPad := s(20)
		metricW := (cardW - metricPad*2 - metricGap*2) / 3

		pingTxt := "Ping  --"
		if stProg.PingMs > 0 {
			pingTxt = fmt.Sprintf("Ping  %.0f ms", stProg.PingMs)
		}
		dlTxt := "--"
		if stProg.DownloadMbps > 0 || stProg.Phase == speedtest.PhaseDone || stProg.Phase == speedtest.PhaseUpload || (stProg.Phase == speedtest.PhasePause && stProg.CompletedPhase != speedtest.PhasePing) {
			dlTxt = formatSpeedtestMetric(stProg.DownloadMbps)
		}
		ulTxt := "--"
		if stProg.UploadMbps > 0 || stProg.Phase == speedtest.PhaseDone {
			ulTxt = formatSpeedtestMetric(stProg.UploadMbps)
		}

		metricArrowSz := s(18)
		metricPills := []struct {
			text    string
			brush   uintptr
			iconBmp uintptr
		}{
			{pingTxt, bMint, 0},
			{dlTxt, bCyan, w.dlMetricBmp},
			{ulTxt, bLime, w.ulMetricBmp},
		}
		for i, mp := range metricPills {
			px := marginX + metricPad + int32(i)*(metricW+metricGap)
			gpFillRoundedRect(gfx, bPill, px, metricY, metricW, metricH, metricH/2)
			if mp.iconBmp != 0 {
				drawCenteredIconText(px, metricY, metricW, metricH, mp.iconBmp, metricArrowSz, s(6), w.fontPillMetric, mp.brush, mp.text)
			} else {
				gpDrawString(gfx, w.fontPillMetric, fmtCenter, mp.brush, mp.text, gpRectF{
					X: float32(px + s(4)), Y: float32(metricY), Width: float32(metricW - s(8)), Height: float32(metricH),
				})
			}
		}

		btnW := s(200)
		btnH := s(44)
		btnX := (width - btnW) / 2
		btnY := stCardY + s(272)
		btnLabel := "Run Speed Test"
		if stRunning {
			btnLabel = "Cancel"
		} else if stProg.Phase == speedtest.PhaseDone {
			btnLabel = "Test Again"
		}
		stBtn := uiControl{
			action:   actSpeedTestToggle,
			bounds:   rect{Left: btnX, Top: btnY, Right: btnX + btnW, Bottom: btnY + btnH},
			label:    btnLabel,
			selected: !stRunning,
			isButton: true,
		}
		w.controls = append(w.controls, stBtn)
		drawPill(stBtn)

		appCardY := stCardY + stCardH + s(12)
		appCardH := s(240)
		drawCard(marginX, appCardY, cardW, appCardH, s(16))

		labelColW := s(68)
		pillStartX := marginX + s(16) + labelColW
		pillAreaW := cardW - s(32) - labelColW
		pillH := s(38)

		drawInlinePillRow := func(y, h int32, title string, items []uiControl) {
			gpDrawString(gfx, w.fontSmall, fmtNear, bMuted, title, gpRectF{
				X: float32(marginX + s(16)), Y: float32(y), Width: float32(labelColW - s(4)), Height: float32(h),
			})
			gap := s(8)
			n := int32(len(items))
			pw := (pillAreaW - gap*(n-1)) / n
			for i := range items {
				px := pillStartX + int32(i)*(pw+gap)
				items[i].bounds = rect{Left: px, Top: y, Right: px + pw, Bottom: y + h}
				w.controls = append(w.controls, items[i])
				drawPill(items[i])
			}
		}

		rowStep := s(50)
		row0Y := appCardY + s(24)
		drawInlinePillRow(row0Y, pillH, "Show", []uiControl{
			{action: actModeBoth, label: "Both", selected: cfg.DisplayMode == config.ModeBoth},
			{action: actModeDownload, label: "Download", selected: cfg.DisplayMode == config.ModeDownload},
			{action: actModeUpload, label: "Upload", selected: cfg.DisplayMode == config.ModeUpload},
			{action: actModeHide, label: "Hide", selected: cfg.DisplayMode == config.ModeHide},
		})
		drawInlinePillRow(row0Y+rowStep, pillH, "Label", []uiControl{
			{action: actLabelArrows, label: "Arrows", selected: cfg.LabelStyle == config.LabelArrows},
			{action: actLabelUD, label: "U / D", selected: cfg.LabelStyle == config.LabelUD},
			{action: actLabelWords, label: "Up / Down", selected: cfg.LabelStyle == config.LabelWords},
		})
		drawInlinePillRow(row0Y+rowStep*2, pillH, "Layout", []uiControl{
			{action: actLayoutStackU, label: "Up / Down", selected: cfg.Layout == config.LayoutStackedUp},
			{action: actLayoutStackD, label: "Down / Up", selected: cfg.Layout == config.LayoutStackedDown},
			{action: actLayoutInline, label: "Inline", selected: cfg.Layout == config.LayoutInline},
			{action: actLayoutCompact, label: "Compact", selected: cfg.Layout == config.LayoutCompact},
		})
		drawInlinePillRow(row0Y+rowStep*3, pillH, "Unit", []uiControl{
			{action: actUnitBytes, label: "Bytes/s (MB/s)", selected: cfg.SpeedUnit == config.UnitBytes},
			{action: actUnitBits, label: "Bits/s (Mbps)", selected: cfg.SpeedUnit == config.UnitBits},
		})

		bottomCardEnd = appCardY + appCardH
	}

	// 4. Clean Footer Row (Start with Windows + GitHub + Sponsor, faint divider, and Made with <heart> by Shubham Bhamare)
	footY := bottomCardEnd + s(12)
	footTopH := s(52)
	footBotH := s(36)
	footH := footTopH + footBotH
	drawCard(marginX, footY, cardW, footH, s(16))

	autoStart := cfg.StartWithWindows
	swW, swH, swPad := toggleSwitchGeometry(dpi)
	swX := marginX + s(16)
	swY := footY + (footTopH-swH)/2

	w.controls = append(w.controls, uiControl{
		action:   actAutoStart,
		bounds:   rect{Left: swX, Top: swY, Right: swX + s(220), Bottom: swY + swH},
		isSwitch: true,
		selected: autoStart,
	})

	if w.switchAnimating {
		animPos := w.switchPos
		if animPos < 0 {
			animPos = 0
		} else if animPos > 1 {
			animPos = 1
		}
		offTrack := pal.switchOffBG
		if w.hoveredAct == actAutoStart {
			offTrack = pal.pillHoverBG
		}
		trackCol := lerpARGB(offTrack, pal.brandCyan, animPos)
		needBytes := int(swW) * int(swH) * 4
		if len(w.switchAnimBuf) != needBytes {
			w.switchAnimBuf = make([]byte, needBytes)
		}
		renderToggleSwitchPixels(w.switchAnimBuf, swW, swH, swPad, trackCol, pal.knobARGB, animPos)
		var animBmp uintptr
		st, _, _ := procGdipCreateBitmapFromScan0.Call(
			uintptr(swW),
			uintptr(swH),
			uintptr(swW*4),
			gpPixelFormat32bppPARGB,
			uintptr(unsafe.Pointer(&w.switchAnimBuf[0])),
			uintptr(unsafe.Pointer(&animBmp)),
		)
		if st == 0 && animBmp != 0 {
			_, _, _ = procGdipDrawImageRectI.Call(gfx, animBmp, uintptr(swX), uintptr(swY), uintptr(swW), uintptr(swH))
			_, _, _ = procGdipDisposeImage.Call(animBmp)
		}
	} else {
		swBmp := w.switchOffBmp
		if autoStart {
			swBmp = w.switchOnBmp
		} else if w.hoveredAct == actAutoStart && w.switchOffHoverBmp != 0 {
			swBmp = w.switchOffHoverBmp
		}
		if swBmp != 0 {
			_, _, _ = procGdipDrawImageRectI.Call(gfx, swBmp, uintptr(swX), uintptr(swY), uintptr(swW), uintptr(swH))
		} else {
			trackBrush := bSwitchOff
			knobD := swH - 2*swPad
			knobX := swX + swPad
			if autoStart {
				trackBrush = bCyan
				knobX = swX + swW - swPad - knobD
			} else if w.hoveredAct == actAutoStart {
				trackBrush = bPillHover
			}
			gpFillRoundedRect(gfx, trackBrush, swX, swY, swW, swH, swH/2)
			gpFillRoundedRect(gfx, bKnob, knobX, swY+swPad, knobD, knobD, knobD/2)
		}
	}
	pillFootH := s(38)
	pillFootY := footY + (footTopH-pillFootH)/2

	spW := s(128)
	spX := marginX + cardW - s(14) - spW
	spCtrl := uiControl{
		action:   actSponsor,
		bounds:   rect{Left: spX, Top: pillFootY, Right: spX + spW, Bottom: pillFootY + pillFootH},
		label:    "Sponsor",
		iconBmp:  w.heartBmp,
		iconSize: s(17),
	}
	w.controls = append(w.controls, spCtrl)
	drawPill(spCtrl)

	ghW := s(116)
	ghX := spX - s(8) - ghW
	ghCtrl := uiControl{
		action:   actGitHub,
		bounds:   rect{Left: ghX, Top: pillFootY, Right: ghX + ghW, Bottom: pillFootY + pillFootH},
		label:    "GitHub",
		iconBmp:  w.githubBmp,
		iconSize: s(18),
	}
	w.controls = append(w.controls, ghCtrl)
	drawPill(ghCtrl)

	autoLabelX := swX + swW + s(12)
	autoLabelW := ghX - s(10) - autoLabelX
	if autoLabelW < s(120) {
		autoLabelW = s(120)
	}
	gpDrawString(gfx, w.fontSmall, fmtNear, bText, "Start with Windows", gpRectF{
		X: float32(autoLabelX), Y: float32(footY), Width: float32(autoLabelW), Height: float32(footTopH),
	})

	// Faint footer divider and centered "Made with [gradient heart] by Shubham Bhamare" line
	divX := marginX + s(16)
	divY := footY + footTopH
	divW := cardW - s(32)
	gpFillRoundedRect(gfx, bFaintBorder, divX, divY, divW, 1, 0)

	partMade := "Made with"
	partBy := "by"
	partAuthor := "Shubham Bhamare"
	wMadeF, _ := gpMeasureString(gfx, w.fontCaption, fmtTypo, partMade)
	wByF, _ := gpMeasureString(gfx, w.fontCaption, fmtTypo, partBy)
	wAuthF, _ := gpMeasureString(gfx, w.fontCaption, fmtTypo, partAuthor)

	wMade := int32(math.Ceil(float64(wMadeF)))
	wBy := int32(math.Ceil(float64(wByF)))
	wAuth := int32(math.Ceil(float64(wAuthF)))
	mhSz := s(19)
	spGap := s(6)

	totalCreditW := wMade + spGap + mhSz + spGap + wBy + spGap + wAuth
	curX := (width - totalCreditW) / 2
	creditY := divY + 1
	creditH := footBotH - 1

	gpDrawString(gfx, w.fontCaption, fmtTypo, bMuted, partMade, gpRectF{
		X: float32(curX), Y: float32(creditY), Width: float32(wMade + s(4)), Height: float32(creditH),
	})
	curX += wMade + spGap

	if w.madeHeartBmp != 0 {
		hy := creditY + (creditH-mhSz)/2
		_, _, _ = procGdipDrawImageRectI.Call(gfx, w.madeHeartBmp, uintptr(curX), uintptr(hy), uintptr(mhSz), uintptr(mhSz))
	}
	curX += mhSz + spGap

	gpDrawString(gfx, w.fontCaption, fmtTypo, bMuted, partBy, gpRectF{
		X: float32(curX), Y: float32(creditY), Width: float32(wBy + s(4)), Height: float32(creditH),
	})
	curX += wBy + spGap

	linkBounds := rect{Left: curX, Top: creditY, Right: curX + wAuth + s(2), Bottom: creditY + creditH}
	w.controls = append(w.controls, uiControl{
		action: actLinkedIn,
		bounds: linkBounds,
		label:  partAuthor,
	})
	gpDrawString(gfx, w.fontCaption, fmtTypo, bCyan, partAuthor, gpRectF{
		X: float32(curX), Y: float32(creditY), Width: float32(wAuth + s(4)), Height: float32(creditH),
	})
	if w.hoveredAct == actLinkedIn {
		ulY := creditY + creditH - s(9)
		gpFillRoundedRect(gfx, bCyan, curX, ulY, wAuth, 1, 0)
	} else {
		ulY := creditY + creditH - s(9)
		gpFillRoundedRect(gfx, bFaintBorder, curX, ulY, wAuth, 1, 0)
	}

	if tipText := themeTooltipText(w.hoveredAct); tipText != "" {
		for _, c := range w.controls {
			if c.action == w.hoveredAct {
				tipPal := resolveTooltipPalette(isLight)
				tipTextW, _ := gpMeasureString(gfx, w.fontSmall, fmtTypo, tipText)
				tipW := int32(math.Ceil(float64(tipTextW))) + s(20)
				tipH := s(28)
				tipX := c.bounds.Left + (c.bounds.Width()-tipW)/2
				if tipX+tipW > width-marginX {
					tipX = width - marginX - tipW
				}
				if tipX < marginX {
					tipX = marginX
				}
				tipY := themeCapY + themeCapH + s(5)
				bTipBorder, _ := gpCreateSolidBrush(tipPal.border)
				bTipBG, _ := gpCreateSolidBrush(tipPal.bg)
				bTipTxt, _ := gpCreateSolidBrush(tipPal.textColor)
				if bTipBorder != 0 {
					gpFillRoundedRect(gfx, bTipBorder, tipX, tipY, tipW, tipH, s(8))
					_, _, _ = procGdipDeleteBrush.Call(bTipBorder)
				}
				if bTipBG != 0 {
					gpFillRoundedRect(gfx, bTipBG, tipX+1, tipY+1, tipW-2, tipH-2, s(7))
					_, _, _ = procGdipDeleteBrush.Call(bTipBG)
				}
				if bTipTxt != 0 {
					gpDrawString(gfx, w.fontSmall, fmtCenter, bTipTxt, tipText, gpRectF{
						X: float32(tipX), Y: float32(tipY), Width: float32(tipW), Height: float32(tipH),
					})
					_, _, _ = procGdipDeleteBrush.Call(bTipTxt)
				}
				break
			}
		}
	}

	if w.activeTab == tabCustomize && w.fontPickerOpen {
		w.drawFontPickerPopover(gfx, pal, width, height, dpi, bCard, bCyan, bBorder, bBadge, bPillHover, bText, bMuted, bAccentTxt, fmtNear, fmtCenter, fmtTypo)
	}
}

func (w *SettingsWindow) releaseDIB() {
	if w.gpBitmap != 0 {
		_, _, _ = procGdipDisposeImage.Call(w.gpBitmap)
		w.gpBitmap = 0
	}
	if w.memDC != 0 {
		if w.oldBitmap != 0 {
			_, _, _ = procSelectObject.Call(w.memDC, w.oldBitmap)
			w.oldBitmap = 0
		}
		_, _, _ = procDeleteDC.Call(w.memDC)
		w.memDC = 0
	}
	if w.hBitmap != 0 {
		_, _, _ = procDeleteObject.Call(w.hBitmap)
		w.hBitmap = 0
	}
	w.pBits = nil
	w.dibW = 0
	w.dibH = 0
}

func (w *SettingsWindow) releaseFontAndIconResources() {
	for _, f := range []*uintptr{
		&w.fontTitle, &w.fontBody, &w.fontSmall, &w.fontCaption, &w.fontCaps,
		&w.fontGaugeHero, &w.fontGaugeUnit, &w.fontPillMetric,
	} {
		if *f != 0 {
			_, _, _ = procGdipDeleteFont.Call(*f)
			*f = 0
		}
	}
	for _, b := range []*uintptr{
		&w.logoBmp, &w.sunBmp, &w.sunSelBmp,
		&w.moonBmp, &w.moonSelBmp, &w.monBmp, &w.monSelBmp,
		&w.githubBmp, &w.heartBmp, &w.madeHeartBmp,
		&w.dlSmallBmp, &w.ulSmallBmp, &w.dlMetricBmp, &w.ulMetricBmp,
		&w.switchOnBmp, &w.switchOffBmp, &w.switchOffHoverBmp,
	} {
		if *b != 0 {
			_, _, _ = procGdipDisposeImage.Call(*b)
			*b = 0
		}
	}
	w.logoBuf = nil
	w.sunBuf, w.sunSelBuf = nil, nil
	w.moonBuf, w.moonSelBuf = nil, nil
	w.monBuf, w.monSelBuf = nil, nil
	w.githubBuf, w.heartBuf, w.madeHeartBuf = nil, nil, nil
	w.dlSmallBuf, w.ulSmallBuf = nil, nil
	w.dlMetricBuf, w.ulMetricBuf = nil, nil
	w.switchOnBuf, w.switchOffBuf, w.switchOffHoverBuf = nil, nil, nil
	w.switchAnimBuf = nil
	w.themeSlideBuf, w.themeIconBlendBuf = nil, nil
	w.thIconPx = 0
	w.resDPI = 0
}

func toggleSwitchGeometry(dpi uint32) (swW, swH, pad int32) {
	swW = scaleDPIInt(48, dpi)
	// Keep swH even at every DPI so both semicircle end-caps and the circular knob
	// share an exact center coordinate and equal top, bottom, and side margins.
	swH = int32(math.Round(float64(dpi)*26.0/96.0/2.0)) * 2
	if swH < 14 {
		swH = 14
	}
	pad = scaleDPIInt(3, dpi)
	if pad < 2 {
		pad = 2
	}
	if maxPad := (swH - 6) / 2; pad > maxPad {
		pad = maxPad
	}
	return swW, swH, pad
}

func clampToggleByte(v float64) byte {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return byte(v)
}

func lerpARGB(c1, c2 uint32, t float64) uint32 {
	if t <= 0 {
		return c1
	}
	if t >= 1 {
		return c2
	}
	lerpCh := func(shift uint) uint32 {
		a := float64((c1 >> shift) & 0xFF)
		b := float64((c2 >> shift) & 0xFF)
		return uint32(clampToggleByte(math.Round(a+(b-a)*t))) << shift
	}
	return lerpCh(24) | lerpCh(16) | lerpCh(8) | lerpCh(0)
}

func capsuleSDF(x, y, cx0, cx1, cy, r float64) float64 {
	cx := x
	if cx < cx0 {
		cx = cx0
	} else if cx > cx1 {
		cx = cx1
	}
	return math.Hypot(x-cx, y-cy) - r
}

// renderToggleSwitchPixels draws a 32bpp PARGB toggle switch into buf for pos in [0..1]
// using 8x8 supersampled signed-distance coverage on edge pixels. During mid-transition
// (0 < pos < 1), the knob subtly elongates horizontally proportionally to glide speed
// and settles back into a pure circle at rest.
func renderToggleSwitchPixels(buf []byte, w, h, pad int32, trackARGB, knobARGB uint32, pos float64) {
	if w <= 0 || h <= 0 || len(buf) < int(w)*int(h)*4 {
		return
	}
	if pos < 0 {
		pos = 0
	} else if pos > 1 {
		pos = 1
	}

	const sub = 8
	const subF = float64(sub)
	const invSamples = 1.0 / float64(sub*sub)

	cy := float64(h) / 2.0
	rTrack := cy
	leftCx := rTrack
	rightCx := float64(w) - rTrack
	if rightCx < leftCx {
		mid := float64(w) / 2.0
		leftCx, rightCx = mid, mid
	}
	rKnob := rTrack - float64(pad)
	if rKnob < 1 {
		rKnob = 1
	}
	knobCx := leftCx + (rightCx-leftCx)*pos
	glide := 4.0 * pos * (1.0 - pos)
	halfStretch := math.Min(rKnob*0.08*glide, math.Min(knobCx-leftCx, rightCx-knobCx))
	if halfStretch < 0 {
		halfStretch = 0
	}
	kLeftCx := knobCx - halfStretch
	kRightCx := knobCx + halfStretch

	rTrackSq := rTrack * rTrack
	rKnobSq := rKnob * rKnob

	ta := float64((trackARGB>>24)&0xFF) / 255.0
	tr := float64((trackARGB>>16)&0xFF) * ta
	tg := float64((trackARGB>>8)&0xFF) * ta
	tb := float64(trackARGB&0xFF) * ta

	ka := float64((knobARGB>>24)&0xFF) / 255.0
	kr := float64((knobARGB>>16)&0xFF) * ka
	kg := float64((knobARGB>>8)&0xFF) * ka
	kb := float64(knobARGB&0xFF) * ka

	tSolidA := clampToggleByte(math.Round(ta * 255.0))
	tSolidR := clampToggleByte(math.Round(tr))
	tSolidG := clampToggleByte(math.Round(tg))
	tSolidB := clampToggleByte(math.Round(tb))

	kSolidA := clampToggleByte(math.Round((ka + ta*(1.0-ka)) * 255.0))
	kSolidR := clampToggleByte(math.Round(kr + tr*(1.0-ka)))
	kSolidG := clampToggleByte(math.Round(kg + tg*(1.0-ka)))
	kSolidB := clampToggleByte(math.Round(kb + tb*(1.0-ka)))

	for py := int32(0); py < h; py++ {
		rowOff := int(py) * int(w) * 4
		yc := float64(py) + 0.5
		for px := int32(0); px < w; px++ {
			xc := float64(px) + 0.5
			off := rowOff + int(px)*4

			dTrack := capsuleSDF(xc, yc, leftCx, rightCx, cy, rTrack)
			dKnob := capsuleSDF(xc, yc, kLeftCx, kRightCx, cy, rKnob)

			// Distance from pixel center to any pixel corner is sqrt(0.5^2+0.5^2) < 0.75,
			// so strictly interior/exterior pixels skip subpixel sampling identically.
			if dKnob <= -0.75 {
				buf[off+0] = kSolidB
				buf[off+1] = kSolidG
				buf[off+2] = kSolidR
				buf[off+3] = kSolidA
				continue
			}
			if dTrack >= 0.75 && dKnob >= 0.75 {
				buf[off+0] = 0
				buf[off+1] = 0
				buf[off+2] = 0
				buf[off+3] = 0
				continue
			}
			if dTrack <= -0.75 && dKnob >= 0.75 {
				buf[off+0] = tSolidB
				buf[off+1] = tSolidG
				buf[off+2] = tSolidR
				buf[off+3] = tSolidA
				continue
			}

			var trackHits, knobHits int
			for sy := 0; sy < sub; sy++ {
				y := float64(py) + (float64(sy)+0.5)/subF
				dy := y - cy
				dySq := dy * dy
				for sx := 0; sx < sub; sx++ {
					x := float64(px) + (float64(sx)+0.5)/subF
					cxCap := x
					if cxCap < leftCx {
						cxCap = leftCx
					} else if cxCap > rightCx {
						cxCap = rightCx
					}
					dxT := x - cxCap
					if dxT*dxT+dySq <= rTrackSq {
						trackHits++
					}
					cxKnob := x
					if cxKnob < kLeftCx {
						cxKnob = kLeftCx
					} else if cxKnob > kRightCx {
						cxKnob = kRightCx
					}
					dxK := x - cxKnob
					if dxK*dxK+dySq <= rKnobSq {
						knobHits++
					}
				}
			}
			if trackHits == 0 && knobHits == 0 {
				buf[off+0] = 0
				buf[off+1] = 0
				buf[off+2] = 0
				buf[off+3] = 0
				continue
			}
			tCov := float64(trackHits) * invSamples
			kCov := float64(knobHits) * invSamples
			invK := 1.0 - kCov*ka

			outA := kCov*ka + tCov*ta*invK
			outR := kCov*kr + tCov*tr*invK
			outG := kCov*kg + tCov*tg*invK
			outB := kCov*kb + tCov*tb*invK

			aByte := clampToggleByte(math.Round(outA * 255.0))
			rByte := clampToggleByte(math.Round(outR))
			gByte := clampToggleByte(math.Round(outG))
			bByte := clampToggleByte(math.Round(outB))
			if rByte > aByte {
				rByte = aByte
			}
			if gByte > aByte {
				gByte = aByte
			}
			if bByte > aByte {
				bByte = aByte
			}
			buf[off+0] = bByte
			buf[off+1] = gByte
			buf[off+2] = rByte
			buf[off+3] = aByte
		}
	}
}

// renderToggleSwitchBitmap renders a 32bpp PARGB toggle switch sprite using 8x8 subpixel
// analytical capsule + circle coverage so the circular knob sits concentrically centered
// inside the pill cap with symmetric anti-aliasing on every edge and DPI scaling factor.
func renderToggleSwitchBitmap(w, h, pad int32, trackARGB, knobARGB uint32, on bool) (uintptr, []byte, error) {
	if w <= 0 || h <= 0 {
		return 0, nil, fmt.Errorf("invalid toggle switch dimensions %dx%d", w, h)
	}
	buf := make([]byte, int(w)*int(h)*4)
	renderToggleSwitchPixels(buf, w, h, pad, trackARGB, knobARGB, togglePosFromBool(on))

	var gpBitmap uintptr
	st, _, _ := procGdipCreateBitmapFromScan0.Call(
		uintptr(w),
		uintptr(h),
		uintptr(w*4),
		gpPixelFormat32bppPARGB,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&gpBitmap)),
	)
	if st != 0 || gpBitmap == 0 {
		return 0, nil, fmt.Errorf("GdipCreateBitmapFromScan0(toggle) failed with status %d", st)
	}
	return gpBitmap, buf, nil
}

func blendPARGBBuffers(dst, offBuf, onBuf []byte, t float64) {
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	inv := 1.0 - t
	for i := 0; i < len(dst); i++ {
		dst[i] = clampToggleByte(math.Round(float64(offBuf[i])*inv + float64(onBuf[i])*t))
	}
}

// renderThemeSlidePixels renders the 3-segment theme pill hover highlight and the
// smoothly gliding cyan selection capsule using 8x8 supersampled SDF coverage.
func renderThemeSlidePixels(buf []byte, areaW, h, segW int32, hoverIdx int, hoverARGB, activeARGB uint32, pos, glide float64) {
	if areaW <= 0 || h <= 0 || segW <= 0 || len(buf) < int(areaW)*int(h)*4 {
		return
	}
	if pos < 0 {
		pos = 0
	} else if pos > 2 {
		pos = 2
	}
	if glide < 0 {
		glide = 0
	} else if glide > 1 {
		glide = 1
	}

	const sub = 8
	const subF = float64(sub)
	const invSamples = 1.0 / float64(sub*sub)

	cy := float64(h) / 2.0
	r := cy
	baseLeft := pos*float64(segW) + r
	baseRight := pos*float64(segW) + float64(segW) - r
	stretch := glide * float64(segW) * 0.08
	aLeft := math.Max(r, baseLeft-stretch)
	aRight := math.Min(float64(areaW)-r, baseRight+stretch)

	hasHover := hoverIdx >= 0 && hoverIdx <= 2
	hLeft := float64(int32(hoverIdx)*segW) + r
	hRight := float64(int32(hoverIdx+1)*segW) - r

	ha := float64((hoverARGB>>24)&0xFF) / 255.0
	hr := float64((hoverARGB>>16)&0xFF) * ha
	hg := float64((hoverARGB>>8)&0xFF) * ha
	hb := float64(hoverARGB&0xFF) * ha

	aa := float64((activeARGB>>24)&0xFF) / 255.0
	ar := float64((activeARGB>>16)&0xFF) * aa
	ag := float64((activeARGB>>8)&0xFF) * aa
	ab := float64(activeARGB&0xFF) * aa

	aSolidA := clampToggleByte(math.Round(aa * 255.0))
	aSolidR := clampToggleByte(math.Round(ar))
	aSolidG := clampToggleByte(math.Round(ag))
	aSolidB := clampToggleByte(math.Round(ab))

	rSq := r * r
	for py := int32(0); py < h; py++ {
		rowOff := int(py) * int(areaW) * 4
		yc := float64(py) + 0.5
		for px := int32(0); px < areaW; px++ {
			xc := float64(px) + 0.5
			off := rowOff + int(px)*4

			dA := capsuleSDF(xc, yc, aLeft, aRight, cy, r)
			if dA <= -0.75 {
				buf[off+0] = aSolidB
				buf[off+1] = aSolidG
				buf[off+2] = aSolidR
				buf[off+3] = aSolidA
				continue
			}

			dH := 10.0
			if hasHover {
				dH = capsuleSDF(xc, yc, hLeft, hRight, cy, r)
			}
			if dA >= 0.75 && dH >= 0.75 {
				buf[off+0] = 0
				buf[off+1] = 0
				buf[off+2] = 0
				buf[off+3] = 0
				continue
			}

			var hoverHits, activeHits int
			for sy := 0; sy < sub; sy++ {
				y := float64(py) + (float64(sy)+0.5)/subF
				dy := y - cy
				dySq := dy * dy
				for sx := 0; sx < sub; sx++ {
					x := float64(px) + (float64(sx)+0.5)/subF
					cxA := x
					if cxA < aLeft {
						cxA = aLeft
					} else if cxA > aRight {
						cxA = aRight
					}
					dxA := x - cxA
					if dxA*dxA+dySq <= rSq {
						activeHits++
					}
					if hasHover {
						cxH := x
						if cxH < hLeft {
							cxH = hLeft
						} else if cxH > hRight {
							cxH = hRight
						}
						dxH := x - cxH
						if dxH*dxH+dySq <= rSq {
							hoverHits++
						}
					}
				}
			}
			if hoverHits == 0 && activeHits == 0 {
				buf[off+0] = 0
				buf[off+1] = 0
				buf[off+2] = 0
				buf[off+3] = 0
				continue
			}

			hCov := float64(hoverHits) * invSamples
			aCov := float64(activeHits) * invSamples
			invA := 1.0 - aCov*aa

			outA := aCov*aa + hCov*ha*invA
			outR := aCov*ar + hCov*hr*invA
			outG := aCov*ag + hCov*hg*invA
			outB := aCov*ab + hCov*hb*invA

			aByte := clampToggleByte(math.Round(outA * 255.0))
			rByte := clampToggleByte(math.Round(outR))
			gByte := clampToggleByte(math.Round(outG))
			bByte := clampToggleByte(math.Round(outB))
			if rByte > aByte {
				rByte = aByte
			}
			if gByte > aByte {
				gByte = aByte
			}
			if bByte > aByte {
				bByte = aByte
			}
			buf[off+0] = bByte
			buf[off+1] = gByte
			buf[off+2] = rByte
			buf[off+3] = aByte
		}
	}
}

func (w *SettingsWindow) releaseDrawResources() {
	w.releaseDIB()
	w.releaseFontAndIconResources()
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
	previewArrowUpPoly = []gpPointI{
		{X: 50, Y: 10},
		{X: 86, Y: 48},
		{X: 62, Y: 48},
		{X: 62, Y: 90},
		{X: 38, Y: 90},
		{X: 38, Y: 48},
		{X: 14, Y: 48},
	}
	previewArrowDownPoly = []gpPointI{
		{X: 38, Y: 10},
		{X: 62, Y: 10},
		{X: 62, Y: 52},
		{X: 86, Y: 52},
		{X: 50, Y: 90},
		{X: 14, Y: 52},
		{X: 38, Y: 52},
	}
)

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

func drawSliderControl(
	gfx uintptr,
	bounds rect,
	dpi uint32,
	minVal, maxVal, val int,
	dimmedAuto, highlighted bool,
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

func (w *SettingsWindow) drawColorSwatchPill(
	gfx uintptr,
	b rect,
	dpi uint32,
	color config.WidgetColor,
	label string,
	selected, hovered bool,
	pal dashboardPalette,
	bPill, bPillHover, bCyan, bText, bAccentTxt, fmtTypo uintptr,
) {
	s := func(px int32) int32 { return scaleDPIInt(px, dpi) }
	r := b.Height() / 2
	switch {
	case selected:
		gpFillRoundedRect(gfx, bCyan, b.Left, b.Top, b.Width(), b.Height(), r)
		gpFillRoundedRect(gfx, bPillHover, b.Left+2, b.Top+2, b.Width()-4, b.Height()-4, r-2)
	case hovered:
		gpFillRoundedRect(gfx, bPillHover, b.Left, b.Top, b.Width(), b.Height(), r)
	default:
		gpFillRoundedRect(gfx, bPill, b.Left, b.Top, b.Width(), b.Height(), r)
	}

	c1, c2 := WidgetColorSwatchARGB(color, pal.isLight)
	dotSz := s(8)
	padL := s(9)
	dotY := b.Top + (b.Height()-dotSz)/2
	dotX := b.Left + padL

	textX := dotX + dotSz + s(5)
	if color == config.ColorBrand {
		mini := s(7)
		miniY := b.Top + (b.Height()-mini)/2
		if b1, err := gpCreateSolidBrush(c1); err == nil {
			_, _, _ = procGdipFillEllipseI.Call(gfx, b1, uintptr(dotX), uintptr(miniY), uintptr(mini), uintptr(mini))
			_, _, _ = procGdipDeleteBrush.Call(b1)
		}
		if b2, err := gpCreateSolidBrush(c2); err == nil {
			_, _, _ = procGdipFillEllipseI.Call(gfx, b2, uintptr(dotX+s(5)), uintptr(miniY), uintptr(mini), uintptr(mini))
			_, _, _ = procGdipDeleteBrush.Call(b2)
		}
		textX = dotX + s(15)
	} else {
		if bDot, err := gpCreateSolidBrush(c1); err == nil {
			_, _, _ = procGdipFillEllipseI.Call(gfx, bDot, uintptr(dotX), uintptr(dotY), uintptr(dotSz), uintptr(dotSz))
			_, _, _ = procGdipDeleteBrush.Call(bDot)
		}
	}

	_ = bAccentTxt
	gpDrawString(gfx, w.fontSmall, fmtTypo, bText, label, gpRectF{
		X: float32(textX), Y: float32(b.Top),
		Width: float32(b.Right - textX - s(3)), Height: float32(b.Height()),
	})
}

func (w *SettingsWindow) drawTaskbarPreviewCard(
	gfx uintptr,
	pal dashboardPalette,
	dpi uint32,
	marginX, cardY, cardW, cardH int32,
	cfg config.Config,
	bMuted, fmtNear, fmtTypo uintptr,
) {
	s := func(px int32) int32 { return scaleDPIInt(px, dpi) }
	gpDrawString(gfx, w.fontCaps, fmtNear, bMuted, "LIVE PREVIEW", gpRectF{
		X: float32(marginX + s(16)), Y: float32(cardY + s(10)), Width: float32(s(140)), Height: float32(s(22)),
	})

	hintText := "Drag widget directly on taskbar"
	hintColor := pal.textMuted
	if cfg.LockPosition {
		hintText = "Drag locked"
		hintColor = pal.brandCyan
	} else if cfg.WidgetPosition == config.PositionCustom {
		hintText = fmt.Sprintf("Custom (%d px)  -  drag widget on taskbar", cfg.PositionOffsetX)
	}
	if fmtFar, fErr := gpCreateTypographicStringFormat(gpStringAlignmentFar, gpStringAlignmentCenter); fErr == nil && fmtFar != 0 {
		if bHint, bErr := gpCreateSolidBrush(hintColor); bErr == nil {
			gpDrawString(gfx, w.fontSmall, fmtFar, bHint, hintText, gpRectF{
				X: float32(marginX + s(160)), Y: float32(cardY + s(10)),
				Width: float32(cardW - s(176)), Height: float32(s(22)),
			})
			_, _, _ = procGdipDeleteBrush.Call(bHint)
		}
		_, _, _ = procGdipDeleteStringFormat.Call(fmtFar)
	}

	tbIsLight := pal.isLight
	if w.app != nil && w.app.hostHWND != 0 {
		tbIsLight = w.app.isLightTheme
	}

	barX := marginX + s(14)
	barY := cardY + s(38)
	barW := cardW - s(28)
	barH := cardH - s(52)
	barBG := uint32(0xFF1A2130)
	barBorder := uint32(0xFF2B354B)
	trayClockARGB := uint32(0xB8E2E8F0)
	if tbIsLight {
		barBG = 0xFFE9EEF5
		barBorder = 0xFFCBD5E1
		trayClockARGB = 0xB8334155
	}
	if bBarBorder, err := gpCreateSolidBrush(barBorder); err == nil {
		gpFillRoundedRect(gfx, bBarBorder, barX, barY, barW, barH, s(12))
		_, _, _ = procGdipDeleteBrush.Call(bBarBorder)
	}
	if bBarBG, err := gpCreateSolidBrush(barBG); err == nil {
		gpFillRoundedRect(gfx, bBarBG, barX+1, barY+1, barW-2, barH-2, s(11))
		_, _, _ = procGdipDeleteBrush.Call(bBarBG)
	}

	// Subtle simulated taskbar tray on the right edge so widget alignment is immediately clear.
	trayW := s(84)
	trayX := barX + barW - trayW - s(10)
	if bClock, err := gpCreateSolidBrush(trayClockARGB); err == nil {
		if fmtCenter, fErr := gpCreateStringFormat(gpStringAlignmentCenter, gpStringAlignmentCenter); fErr == nil && fmtCenter != 0 {
			gpDrawString(gfx, w.fontSmall, fmtCenter, bClock, "11:04 AM", gpRectF{
				X: float32(trayX + s(16)), Y: float32(barY), Width: float32(trayW - s(16)), Height: float32(barH),
			})
			_, _, _ = procGdipDeleteStringFormat.Call(fmtCenter)
		}
		// Faint tray chevron on left edge of simulated tray.
		chevW := s(8)
		chevH := s(5)
		trayChevronUpPoly := []gpPointI{
			{X: 10, Y: 76},
			{X: 50, Y: 24},
			{X: 90, Y: 76},
		}
		gpFillScaledPolygon(gfx, bClock, trayChevronUpPoly, 100, trayX+s(2), barY+(barH-chevH)/2, chevW, chevH)
		_, _, _ = procGdipDeleteBrush.Call(bClock)
	}

	if cfg.DisplayMode == config.ModeHide {
		if bMsg, err := gpCreateSolidBrush(trayClockARGB); err == nil {
			gpDrawString(gfx, w.fontSmall, fmtTypo, bMsg, "Widget hidden (Display Mode = Hide)", gpRectF{
				X: float32(barX + s(18)), Y: float32(barY), Width: float32(barW - trayW - s(36)), Height: float32(barH),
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
	if isInline || cfg.DisplayMode != config.ModeBoth {
		rowH = fontPx + scaleDPIInt(8, dpi)
		rowGap = 0
	}
	maxContentH := barH - s(8)
	if !isInline && cfg.DisplayMode == config.ModeBoth {
		totalH := rowH*2 + rowGap + s(4)
		if totalH > maxContentH && maxContentH > s(24) {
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
	prevFont, fErr := gpCreateFontPx(screenDC, fontFace, fontPx, fontWeight)
	if fErr != nil || prevFont == 0 {
		prevFont, _ = gpCreateFontPx(screenDC, "Segoe UI", fontPx, fontWeight)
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

	padX := s(8)
	iconGap := s(5)
	inlineGap := s(12)
	switch cfg.WidgetPadding {
	case config.PaddingTight:
		padX = s(5)
		iconGap = s(3)
		inlineGap = s(7)
	case config.PaddingWide:
		padX = s(13)
		iconGap = s(7)
		inlineGap = s(17)
	}
	iconSz := fontPx
	if iconSz > rowH {
		iconSz = rowH
	}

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
			indW = int32(math.Ceil(float64(iwF))) + s(3)
		case config.LabelWords:
			iwF, _ := gpMeasureString(gfx, prevFont, fmtPrev, "Down")
			indW = int32(math.Ceil(float64(iwF))) + s(3)
		default:
			indW = iconSz
		}
		return indW, txtW
	}

	dlText := dlRate.Value + " " + dlRate.Unit
	ulText := ulRate.Value + " " + ulRate.Unit
	dlIndW, dlTxtW := measureItem(false, dlText)
	ulIndW, ulTxtW := measureItem(true, ulText)
	indColW := dlIndW
	if ulIndW > indColW {
		indColW = ulIndW
	}
	valColW := dlTxtW
	if ulTxtW > valColW {
		valColW = ulTxtW
	}
	itemW := indColW + iconGap + valColW

	widgetW := padX*2 + itemW
	widgetH := rowH + s(6)
	if isInline {
		widgetW = padX*2 + itemW*2 + inlineGap
	} else if cfg.DisplayMode == config.ModeBoth {
		widgetH = rowH*2 + rowGap + s(6)
	}
	if widgetH > barH-s(6) {
		widgetH = barH - s(6)
	}

	availLeft := barX + s(12)
	availRight := trayX - s(10)
	if availRight-widgetW < availLeft {
		availRight = barX + barW - s(12)
	}
	var wx int32
	switch cfg.WidgetPosition {
	case config.PositionLeft:
		wx = availLeft
	case config.PositionCustom:
		span := availRight - widgetW - availLeft
		if span < 0 {
			span = 0
		}
		ratio := float64(config.ClampPositionOffsetX(cfg.PositionOffsetX)) / 1800.0
		if ratio < 0 {
			ratio = 0
		} else if ratio > 1 {
			ratio = 1
		}
		wx = availLeft + int32(math.Round(float64(span)*ratio))
	default:
		wx = availRight - widgetW
		if wx < availLeft {
			wx = availLeft
		}
	}
	wy := barY + (barH-widgetH)/2

	prevColors := ApplyWidgetAppearanceColors(ColorsForTheme(tbIsLight), cfg.WidgetStyle, cfg.WidgetColor, cfg.WidgetOpacity, false)
	if cfg.WidgetStyle == config.StylePill {
		if bPB, err := gpCreateSolidBrush(prevColors.HoverBorderARGB); err == nil {
			gpFillRoundedRect(gfx, bPB, wx, wy, widgetW, widgetH, s(5))
			_, _, _ = procGdipDeleteBrush.Call(bPB)
		}
		if bPF, err := gpCreateSolidBrush(scaleARGBAlpha(prevColors.HoverFillARGB, 0.72)); err == nil {
			gpFillRoundedRect(gfx, bPF, wx+1, wy+1, widgetW-2, widgetH-2, s(4))
			_, _, _ = procGdipDeleteBrush.Call(bPF)
		}
	}

	bPrevText, _ := gpCreateSolidBrush(prevColors.TextARGB)
	bPrevDown, _ := gpCreateSolidBrush(prevColors.DownARGB)
	bPrevUp, _ := gpCreateSolidBrush(prevColors.UpARGB)
	defer func() {
		for _, br := range []uintptr{bPrevText, bPrevDown, bPrevUp} {
			if br != 0 {
				_, _, _ = procGdipDeleteBrush.Call(br)
			}
		}
	}()

	drawItem := func(ix, iy int32, isUpload bool, text string) {
		indBrush := bPrevDown
		poly := previewArrowDownPoly
		wordLbl := "Down"
		udLbl := "D"
		if isUpload {
			indBrush = bPrevUp
			poly = previewArrowUpPoly
			wordLbl = "Up"
			udLbl = "U"
		}
		if cfg.LabelStyle == config.LabelArrows {
			iyBox := iy + (rowH-iconSz)/2
			gpFillScaledPolygon(gfx, indBrush, poly, 100, ix+(indColW-iconSz)/2, iyBox, iconSz, iconSz)
		} else {
			lbl := wordLbl
			if cfg.LabelStyle == config.LabelUD {
				lbl = udLbl
			}
			gpDrawString(gfx, prevFont, fmtPrev, indBrush, lbl, gpRectF{
				X: float32(ix), Y: float32(iy), Width: float32(indColW + s(2)), Height: float32(rowH),
			})
		}
		gpDrawString(gfx, prevFont, fmtPrev, bPrevText, text, gpRectF{
			X: float32(ix + indColW + iconGap), Y: float32(iy), Width: float32(valColW + s(4)), Height: float32(rowH),
		})
	}

	switch cfg.DisplayMode {
	case config.ModeDownload:
		drawItem(wx+padX, wy+(widgetH-rowH)/2, false, dlText)
	case config.ModeUpload:
		drawItem(wx+padX, wy+(widgetH-rowH)/2, true, ulText)
	default:
		switch {
		case isInline:
			ry := wy + (widgetH-rowH)/2
			drawItem(wx+padX, ry, true, ulText)
			drawItem(wx+padX+itemW+inlineGap, ry, false, dlText)
		case cfg.Layout == config.LayoutStackedDown:
			topY := wy + (widgetH-(rowH*2+rowGap))/2
			drawItem(wx+padX, topY, false, dlText)
			drawItem(wx+padX, topY+rowH+rowGap, true, ulText)
		default:
			topY := wy + (widgetH-(rowH*2+rowGap))/2
			drawItem(wx+padX, topY, true, ulText)
			drawItem(wx+padX, topY+rowH+rowGap, false, dlText)
		}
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
	// 1. Register full-window backdrop dismiss first so clicks outside popover close cleanly.
	w.controls = append(w.controls, uiControl{
		action: actFontDropdownDismiss,
		bounds: rect{Left: 0, Top: 0, Right: winW, Bottom: winH},
	})

	popW := w.fontTriggerBounds.Width()
	if popW < s(340) {
		popW = s(340)
	}
	popH := s(304)
	popX := w.fontTriggerBounds.Left
	if popX+popW > winW-s(16) {
		popX = winW - s(16) - popW
	}
	if popX < s(16) {
		popX = s(16)
	}
	popY := w.fontTriggerBounds.Bottom + s(6)
	if popY+popH > winH-s(14) {
		popY = w.fontTriggerBounds.Top - popH - s(6)
		if popY < s(14) {
			popY = winH - s(14) - popH
		}
	}
	if popY < s(12) {
		popY = s(12)
	}

	popRect := rect{Left: popX, Top: popY, Right: popX + popW, Bottom: popY + popH}
	w.controls = append(w.controls, uiControl{action: actFontSearchFocus, bounds: popRect})

	// Drop halo + crisp bordered surface.
	if bShadow, err := gpCreateSolidBrush(0x38000000); err == nil {
		gpFillRoundedRect(gfx, bShadow, popX-s(2), popY+s(2), popW+s(4), popH+s(4), s(16))
		_, _, _ = procGdipDeleteBrush.Call(bShadow)
	}
	gpFillRoundedRect(gfx, bBorder, popX, popY, popW, popH, s(14))
	gpFillRoundedRect(gfx, bCard, popX+1, popY+1, popW-2, popH-2, s(13))

	// 2. Search input box + Clear button + installed count.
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

	// 3. Scrollable list viewport.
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
	w.fontPickerScroll = clampFontPickerScroll(w.fontPickerScroll, len(filtered), visibleRows)

	if len(filtered) == 0 {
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
	endIdx := w.fontPickerScroll + visibleRows
	if endIdx > len(filtered) {
		endIdx = len(filtered)
	}

	for idx := w.fontPickerScroll; idx < endIdx; idx++ {
		visPos := int32(idx - w.fontPickerScroll)
		ry := listTop + visPos*rowH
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
		w.controls = append(w.controls, ctrl)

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
		maxScroll := fontPickerMaxScroll(len(filtered), visibleRows)
		thumbTravel := trackRect.Height() - thumbH
		thumbY := trackRect.Top
		if maxScroll > 0 && thumbTravel > 0 {
			thumbY += thumbTravel * int32(w.fontPickerScroll) / int32(maxScroll)
		}
		thumbBrush := bMuted
		if w.fontScrollDragging || w.hoveredAct == actFontScrollbar {
			thumbBrush = bCyan
		}
		gpFillRoundedRect(gfx, thumbBrush, trackRect.Left, thumbY, trackRect.Width(), thumbH, trackRect.Width()/2)
	}
}
