package ui

import (
	"fmt"
	"math"
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/WhatsMySpeed/WhatsMySpeed/internal/config"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/history"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/network"
	"golang.org/x/sys/windows"
)

const (
	hostClassName     = "WhatsMySpeedHostWindow"
	overlayClassName  = "WhatsMySpeedOverlayWindow"
	timerSampleID      = 1
	timerZOrderID      = 2
	timerReassertID    = 3
	timerValueFadeID     = 5
	timerWakeRecoverID   = 6
	timerDisplaySettleID = 7
	zOrderIntervalMs     = 200
	reassertDelayMs      = 50
	valueFadeTickMs      = 10
	wakeRecoverDelayMs   = 2500
	displaySettleDelayMs = 5500
)

func valueAnimDuration(anim config.ValueAnimation) time.Duration {
	switch anim {
	case config.ValueAnimFade:
		return 380 * time.Millisecond
	case config.ValueAnimSlideUp, config.ValueAnimSlideDown, config.ValueAnimSmart:
		return 340 * time.Millisecond
	case config.ValueAnimRoll:
		return 420 * time.Millisecond
	case config.ValueAnimWave:
		return 440 * time.Millisecond
	case config.ValueAnimCascade:
		return 460 * time.Millisecond
	case config.ValueAnimShutter:
		return 380 * time.Millisecond
	case config.ValueAnimGlow:
		return 480 * time.Millisecond
	case config.ValueAnimScramble:
		return 440 * time.Millisecond
	default:
		return 0
	}
}

type layoutMetrics struct {
	width           int32
	height          int32
	padX            int32
	padY            int32
	indicatorW      int32
	iconSize        int32
	iconGap         int32
	valueWidth      int32
	unitGap         int32
	unitWidth       int32
	itemWidth       int32
	inlineGap       int32
	rowHeight       int32
	subRowHeight    int32
	rowGap          int32
	itemGap         int32
	cornerRad       int32
	fontPx          int32
	subFontPx       int32
	splitUnit       bool
	effectiveInline bool
}

// App manages the Win32 layered taskbar overlay, system tray icon, settings window, and configurable refresh loop.
type App struct {
	cfgPath     string
	cfg         config.Config
	dirtyConfig bool
	monitor     *network.Monitor
	openOnStart bool

	gdipToken           uintptr
	fontFamily          string
	hostHWND            uintptr
	hostHWNDAtomic      atomic.Uintptr
	hwnd                uintptr
	attachedParent      uintptr
	userClosing         bool
	wndProcCB           uintptr
	wmTaskbarCreated    uint32
	tray                *TrayManager
	settings            *SettingsWindow
	history             *history.Store
	tooltip             *overlayTooltip
	tooltipTimerOn      bool
	menuOpen            bool
	currentSample       network.SpeedSample
	currentColors       ThemeColors
	isLightTheme        bool
	isAppLightTheme     bool
	currentDPI          uint32
	lastTaskbarWidth    int32
	lastTaskbarHeight   int32
	isHovered           bool
	trackingLeave       bool
	isVisible           bool
	lastX               int32
	lastY               int32
	lastPaintX          int32
	lastPaintY          int32
	lastW               int32
	lastH               int32
	hasPos              bool
	lastCustomOffset    int
	hasLastCustomOffset bool
	dragPressed         bool
	dragging            bool
	dragVertical        bool
	dragStartCursor     point
	dragStartOriginX    int32
	dragStartOriginY    int32
	dragTaskbarRect     rect
	dragDPI             uint32

	winEventCB                  uintptr
	foregroundHook              uintptr
	explorerHook                uintptr
	explorerPID                 uint32
	displayPowerNotify          uintptr
	wtsRegistered               bool
	taskbarHWND                 uintptr
	needsUIATray                bool
	lastTaskbarRect             rect
	lastMonitorRect             rect
	forcePopupFallbackForParent uintptr
	lastTraySpan                int32
	lastTrayVertical            bool
	lastTrayDPI                 uint32
	startupSettleUntil          time.Time
	syncPending                 atomic.Bool
	recoverPending              atomic.Bool
	historyEnabledAtomic        atomic.Bool
	lastCloakRecreateAt         time.Time
	cloakRecreateCount          int

	metrics layoutMetrics

	// Cached GDI / GDI+ drawing resources (rebuilt only on DPI/theme/mode/layout change).
	memDC           uintptr
	hBitmap         uintptr
	oldBitmap       uintptr
	pBits           unsafe.Pointer
	gpBitmap        uintptr
	dibW            int32
	dibH            int32
	gpFont          uintptr
	gpSubFont       uintptr
	fmtNear         uintptr
	fmtCenter       uintptr
	textBrush       uintptr
	downValBrush    uintptr
	upValBrush      uintptr
	downBrush       uintptr
	upBrush         uintptr
	hoverBrush      uintptr
	pillBrush       uintptr
	pillBorderBrush uintptr
	upBitmap        uintptr
	upBuf           []byte
	downBitmap      uintptr
	downBuf         []byte

	// Optional value-transition animation state (inactive and timer-free when ValueAnimation is Off).
	valueFadeActive bool
	valueFadeTimer  bool
	valueFadeStart  time.Time
	valueFadePos    float64
	activeValueAnim config.ValueAnimation
	fadePrevUp      network.FormattedSpeed
	fadePrevDown    network.FormattedSpeed
	fadePrevUpBps   float64
	fadePrevDownBps float64
	fadeNextUpBps   float64
	fadeNextDownBps float64
	fadeUpChanged   bool
	fadeDownChanged bool
	hasPrevDisplay  bool
	prevUpFmt       network.FormattedSpeed
	prevDownFmt     network.FormattedSpeed
	prevUpBps       float64
	prevDownBps     float64
}

var (
	activeAppMu sync.Mutex
	activeApp   *App
)

// NewApp constructs the UI application with the provided configuration and network monitor.
func NewApp(cfg config.Config, cfgPath string, monitor *network.Monitor, openOnStart bool) *App {
	norm := config.Normalize(cfg)
	if monitor != nil {
		monitor.SetTargetAdapter(norm.NetworkAdapter)
	}
	histStore, _ := history.NewStore(history.PathFromConfig(cfgPath))
	app := &App{
		cfg:         norm,
		cfgPath:     cfgPath,
		monitor:     monitor,
		history:     histStore,
		openOnStart: openOnStart,
	}
	app.historyEnabledAtomic.Store(norm.HistoryEnabled)
	return app
}

func (a *App) saveSupportPromptSchedule(next config.Config) {
	norm := config.Normalize(next)
	a.cfg.SupportPromptInstalledAt = norm.SupportPromptInstalledAt
	a.cfg.SupportPromptNextAt = norm.SupportPromptNextAt
	if a.cfgPath != "" {
		_ = config.SaveTo(a.cfgPath, a.cfg)
	} else {
		_ = config.Save(a.cfg)
	}
}

// Run initializes Win32/GDI+, docks the overlay to the Windows taskbar,
// and runs the message loop until Exit is selected.
func (a *App) Run() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	EnableDPIAwareness()

	token, err := StartupGDIPlus()
	if err != nil {
		return err
	}
	a.gdipToken = token
	defer ShutdownGDIPlus(a.gdipToken)

	a.fontFamily = ResolveTaskbarFontName()

	msgTaskbar, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("TaskbarCreated"))))
	a.wmTaskbarCreated = uint32(msgTaskbar)

	activeAppMu.Lock()
	activeApp = a
	activeAppMu.Unlock()
	defer func() {
		activeAppMu.Lock()
		if activeApp == a {
			activeApp = nil
		}
		activeAppMu.Unlock()
	}()

	if err := a.createHostWindow(); err != nil {
		return err
	}
	if err := a.createWindow(); err != nil {
		_, _, _ = procDestroyWindow.Call(a.hostHWND)
		return err
	}
	defer a.cleanupResources()

	a.tray = NewTrayManager(a.hostHWND)
	defer a.tray.Remove()

	a.settings = NewSettingsWindow(a)
	defer a.settings.Destroy()

	a.startupSettleUntil = time.Now().Add(20 * time.Second)
	defer globalTrayProbe.Stop()

	a.refreshEnvironment(true)
	a.triggerUIATrayProbe(0)

	// Take initial baseline reading immediately.
	if s, err := a.monitor.Sample(); err == nil {
		a.currentSample = s
	}
	a.syncDisplayedBaseline()
	a.renderAndPosition()
	if nextCfg, changed := config.EnsureSupportPromptSchedule(a.cfg, time.Now()); changed {
		a.saveSupportPromptSchedule(nextCfg)
	}
	if a.openOnStart {
		a.OpenSettingsWindow(false)
	} else {
		debug.FreeOSMemory()
		trimProcessWorkingSet()
	}

	a.ensureWinEventHooks(a.taskbarHWND)
	defer a.uninstallWinEventHooks()

	if procRegisterPowerSettingNotification.Find() == nil {
		h, _, _ := procRegisterPowerSettingNotification.Call(
			a.hostHWND,
			uintptr(unsafe.Pointer(&guidConsoleDisplayState)),
			deviceNotifyWindowHandle,
		)
		if h != 0 {
			a.displayPowerNotify = h
		}
	}
	if procWTSRegisterSessionNotification.Find() == nil {
		if ok, _, _ := procWTSRegisterSessionNotification.Call(a.hostHWND, notifyForThisSession); ok != 0 {
			a.wtsRegistered = true
		}
	}
	defer a.cleanupHostRegistrations()

	_, _, _ = procSetTimer.Call(a.hostHWND, timerSampleID, uintptr(a.sampleIntervalMs()), 0)
	defer procKillTimer.Call(a.hostHWND, timerSampleID)
	_, _, _ = procSetTimer.Call(a.hostHWND, timerZOrderID, zOrderIntervalMs, 0)
	defer procKillTimer.Call(a.hostHWND, timerZOrderID)
	defer procKillTimer.Call(a.hostHWND, timerReassertID)
	defer procKillTimer.Call(a.hostHWND, timerTooltipID)
	defer procKillTimer.Call(a.hostHWND, timerValueFadeID)
	defer procKillTimer.Call(a.hostHWND, timerWakeRecoverID)
	defer procKillTimer.Call(a.hostHWND, timerDisplaySettleID)

	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}

func (a *App) ensureWndProcCallback() uintptr {
	if a.wndProcCB == 0 {
		a.wndProcCB = windows.NewCallback(wndProc)
	}
	return a.wndProcCB
}

func (a *App) createHostWindow() error {
	hInst := getModuleHandle()
	clsName, err := windows.UTF16PtrFromString(hostClassName)
	if err != nil {
		return err
	}
	winTitle, err := windows.UTF16PtrFromString(config.AppName + "Host")
	if err != nil {
		return err
	}

	wcx := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   a.ensureWndProcCallback(),
		HInstance:     hInst,
		LpszClassName: clsName,
	}
	_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wcx)))

	hwnd, _, callErr := procCreateWindowExW.Call(
		uintptr(wsExToolWindow|wsExNoActivate),
		uintptr(unsafe.Pointer(clsName)),
		uintptr(unsafe.Pointer(winTitle)),
		uintptr(wsPopup),
		0, 0, 0, 0,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW host failed: %w", callErr)
	}
	a.hostHWND = hwnd
	a.hostHWNDAtomic.Store(hwnd)
	return nil
}

func (a *App) cleanupHostRegistrations() {
	if a.displayPowerNotify != 0 && procUnregisterPowerSettingNotification.Find() == nil {
		_, _, _ = procUnregisterPowerSettingNotification.Call(a.displayPowerNotify)
		a.displayPowerNotify = 0
	}
	if a.wtsRegistered && a.hostHWND != 0 && procWTSUnRegisterSessionNotification.Find() == nil {
		_, _, _ = procWTSUnRegisterSessionNotification.Call(a.hostHWND)
		a.wtsRegistered = false
	}
}

func (a *App) isOverlayHealthyForCurrentTaskbar() bool {
	if a.cfg.DisplayMode == config.ModeHide {
		return false
	}
	if a.hwnd == 0 || !a.isVisible || !isWindowActuallyVisible(a.hwnd) || isWindowCloaked(a.hwnd) {
		return false
	}
	info := QueryTaskbarInfoWithExclusion(a.hwnd)
	if !info.Valid || info.TaskbarHidden || info.TaskbarHWND == 0 {
		return false
	}
	if a.taskbarHWND != info.TaskbarHWND || a.currentDPI != info.DPI || !a.hasPos {
		return false
	}
	if !a.lastMonitorRect.Empty() && !info.MonitorRect.Empty() && a.lastMonitorRect != info.MonitorRect {
		return false
	}
	return true
}

func (a *App) createWindow() error {
	hInst := getModuleHandle()
	clsName, err := windows.UTF16PtrFromString(overlayClassName)
	if err != nil {
		return err
	}
	winTitle, err := windows.UTF16PtrFromString(config.AppName)
	if err != nil {
		return err
	}

	hCursor, _, _ := procLoadCursorW.Call(0, idcArrow)
	wcx := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		Style:         csDblClks,
		LpfnWndProc:   a.ensureWndProcCallback(),
		HInstance:     hInst,
		HCursor:       hCursor,
		LpszClassName: clsName,
	}
	_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wcx)))

	exStyle := uintptr(wsExToolWindow | wsExTopmost | wsExLayered | wsExNoActivate)
	style := uintptr(wsPopup)

	hwnd, _, callErr := procCreateWindowExW.Call(
		exStyle,
		uintptr(unsafe.Pointer(clsName)),
		uintptr(unsafe.Pointer(winTitle)),
		style,
		0, 0, 120, 40,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW failed: %w", callErr)
	}
	a.hwnd = hwnd
	a.attachedParent = 0
	return nil
}

func (a *App) ensureOverlayWindow() bool {
	if a.hwnd != 0 {
		if isWindowHandleValid(a.hwnd) {
			return true
		}
		a.hwnd = 0
		a.attachedParent = 0
		a.isVisible = false
		a.hasPos = false
		a.trackingLeave = false
	}
	if err := a.createWindow(); err != nil {
		return false
	}
	return a.hwnd != 0
}

// recreateOverlayWindow drops the current overlay HWND and stale taskbar/monitor caches so
// the next render creates and attaches a fresh layered window (matching a clean app restart
// without interrupting the host window, tray icon, settings UI, or history tracking).
func (a *App) recreateOverlayWindow() {
	a.cancelOverlayDrag(false)
	a.hideOverlayTooltip()
	if a.tooltip != nil {
		a.tooltip.Destroy()
	}
	a.stopValueFade()
	a.isHovered = false
	a.trackingLeave = false
	if a.hwnd != 0 {
		old := a.hwnd
		// Clear a.hwnd before DestroyWindow so wmDestroy does not affect new state or quit the app.
		a.hwnd = 0
		a.attachedParent = 0
		a.isVisible = false
		a.hasPos = false
		_, _, _ = procDestroyWindow.Call(old)
	} else {
		a.attachedParent = 0
		a.isVisible = false
		a.hasPos = false
	}
	a.forcePopupFallbackForParent = 0
	a.lastTraySpan = 0
	a.lastTrayVertical = false
	a.lastTrayDPI = 0
	a.lastTaskbarRect = rect{}
	a.lastMonitorRect = rect{}
}

func (a *App) recoverOverlayAndTaskbar(forceTrayReadd bool, settleDur time.Duration, armDelayed bool) {
	if settleDur > 0 {
		a.startupSettleUntil = time.Now().Add(settleDur)
	}
	a.recreateOverlayWindow()
	a.refreshEnvironment(forceTrayReadd)
	a.triggerUIATrayProbe(0)
	a.renderAndPosition()
	if armDelayed && a.hostHWND != 0 {
		_, _, _ = procSetTimer.Call(a.hostHWND, timerWakeRecoverID, wakeRecoverDelayMs, 0)
		// Second delayed settle handles slow DisplayPort / HDR / dock handshakes (>2.5s).
		_, _, _ = procSetTimer.Call(a.hostHWND, timerDisplaySettleID, displaySettleDelayMs, 0)
	}
}

func wndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	activeAppMu.Lock()
	app := activeApp
	activeAppMu.Unlock()

	if app == nil || (app.hwnd != hwnd && app.hostHWND != hwnd) {
		ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
		return ret
	}
	return app.handleMessage(hwnd, message, wParam, lParam)
}

func (a *App) handleMessage(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	if a.wmTaskbarCreated != 0 && message == a.wmTaskbarCreated {
		a.recoverOverlayAndTaskbar(true, 20*time.Second, true)
		return 0
	}

	switch message {
	case wmTimer:
		switch wParam {
		case timerSampleID:
			a.onSampleTick()
		case timerZOrderID:
			a.syncPositionAndZOrder()
		case timerReassertID:
			_, _, _ = procKillTimer.Call(a.hostHWND, timerReassertID)
			a.syncPositionAndZOrder()
		case timerValueFadeID:
			a.onValueFadeTick()
		case timerWakeRecoverID:
			if a.hostHWND != 0 {
				_, _, _ = procKillTimer.Call(a.hostHWND, timerWakeRecoverID)
			}
			if a.cfg.DisplayMode == config.ModeHide && a.hwnd == 0 {
				if a.tray != nil && !a.cfg.HideTrayIcon && !a.tray.added {
					a.refreshEnvironment(true)
				}
			} else if !a.isOverlayHealthyForCurrentTaskbar() {
				a.recoverOverlayAndTaskbar(true, 0, false)
			} else if a.tray != nil && !a.cfg.HideTrayIcon && !a.tray.added {
				a.refreshEnvironment(true)
			}
			a.updateTrayTooltip()
		case timerDisplaySettleID:
			if a.hostHWND != 0 {
				_, _, _ = procKillTimer.Call(a.hostHWND, timerDisplaySettleID)
			}
			if a.cfg.DisplayMode == config.ModeHide && a.hwnd == 0 {
				if a.tray != nil && !a.cfg.HideTrayIcon && !a.tray.added {
					a.refreshEnvironment(true)
				}
			} else if !a.isOverlayHealthyForCurrentTaskbar() {
				a.recoverOverlayAndTaskbar(true, 0, false)
			} else if a.tray != nil && !a.cfg.HideTrayIcon && !a.tray.added {
				a.refreshEnvironment(true)
			}
			a.updateTrayTooltip()
		case timerTooltipID:
			_, _, _ = procKillTimer.Call(a.hostHWND, timerTooltipID)
			a.tooltipTimerOn = false
			if a.isHovered && !a.menuOpen && a.isVisible && a.hwnd != 0 {
				var pt point
				_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
				if r, ok := getWindowRect(a.hwnd); ok && r.Contains(pt.X, pt.Y) {
					a.showOrUpdateTooltip()
				}
			}
		}
		return 0

	case wmSyncOverlay:
		a.syncPending.Store(false)
		a.triggerUIATrayProbe(150 * time.Millisecond)
		a.syncPositionAndZOrder()
		a.syncTooltipOnTick()
		_, _, _ = procSetTimer.Call(a.hostHWND, timerReassertID, reassertDelayMs, 0)
		return 0

	case wmShowDashboard:
		a.OpenSettingsWindow(false)
		return 0

	case wmRecoverOverlay:
		a.recoverPending.Store(false)
		a.recoverOverlayAndTaskbar(false, 15*time.Second, true)
		a.syncTooltipOnTick()
		if a.settings != nil {
			a.settings.RefreshAppearance()
		}
		return 0

	case wmSetCursor:
		if a.hwnd != 0 && hwnd == a.hwnd && a.dragging {
			if hCur, _, _ := procLoadCursorW.Call(0, idcSizeAll); hCur != 0 {
				_, _, _ = procSetCursor.Call(hCur)
				return 1
			}
		}

	case wmMouseMove:
		if a.hwnd != 0 && hwnd == a.hwnd && a.dragPressed {
			var pt point
			_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
			dx := pt.X - a.dragStartCursor.X
			dy := pt.Y - a.dragStartCursor.Y
			if !a.dragging {
				absDX, absDY := dx, dy
				if absDX < 0 {
					absDX = -absDX
				}
				if absDY < 0 {
					absDY = -absDY
				}
				if absDX >= 4 || absDY >= 4 {
					a.dragging = true
					a.hideOverlayTooltip()
					if hCur, _, _ := procLoadCursorW.Call(0, idcSizeAll); hCur != 0 {
						_, _, _ = procSetCursor.Call(hCur)
					}
				}
			}
			if a.dragging {
				nx, ny := computeDraggedOverlayOrigin(
					a.dragVertical,
					a.dragStartOriginX,
					a.dragStartOriginY,
					dx,
					dy,
					a.dragTaskbarRect,
					a.metrics.width,
					a.metrics.height,
					a.dragDPI,
				)
				a.moveDraggedOverlayToScreen(nx, ny)
				return 0
			}
		}
		wasHovered := a.isHovered
		if !wasHovered {
			a.isHovered = true
			a.paintLayered()
			if !a.dragPressed && !a.menuOpen && a.hostHWND != 0 && (a.tooltip == nil || !a.tooltip.visible) && !a.tooltipTimerOn {
				a.tooltipTimerOn = true
				_, _, _ = procSetTimer.Call(a.hostHWND, timerTooltipID, tooltipHoverDelayMs, 0)
			}
		}
		if !a.trackingLeave && a.hwnd != 0 {
			tme := trackMouseEventStruct{
				CbSize:    uint32(unsafe.Sizeof(trackMouseEventStruct{})),
				DwFlags:   tmeLeave,
				HwndTrack: a.hwnd,
			}
			ok, _, _ := procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			a.trackingLeave = ok != 0
		}
		return 0

	case wmMouseLeave:
		a.isHovered = false
		a.trackingLeave = false
		a.hideOverlayTooltip()
		a.paintLayered()
		return 0

	case wmMouseActivate:
		return maNoActivate

	case wmLButtonDown:
		if a.tray != nil {
			a.tray.DismissMenu()
		}
		a.hideOverlayTooltip()
		if a.hwnd != 0 && hwnd == a.hwnd && !a.cfg.LockPosition {
			a.beginOverlayDrag()
		}
		return 0

	case wmLButtonUp:
		if a.hwnd != 0 && hwnd == a.hwnd && (a.dragPressed || a.dragging) {
			a.finishOverlayDrag()
			return 0
		}
		return 0

	case wmLButtonDblClk:
		a.cancelOverlayDrag(false)
		a.hideOverlayTooltip()
		a.OpenSettingsWindow(false)
		return 0

	case wmCaptureChanged, wmCancelMode:
		if a.hwnd != 0 && hwnd == a.hwnd && (a.dragPressed || a.dragging) {
			wasDragging := a.dragging
			a.dragPressed = false
			a.dragging = false
			if wasDragging {
				a.positionOverlay(false)
			}
		}
		return 0

	case wmRButtonUp, wmContextMenu:
		if a.dragPressed || a.dragging {
			a.cancelOverlayDrag(true)
		}
		a.hideOverlayTooltip()
		a.openContextMenu()
		return 0

	case wmNotify:
		if a.tooltip != nil {
			if handled, res := a.tooltip.HandleNotify(lParam); handled {
				return res
			}
		}

	case wmTrayCallback:
		ev := uint32(loWord(lParam))
		if ev == wmRButtonUp || ev == wmContextMenu {
			a.hideOverlayTooltip()
			a.openContextMenu()
		} else if ev == wmLButtonUp || ev == wmLButtonDblClk {
			if a.tray != nil {
				a.tray.DismissMenu()
			}
			a.hideOverlayTooltip()
			a.OpenSettingsWindow(false)
		}
		return 0

	case wmDisplayChange, wmDwmCompositionChanged:
		if hwnd != a.hostHWND {
			return 0
		}
		a.recoverOverlayAndTaskbar(false, 15*time.Second, true)
		a.syncTooltipOnTick()
		if a.settings != nil {
			a.settings.RefreshAppearance()
		}
		return 0

	case wmDpiChanged, wmDpiChangedAfterParent:
		if hwnd != a.hostHWND && a.hostHWND != 0 {
			if a.recoverPending.CompareAndSwap(false, true) {
				_, _, _ = procPostMessageW.Call(a.hostHWND, wmRecoverOverlay, 0, 0)
			}
			return 0
		}
		a.recoverOverlayAndTaskbar(false, 15*time.Second, true)
		a.syncTooltipOnTick()
		if a.settings != nil {
			a.settings.RefreshAppearance()
		}
		return 0

	case wmWTSSessionChange:
		if hwnd != a.hostHWND {
			return 0
		}
		if wParam == wtsSessionUnlock || wParam == wtsConsoleConnect || wParam == wtsRemoteConnect {
			a.recoverOverlayAndTaskbar(true, 15*time.Second, true)
			a.updateTrayTooltip()
			a.syncTooltipOnTick()
			if a.settings != nil {
				a.settings.RefreshAppearance()
			}
		}
		return 0

	case wmSettingChange:
		if hwnd != a.hostHWND {
			return 0
		}
		if wParam == spiSetWorkArea {
			a.recoverOverlayAndTaskbar(false, 15*time.Second, true)
		} else {
			a.refreshEnvironment(false)
			a.triggerUIATrayProbe(0)
			a.renderAndPosition()
		}
		a.syncTooltipOnTick()
		if a.settings != nil {
			a.settings.RefreshAppearance()
		}
		return 0

	case wmPowerBroadcast:
		if hwnd != a.hostHWND {
			return 1
		}
		if wParam == pbtApmSuspend {
			if a.hostHWND != 0 {
				_, _, _ = procKillTimer.Call(a.hostHWND, timerWakeRecoverID)
				_, _, _ = procKillTimer.Call(a.hostHWND, timerDisplaySettleID)
			}
			a.stopValueFade()
			a.monitor.Reset()
			a.currentSample = network.SpeedSample{Timestamp: time.Now()}
			a.syncDisplayedBaseline()
			a.updateTrayTooltip()
			a.renderAndPosition()
			return 1
		}
		if wParam == pbtPowerSettingChange {
			if state, ok := parseConsoleDisplayState(lParam); ok && state == 1 {
				a.recoverOverlayAndTaskbar(true, 15*time.Second, true)
				a.updateTrayTooltip()
			}
			return 1
		}
		if wParam == pbtApmResumeAutomatic || wParam == pbtApmResumeSuspend {
			a.stopValueFade()
			a.hideOverlayTooltip()
			a.monitor.Reset()
			if s, err := a.monitor.Sample(); err == nil {
				a.currentSample = s
			} else {
				a.currentSample = network.SpeedSample{Timestamp: time.Now()}
			}
			a.syncDisplayedBaseline()
			a.recoverOverlayAndTaskbar(true, 15*time.Second, true)
			a.updateTrayTooltip()
		}
		return 1

	case wmQueryEndSession:
		return 1

	case wmEndSession:
		if wParam != 0 {
			a.userClosing = true
			if a.hostHWND != 0 {
				_, _, _ = procKillTimer.Call(a.hostHWND, timerWakeRecoverID)
				_, _, _ = procKillTimer.Call(a.hostHWND, timerDisplaySettleID)
			}
			globalTrayProbe.Stop()
			a.uninstallWinEventHooks()
			if a.settings != nil {
				a.settings.CancelSpeedTest()
			}
			if a.history != nil {
				_ = a.history.Flush()
			}
			if a.tray != nil {
				a.tray.Remove()
			}
			if a.hwnd != 0 {
				_, _, _ = procDestroyWindow.Call(a.hwnd)
			}
			a.cleanupHostRegistrations()
			if a.hostHWND != 0 {
				_, _, _ = procDestroyWindow.Call(a.hostHWND)
			}
		}
		return 0

	case wmClose:
		a.userClosing = true
		UnregisterAppRestart()
		if a.hostHWND != 0 {
			_, _, _ = procKillTimer.Call(a.hostHWND, timerWakeRecoverID)
			_, _, _ = procKillTimer.Call(a.hostHWND, timerDisplaySettleID)
		}
		if a.settings != nil {
			a.settings.CancelSpeedTest()
		}
		if a.history != nil {
			_ = a.history.Flush()
		}
		if a.hwnd != 0 {
			_, _, _ = procDestroyWindow.Call(a.hwnd)
		}
		a.cleanupHostRegistrations()
		if a.hostHWND != 0 {
			_, _, _ = procDestroyWindow.Call(a.hostHWND)
		}
		return 0

	case wmDestroy:
		if hwnd == a.hwnd {
			a.hwnd = 0
			a.attachedParent = 0
			a.isVisible = false
			a.hasPos = false
			a.trackingLeave = false
			if a.userClosing && a.hostHWND == 0 {
				_, _, _ = procPostQuitMessage.Call(0)
			}
			return 0
		}
		if hwnd == a.hostHWND {
			a.cleanupHostRegistrations()
			a.hostHWND = 0
			a.hostHWNDAtomic.Store(0)
			_, _, _ = procPostQuitMessage.Call(0)
			return 0
		}
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
	return ret
}

func (a *App) sampleIntervalMs() uint32 {
	return uint32(config.NormalizeSampleRateSec(a.cfg.SampleRateSec)) * 1000
}

func (a *App) syncDisplayedBaseline() {
	a.prevUpBps = a.currentSample.UploadBytesPerSec
	a.prevDownBps = a.currentSample.DownloadBytesPerSec
	a.prevUpFmt = a.formatRate(a.prevUpBps)
	a.prevDownFmt = a.formatRate(a.prevDownBps)
	a.hasPrevDisplay = true
}

func (a *App) stopValueFade() {
	a.valueFadeActive = false
	a.valueFadePos = 1.0
	a.activeValueAnim = config.ValueAnimOff
	a.fadeUpChanged = false
	a.fadeDownChanged = false
	if a.valueFadeTimer && a.hostHWND != 0 {
		_, _, _ = procKillTimer.Call(a.hostHWND, timerValueFadeID)
	}
	a.valueFadeTimer = false
}

func (a *App) beginValueFadeIfChanged(
	hadPrev bool,
	prevUp, prevDown, nextUp, nextDown network.FormattedSpeed,
	prevUpBps, prevDownBps, nextUpBps, nextDownBps float64,
	allowAnim bool,
	now time.Time,
) bool {
	a.prevUpFmt = nextUp
	a.prevDownFmt = nextDown
	a.prevUpBps = nextUpBps
	a.prevDownBps = nextDownBps
	a.hasPrevDisplay = true
	anim := config.NormalizeValueAnimation(a.cfg.ValueAnimation)
	if !hadPrev || !allowAnim || anim == config.ValueAnimOff {
		a.stopValueFade()
		return false
	}
	upChanged := prevUp != nextUp
	downChanged := prevDown != nextDown
	if a.cfg.DisplayMode == config.ModeDownload {
		upChanged = false
	} else if a.cfg.DisplayMode == config.ModeUpload {
		downChanged = false
	}
	if !upChanged && !downChanged {
		return false
	}
	a.activeValueAnim = anim
	a.fadePrevUp = prevUp
	a.fadePrevDown = prevDown
	a.fadePrevUpBps = prevUpBps
	a.fadePrevDownBps = prevDownBps
	a.fadeNextUpBps = nextUpBps
	a.fadeNextDownBps = nextDownBps
	a.fadeUpChanged = upChanged
	a.fadeDownChanged = downChanged
	a.valueFadeStart = now
	a.valueFadePos = 0.0
	a.valueFadeActive = true
	if a.hostHWND != 0 && !a.valueFadeTimer {
		if ret, _, _ := procSetTimer.Call(a.hostHWND, timerValueFadeID, valueFadeTickMs, 0); ret != 0 {
			a.valueFadeTimer = true
		}
	}
	return true
}

// valueFadeAlphas returns smoothly overlapping cosine-eased outgoing and incoming opacities
// for normalized fade progress u in [0, 1], keeping transitions fluid without harsh double-vision.
func valueFadeAlphas(u float64) (outAlpha, inAlpha float64) {
	u = clamp01(u)
	const outEnd = 0.78
	const inStart = 0.14
	if u < outEnd {
		t := u / outEnd
		outAlpha = 0.5 * (1.0 + math.Cos(math.Pi*t))
	}
	if u > inStart {
		t := (u - inStart) / (1.0 - inStart)
		inAlpha = 0.5 * (1.0 - math.Cos(math.Pi*t))
	}
	return outAlpha, inAlpha
}

// valueAnimSlideOffsets returns outgoing/incoming vertical pixel offsets and opacities
// for Slide Up, Slide Down, and Smart Flip transitions.
func valueAnimSlideOffsets(anim config.ValueAnimation, prevBps, nextBps, u float64, slideDist float32) (oldY, newY float32, outAlpha, inAlpha float64) {
	u = clamp01(u)
	e := 1.0 - math.Pow(1.0-u, 3)
	dir := float32(-1)
	switch anim {
	case config.ValueAnimSlideDown:
		dir = 1
	case config.ValueAnimSmart:
		if nextBps < prevBps {
			dir = 1
		}
	}
	oldY = dir * slideDist * float32(e)
	newY = -dir * slideDist * float32(1.0-e)
	outAlpha = math.Pow(1.0-u, 1.35)
	inAlpha = 1.0 - math.Pow(1.0-u, 2.0)
	return oldY, newY, outAlpha, inAlpha
}

// valueRollRate smoothly interpolates a numeric speed rate using cubic ease-out.
func valueRollRate(prevBps, nextBps, u float64) float64 {
	e := 1.0 - math.Pow(1.0-clamp01(u), 3)
	val := prevBps + (nextBps-prevBps)*e
	if val < 0 {
		return 0
	}
	return val
}

// valueWaveRevealFrac returns the left-to-right wipe fraction and leading accent sheen alpha.
func valueWaveRevealFrac(u float64) (revealFrac, sheenAlpha float64) {
	u = clamp01(u)
	if u < 0.5 {
		revealFrac = 4 * u * u * u
	} else {
		revealFrac = 1 - math.Pow(-2*u+2, 3)/2
	}
	sheenAlpha = math.Sin(math.Pi*u) * 0.55
	return revealFrac, sheenAlpha
}

// valueShutterFrac returns the center-out vertical opening fraction using cubic ease-out.
func valueShutterFrac(u float64) float64 {
	u = clamp01(u)
	return 1.0 - math.Pow(1.0-u, 3)
}

// valueGlowColor pulses baseARGB toward accentARGB smoothly while preserving baseARGB alpha (respecting WidgetOpacity).
func valueGlowColor(baseARGB, accentARGB uint32, u float64) uint32 {
	u = clamp01(u)
	var p float64
	if u < 0.25 {
		p = math.Sin((u / 0.25) * (math.Pi / 2))
	} else {
		p = math.Pow(1.0-(u-0.25)/0.75, 2)
	}
	blended := lerpARGB(baseARGB, accentARGB, p*0.82)
	return (baseARGB & 0xFF000000) | (blended & 0x00FFFFFF)
}

// valueScrambleText cycles changed digit positions deterministically and locks left-to-right onto targetStr.
func valueScrambleText(prevStr, targetStr string, u float64) string {
	u = clamp01(u)
	if u >= 0.99 || targetStr == "" {
		return targetStr
	}
	prevRunes := []rune(prevStr)
	targetRunes := []rune(targetStr)
	n := len(targetRunes)
	lockCount := int(math.Floor(u * float64(n+1)))
	tick := int(math.Floor(u * 14.0))

	out := make([]rune, n)
	for i, r := range targetRunes {
		isDigit := r >= '0' && r <= '9'
		sameAsPrev := i < len(prevRunes) && prevRunes[i] == r
		if !isDigit || sameAsPrev || i < lockCount {
			out[i] = r
			continue
		}
		targetDigit := int(r - '0')
		seed := (tick*7 + i*13 + targetDigit*3) % 10
		if seed < 0 {
			seed += 10
		}
		if seed == targetDigit {
			seed = (seed + 1) % 10
		}
		out[i] = rune('0' + seed)
	}
	return string(out)
}

func (a *App) onValueFadeTick() {
	anim := config.NormalizeValueAnimation(a.cfg.ValueAnimation)
	dur := valueAnimDuration(anim)
	if !a.valueFadeActive || anim == config.ValueAnimOff || dur <= 0 || a.dragging || a.dragPressed || !a.isVisible || a.cfg.DisplayMode == config.ModeHide {
		a.stopValueFade()
		a.paintLayered()
		return
	}
	u := float64(time.Since(a.valueFadeStart)) / float64(dur)
	if u >= 1.0 || u < 0 {
		a.stopValueFade()
		a.paintLayered()
		return
	}
	a.valueFadePos = clamp01(u)
	a.paintLayered()
}

func (a *App) onSampleTick() {
	hadPrev := a.hasPrevDisplay
	prevUp := a.prevUpFmt
	prevDown := a.prevDownFmt
	prevUpBps := a.prevUpBps
	prevDownBps := a.prevDownBps
	intervalSec := uint64(config.NormalizeSampleRateSec(a.cfg.SampleRateSec))

	if s, err := a.monitor.Sample(); err == nil {
		a.currentSample = s
		if a.cfg.HistoryEnabled && a.history != nil {
			a.history.RecordSampleWithDuration(s, intervalSec)
			_ = a.history.FlushIfDue(s.Timestamp)
		}
	} else {
		a.currentSample = network.SpeedSample{Timestamp: time.Now()}
	}

	prevAppLight := a.isAppLightTheme
	tbInfo, rebuilt := a.refreshEnvironment(false)
	nextUpBps := a.currentSample.UploadBytesPerSec
	nextDownBps := a.currentSample.DownloadBytesPerSec
	nextUp := a.formatRate(nextUpBps)
	nextDown := a.formatRate(nextDownBps)
	allowAnim := config.NormalizeValueAnimation(a.cfg.ValueAnimation) != config.ValueAnimOff && !a.dragging && !a.dragPressed && a.isVisible && a.cfg.DisplayMode != config.ModeHide
	if allowAnim {
		if hc, _, _ := DetectHighContrast(); hc {
			allowAnim = false
		}
	}
	a.beginValueFadeIfChanged(hadPrev, prevUp, prevDown, nextUp, nextDown, prevUpBps, prevDownBps, nextUpBps, nextDownBps, allowAnim, time.Now())

	minAge := 2 * time.Second
	if time.Now().Before(a.startupSettleUntil) {
		minAge = 500 * time.Millisecond
	}
	a.triggerUIATrayProbe(minAge)
	a.updateTrayTooltip()
	needsRepaint := !hadPrev || rebuilt || a.valueFadeActive || prevUp != nextUp || prevDown != nextDown
	a.positionOverlayWithInfo(needsRepaint, tbInfo)
	a.syncTooltipOnTick()

	if a.settings != nil {
		if a.cfg.Theme == config.ThemeSystem && a.isAppLightTheme != prevAppLight {
			a.settings.RefreshAppearance()
		}
		a.settings.NotifySampleUpdated()
	}
}

func formatOptionsFromConfig(cfg config.Config) network.FormatOptions {
	scale := network.UnitScaleAuto
	switch cfg.SpeedScale {
	case config.ScaleKilo:
		scale = network.UnitScaleKilo
	case config.ScaleMega:
		scale = network.UnitScaleMega
	case config.ScaleGiga:
		scale = network.UnitScaleGiga
	}
	dec := network.AutoDecimals
	switch cfg.SpeedDecimals {
	case config.Decimals0:
		dec = 0
	case config.Decimals1:
		dec = 1
	case config.Decimals2:
		dec = 2
	}
	return network.FormatOptions{
		Scale:    scale,
		Decimals: dec,
	}
}

func (a *App) formatRate(bytesPerSec float64) network.FormattedSpeed {
	opts := formatOptionsFromConfig(a.cfg)
	if a.cfg.SpeedUnit == config.UnitBits {
		return network.FormatSpeedBitsWithOptions(bytesPerSec, opts)
	}
	return network.FormatSpeedWithOptions(bytesPerSec, opts)
}

func (a *App) updateTrayTooltip() {
	if a.tray == nil || a.cfg.HideTrayIcon {
		return
	}
	down := a.formatRate(a.currentSample.DownloadBytesPerSec)
	up := a.formatRate(a.currentSample.UploadBytesPerSec)
	tip := fmt.Sprintf("%s\n↓ %s   ↑ %s", config.AppName, down.String(), up.String())
	a.tray.UpdateTooltip(tip)
}

func (a *App) resolvedFontSpec() (string, int32) {
	return ResolveOverlayFontSpec(a.cfg.FontFamily, a.cfg.FontWeight)
}

func (a *App) resolvedOverlayColors() ThemeColors {
	base := DetectTaskbarColors()
	hc, _, _ := DetectHighContrast()
	return ApplyWidgetAppearanceColorsEx(
		base,
		a.cfg.WidgetStyle,
		a.cfg.WidgetColor,
		a.cfg.DownloadColor,
		a.cfg.UploadColor,
		a.cfg.ColorTarget,
		a.cfg.WidgetOpacity,
		hc,
	)
}

// triggerUIATrayProbe lazily initializes and schedules the background UIAutomation tray probe
// only when the active taskbar hosts a Windows 11 XAML island or Win32 tray detection fell back.
// Classic Win32 taskbars (Windows 10, StartAllBack) skip loading UIAutomationCore.dll and COM.
func (a *App) triggerUIATrayProbe(minAge time.Duration) {
	if !a.needsUIATray || a.cfg.DisplayMode == config.ModeHide || a.taskbarHWND == 0 || a.lastTaskbarRect.Empty() {
		return
	}
	globalTrayProbe.Start(func() {
		host := a.hostHWNDAtomic.Load()
		if host != 0 && a.syncPending.CompareAndSwap(false, true) {
			_, _, _ = procPostMessageW.Call(host, wmSyncOverlay, 0, 0)
		}
	})
	globalTrayProbe.Trigger(a.taskbarHWND, a.lastTaskbarRect, a.currentDPI, minAge)
}

func (a *App) refreshEnvironment(forceTrayReadd bool) (TaskbarInfo, bool) {
	info := QueryTaskbarInfoWithExclusion(a.hwnd)
	dpi := info.DPI
	if dpi == 0 {
		dpi = getSystemDPI()
	}

	colors := a.resolvedOverlayColors()
	isLight := colors.IsLight
	appLight := DetectAppsLightTheme()
	var tbWidth, tbHeight int32
	if info.Valid && !info.TaskbarRect.Empty() {
		tbWidth = info.TaskbarRect.Width()
		tbHeight = info.TaskbarRect.Height()
		a.lastTaskbarRect = info.TaskbarRect
	} else {
		a.lastTaskbarRect = rect{}
	}
	if info.TaskbarHWND != 0 {
		a.taskbarHWND = info.TaskbarHWND
	}
	a.needsUIATray = info.NeedsUIATray
	if !a.needsUIATray || a.cfg.DisplayMode == config.ModeHide {
		globalTrayProbe.Stop()
	}

	needRebuild := a.gpFont == 0 ||
		a.currentDPI != dpi ||
		a.currentColors != colors ||
		a.isLightTheme != isLight ||
		a.lastTaskbarWidth != tbWidth ||
		a.lastTaskbarHeight != tbHeight

	a.currentDPI = dpi
	a.currentColors = colors
	a.isLightTheme = isLight
	a.isAppLightTheme = appLight
	a.lastTaskbarWidth = tbWidth
	a.lastTaskbarHeight = tbHeight

	if needRebuild {
		a.rebuildDrawingResourcesWithColors(dpi, colors, tbWidth, tbHeight)
	}
	if a.tray != nil {
		if a.cfg.HideTrayIcon {
			a.tray.HideIcon()
		} else {
			_ = a.tray.SyncIcon(dpi, colors, forceTrayReadd)
		}
	}
	return info, needRebuild
}

func (a *App) rebuildDrawingResources(dpi uint32, isLight bool, taskbarWidth, taskbarHeight int32) {
	hc, _, _ := DetectHighContrast()
	colors := ApplyWidgetAppearanceColorsEx(
		ColorsForTheme(isLight),
		a.cfg.WidgetStyle,
		a.cfg.WidgetColor,
		a.cfg.DownloadColor,
		a.cfg.UploadColor,
		a.cfg.ColorTarget,
		a.cfg.WidgetOpacity,
		hc,
	)
	a.rebuildDrawingResourcesWithColors(dpi, colors, taskbarWidth, taskbarHeight)
}

func (a *App) rebuildDrawingResourcesWithColors(dpi uint32, colors ThemeColors, taskbarWidth, taskbarHeight int32) {
	a.releaseRenderResources()

	a.currentColors = colors
	a.metrics = a.computeMetrics(dpi, taskbarWidth, taskbarHeight)

	screenDC, _, _ := procGetDC.Call(0)
	if screenDC != 0 {
		defer procReleaseDC.Call(0, screenDC)
	}

	fontFace, fontWeight := a.resolvedFontSpec()
	if font, err := gpCreateFontPxStyled(screenDC, fontFace, a.metrics.fontPx, fontWeight, a.cfg.FontItalic); err == nil {
		a.gpFont = font
	} else if font, err := gpCreateFontPxStyled(screenDC, "Segoe UI", a.metrics.fontPx, fontWeight, a.cfg.FontItalic); err == nil {
		a.gpFont = font
	}
	if a.metrics.splitUnit && a.metrics.subFontPx > 0 {
		if subFont, err := gpCreateFontPxStyled(screenDC, fontFace, a.metrics.subFontPx, fontWeight, a.cfg.FontItalic); err == nil {
			a.gpSubFont = subFont
		} else if subFont, err := gpCreateFontPxStyled(screenDC, "Segoe UI", a.metrics.subFontPx, fontWeight, a.cfg.FontItalic); err == nil {
			a.gpSubFont = subFont
		}
	}

	a.fmtNear, _ = gpCreateTypographicStringFormat(gpStringAlignmentNear, gpStringAlignmentCenter)
	a.fmtCenter, _ = gpCreateTypographicStringFormat(gpStringAlignmentCenter, gpStringAlignmentCenter)
	a.textBrush, _ = gpCreateSolidBrush(colors.TextARGB)
	a.downValBrush, _ = gpCreateSolidBrush(colors.DownValueARGB)
	a.upValBrush, _ = gpCreateSolidBrush(colors.UpValueARGB)
	a.downBrush, _ = gpCreateSolidBrush(colors.DownARGB)
	a.upBrush, _ = gpCreateSolidBrush(colors.UpARGB)
	a.hoverBrush, _ = gpCreateSolidBrush(colors.HoverFillARGB)
	if a.cfg.WidgetStyle == config.StylePill {
		a.pillBrush, _ = gpCreateSolidBrush(scaleARGBAlpha(colors.HoverFillARGB, 0.72))
		a.pillBorderBrush, _ = gpCreateSolidBrush(colors.HoverBorderARGB)
	}

	upAsset, downAsset := PhosphorArrowAssetPaths(a.cfg.ArrowStyle)
	a.upBitmap, a.upBuf, _ = RasterizeSVGToBitmap(
		upAsset,
		a.metrics.iconSize,
		a.metrics.iconSize,
		colors.UpARGB,
	)
	a.downBitmap, a.downBuf, _ = RasterizeSVGToBitmap(
		downAsset,
		a.metrics.iconSize,
		a.metrics.iconSize,
		colors.DownARGB,
	)

	a.ensureDIB(a.metrics.width, a.metrics.height)
}

func (a *App) computeMetrics(dpi uint32, taskbarWidth, taskbarHeight int32) layoutMetrics {
	isCompact := a.cfg.Layout == config.LayoutCompact
	isVertical := taskbarWidth > 0 && taskbarHeight > 0 && taskbarWidth < taskbarHeight
	isInline := a.cfg.Layout == config.LayoutInline && a.cfg.DisplayMode == config.ModeBoth

	m := layoutMetrics{
		padX:            scaleDPIInt(8, dpi),
		iconGap:         scaleDPIInt(2, dpi),
		unitGap:         scaleDPIInt(3, dpi),
		inlineGap:       scaleDPIInt(10, dpi),
		cornerRad:       scaleDPIInt(5, dpi),
		effectiveInline: isInline,
	}
	if isCompact {
		m.padX = scaleDPIInt(6, dpi)
		m.iconGap = scaleDPIInt(1, dpi)
		m.unitGap = scaleDPIInt(2, dpi)
	}

	switch {
	case a.cfg.DisplayMode != config.ModeBoth || isInline:
		m.fontPx = scaleDPIInt(18, dpi)
		m.iconSize = scaleDPIInt(19, dpi)
		m.rowHeight = scaleDPIInt(29, dpi)
		m.rowGap = 0
		m.height = scaleDPIInt(41, dpi)
		m.iconGap = scaleDPIInt(2, dpi)
		m.unitGap = scaleDPIInt(3, dpi)
		m.inlineGap = scaleDPIInt(12, dpi)
		if isCompact {
			m.fontPx = scaleDPIInt(16, dpi)
			m.iconSize = scaleDPIInt(17, dpi)
			m.rowHeight = scaleDPIInt(25, dpi)
			m.height = scaleDPIInt(36, dpi)
			m.iconGap = scaleDPIInt(1, dpi)
			m.unitGap = scaleDPIInt(2, dpi)
		}
	case isCompact:
		m.fontPx = scaleDPIInt(12, dpi)
		m.iconSize = scaleDPIInt(14, dpi)
		m.rowHeight = scaleDPIInt(15, dpi)
		m.rowGap = 0
		m.height = m.rowHeight*2 + scaleDPIInt(6, dpi)
	default:
		m.fontPx = scaleDPIInt(14, dpi)
		m.iconSize = scaleDPIInt(15, dpi)
		m.rowHeight = scaleDPIInt(17, dpi)
		m.rowGap = scaleDPIInt(1, dpi)
		m.iconGap = scaleDPIInt(2, dpi)
		m.height = m.rowHeight*2 + m.rowGap + scaleDPIInt(6, dpi)
	}

	if customSz := config.NormalizeFontSize(a.cfg.FontSize); customSz > 0 {
		pt := customSz
		switch {
		case a.cfg.DisplayMode != config.ModeBoth || isInline:
			if isCompact {
				m.fontPx = scaleDPIInt(int32(pt+1), dpi)
			} else {
				m.fontPx = scaleDPIInt(int32(pt+3), dpi)
			}
			m.iconSize = m.fontPx + scaleDPIInt(1, dpi)
			m.rowHeight = m.fontPx + scaleDPIInt(9, dpi)
			m.height = m.rowHeight + scaleDPIInt(10, dpi)
		case isCompact:
			adj := pt - 2
			if adj < 9 {
				adj = 9
			}
			m.fontPx = scaleDPIInt(int32(adj), dpi)
			m.iconSize = m.fontPx + scaleDPIInt(2, dpi)
			m.rowHeight = m.fontPx + scaleDPIInt(3, dpi)
			m.height = m.rowHeight*2 + scaleDPIInt(6, dpi)
		default:
			m.fontPx = scaleDPIInt(int32(pt), dpi)
			m.iconSize = m.fontPx + scaleDPIInt(1, dpi)
			m.rowHeight = m.fontPx + scaleDPIInt(3, dpi)
			m.height = m.rowHeight*2 + m.rowGap + scaleDPIInt(6, dpi)
		}
	}

	switch a.cfg.WidgetPadding {
	case config.PaddingTight:
		m.padX = scaleDPIInt(4, dpi)
		m.iconGap = scaleDPIInt(1, dpi)
		m.unitGap = scaleDPIInt(2, dpi)
		m.rowGap = 0
		m.inlineGap = scaleDPIInt(6, dpi)
	case config.PaddingWide:
		m.padX = scaleDPIInt(12, dpi)
		m.iconGap = scaleDPIInt(3, dpi)
		m.unitGap = scaleDPIInt(4, dpi)
		m.inlineGap = scaleDPIInt(16, dpi)
		if !isVertical && a.cfg.DisplayMode == config.ModeBoth && !isInline {
			m.rowGap = scaleDPIInt(2, dpi)
			m.height += scaleDPIInt(4, dpi)
		}
	}

	if a.cfg.LabelGap >= 0 {
		m.iconGap = scaleDPIInt(int32(a.cfg.LabelGap), dpi)
	}
	if a.cfg.ItemSpacing >= 0 && a.cfg.DisplayMode == config.ModeBoth {
		customGap := scaleDPIInt(int32(a.cfg.ItemSpacing), dpi)
		if isInline {
			m.inlineGap = customGap
		} else {
			m.rowGap = customGap
			m.height = m.rowHeight*2 + m.rowGap + scaleDPIInt(6, dpi)
		}
	}

	if !isVertical && taskbarHeight > 0 {
		maxH := taskbarHeight - scaleDPIInt(6, dpi)
		if maxH > 16 && m.height > maxH {
			m.height = maxH
			if !m.effectiveInline && a.cfg.DisplayMode == config.ModeBoth {
				availRows := m.height - scaleDPIInt(4, dpi) - m.rowGap
				if availRows >= 16 {
					m.rowHeight = availRows / 2
				}
				// On compact horizontal taskbars (e.g., StartAllBack / classic Win10 40dp or 30dp),
				// scale default font and arrow icons into rowHeight so stacked rows never touch vertically.
				if taskbarHeight < scaleDPIInt(44, dpi) && config.NormalizeFontSize(a.cfg.FontSize) == 0 && a.cfg.ItemSpacing < 0 {
					minFont := scaleDPIInt(9, dpi)
					maxRowFont := m.rowHeight - scaleDPIInt(2, dpi)
					if maxRowFont < minFont {
						maxRowFont = minFont
					}
					if m.fontPx > maxRowFont {
						m.fontPx = maxRowFont
					}
					maxRowIcon := m.rowHeight - scaleDPIInt(1, dpi)
					if maxRowIcon < minFont {
						maxRowIcon = minFont
					}
					if m.iconSize > maxRowIcon {
						m.iconSize = maxRowIcon
					}
				}
			}
		}
	}

	m.indicatorW, m.valueWidth, m.unitWidth = a.measureColumns(dpi, m.fontPx, m.fontPx, m.iconSize)
	m.itemWidth = m.indicatorW + m.iconGap + m.valueWidth + m.unitGap + m.unitWidth
	if isInline {
		m.width = m.padX + m.itemWidth + m.inlineGap + m.itemWidth + m.padX
	} else {
		m.width = m.padX + m.itemWidth + m.padX
	}

	if isVertical {
		maxW := taskbarWidth - scaleDPIInt(4, dpi)
		if maxW < scaleDPIInt(32, dpi) {
			maxW = taskbarWidth
		}
		// If Inline side-by-side doesn't fit inside a vertical taskbar, stack items cleanly.
		if isInline && m.width > maxW {
			m.effectiveInline = false
			if isCompact {
				m.fontPx = scaleDPIInt(12, dpi)
				m.iconSize = scaleDPIInt(14, dpi)
				m.rowHeight = scaleDPIInt(15, dpi)
				m.height = m.rowHeight*2 + scaleDPIInt(6, dpi)
			} else {
				m.fontPx = scaleDPIInt(14, dpi)
				m.iconSize = scaleDPIInt(15, dpi)
				m.rowHeight = scaleDPIInt(17, dpi)
				m.rowGap = scaleDPIInt(1, dpi)
				m.height = m.rowHeight*2 + m.rowGap + scaleDPIInt(6, dpi)
			}
			m.iconGap = scaleDPIInt(2, dpi)
			if isCompact {
				m.iconGap = scaleDPIInt(1, dpi)
			}
			if a.cfg.LabelGap >= 0 {
				m.iconGap = scaleDPIInt(int32(a.cfg.LabelGap), dpi)
			}
			if a.cfg.ItemSpacing >= 0 {
				m.rowGap = scaleDPIInt(int32(a.cfg.ItemSpacing), dpi)
				m.height = m.rowHeight*2 + m.rowGap + scaleDPIInt(6, dpi)
			}
			m.unitGap = scaleDPIInt(3, dpi)
			m.indicatorW, m.valueWidth, m.unitWidth = a.measureColumns(dpi, m.fontPx, m.fontPx, m.iconSize)
			m.itemWidth = m.indicatorW + m.iconGap + m.valueWidth + m.unitGap + m.unitWidth
			m.width = m.padX + m.itemWidth + m.padX
		}
		// Narrow Left/Right taskbar: stack unit beneath (indicator + value) so nothing clips horizontally.
		if m.width > maxW {
			return a.computeVerticalSplitMetrics(dpi, maxW, isCompact)
		}
	}

	if m.effectiveInline || a.cfg.DisplayMode != config.ModeBoth {
		if m.rowHeight > m.height {
			m.rowHeight = m.height
		}
		if maxIcon := m.height - scaleDPIInt(4, dpi); maxIcon > 0 && m.iconSize > maxIcon {
			m.iconSize = maxIcon
		}
	}
	return m
}

func (a *App) computeVerticalSplitMetrics(dpi uint32, maxW int32, isCompact bool) layoutMetrics {
	baseFont := int32(14)
	if a.cfg.DisplayMode != config.ModeBoth {
		baseFont = 16
	} else if isCompact {
		baseFont = 13
	}

	m := layoutMetrics{
		padX:      scaleDPIInt(4, dpi),
		padY:      scaleDPIInt(5, dpi),
		iconGap:   scaleDPIInt(2, dpi),
		cornerRad: scaleDPIInt(5, dpi),
		splitUnit: true,
	}
	if a.cfg.DisplayMode == config.ModeBoth {
		m.itemGap = scaleDPIInt(6, dpi)
		if isCompact {
			m.itemGap = scaleDPIInt(4, dpi)
		}
		if a.cfg.ItemSpacing >= 0 {
			m.itemGap = scaleDPIInt(int32(a.cfg.ItemSpacing), dpi)
		}
	}
	if a.cfg.LabelGap >= 0 {
		m.iconGap = scaleDPIInt(int32(a.cfg.LabelGap), dpi)
	}

	maxInnerW := maxW - m.padX*2
	if maxInnerW < 20 {
		m.padX = 2
		maxInnerW = maxW - 4
	}

	for pt := baseFont; pt >= 8; pt-- {
		subPt := pt - 3
		if subPt < 8 {
			subPt = 8
		}
		iconPt := pt - 1
		if iconPt < 9 {
			iconPt = 9
		}

		m.fontPx = scaleDPIInt(pt, dpi)
		m.subFontPx = scaleDPIInt(subPt, dpi)
		m.iconSize = scaleDPIInt(iconPt, dpi)
		m.indicatorW, m.valueWidth, m.unitWidth = a.measureColumns(dpi, m.fontPx, m.subFontPx, m.iconSize)

		line1W := m.indicatorW + m.iconGap + m.valueWidth
		neededInner := line1W
		if m.unitWidth > neededInner {
			neededInner = m.unitWidth
		}
		if neededInner <= maxInnerW || pt == 8 {
			if pt == 8 && neededInner > maxInnerW && m.iconGap > 1 {
				m.iconGap = 1
			}
			break
		}
	}

	m.rowHeight = m.fontPx + scaleDPIInt(4, dpi)
	m.subRowHeight = m.subFontPx + scaleDPIInt(3, dpi)
	m.width = maxW
	m.itemWidth = m.width - m.padX*2

	blockH := m.rowHeight + m.subRowHeight
	if a.cfg.DisplayMode == config.ModeBoth {
		m.height = m.padY*2 + blockH*2 + m.itemGap
	} else {
		m.height = m.padY*2 + blockH
	}
	return m
}

func (a *App) measureColumns(dpi uint32, fontPx, unitFontPx, iconSize int32) (int32, int32, int32) {
	fallbackInd := iconSize
	fallbackVal := scaleDPIInt(33, dpi)
	fallbackUnit := scaleDPIInt(30, dpi)

	buf := make([]byte, 16)
	var bmp uintptr
	st, _, _ := procGdipCreateBitmapFromScan0.Call(2, 2, 8, gpPixelFormat32bppPARGB, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bmp)))
	if st != 0 || bmp == 0 {
		return fallbackInd, fallbackVal, fallbackUnit
	}
	defer runtime.KeepAlive(buf)
	defer procGdipDisposeImage.Call(bmp)

	var gfx uintptr
	st, _, _ = procGdipGetImageGraphicsContext.Call(bmp, uintptr(unsafe.Pointer(&gfx)))
	if st != 0 || gfx == 0 {
		return fallbackInd, fallbackVal, fallbackUnit
	}
	defer procGdipDeleteGraphics.Call(gfx)
	_, _, _ = procGdipSetTextRenderingHint.Call(gfx, gpTextRenderingHintAntiAliasGridFit)

	screenDC, _, _ := procGetDC.Call(0)
	if screenDC != 0 {
		defer procReleaseDC.Call(0, screenDC)
	}
	fontFace, fontWeight := a.resolvedFontSpec()
	font, err := gpCreateFontPxStyled(screenDC, fontFace, fontPx, fontWeight, a.cfg.FontItalic)
	if err != nil {
		return fallbackInd, fallbackVal, fallbackUnit
	}
	defer procGdipDeleteFont.Call(font)

	strFmt, err := gpCreateTypographicStringFormat(gpStringAlignmentNear, gpStringAlignmentCenter)
	if err != nil {
		return fallbackInd, fallbackVal, fallbackUnit
	}
	defer procGdipDeleteStringFormat.Call(strFmt)

	indW := cachedArrowTrimMetrics(a.cfg.ArrowStyle, iconSize).tightW
	if indW <= 0 {
		indW = iconSize
	}
	switch a.cfg.LabelStyle {
	case config.LabelUD:
		var maxW float32
		for _, s := range []string{"U", "D"} {
			w, _ := gpMeasureString(gfx, font, strFmt, s)
			if w > maxW {
				maxW = w
			}
		}
		indW = int32(math.Ceil(float64(maxW))) + scaleDPIInt(1, dpi)
	case config.LabelWords:
		var maxW float32
		for _, s := range []string{"Up", "Down"} {
			w, _ := gpMeasureString(gfx, font, strFmt, s)
			if w > maxW {
				maxW = w
			}
		}
		indW = int32(math.Ceil(float64(maxW))) + scaleDPIInt(1, dpi)
	}

	valSamples := []string{"999.9", "888.8", "1023", "88.8", "8.88"}
	if a.cfg.SpeedScale != config.ScaleAuto || a.cfg.SpeedDecimals != config.DecimalsAuto {
		switch {
		case a.cfg.SpeedScale == config.ScaleKilo && a.cfg.SpeedDecimals == config.Decimals2:
			valSamples = []string{"9999.99", "8888.88"}
		case a.cfg.SpeedScale == config.ScaleKilo && a.cfg.SpeedDecimals == config.Decimals1:
			valSamples = []string{"9999.9", "8888.8"}
		case a.cfg.SpeedScale == config.ScaleKilo:
			valSamples = []string{"9999", "8888", "99.9", "9.99"}
		case a.cfg.SpeedDecimals == config.Decimals2:
			valSamples = []string{"999.99", "888.88", "1023.99"}
		case a.cfg.SpeedDecimals == config.Decimals1:
			valSamples = []string{"999.9", "888.8", "1023.9"}
		case a.cfg.SpeedDecimals == config.Decimals0:
			valSamples = []string{"999", "1023"}
		}
	}

	var maxValW float32
	for _, sample := range valSamples {
		w, _ := gpMeasureString(gfx, font, strFmt, sample)
		if w > maxValW {
			maxValW = w
		}
	}

	unitLabels := []string{"B/s", "KB/s", "MB/s", "GB/s"}
	if a.cfg.SpeedUnit == config.UnitBits {
		unitLabels = []string{"bps", "Kbps", "Mbps", "Gbps"}
	}
	switch a.cfg.SpeedScale {
	case config.ScaleKilo:
		unitLabels = unitLabels[1:2]
	case config.ScaleMega:
		unitLabels = unitLabels[2:3]
	case config.ScaleGiga:
		unitLabels = unitLabels[3:4]
	}

	unitFont := font
	if unitFontPx > 0 && unitFontPx != fontPx {
		if sf, sErr := gpCreateFontPxStyled(screenDC, fontFace, unitFontPx, fontWeight, a.cfg.FontItalic); sErr == nil {
			unitFont = sf
			defer procGdipDeleteFont.Call(sf)
		}
	}

	var maxUnitW float32
	for _, unit := range unitLabels {
		w, _ := gpMeasureString(gfx, unitFont, strFmt, unit)
		if w > maxUnitW {
			maxUnitW = w
		}
	}

	valW := int32(math.Ceil(float64(maxValW))) + scaleDPIInt(2, dpi)
	unitW := int32(math.Ceil(float64(maxUnitW))) + scaleDPIInt(2, dpi)
	if maxValW <= 0 && valW < fallbackVal {
		valW = fallbackVal
	}
	if maxUnitW <= 0 && unitW < fallbackUnit {
		unitW = fallbackUnit
	}
	return indW, valW, unitW
}

func (a *App) ensureDIB(width, height int32) {
	if a.memDC != 0 && a.dibW == width && a.dibH == height {
		return
	}
	a.releaseDIB()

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
			BiWidth:       width,
			BiHeight:      -height, // top-down DIB
			BiPlanes:      1,
			BiBitCount:    32,
			BiCompression: biRGB,
		},
	}

	var pBits unsafe.Pointer
	hBitmap, _, _ := procCreateDIBSection.Call(
		screenDC,
		uintptr(unsafe.Pointer(&bmi)),
		0,
		uintptr(unsafe.Pointer(&pBits)),
		0,
		0,
	)
	if hBitmap == 0 || pBits == nil {
		_, _, _ = procDeleteDC.Call(memDC)
		return
	}

	oldObj, _, _ := procSelectObject.Call(memDC, hBitmap)

	var gpBitmap uintptr
	st, _, _ := procGdipCreateBitmapFromScan0.Call(
		uintptr(width),
		uintptr(height),
		uintptr(width*4),
		gpPixelFormat32bppPARGB,
		uintptr(pBits),
		uintptr(unsafe.Pointer(&gpBitmap)),
	)
	if st != 0 || gpBitmap == 0 {
		_, _, _ = procSelectObject.Call(memDC, oldObj)
		_, _, _ = procDeleteObject.Call(hBitmap)
		_, _, _ = procDeleteDC.Call(memDC)
		return
	}

	a.memDC = memDC
	a.hBitmap = hBitmap
	a.oldBitmap = oldObj
	a.pBits = pBits
	a.gpBitmap = gpBitmap
	a.dibW = width
	a.dibH = height
}

func (a *App) attachToTaskbar(taskbarHWND uintptr) {
	if a.hwnd == 0 {
		return
	}
	if taskbarHWND == 0 {
		if a.attachedParent != 0 {
			// Clear WS_CHILD and restore WS_POPUP before detaching per MSDN SetParent guidance.
			setWindowStyle(a.hwnd, (getWindowStyle(a.hwnd)&^wsChild)|wsPopup)
			setWindowExStyle(a.hwnd, getWindowExStyle(a.hwnd)|wsExTopmost)
			_, _, _ = procSetParent.Call(a.hwnd, 0)
			_, _, _ = procSetWindowPos.Call(
				a.hwnd,
				hwndTopmost,
				0, 0, 0, 0,
				swpNoMove|swpNoSize|swpNoActivate|swpFrameChanged,
			)
			a.attachedParent = 0
			a.hasPos = false
		}
		return
	}
	if a.attachedParent == taskbarHWND && getParentWindow(a.hwnd) == taskbarHWND {
		return
	}

	// Attach as a layered child of Shell_TrayWnd so the overlay inherits the taskbar's
	// own DWM Z-order band across Quick Settings (Battery/Speaker/Wi-Fi) and Alt+Tab.
	setWindowStyle(a.hwnd, (getWindowStyle(a.hwnd)&^wsPopup)|wsChild|wsClipSiblings)
	setWindowExStyle(a.hwnd, getWindowExStyle(a.hwnd)&^wsExTopmost)
	_, _, _ = procSetParent.Call(a.hwnd, taskbarHWND)
	if getParentWindow(a.hwnd) == taskbarHWND {
		_, _, _ = procSetWindowPos.Call(
			a.hwnd,
			hwndTop,
			0, 0, 0, 0,
			swpNoMove|swpNoSize|swpNoActivate|swpFrameChanged,
		)
		a.attachedParent = taskbarHWND
		a.hasPos = false
		return
	}

	// Fallback cleanly to an independent topmost popup if SetParent is denied.
	setWindowStyle(a.hwnd, (getWindowStyle(a.hwnd)&^wsChild)|wsPopup)
	setWindowExStyle(a.hwnd, getWindowExStyle(a.hwnd)|wsExTopmost)
	_, _, _ = procSetParent.Call(a.hwnd, 0)
	_, _, _ = procSetWindowPos.Call(
		a.hwnd,
		hwndTopmost,
		0, 0, 0, 0,
		swpNoMove|swpNoSize|swpNoActivate|swpFrameChanged,
	)
	a.attachedParent = 0
	a.hasPos = false
}

func (a *App) renderAndPosition() {
	a.positionOverlay(true)
}

func (a *App) syncPositionAndZOrder() {
	a.positionOverlay(false)
}

func (a *App) hideOverlayTooltip() {
	if a.tooltipTimerOn && a.hostHWND != 0 {
		_, _, _ = procKillTimer.Call(a.hostHWND, timerTooltipID)
		a.tooltipTimerOn = false
	}
	if a.tooltip != nil {
		a.tooltip.Hide()
	}
}

func (a *App) showOrUpdateTooltip() {
	if a.hwnd == 0 || !a.isVisible || a.menuOpen {
		a.hideOverlayTooltip()
		return
	}
	olRect, ok := getWindowRect(a.hwnd)
	if !ok || olRect.Empty() {
		a.hideOverlayTooltip()
		return
	}
	monRect, ok := monitorBoundsForWindow(a.hwnd)
	if !ok {
		monRect = rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080}
	}
	if a.tooltip == nil {
		a.tooltip = &overlayTooltip{}
	}
	dpi := a.currentDPI
	if dpi == 0 {
		dpi = getSystemDPI()
	}
	down := a.formatRate(a.currentSample.DownloadBytesPerSec).String()
	up := a.formatRate(a.currentSample.UploadBytesPerSec).String()
	a.tooltip.ShowOrUpdate(a.hwnd, olRect, a.lastTaskbarRect, monRect, dpi, a.cfg.Theme, a.fontFamily, down, up)
}

func (a *App) syncTooltipOnTick() {
	if a.tooltip == nil || !a.tooltip.visible {
		return
	}
	if !a.isVisible || a.menuOpen || a.hwnd == 0 || !isWindowActuallyVisible(a.hwnd) {
		a.hideOverlayTooltip()
		return
	}
	var pt point
	_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	r, ok := getWindowRect(a.hwnd)
	occluded := false
	if ok && r.Contains(pt.X, pt.Y) {
		if top := windowFromPoint(pt); top != 0 && top != a.hwnd && (a.tooltip == nil || top != a.tooltip.hwnd) && (a.attachedParent == 0 || top != a.attachedParent) {
			occluded = true
		}
	}
	if !ok || !r.Contains(pt.X, pt.Y) || occluded {
		a.isHovered = false
		a.trackingLeave = false
		a.hideOverlayTooltip()
		a.paintLayered()
		return
	}
	a.showOrUpdateTooltip()
}

func (a *App) hideOverlayWindow() {
	a.stopValueFade()
	a.isHovered = false
	a.trackingLeave = false
	a.hideOverlayTooltip()
	if a.hwnd != 0 && (a.isVisible || isWindowActuallyVisible(a.hwnd)) {
		_, _, _ = procShowWindow.Call(a.hwnd, swHide)
		a.isVisible = false
	}
}

func computeDraggedOverlayOrigin(dragVertical bool, startX, startY, dx, dy int32, tb rect, overlayW, overlayH int32, dpi uint32) (int32, int32) {
	if tb.Empty() {
		return startX + dx, startY + dy
	}
	pad := scaleDPIInt(4, dpi)
	if dragVertical {
		x := tb.Left + (tb.Width()-overlayW)/2
		if x+overlayW > tb.Right {
			x = tb.Right - overlayW
		}
		if x < tb.Left {
			x = tb.Left
		}
		minY := tb.Top + pad
		maxY := tb.Bottom - overlayH - pad
		if maxY < minY {
			minY = tb.Top
			maxY = tb.Bottom - overlayH
		}
		y := startY + dy
		if y < minY {
			y = minY
		}
		if maxY >= minY && y > maxY {
			y = maxY
		}
		return x, y
	}

	y := tb.Top + (tb.Height()-overlayH)/2
	if y < tb.Top {
		y = tb.Top
	}
	minX := tb.Left + pad
	maxX := tb.Right - overlayW - pad
	if maxX < minX {
		minX = tb.Left
		maxX = tb.Right - overlayW
	}
	x := startX + dx
	if x < minX {
		x = minX
	}
	if maxX >= minX && x > maxX {
		x = maxX
	}
	return x, y
}

func customOffsetFromOverlayOrigin(dragVertical bool, x, y int32, tb rect, dpi uint32) int {
	if tb.Empty() {
		return 0
	}
	if dpi == 0 {
		dpi = 96
	}
	px := x - tb.Left
	if dragVertical {
		px = y - tb.Top
	}
	dp := int(math.Round(float64(px) * 96.0 / float64(dpi)))
	return config.ClampPositionOffsetX(dp)
}

func (a *App) captureCurrentCustomOffset() int {
	if !a.hasPos || a.lastTaskbarRect.Empty() {
		return 0
	}
	dpi := a.currentDPI
	if dpi == 0 {
		dpi = getSystemDPI()
	}
	isVertical := a.lastTaskbarRect.Height() > a.lastTaskbarRect.Width()
	dp := customOffsetFromOverlayOrigin(isVertical, a.lastX, a.lastY, a.lastTaskbarRect, dpi)
	if dp <= 4 {
		// Left Side placement rests at the 4dp safety inset; normalize it to 0px so Custom does not display +4px.
		return 0
	}
	return dp
}

func (a *App) beginOverlayDrag() {
	var pt point
	_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	startX, startY := a.lastX, a.lastY
	if r, ok := getWindowRect(a.hwnd); ok {
		startX, startY = r.Left, r.Top
	}
	tb := a.lastTaskbarRect
	if tb.Empty() {
		if info := QueryTaskbarInfoWithExclusion(a.hwnd); info.Valid && !info.TaskbarRect.Empty() {
			tb = info.TaskbarRect
			a.lastTaskbarRect = tb
		}
	}
	dpi := a.currentDPI
	if dpi == 0 {
		dpi = getSystemDPI()
	}
	a.stopValueFade()
	a.dragPressed = true
	a.dragging = false
	a.dragStartCursor = pt
	a.dragStartOriginX = startX
	a.dragStartOriginY = startY
	a.dragTaskbarRect = tb
	a.dragVertical = tb.Height() > tb.Width()
	a.dragDPI = dpi
	_, _, _ = procSetCapture.Call(a.hwnd)
}

func (a *App) moveDraggedOverlayToScreen(x, y int32) {
	if a.hwnd == 0 {
		return
	}
	paintX, paintY := x, y
	if a.attachedParent != 0 {
		if cx, cy, ok := mapScreenRectToClientOrigin(a.attachedParent, x, y, a.metrics.width, a.metrics.height); ok {
			paintX, paintY = cx, cy
		} else if !a.dragTaskbarRect.Empty() {
			paintX = x - a.dragTaskbarRect.Left
			paintY = y - a.dragTaskbarRect.Top
		}
	}
	a.lastX = x
	a.lastY = y
	a.lastPaintX = paintX
	a.lastPaintY = paintY
	a.hasPos = true
	_, _, _ = procSetWindowPos.Call(
		a.hwnd,
		0,
		uintptr(paintX),
		uintptr(paintY),
		0, 0,
		swpNoSize|swpNoZOrder|swpNoActivate,
	)
}

func (a *App) cancelOverlayDrag(restorePos bool) {
	wasDragging := a.dragging
	wasPressed := a.dragPressed
	a.dragPressed = false
	a.dragging = false
	if wasPressed || wasDragging {
		_, _, _ = procReleaseCapture.Call()
	}
	if restorePos && wasDragging {
		a.positionOverlay(false)
	}
}

func (a *App) finishOverlayDrag() {
	wasDragging := a.dragging
	x, y := a.lastX, a.lastY
	tb, dpi, vert := a.dragTaskbarRect, a.dragDPI, a.dragVertical
	a.dragPressed = false
	a.dragging = false
	_, _, _ = procReleaseCapture.Call()
	if !wasDragging {
		return
	}
	next := a.cfg
	next.WidgetPosition = config.PositionCustom
	next.PositionOffsetX = customOffsetFromOverlayOrigin(vert, x, y, tb, dpi)
	a.lastCustomOffset = next.PositionOffsetX
	a.hasLastCustomOffset = true
	a.ApplyConfig(next)
}

func (a *App) positionOverlay(repaint bool) {
	if a.cfg.DisplayMode == config.ModeHide {
		a.hideOverlayWindow()
		return
	}
	if a.dragging {
		return
	}
	if !a.ensureOverlayWindow() {
		return
	}
	a.positionOverlayWithInfo(repaint, QueryTaskbarInfoWithExclusion(a.hwnd))
}

func (a *App) positionOverlayWithInfo(repaint bool, info TaskbarInfo) {
	if a.cfg.DisplayMode == config.ModeHide {
		a.hideOverlayWindow()
		return
	}
	if a.dragging {
		return
	}

	if !a.ensureOverlayWindow() {
		return
	}

	a.ensureWinEventHooks(info.TaskbarHWND)
	a.taskbarHWND = info.TaskbarHWND
	if info.Valid {
		a.needsUIATray = info.NeedsUIATray
		if !a.needsUIATray {
			globalTrayProbe.Stop()
		}
	}
	if info.Valid && !info.TaskbarRect.Empty() {
		if !a.lastMonitorRect.Empty() && !info.MonitorRect.Empty() && a.lastMonitorRect != info.MonitorRect {
			// Primary taskbar moved to a different monitor or resolution (e.g., monitor power-cycle or KVM switch).
			a.recreateOverlayWindow()
			if !a.ensureOverlayWindow() {
				return
			}
			if info.DPI != a.currentDPI || info.TaskbarRect.Width() != a.lastTaskbarWidth || info.TaskbarRect.Height() != a.lastTaskbarHeight {
				a.refreshEnvironment(false)
			}
		}
		a.lastTaskbarRect = info.TaskbarRect
		if !info.MonitorRect.Empty() {
			a.lastMonitorRect = info.MonitorRect
		}
		isVertical := info.TaskbarRect.Height() > info.TaskbarRect.Width()
		if !info.TrayRect.Empty() {
			var span int32
			switch {
			case isVertical:
				span = info.TaskbarRect.Bottom - info.TrayRect.Top
			case info.RTL:
				span = info.TrayRect.Right - info.TaskbarRect.Left
			default:
				span = info.TaskbarRect.Right - info.TrayRect.Left
			}
			if span > 0 {
				a.lastTraySpan = span
				a.lastTrayVertical = isVertical
				a.lastTrayDPI = info.DPI
			}
		} else if a.lastTraySpan > 0 && a.lastTrayVertical == isVertical && a.lastTrayDPI == info.DPI {
			// Reuse last observed tray width briefly if tray children are mid-restart.
			switch {
			case isVertical && info.TaskbarRect.Bottom-a.lastTraySpan > info.TaskbarRect.Top:
				info.TrayRect = rect{
					Left:   info.TaskbarRect.Left,
					Top:    info.TaskbarRect.Bottom - a.lastTraySpan,
					Right:  info.TaskbarRect.Right,
					Bottom: info.TaskbarRect.Bottom,
				}
			case info.RTL && info.TaskbarRect.Left+a.lastTraySpan < info.TaskbarRect.Right:
				info.TrayRect = rect{
					Left:   info.TaskbarRect.Left,
					Top:    info.TaskbarRect.Top,
					Right:  info.TaskbarRect.Left + a.lastTraySpan,
					Bottom: info.TaskbarRect.Bottom,
				}
			case !isVertical && !info.RTL && info.TaskbarRect.Right-a.lastTraySpan > info.TaskbarRect.Left:
				info.TrayRect = rect{
					Left:   info.TaskbarRect.Right - a.lastTraySpan,
					Top:    info.TaskbarRect.Top,
					Right:  info.TaskbarRect.Right,
					Bottom: info.TaskbarRect.Bottom,
				}
			}
		}
	}

	x, y, shouldShow := ComputeOverlayBoundsWithConfig(info, a.metrics.width, a.metrics.height, a.cfg)
	if !shouldShow {
		a.hideOverlayWindow()
		return
	}

	attachHWND := info.TaskbarHWND
	if attachHWND != 0 && attachHWND == a.forcePopupFallbackForParent {
		attachHWND = 0
	}
	if attachHWND != 0 && info.Valid && !info.TaskbarRect.Empty() {
		localChild := rect{
			Left:   x - info.TaskbarRect.Left,
			Top:    y - info.TaskbarRect.Top,
			Right:  x - info.TaskbarRect.Left + a.metrics.width,
			Bottom: y - info.TaskbarRect.Top + a.metrics.height,
		}
		if isTaskbarRegionClippingChild(attachHWND, localChild) {
			attachHWND = 0
		}
	}
	if a.hwnd != 0 {
		cloaked := isWindowCloaked(a.hwnd)
		if !cloaked {
			a.cloakRecreateCount = 0
		}
		lostChildStyle := a.attachedParent != 0 && (getWindowStyle(a.hwnd)&wsChild) == 0
		shouldRecreateCloaked := cloaked &&
			!(info.TaskbarHWND != 0 && isWindowCloaked(info.TaskbarHWND)) &&
			a.cloakRecreateCount < 5 &&
			(a.lastCloakRecreateAt.IsZero() || time.Since(a.lastCloakRecreateAt) >= time.Second)
		if shouldRecreateCloaked || lostChildStyle {
			savedFallback := a.forcePopupFallbackForParent
			if shouldRecreateCloaked {
				a.lastCloakRecreateAt = time.Now()
				a.cloakRecreateCount++
			}
			a.recreateOverlayWindow()
			if shouldRecreateCloaked {
				a.forcePopupFallbackForParent = savedFallback
			}
			if !a.ensureOverlayWindow() {
				return
			}
			a.lastTaskbarRect = info.TaskbarRect
			if !info.MonitorRect.Empty() {
				a.lastMonitorRect = info.MonitorRect
			}
		}
	}
	a.attachToTaskbar(attachHWND)

	paintX, paintY := x, y
	zAfter := hwndTopmost
	aboveTarget := true
	if a.attachedParent != 0 {
		if cx, cy, ok := mapScreenRectToClientOrigin(a.attachedParent, x, y, a.metrics.width, a.metrics.height); ok {
			paintX, paintY = cx, cy
		} else {
			paintX = x - info.TaskbarRect.Left
			paintY = y - info.TaskbarRect.Top
		}
		zAfter = hwndTop
		aboveTarget = getTopChildWindow(a.attachedParent) == a.hwnd
	} else {
		aboveTarget = info.TaskbarHWND == 0 || isWindowAbove(a.hwnd, info.TaskbarHWND)
	}

	winVisible := isWindowActuallyVisible(a.hwnd)
	wasHidden := !a.isVisible || !winVisible
	curRect, hasCurRect := getWindowRect(a.hwnd)
	drifted := hasCurRect && (curRect.Left != x || curRect.Top != y || curRect.Width() != a.metrics.width || curRect.Height() != a.metrics.height)
	posChanged := !a.hasPos ||
		drifted ||
		a.lastX != x ||
		a.lastY != y ||
		a.lastPaintX != paintX ||
		a.lastPaintY != paintY ||
		a.lastW != a.metrics.width ||
		a.lastH != a.metrics.height

	if repaint || wasHidden || posChanged {
		if !a.paintLayeredAt(paintX, paintY) && a.attachedParent != 0 {
			a.forcePopupFallbackForParent = a.attachedParent
			a.attachToTaskbar(0)
			paintX, paintY = x, y
			zAfter = hwndTopmost
			aboveTarget = info.TaskbarHWND == 0 || isWindowAbove(a.hwnd, info.TaskbarHWND)
			posChanged = true
			_ = a.paintLayeredAt(paintX, paintY)
		}
	}

	if wasHidden {
		_, _, _ = procShowWindow.Call(a.hwnd, swShowNoActive)
		a.isVisible = true
		posChanged = true
	}

	swpOK := uintptr(1)
	if posChanged {
		flags := uintptr(swpNoActivate)
		if !winVisible {
			flags |= swpShowWindow
		}
		swpOK, _, _ = procSetWindowPos.Call(
			a.hwnd,
			zAfter,
			uintptr(paintX),
			uintptr(paintY),
			uintptr(a.metrics.width),
			uintptr(a.metrics.height),
			flags,
		)
	} else if !aboveTarget {
		swpOK, _, _ = procSetWindowPos.Call(
			a.hwnd,
			zAfter,
			0, 0, 0, 0,
			swpNoMove|swpNoSize|swpNoActivate,
		)
	}
	if swpOK == 0 {
		a.hasPos = false
		if a.attachedParent != 0 {
			a.forcePopupFallbackForParent = a.attachedParent
		}
		return
	}
	if wasHidden {
		// Re-commit the layered surface once visible so slow sample rates (e.g., 5s) never wait blank.
		_ = a.paintLayeredAt(paintX, paintY)
	}

	if a.attachedParent == 0 && (posChanged || !aboveTarget) && info.TaskbarHWND != 0 && !isWindowAbove(a.hwnd, info.TaskbarHWND) {
		_, _, _ = procSetWindowPos.Call(
			a.hwnd,
			hwndNoTopmost,
			0, 0, 0, 0,
			swpNoMove|swpNoSize|swpNoActivate,
		)
		_, _, _ = procSetWindowPos.Call(
			a.hwnd,
			hwndTopmost,
			uintptr(x),
			uintptr(y),
			uintptr(a.metrics.width),
			uintptr(a.metrics.height),
			swpNoActivate|swpShowWindow,
		)
	}

	a.lastX = x
	a.lastY = y
	a.lastPaintX = paintX
	a.lastPaintY = paintY
	a.lastW = a.metrics.width
	a.lastH = a.metrics.height
	a.hasPos = true
}

func winEventProc(hWinEventHook, event, hwnd, idObject, idChild, idEventThread, dwmsEventTime uintptr) uintptr {
	activeAppMu.Lock()
	app := activeApp
	activeAppMu.Unlock()
	if app == nil {
		return 0
	}
	host := app.hostHWNDAtomic.Load()
	if host == 0 {
		return 0
	}

	ev := uint32(event)
	if ev >= eventObjectShow {
		if app.hwnd != 0 && hwnd == app.hwnd {
			return 0
		}
		if (ev != eventObjectShow && ev != eventObjectHide && ev != eventObjectReorder && ev != eventObjectLocationChange) ||
			int32(idObject) != objidWindow || int32(idChild) != 0 {
			return 0
		}
		if ev == eventObjectLocationChange && app.taskbarHWND != 0 && !isDescendantWindow(app.taskbarHWND, hwnd) {
			return 0
		}
	}

	if app.syncPending.CompareAndSwap(false, true) {
		_, _, _ = procPostMessageW.Call(host, wmSyncOverlay, 0, 0)
	}
	return 0
}

func (a *App) ensureWinEventHooks(taskbarHWND uintptr) {
	if procSetWinEventHook.Find() != nil {
		return
	}
	if a.winEventCB == 0 {
		a.winEventCB = windows.NewCallback(winEventProc)
	}

	flags := uintptr(winEventOutOfContext | winEventSkipOwnProcess)
	if a.foregroundHook == 0 {
		h, _, _ := procSetWinEventHook.Call(
			eventSystemForeground,
			eventSystemCaptureEnd,
			0,
			a.winEventCB,
			0,
			0,
			flags,
		)
		a.foregroundHook = h
	}

	if taskbarHWND != 0 && (a.explorerHook == 0 || taskbarHWND != a.taskbarHWND) {
		pid := getWindowProcessID(taskbarHWND)
		if pid != 0 && (a.explorerHook == 0 || pid != a.explorerPID) {
			if a.explorerHook != 0 {
				_, _, _ = procUnhookWinEvent.Call(a.explorerHook)
				a.explorerHook = 0
			}
			h, _, _ := procSetWinEventHook.Call(
				eventObjectShow,
				eventObjectLocationChange,
				0,
				a.winEventCB,
				uintptr(pid),
				0,
				flags,
			)
			a.explorerHook = h
			a.explorerPID = pid
		}
	}
}

func (a *App) uninstallWinEventHooks() {
	if a.foregroundHook != 0 {
		_, _, _ = procUnhookWinEvent.Call(a.foregroundHook)
		a.foregroundHook = 0
	}
	if a.explorerHook != 0 {
		_, _, _ = procUnhookWinEvent.Call(a.explorerHook)
		a.explorerHook = 0
	}
	a.explorerPID = 0
}

var updateLayeredWindowCall = func(hwnd, hdcDst uintptr, pptDst *point, psize *size, hdcSrc uintptr, pptSrc *point, crKey uint32, pblend *blendFunction, dwFlags uint32) bool {
	ok, _, _ := procUpdateLayeredWindow.Call(
		hwnd,
		hdcDst,
		uintptr(unsafe.Pointer(pptDst)),
		uintptr(unsafe.Pointer(psize)),
		hdcSrc,
		uintptr(unsafe.Pointer(pptSrc)),
		uintptr(crKey),
		uintptr(unsafe.Pointer(pblend)),
		uintptr(dwFlags),
	)
	return ok != 0
}

func (a *App) paintLayered() {
	if a.hwnd == 0 || !a.isVisible || a.cfg.DisplayMode == config.ModeHide {
		return
	}
	if !a.paintLayeredAt(a.lastPaintX, a.lastPaintY) && a.attachedParent != 0 {
		a.forcePopupFallbackForParent = a.attachedParent
		a.positionOverlay(true)
	}
}

func (a *App) paintLayeredAt(x, y int32) bool {
	if a.memDC == 0 || a.gpBitmap == 0 || a.gpFont == 0 {
		return true
	}

	var gfx uintptr
	st, _, _ := procGdipGetImageGraphicsContext.Call(a.gpBitmap, uintptr(unsafe.Pointer(&gfx)))
	if st != 0 || gfx == 0 {
		return true
	}

	_, _, _ = procGdipSetSmoothingMode.Call(gfx, gpSmoothingModeHighQuality)
	_, _, _ = procGdipSetTextRenderingHint.Call(gfx, gpTextRenderingHintAntiAliasGridFit)
	// Alpha=1 keeps the entire overlay rect hit-testable for clicks while remaining visually transparent.
	_, _, _ = procGdipGraphicsClear.Call(gfx, 0x01000000)

	if a.isHovered && a.hoverBrush != 0 {
		gpFillRoundedRect(gfx, a.hoverBrush, 0, 0, a.metrics.width, a.metrics.height, a.metrics.cornerRad)
	} else if a.cfg.WidgetStyle == config.StylePill && a.pillBrush != 0 {
		if a.pillBorderBrush != 0 {
			gpFillRoundedRect(gfx, a.pillBorderBrush, 0, 0, a.metrics.width, a.metrics.height, a.metrics.cornerRad)
		}
		gpFillRoundedRect(gfx, a.pillBrush, 1, 1, a.metrics.width-2, a.metrics.height-2, a.metrics.cornerRad-1)
	}

	down := a.formatRate(a.currentSample.DownloadBytesPerSec)
	up := a.formatRate(a.currentSample.UploadBytesPerSec)

	a.drawOverlayContent(gfx, up, down)

	// Deleting Graphics commits all GDI+ drawing into the Scan0 DIB buffer before UpdateLayeredWindow.
	_, _, _ = procGdipDeleteGraphics.Call(gfx)

	screenDC, _, _ := procGetDC.Call(0)
	if screenDC == 0 {
		return true
	}
	defer procReleaseDC.Call(0, screenDC)

	ptDst := point{X: x, Y: y}
	winSz := size{Cx: a.metrics.width, Cy: a.metrics.height}
	ptSrc := point{X: 0, Y: 0}
	blend := blendFunction{
		BlendOp:             acSrcOver,
		SourceConstantAlpha: 255,
		AlphaFormat:         acSrcAlpha,
	}

	if updateLayeredWindowCall(a.hwnd, screenDC, &ptDst, &winSz, a.memDC, &ptSrc, 0, &blend, ulwAlpha) {
		return true
	}
	if a.hwnd == 0 {
		return false
	}
	exStyle := getWindowExStyle(a.hwnd)
	if (exStyle & wsExLayered) == 0 {
		setWindowExStyle(a.hwnd, exStyle|wsExLayered)
	}
	return updateLayeredWindowCall(a.hwnd, screenDC, &ptDst, &winSz, a.memDC, &ptSrc, 0, &blend, ulwAlpha)
}

func (a *App) drawOverlayContent(gfx uintptr, up, down network.FormattedSpeed) {
	blockH := a.metrics.rowHeight
	rowGap := a.metrics.rowGap
	if a.metrics.splitUnit {
		blockH += a.metrics.subRowHeight
		rowGap = a.metrics.itemGap
	}

	switch a.cfg.DisplayMode {
	case config.ModeBoth:
		switch {
		case a.metrics.effectiveInline:
			rowY := (a.metrics.height - blockH) / 2
			leftX := a.metrics.padX
			rightX := leftX + a.metrics.itemWidth + a.metrics.inlineGap
			a.drawSpeedItem(gfx, leftX, rowY, true, up)
			a.drawSpeedItem(gfx, rightX, rowY, false, down)
		case a.cfg.Layout == config.LayoutStackedDown:
			totalRowsH := blockH*2 + rowGap
			topY := (a.metrics.height - totalRowsH) / 2
			a.drawSpeedItem(gfx, a.metrics.padX, topY, false, down)
			a.drawSpeedItem(gfx, a.metrics.padX, topY+blockH+rowGap, true, up)
		default: // LayoutStackedUp, LayoutCompact, or vertical taskbar Inline fallback
			totalRowsH := blockH*2 + rowGap
			topY := (a.metrics.height - totalRowsH) / 2
			a.drawSpeedItem(gfx, a.metrics.padX, topY, true, up)
			a.drawSpeedItem(gfx, a.metrics.padX, topY+blockH+rowGap, false, down)
		}
	case config.ModeDownload:
		topY := (a.metrics.height - blockH) / 2
		a.drawSpeedItem(gfx, a.metrics.padX, topY, false, down)
	case config.ModeUpload:
		topY := (a.metrics.height - blockH) / 2
		a.drawSpeedItem(gfx, a.metrics.padX, topY, true, up)
	}
}

func (a *App) directionLabel(isUpload bool) string {
	switch a.cfg.LabelStyle {
	case config.LabelUD:
		if isUpload {
			return "U"
		}
		return "D"
	case config.LabelWords:
		if isUpload {
			return "Up"
		}
		return "Down"
	default:
		return ""
	}
}

func (a *App) drawSpeedItem(gfx uintptr, startX, rowY int32, isUpload bool, speed network.FormattedSpeed) {
	actualValW := float32(0)
	if a.fmtNear != 0 {
		if mw, _ := gpMeasureString(gfx, a.gpFont, a.fmtNear, speed.Value); mw > 0 {
			actualValW = float32(math.Ceil(float64(mw)))
		}
	}

	indX := startX
	if a.metrics.splitUnit {
		valSpan := int32(actualValW)
		if valSpan <= 0 {
			valSpan = a.metrics.valueWidth
		}
		line1W := a.metrics.indicatorW + a.metrics.iconGap + valSpan
		indX = startX + (a.metrics.itemWidth-line1W)/2
	}

	if a.cfg.LabelStyle == config.LabelArrows {
		bmp := a.downBitmap
		trimMeta := cachedArrowTrimMetrics(a.cfg.ArrowStyle, a.metrics.iconSize)
		trimL := trimMeta.downTrimL
		visW := trimMeta.downVisW
		if isUpload {
			bmp = a.upBitmap
			trimL = trimMeta.upTrimL
			visW = trimMeta.upVisW
		}
		if bmp != 0 {
			iconY := rowY + (a.metrics.rowHeight-a.metrics.iconSize)/2
			drawX := indX - trimL + (a.metrics.indicatorW-visW)/2
			_, _, _ = procGdipDrawImageRectI.Call(
				gfx,
				bmp,
				uintptr(drawX),
				uintptr(iconY),
				uintptr(a.metrics.iconSize),
				uintptr(a.metrics.iconSize),
			)
		}
	} else {
		indBrush := a.downBrush
		if isUpload {
			indBrush = a.upBrush
		}
		if indBrush == 0 {
			indBrush = a.textBrush
		}
		if indBrush != 0 {
			label := a.directionLabel(isUpload)
			fmtHandle := a.fmtNear
			if a.cfg.LabelStyle == config.LabelUD {
				fmtHandle = a.fmtCenter
			}
			if fmtHandle != 0 {
				gpDrawString(gfx, a.gpFont, fmtHandle, indBrush, label, gpRectF{
					X: float32(indX), Y: float32(rowY),
					Width: float32(a.metrics.indicatorW), Height: float32(a.metrics.rowHeight),
				})
			}
		}
	}

	valX := float32(indX + a.metrics.indicatorW + a.metrics.iconGap)
	rowF := float32(rowY)
	rowHF := float32(a.metrics.rowHeight)

	valBrush := a.downValBrush
	if isUpload {
		valBrush = a.upValBrush
	}
	if valBrush == 0 {
		valBrush = a.textBrush
	}
	if valBrush == 0 {
		return
	}

	animating := a.valueFadeActive && ((isUpload && a.fadeUpChanged) || (!isUpload && a.fadeDownChanged))
	prevSpeed := a.fadePrevDown
	prevBps := a.fadePrevDownBps
	nextBps := a.fadeNextDownBps
	baseARGB := a.currentColors.DownValueARGB
	if isUpload {
		prevSpeed = a.fadePrevUp
		prevBps = a.fadePrevUpBps
		nextBps = a.fadeNextUpBps
		baseARGB = a.currentColors.UpValueARGB
	}
	if baseARGB == 0 {
		baseARGB = a.currentColors.TextARGB
	}
	ctx := valueTransitionCtx{
		anim:         a.activeValueAnim,
		u:            a.valueFadePos,
		font:         a.gpFont,
		subFont:      a.gpSubFont,
		fmtNear:      a.fmtNear,
		fmtCenter:    a.fmtCenter,
		rowHeight:    a.metrics.rowHeight,
		subRowHeight: a.metrics.subRowHeight,
		itemWidth:    a.metrics.itemWidth,
		valueWidth:   a.metrics.valueWidth,
		unitGap:      a.metrics.unitGap,
		unitWidth:    a.metrics.unitWidth,
		splitUnit:    a.metrics.splitUnit,
		accentARGB: valueAnimFallbackAccent(isUpload, a.isLightTheme, func() uint32 {
			if isUpload {
				return a.currentColors.UpARGB
			}
			return a.currentColors.DownARGB
		}(), baseARGB),
		formatRate: a.formatRate,
	}
	if !animating || a.activeValueAnim == config.ValueAnimOff {
		if a.fmtNear != 0 {
			maxRowW := float32(startX+a.metrics.itemWidth) - valX + 2
			if maxRowW < 4 {
				maxRowW = 4
			}
			gpDrawString(gfx, a.gpFont, a.fmtNear, valBrush, speed.Value, gpRectF{
				X: valX, Y: rowF, Width: maxRowW, Height: rowHF,
			})
		}
		drawUnitOnly(gfx, ctx, startX, valX, rowY, rowF, rowHF, speed.Unit, actualValW, valBrush)
		return
	}
	drawAnimatedSpeedValue(gfx, ctx, startX, valX, rowY, rowF, rowHF, prevSpeed, speed, prevBps, nextBps, baseARGB, valBrush)
}

type valueTransitionCtx struct {
	anim         config.ValueAnimation
	u            float64
	font         uintptr
	subFont      uintptr
	fmtNear      uintptr
	fmtCenter    uintptr
	rowHeight    int32
	subRowHeight int32
	itemWidth    int32
	valueWidth   int32
	unitGap      int32
	unitWidth    int32
	splitUnit    bool
	accentARGB   uint32
	formatRate   func(bps float64) network.FormattedSpeed
	clipRight    int32
}

func drawAnimatedSpeedValue(
	gfx uintptr,
	ctx valueTransitionCtx,
	startX int32, valX float32, rowY int32, rowF, rowHF float32,
	prevSpeed, speed network.FormattedSpeed,
	prevBps, nextBps float64,
	baseARGB uint32, valBrush uintptr,
) {
	if ctx.font == 0 || ctx.fmtNear == 0 || valBrush == 0 {
		return
	}
	drawVal := func(rx float32, ry int32, rf float32, sp network.FormattedSpeed, measW float32, br uintptr, drawUnit bool) {
		maxRowW := float32(startX+ctx.itemWidth) - rx + 2
		if ctx.clipRight > 0 {
			if alt := float32(ctx.clipRight) - rx + 2; alt > maxRowW {
				maxRowW = alt
			}
		}
		if maxRowW < 4 {
			maxRowW = 4
		}
		gpDrawString(gfx, ctx.font, ctx.fmtNear, br, sp.Value, gpRectF{
			X: rx, Y: rf, Width: maxRowW, Height: rowHF,
		})
		if drawUnit {
			drawUnitOnly(gfx, ctx, startX, rx, ry, rf, rowHF, sp.Unit, measW, br)
		}
	}

	if ctx.anim == config.ValueAnimRoll && ctx.formatRate != nil {
		rollSpeed := ctx.formatRate(valueRollRate(prevBps, nextBps, ctx.u))
		actualValW := float32(0)
		if mw, _ := gpMeasureString(gfx, ctx.font, ctx.fmtNear, speed.Value); mw > 0 {
			actualValW = float32(math.Ceil(float64(mw)))
		}
		rollValW := float32(0)
		if mw, _ := gpMeasureString(gfx, ctx.font, ctx.fmtNear, rollSpeed.Value); mw > 0 {
			rollValW = float32(math.Ceil(float64(mw)))
		}
		if rollSpeed.Unit == speed.Unit && math.Abs(float64(rollValW-actualValW)) <= 1.0 {
			drawVal(valX, rowY, rowF, rollSpeed, actualValW, valBrush, true)
		} else {
			drawVal(valX, rowY, rowF, rollSpeed, rollValW, valBrush, true)
		}
		return
	}

	actualValW := float32(0)
	if mw, _ := gpMeasureString(gfx, ctx.font, ctx.fmtNear, speed.Value); mw > 0 {
		actualValW = float32(math.Ceil(float64(mw)))
	}
	prevValW := float32(0)
	if mw, _ := gpMeasureString(gfx, ctx.font, ctx.fmtNear, prevSpeed.Value); mw > 0 {
		prevValW = float32(math.Ceil(float64(mw)))
	}
	sameUnitSpot := prevSpeed.Unit == speed.Unit && math.Abs(float64(prevValW-actualValW)) <= 1.0
	u := clamp01(ctx.u)

	switch ctx.anim {
	case config.ValueAnimWave:
		revealFrac, sheenAlpha := valueWaveRevealFrac(u)
		left := int32(math.Floor(float64(valX)))
		right := startX + ctx.itemWidth
		if ctx.splitUnit {
			left = startX
		} else if sameUnitSpot && actualValW > 0 {
			valRight := left + int32(math.Ceil(float64(actualValW))) + 2
			if valRight > left+2 && valRight < right {
				right = valRight
			}
		}
		span := right - left
		if span < 2 {
			drawVal(valX, rowY, rowF, speed, actualValW, valBrush, true)
			return
		}
		clipBottom := rowY + ctx.rowHeight
		if !sameUnitSpot && ctx.splitUnit {
			clipBottom += ctx.subRowHeight
		}
		revealX := left + int32(math.Round(float64(span)*revealFrac))
		if revealX < right {
			oldClip := rect{Left: revealX, Top: rowY, Right: right, Bottom: clipBottom}
			if !oldClip.Empty() {
				gpSetClipRect(gfx, oldClip)
				oldAlpha := math.Pow(1.0-u, 0.7)
				if oldAlpha > 0.02 {
					if br, err := gpCreateSolidBrush(scaleARGBAlpha(baseARGB, oldAlpha)); err == nil && br != 0 {
						drawVal(valX, rowY, rowF, prevSpeed, prevValW, br, !sameUnitSpot)
						_, _, _ = procGdipDeleteBrush.Call(br)
					}
				}
				gpResetClip(gfx)
			}
		}
		if revealX > left {
			newClip := rect{Left: left, Top: rowY, Right: revealX, Bottom: clipBottom}
			if !newClip.Empty() {
				gpSetClipRect(gfx, newClip)
				drawVal(valX, rowY, rowF, speed, actualValW, valBrush, !sameUnitSpot)
				gpResetClip(gfx)
			}
		}
		if sheenAlpha > 0.02 && revealX > left && revealX < right {
			baseOpacity := float64((baseARGB>>24)&0xFF) / 255.0
			beamAlpha := sheenAlpha * baseOpacity
			if beamAlpha > 0.01 {
				if br, err := gpCreateSolidBrush(scaleARGBAlpha(ctx.accentARGB, beamAlpha)); err == nil && br != 0 {
					totalH := clipBottom - rowY
					beamH := totalH - 4
					if beamH < 6 {
						beamH = totalH
					}
					gpFillRoundedRect(gfx, br, revealX-1, rowY+(totalH-beamH)/2, 2, beamH, 1)
					_, _, _ = procGdipDeleteBrush.Call(br)
				}
			}
		}
		if sameUnitSpot {
			drawUnitOnly(gfx, ctx, startX, valX, rowY, rowF, rowHF, speed.Unit, actualValW, valBrush)
		}

	case config.ValueAnimShutter:
		oldAlpha := math.Pow(1.0-u, 1.5)
		if oldAlpha > 0.01 {
			if br, err := gpCreateSolidBrush(scaleARGBAlpha(baseARGB, oldAlpha)); err == nil && br != 0 {
				drawVal(valX, rowY, rowF, prevSpeed, prevValW, br, !sameUnitSpot)
				_, _, _ = procGdipDeleteBrush.Call(br)
			}
		}
		clipH := ctx.rowHeight
		if !sameUnitSpot && ctx.splitUnit {
			clipH += ctx.subRowHeight
		}
		midY := rowY + clipH/2
		halfH := int32(math.Round(float64(clipH) * 0.5 * valueShutterFrac(u)))
		if halfH >= 1 {
			openClip := rect{Left: startX, Top: midY - halfH, Right: startX + ctx.itemWidth, Bottom: midY + halfH}
			if openClip.Top < rowY {
				openClip.Top = rowY
			}
			if openClip.Bottom > rowY+clipH {
				openClip.Bottom = rowY + clipH
			}
			if !openClip.Empty() {
				gpSetClipRect(gfx, openClip)
				drawVal(valX, rowY, rowF, speed, actualValW, valBrush, !sameUnitSpot)
				gpResetClip(gfx)
			}
		}
		if sameUnitSpot {
			drawUnitOnly(gfx, ctx, startX, valX, rowY, rowF, rowHF, speed.Unit, actualValW, valBrush)
		}

	case config.ValueAnimCascade:
		newRunes := []rune(speed.Value)
		prevRunes := []rune(prevSpeed.Value)
		maxLen := len(newRunes)
		if len(prevRunes) > maxLen {
			maxLen = len(prevRunes)
		}
		if maxLen == 0 {
			drawVal(valX, rowY, rowF, speed, actualValW, valBrush, true)
			return
		}
		clipRect := rect{Left: startX, Top: rowY, Right: startX + ctx.itemWidth, Bottom: rowY + ctx.rowHeight}
		if !clipRect.Empty() {
			gpSetClipRect(gfx, clipRect)
		}
		slideAmp := float32(ctx.rowHeight) * 0.45
		staggerStep := 0.08
		if maxLen > 5 {
			staggerStep = 0.05
		}
		maxW := float32(startX+ctx.itemWidth) - valX + 2
		if maxW < 8 {
			maxW = 8
		}
		measurePrefix := func(rs []rune, end int) float32 {
			if end <= 0 {
				return 0
			}
			mw, _ := gpMeasureString(gfx, ctx.font, ctx.fmtNear, string(rs[:end]))
			return mw
		}
		for i := 0; i < maxLen; i++ {
			hasNew := i < len(newRunes)
			hasOld := i < len(prevRunes)
			if hasNew && hasOld && prevRunes[i] == newRunes[i] {
				px := valX + measurePrefix(newRunes, i)
				charW := maxW
				if d := (valX + measurePrefix(newRunes, i+1)) - px + 4; d > 4 && d < charW {
					charW = d
				}
				gpDrawString(gfx, ctx.font, ctx.fmtNear, valBrush, string(newRunes[i]), gpRectF{
					X: px, Y: rowF, Width: charW, Height: rowHF,
				})
				continue
			}
			localU := clamp01((u - float64(i)*staggerStep) / 0.52)
			ease := 1.0 - math.Pow(1.0-localU, 3)
			if hasOld {
				outA := math.Pow(1.0-localU, 1.4)
				if outA > 0.01 {
					oldX := valX + measurePrefix(prevRunes, i)
					oldY := rowF - slideAmp*float32(ease)
					if br, err := gpCreateSolidBrush(scaleARGBAlpha(baseARGB, outA)); err == nil && br != 0 {
						gpDrawString(gfx, ctx.font, ctx.fmtNear, br, string(prevRunes[i]), gpRectF{
							X: oldX, Y: oldY, Width: maxW, Height: rowHF,
						})
						_, _, _ = procGdipDeleteBrush.Call(br)
					}
				}
			}
			if hasNew {
				inA := 1.0 - math.Pow(1.0-localU, 2.0)
				if inA > 0.01 {
					px := valX + measurePrefix(newRunes, i)
					charW := maxW
					if d := (valX + measurePrefix(newRunes, i+1)) - px + 4; d > 4 && d < charW {
						charW = d
					}
					newY := rowF + slideAmp*float32(1.0-ease)
					if br, err := gpCreateSolidBrush(scaleARGBAlpha(baseARGB, inA)); err == nil && br != 0 {
						gpDrawString(gfx, ctx.font, ctx.fmtNear, br, string(newRunes[i]), gpRectF{
							X: px, Y: newY, Width: charW, Height: rowHF,
						})
						_, _, _ = procGdipDeleteBrush.Call(br)
					}
				}
			}
		}
		if !clipRect.Empty() {
			gpResetClip(gfx)
		}
		if sameUnitSpot {
			drawUnitOnly(gfx, ctx, startX, valX, rowY, rowF, rowHF, speed.Unit, actualValW, valBrush)
		} else {
			outA, inA := valueFadeAlphas(u)
			if outA > 0.01 {
				if br, err := gpCreateSolidBrush(scaleARGBAlpha(baseARGB, outA)); err == nil && br != 0 {
					drawUnitOnly(gfx, ctx, startX, valX, rowY, rowF, rowHF, prevSpeed.Unit, prevValW, br)
					_, _, _ = procGdipDeleteBrush.Call(br)
				}
			}
			if inA > 0.01 {
				if br, err := gpCreateSolidBrush(scaleARGBAlpha(baseARGB, inA)); err == nil && br != 0 {
					drawUnitOnly(gfx, ctx, startX, valX, rowY, rowF, rowHF, speed.Unit, actualValW, br)
					_, _, _ = procGdipDeleteBrush.Call(br)
				}
			}
		}

	case config.ValueAnimGlow:
		glowARGB := valueGlowColor(baseARGB, ctx.accentARGB, u)
		outA, inA := valueFadeAlphas(u)
		if outA > 0.008 {
			if br, err := gpCreateSolidBrush(scaleARGBAlpha(glowARGB, outA)); err == nil && br != 0 {
				drawVal(valX, rowY, rowF, prevSpeed, prevValW, br, !sameUnitSpot)
				_, _, _ = procGdipDeleteBrush.Call(br)
			}
		}
		if inA > 0.008 {
			if br, err := gpCreateSolidBrush(scaleARGBAlpha(glowARGB, inA)); err == nil && br != 0 {
				drawVal(valX, rowY, rowF, speed, actualValW, br, !sameUnitSpot)
				_, _, _ = procGdipDeleteBrush.Call(br)
			}
		}
		if sameUnitSpot {
			if br, err := gpCreateSolidBrush(glowARGB); err == nil && br != 0 {
				drawUnitOnly(gfx, ctx, startX, valX, rowY, rowF, rowHF, speed.Unit, actualValW, br)
				_, _, _ = procGdipDeleteBrush.Call(br)
			} else {
				drawUnitOnly(gfx, ctx, startX, valX, rowY, rowF, rowHF, speed.Unit, actualValW, valBrush)
			}
		}

	case config.ValueAnimScramble:
		curSpeed := network.FormattedSpeed{
			Value: valueScrambleText(prevSpeed.Value, speed.Value, u),
			Unit:  speed.Unit,
		}
		curValW := actualValW
		if !sameUnitSpot {
			if mw, _ := gpMeasureString(gfx, ctx.font, ctx.fmtNear, curSpeed.Value); mw > 0 {
				curValW = float32(math.Ceil(float64(mw)))
			}
		}
		drawVal(valX, rowY, rowF, curSpeed, curValW, valBrush, sameUnitSpot)
		if !sameUnitSpot {
			outA, inA := valueFadeAlphas(u)
			if outA > 0.01 {
				if br, err := gpCreateSolidBrush(scaleARGBAlpha(baseARGB, outA)); err == nil && br != 0 {
					drawUnitOnly(gfx, ctx, startX, valX, rowY, rowF, rowHF, prevSpeed.Unit, prevValW, br)
					_, _, _ = procGdipDeleteBrush.Call(br)
				}
			}
			if inA > 0.01 {
				if br, err := gpCreateSolidBrush(scaleARGBAlpha(baseARGB, inA)); err == nil && br != 0 {
					drawUnitOnly(gfx, ctx, startX, valX, rowY, rowF, rowHF, speed.Unit, actualValW, br)
					_, _, _ = procGdipDeleteBrush.Call(br)
				}
			}
		}

	case config.ValueAnimSlideUp, config.ValueAnimSlideDown, config.ValueAnimSmart:
		slideDist := float32(ctx.rowHeight) * 0.72
		oldY, newY, outAlpha, inAlpha := valueAnimSlideOffsets(ctx.anim, prevBps, nextBps, u, slideDist)
		clipBottom := rowY + ctx.rowHeight
		if !sameUnitSpot && ctx.splitUnit {
			clipBottom += ctx.subRowHeight
		}
		slideClip := rect{Left: startX, Top: rowY, Right: startX + ctx.itemWidth, Bottom: clipBottom}
		if !slideClip.Empty() {
			gpSetClipRect(gfx, slideClip)
		}
		if outAlpha > 0.008 {
			if br, err := gpCreateSolidBrush(scaleARGBAlpha(baseARGB, outAlpha)); err == nil && br != 0 {
				drawVal(valX, rowY+int32(math.Round(float64(oldY))), rowF+oldY, prevSpeed, prevValW, br, !sameUnitSpot)
				_, _, _ = procGdipDeleteBrush.Call(br)
			}
		}
		if inAlpha > 0.008 {
			if br, err := gpCreateSolidBrush(scaleARGBAlpha(baseARGB, inAlpha)); err == nil && br != 0 {
				drawVal(valX, rowY+int32(math.Round(float64(newY))), rowF+newY, speed, actualValW, br, !sameUnitSpot)
				_, _, _ = procGdipDeleteBrush.Call(br)
			}
		}
		if !slideClip.Empty() {
			gpResetClip(gfx)
		}
		if sameUnitSpot {
			drawUnitOnly(gfx, ctx, startX, valX, rowY, rowF, rowHF, speed.Unit, actualValW, valBrush)
		}

	default: // config.ValueAnimFade
		outAlpha, inAlpha := valueFadeAlphas(u)
		if outAlpha > 0.008 {
			if br, err := gpCreateSolidBrush(scaleARGBAlpha(baseARGB, outAlpha)); err == nil && br != 0 {
				drawVal(valX, rowY, rowF, prevSpeed, prevValW, br, !sameUnitSpot)
				_, _, _ = procGdipDeleteBrush.Call(br)
			}
		}
		if inAlpha > 0.008 {
			if br, err := gpCreateSolidBrush(scaleARGBAlpha(baseARGB, inAlpha)); err == nil && br != 0 {
				drawVal(valX, rowY, rowF, speed, actualValW, br, !sameUnitSpot)
				_, _, _ = procGdipDeleteBrush.Call(br)
			}
		}
		if sameUnitSpot {
			drawUnitOnly(gfx, ctx, startX, valX, rowY, rowF, rowHF, speed.Unit, actualValW, valBrush)
		}
	}
}

func drawUnitOnly(
	gfx uintptr, ctx valueTransitionCtx,
	startX int32, valX float32, rowY int32, rowF, rowHF float32,
	unit string, measuredValW float32, valBrush uintptr,
) {
	if ctx.splitUnit {
		unitFont := ctx.subFont
		if unitFont == 0 {
			unitFont = ctx.font
		}
		if ctx.fmtCenter != 0 {
			gpDrawString(gfx, unitFont, ctx.fmtCenter, valBrush, unit, gpRectF{
				X:      float32(startX),
				Y:      float32(rowY + ctx.rowHeight),
				Width:  float32(ctx.itemWidth),
				Height: float32(ctx.subRowHeight),
			})
		}
		return
	}
	if ctx.fmtNear == 0 {
		return
	}
	if measuredValW <= 0 {
		measuredValW = float32(ctx.valueWidth)
	}
	unitX := valX + measuredValW + float32(ctx.unitGap)
	unitW := float32(startX+ctx.itemWidth) - unitX + 2
	if unitW < 4 {
		unitW = float32(ctx.unitWidth)
	}
	gpDrawString(gfx, ctx.font, ctx.fmtNear, valBrush, unit, gpRectF{
		X: unitX, Y: rowF, Width: unitW, Height: rowHF,
	})
}

func valueAnimFallbackAccent(isUpload, isLight bool, accent, baseARGB uint32) uint32 {
	if accent == 0 || (accent&0x00FFFFFF) == (baseARGB&0x00FFFFFF) {
		if isLight {
			if isUpload {
				return 0xFF4D7C0F
			}
			return 0xFF0E7490
		}
		if isUpload {
			return 0xFFA3E635
		}
		return 0xFF22D3EE
	}
	return accent
}

func (a *App) openContextMenu() {
	if a.tray == nil {
		return
	}
	a.hideOverlayTooltip()
	a.menuOpen = true
	cmd, adapterChoices := a.tray.ShowContextMenuWithAdapters(a.cfg, a.cfg.StartWithWindows)
	a.menuOpen = false
	if a.isHovered && a.hwnd != 0 {
		var pt point
		_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
		if r, ok := getWindowRect(a.hwnd); !ok || !r.Contains(pt.X, pt.Y) {
			a.isHovered = false
			a.trackingLeave = false
			a.paintLayered()
		}
	}

	next := a.cfg
	switch cmd {
	case cmdOpenWindow:
		if a.settings != nil {
			a.settings.ShowHome()
		}
		return
	case cmdRunSpeedTest:
		a.OpenSettingsWindow(true)
		return
	case cmdCustomizeWidget:
		if a.settings != nil {
			a.settings.ShowCustomize()
		}
		return
	case cmdOpenPosition:
		if a.settings != nil {
			a.settings.ShowPosition()
		}
		return
	case cmdOpenAbout:
		if a.settings != nil {
			a.settings.ShowAbout()
		}
		return
	case cmdPosTray:
		if next.WidgetPosition == config.PositionCustom {
			next.PositionOffsetX = 0
		}
		next.WidgetPosition = config.PositionNearTray
	case cmdPosLeft:
		if next.WidgetPosition == config.PositionCustom {
			next.PositionOffsetX = 0
		}
		next.WidgetPosition = config.PositionLeft
	case cmdPosCustom:
		if next.WidgetPosition != config.PositionCustom {
			if a.hasLastCustomOffset {
				next.PositionOffsetX = config.ClampPositionOffsetX(a.lastCustomOffset)
			} else {
				next.PositionOffsetX = a.captureCurrentCustomOffset()
			}
		}
		next.WidgetPosition = config.PositionCustom
		a.lastCustomOffset = next.PositionOffsetX
		a.hasLastCustomOffset = true
	case cmdLockPosition:
		next.LockPosition = !next.LockPosition
	case cmdPosResetOffset:
		if !confirmActionNative(a.hostHWND, "Reset Position Settings?", "Widget placement, offset, saved custom position, and drag lock will return to defaults.") {
			return
		}
		next = resetPositionDefaults(next)
		a.hasLastCustomOffset = false
		a.lastCustomOffset = 0
	case cmdShowBoth:
		next.DisplayMode = config.ModeBoth
	case cmdDownloadOnly:
		next.DisplayMode = config.ModeDownload
	case cmdUploadOnly:
		next.DisplayMode = config.ModeUpload
	case cmdHideSpeed:
		next.DisplayMode = config.ModeHide
	case cmdUnitBytes:
		next.SpeedUnit = config.UnitBytes
	case cmdUnitBits:
		next.SpeedUnit = config.UnitBits
	case cmdScaleAuto:
		next.SpeedScale = config.ScaleAuto
	case cmdScaleKilo:
		next.SpeedScale = config.ScaleKilo
	case cmdScaleMega:
		next.SpeedScale = config.ScaleMega
	case cmdScaleGiga:
		next.SpeedScale = config.ScaleGiga
	case cmdDecAuto:
		next.SpeedDecimals = config.DecimalsAuto
	case cmdDec0:
		next.SpeedDecimals = config.Decimals0
	case cmdDec1:
		next.SpeedDecimals = config.Decimals1
	case cmdDec2:
		next.SpeedDecimals = config.Decimals2
	case cmdRefresh1s:
		next.SampleRateSec = 1
	case cmdRefresh2s:
		next.SampleRateSec = 2
	case cmdRefresh3s:
		next.SampleRateSec = 3
	case cmdRefresh5s:
		next.SampleRateSec = 5
	case cmdArrowClassic:
		next.LabelStyle = config.LabelArrows
		next.ArrowStyle = config.ArrowClassic
	case cmdArrowCaret:
		next.LabelStyle = config.LabelArrows
		next.ArrowStyle = config.ArrowCaret
	case cmdArrowTriangle:
		next.LabelStyle = config.LabelArrows
		next.ArrowStyle = config.ArrowTriangle
	case cmdArrowFatFill:
		next.LabelStyle = config.LabelArrows
		next.ArrowStyle = config.ArrowFatFill
	case cmdLabelUD:
		next.LabelStyle = config.LabelUD
	case cmdLabelWords:
		next.LabelStyle = config.LabelWords
	case cmdLayoutStackU:
		next.Layout = config.LayoutStackedUp
	case cmdLayoutStackD:
		next.Layout = config.LayoutStackedDown
	case cmdLayoutInline:
		next.Layout = config.LayoutInline
	case cmdLayoutComp:
		next.Layout = config.LayoutCompact
	case cmdThemeSystem:
		next.Theme = config.ThemeSystem
	case cmdThemeDark:
		next.Theme = config.ThemeDark
	case cmdThemeLight:
		next.Theme = config.ThemeLight
	case cmdToggleHistory:
		if next.HistoryEnabled && a.history != nil {
			_ = a.history.Flush()
		}
		next.HistoryEnabled = !next.HistoryEnabled
	case cmdToggleTrayIcon:
		if next.DisplayMode == config.ModeHide {
			next.HideTrayIcon = false
		} else {
			next.HideTrayIcon = !next.HideTrayIcon
		}
	case cmdAutoStart:
		next.StartWithWindows = !a.cfg.StartWithWindows
	case cmdExit:
		target := a.hostHWND
		if target == 0 {
			target = a.hwnd
		}
		_, _, _ = procPostMessageW.Call(target, wmClose, 0, 0)
		return
	default:
		if cmd >= cmdAdapterBase && cmd <= cmdAdapterMax {
			idx := int(cmd - cmdAdapterBase)
			if idx >= 0 && idx < len(adapterChoices) {
				chosen := adapterChoices[idx]
				guid := config.NormalizeAdapterGUID(chosen.GUID)
				next.NetworkAdapter = guid
				if guid == "" {
					next.NetworkAdapterName = ""
				} else {
					next.NetworkAdapterName = config.NormalizeAdapterName(chosen.DisplayName())
				}
			} else {
				return
			}
		} else {
			return
		}
	}

	a.ApplyConfig(next)
}

// ApplyConfig persists updated user preferences and refreshes the taskbar overlay, tray tooltip, and settings UI.
func (a *App) ApplyConfig(next config.Config) {
	a.applyConfig(next, true)
}

// ApplyConfigPreview applies visual preferences live (e.g., while scrubbing sliders) without writing disk on every frame.
func (a *App) ApplyConfigPreview(next config.Config) {
	a.applyConfig(next, false)
}

func (a *App) applyConfig(next config.Config, save bool) {
	if !config.ValidDisplayMode(next.DisplayMode) {
		next.DisplayMode = a.cfg.DisplayMode
	}
	if !config.ValidSpeedUnit(next.SpeedUnit) {
		next.SpeedUnit = a.cfg.SpeedUnit
	}
	if !config.ValidSpeedScale(next.SpeedScale) {
		next.SpeedScale = a.cfg.SpeedScale
	}
	if !config.ValidSpeedDecimals(next.SpeedDecimals) {
		next.SpeedDecimals = a.cfg.SpeedDecimals
	}
	if !config.ValidLabelStyle(next.LabelStyle) {
		next.LabelStyle = a.cfg.LabelStyle
	}
	if !config.ValidArrowStyle(next.ArrowStyle) {
		next.ArrowStyle = a.cfg.ArrowStyle
	}
	if !config.ValidLayout(next.Layout) {
		next.Layout = a.cfg.Layout
	}
	if !config.ValidThemeMode(next.Theme) {
		next.Theme = a.cfg.Theme
	}
	if !config.ValidWidgetPosition(next.WidgetPosition) {
		next.WidgetPosition = a.cfg.WidgetPosition
	}
	if !config.ValidFontWeight(next.FontWeight) {
		next.FontWeight = a.cfg.FontWeight
	}
	if !config.ValidWidgetPadding(next.WidgetPadding) {
		next.WidgetPadding = a.cfg.WidgetPadding
	}
	if !config.ValidWidgetStyle(next.WidgetStyle) {
		next.WidgetStyle = a.cfg.WidgetStyle
	}
	if !config.ValidWidgetColor(next.WidgetColor) {
		next.WidgetColor = a.cfg.WidgetColor
	}
	if !config.ValidColorTarget(next.ColorTarget) {
		next.ColorTarget = a.cfg.ColorTarget
	}
	next.PositionOffsetX = config.ClampPositionOffsetX(next.PositionOffsetX)
	next.FontSize = config.NormalizeFontSize(next.FontSize)
	next.FontFamily = config.NormalizeFontFamily(next.FontFamily)
	next.ItemSpacing = config.NormalizeSpacing(next.ItemSpacing, config.MaxItemSpacing)
	next.LabelGap = config.NormalizeSpacing(next.LabelGap, config.MaxLabelGap)
	next.WidgetOpacity = config.NormalizeWidgetOpacity(next.WidgetOpacity)
	next.DownloadColor = config.NormalizeColorValue(next.DownloadColor)
	next.UploadColor = config.NormalizeColorValue(next.UploadColor)
	next = config.Normalize(next)
	if next == a.cfg {
		if save && a.dirtyConfig {
			if a.cfgPath != "" {
				_ = config.SaveTo(a.cfgPath, a.cfg)
			} else {
				_ = config.Save(a.cfg)
			}
			a.dirtyConfig = false
		}
		return
	}

	if next.StartWithWindows != a.cfg.StartWithWindows {
		if err := config.SetAutoStart(next.StartWithWindows); err != nil {
			if actual, qErr := config.IsAutoStartEnabled(); qErr == nil {
				next.StartWithWindows = actual
			} else {
				next.StartWithWindows = a.cfg.StartWithWindows
			}
		}
		if next == a.cfg {
			return
		}
	}

	wasHidden := a.cfg.DisplayMode == config.ModeHide
	adapterChanged := next.NetworkAdapter != a.cfg.NetworkAdapter
	sampleRateChanged := next.SampleRateSec != a.cfg.SampleRateSec
	a.cfg = next
	a.historyEnabledAtomic.Store(a.cfg.HistoryEnabled)
	if save {
		if a.cfgPath != "" {
			_ = config.SaveTo(a.cfgPath, a.cfg)
		} else {
			_ = config.Save(a.cfg)
		}
		a.dirtyConfig = false
	} else {
		a.dirtyConfig = true
	}

	if adapterChanged && a.monitor != nil {
		a.monitor.SetTargetAdapter(a.cfg.NetworkAdapter)
		if a.cfg.DisplayMode != config.ModeHide {
			if s, err := a.monitor.Sample(); err == nil {
				a.currentSample = s
			} else {
				a.currentSample = network.SpeedSample{Timestamp: time.Now()}
			}
		} else {
			a.currentSample = network.SpeedSample{Timestamp: time.Now()}
		}
	} else if wasHidden && a.cfg.DisplayMode != config.ModeHide {
		a.monitor.Reset()
		if s, err := a.monitor.Sample(); err == nil {
			a.currentSample = s
		} else {
			a.currentSample = network.SpeedSample{Timestamp: time.Now()}
		}
	}
	a.stopValueFade()
	a.syncDisplayedBaseline()
	if sampleRateChanged && a.hostHWND != 0 {
		_, _, _ = procSetTimer.Call(a.hostHWND, timerSampleID, uintptr(a.sampleIntervalMs()), 0)
	}

	if a.hostHWND == 0 && a.hwnd == 0 {
		if a.settings != nil {
			a.settings.RefreshAppearance()
		}
		return
	}

	colors := a.resolvedOverlayColors()
	if colors.TextARGB == 0 {
		hc, _, _ := DetectHighContrast()
		colors = ApplyWidgetAppearanceColorsEx(
			ColorsForTheme(a.isLightTheme),
			a.cfg.WidgetStyle,
			a.cfg.WidgetColor,
			a.cfg.DownloadColor,
			a.cfg.UploadColor,
			a.cfg.ColorTarget,
			a.cfg.WidgetOpacity,
			hc,
		)
	}
	a.rebuildDrawingResourcesWithColors(a.currentDPI, colors, a.lastTaskbarWidth, a.lastTaskbarHeight)
	a.hasPos = false
	if a.tray != nil {
		if a.cfg.HideTrayIcon {
			a.tray.HideIcon()
		} else {
			_ = a.tray.SyncIcon(a.currentDPI, colors, false)
		}
	}
	if a.cfg.DisplayMode == config.ModeHide {
		globalTrayProbe.Stop()
	} else if wasHidden {
		a.triggerUIATrayProbe(0)
	}
	a.updateTrayTooltip()
	a.renderAndPosition()
	a.syncTooltipOnTick()

	if a.settings != nil {
		a.settings.RefreshAppearance()
	}
}

// ActivateExistingInstance signals an already-running WhatsMySpeed instance to show and focus its dashboard window.
func ActivateExistingInstance() bool {
	for attempt := 0; attempt < 10; attempt++ {
		hwnd := findWindow(hostClassName)
		if hwnd != 0 {
			if pid := getWindowProcessID(hwnd); pid != 0 {
				_, _, _ = procAllowSetForegroundWindow.Call(uintptr(pid))
			}
			_, _, _ = procPostMessageW.Call(hwnd, wmShowDashboard, 0, 0)
			return true
		}
		time.Sleep(50 * time.Millisecond)
	}
	return false
}

// OpenSettingsWindow opens and focuses the WhatsMySpeed settings and speedtest window.
func (a *App) OpenSettingsWindow(startSpeedTest bool) {
	if a.settings == nil {
		return
	}
	a.settings.Show(startSpeedTest)
}

func (a *App) releaseDIB() {
	if a.gpBitmap != 0 {
		_, _, _ = procGdipDisposeImage.Call(a.gpBitmap)
		a.gpBitmap = 0
	}
	if a.memDC != 0 {
		if a.oldBitmap != 0 {
			_, _, _ = procSelectObject.Call(a.memDC, a.oldBitmap)
			a.oldBitmap = 0
		}
		_, _, _ = procDeleteDC.Call(a.memDC)
		a.memDC = 0
	}
	if a.hBitmap != 0 {
		_, _, _ = procDeleteObject.Call(a.hBitmap)
		a.hBitmap = 0
	}
	a.pBits = nil
	a.dibW = 0
	a.dibH = 0
}

func (a *App) releaseRenderResources() {
	a.releaseDIB()
	if a.gpFont != 0 {
		_, _, _ = procGdipDeleteFont.Call(a.gpFont)
		a.gpFont = 0
	}
	if a.gpSubFont != 0 {
		_, _, _ = procGdipDeleteFont.Call(a.gpSubFont)
		a.gpSubFont = 0
	}
	if a.fmtNear != 0 {
		_, _, _ = procGdipDeleteStringFormat.Call(a.fmtNear)
		a.fmtNear = 0
	}
	if a.fmtCenter != 0 {
		_, _, _ = procGdipDeleteStringFormat.Call(a.fmtCenter)
		a.fmtCenter = 0
	}
	if a.textBrush != 0 {
		_, _, _ = procGdipDeleteBrush.Call(a.textBrush)
		a.textBrush = 0
	}
	if a.downValBrush != 0 {
		_, _, _ = procGdipDeleteBrush.Call(a.downValBrush)
		a.downValBrush = 0
	}
	if a.upValBrush != 0 {
		_, _, _ = procGdipDeleteBrush.Call(a.upValBrush)
		a.upValBrush = 0
	}
	if a.downBrush != 0 {
		_, _, _ = procGdipDeleteBrush.Call(a.downBrush)
		a.downBrush = 0
	}
	if a.upBrush != 0 {
		_, _, _ = procGdipDeleteBrush.Call(a.upBrush)
		a.upBrush = 0
	}
	if a.hoverBrush != 0 {
		_, _, _ = procGdipDeleteBrush.Call(a.hoverBrush)
		a.hoverBrush = 0
	}
	if a.pillBrush != 0 {
		_, _, _ = procGdipDeleteBrush.Call(a.pillBrush)
		a.pillBrush = 0
	}
	if a.pillBorderBrush != 0 {
		_, _, _ = procGdipDeleteBrush.Call(a.pillBorderBrush)
		a.pillBorderBrush = 0
	}
	if a.upBitmap != 0 {
		_, _, _ = procGdipDisposeImage.Call(a.upBitmap)
		a.upBitmap = 0
	}
	if a.downBitmap != 0 {
		_, _, _ = procGdipDisposeImage.Call(a.downBitmap)
		a.downBitmap = 0
	}
	a.upBuf = nil
	a.downBuf = nil
}

func (a *App) cleanupResources() {
	a.stopValueFade()
	if a.history != nil {
		_ = a.history.Flush()
	}
	a.hideOverlayTooltip()
	if a.tooltip != nil {
		a.tooltip.Destroy()
		a.tooltip = nil
	}
	a.releaseRenderResources()
}
