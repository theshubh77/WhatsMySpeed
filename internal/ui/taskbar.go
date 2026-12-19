package ui

import (
	"unsafe"

	"github.com/WhatsMySpeed/WhatsMySpeed/internal/config"
	"golang.org/x/sys/windows"
)

// TaskbarInfo describes the current Windows taskbar, system tray, and third-party widget geometry.
type TaskbarInfo struct {
	Valid              bool
	TaskbarHWND        uintptr
	TaskbarRect        rect
	TrayRect           rect
	ThirdPartyWidgets  []rect
	MonitorRect        rect
	DPI                uint32
	RTL                bool
	AutoHide           bool
	TaskbarHidden      bool
	FullscreenBlocking bool
}

func findWindow(className string) uintptr {
	u16, err := windows.UTF16PtrFromString(className)
	if err != nil {
		return 0
	}
	hwnd, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(u16)), 0)
	return hwnd
}

func findWindowEx(parent, childAfter uintptr, className string) uintptr {
	u16, err := windows.UTF16PtrFromString(className)
	if err != nil {
		return 0
	}
	hwnd, _, _ := procFindWindowExW.Call(parent, childAfter, uintptr(unsafe.Pointer(u16)), 0)
	return hwnd
}

func getWindowRect(hwnd uintptr) (rect, bool) {
	var r rect
	if hwnd == 0 {
		return r, false
	}
	ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r, ok != 0
}

func getWindowClassName(hwnd uintptr) string {
	if hwnd == 0 {
		return ""
	}
	var buf [128]uint16
	n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

func isWindowCloaked(hwnd uintptr) bool {
	if hwnd == 0 || procDwmGetWindowAttribute.Find() != nil {
		return false
	}
	var cloaked uint32
	hr, _, _ := procDwmGetWindowAttribute.Call(
		hwnd,
		dwmwaCloaked,
		uintptr(unsafe.Pointer(&cloaked)),
		unsafe.Sizeof(cloaked),
	)
	return hr == 0 && cloaked != 0
}

func isTaskbarAutoHide() bool {
	var abd appBarData
	abd.CbSize = uint32(unsafe.Sizeof(abd))
	state, _, _ := procSHAppBarMessage.Call(abmGetState, uintptr(unsafe.Pointer(&abd)))
	return (state & absAutohide) != 0
}

func isFullscreenWindowOnMonitor(hMon uintptr, monRect rect, taskbarHWND uintptr) bool {
	if hMon == 0 || monRect.Empty() {
		return false
	}
	fg, _, _ := procGetForegroundWindow.Call()
	if fg == 0 || fg == taskbarHWND {
		return false
	}
	if vis, _, _ := procIsWindowVisible.Call(fg); vis == 0 {
		return false
	}
	if iconic, _, _ := procIsIconic.Call(fg); iconic != 0 {
		return false
	}
	if isWindowCloaked(fg) {
		return false
	}

	pid := getWindowProcessID(fg)
	if pid != 0 && pid == windows.GetCurrentProcessId() {
		return false
	}

	cls := getWindowClassName(fg)
	exe := getProcessExeName(pid)
	if isShellOrFlyoutWindow(cls, exe) {
		return false
	}
	if (getWindowExStyle(fg) & wsExTransparent) != 0 {
		return false
	}

	fgMon, _, _ := procMonitorFromWindow.Call(fg, monitorDefaultToNearest)
	if fgMon != hMon {
		return false
	}

	quns, hasQuns := queryUserNotificationState()
	if hasQuns && (quns == qunsRunningD3DFullScreen || quns == qunsPresentationMode) {
		return true
	}

	fgRect, ok := getWindowVisibleBounds(fg)
	if !ok {
		return false
	}
	if fgRect.Left > monRect.Left || fgRect.Top > monRect.Top ||
		fgRect.Right < monRect.Right || fgRect.Bottom < monRect.Bottom {
		return false
	}
	// If Windows keeps Shell_TrayWnd above fg in Z-order (e.g. third-party desktop widgets),
	// the taskbar is not actually covered by a fullscreen window.
	if taskbarHWND != 0 && isWindowAbove(taskbarHWND, fg) {
		return false
	}

	style := getWindowStyle(fg)
	if (style & wsCaption) == wsCaption {
		return hasQuns && quns == qunsBusy
	}
	return true
}

func findChildWindow(parent, childAfter uintptr) uintptr {
	hwnd, _, _ := procFindWindowExW.Call(parent, childAfter, 0, 0)
	return hwnd
}

func findPrimaryTaskbarWindow() uintptr {
	var firstMatch, explorerMatch uintptr
	cur := uintptr(0)
	for i := 0; i < 32; i++ {
		cur = findWindowEx(0, cur, "Shell_TrayWnd")
		if cur == 0 {
			break
		}
		if firstMatch == 0 {
			firstMatch = cur
		}
		if getProcessExeName(getWindowProcessID(cur)) == "explorer.exe" {
			if explorerMatch == 0 {
				explorerMatch = cur
			}
			if isWindowActuallyVisible(cur) {
				return cur
			}
		}
	}
	if explorerMatch != 0 {
		return explorerMatch
	}
	if firstMatch != 0 {
		return firstMatch
	}
	return findWindow("Shell_TrayWnd")
}

func isWin32TrayDescendant(cls string, r, tb rect, dpi uint32, isRTL bool) bool {
	if r.Empty() || tb.Empty() {
		return false
	}
	if r.Right <= tb.Left || r.Left >= tb.Right || r.Bottom <= tb.Top || r.Top >= tb.Bottom {
		return false
	}

	isVertical := tb.Height() > tb.Width()
	if !isVertical {
		if r.Width() >= (tb.Width()*3)/4 {
			return false
		}
		if isRTL {
			if r.Right >= tb.Right {
				return false
			}
		} else if r.Left <= tb.Left {
			return false
		}
		switch cls {
		case "TrayNotifyWnd",
			"TrayInputIndicatorWClass",
			"TrayClockWClass",
			"TrayButton",
			"TrayShowDesktopButtonWClass",
			"SystemTray_Main":
			return true
		case "DynamicContent1",
			"DynamicContent2",
			"DynamicContent3":
			// Windows 10 News and interests taskbar button sits adjacent to TrayNotifyWnd on the tray half.
			if isRTL {
				return r.Right <= tb.Left+tb.Width()/2
			}
			return r.Left >= tb.Left+tb.Width()/2
		case "ToolbarWindow32",
			"Windows.UI.Composition.DesktopWindowContentBridge",
			"Windows.UI.Input.InputSite.WindowClass":
			if isRTL {
				return r.Right <= tb.Left+tb.Width()/2 && r.Left <= tb.Left+scaleDPIInt(420, dpi)
			}
			return r.Left >= tb.Left+tb.Width()/2 && r.Right >= tb.Right-scaleDPIInt(420, dpi)
		default:
			return false
		}
	}

	if r.Top <= tb.Top || r.Height() >= (tb.Height()*3)/4 {
		return false
	}
	switch cls {
	case "TrayNotifyWnd",
		"TrayInputIndicatorWClass",
		"TrayClockWClass",
		"TrayButton",
		"TrayShowDesktopButtonWClass",
		"SystemTray_Main":
		return true
	case "DynamicContent1",
		"DynamicContent2",
		"DynamicContent3":
		return r.Top >= tb.Top+tb.Height()/2
	case "ToolbarWindow32",
		"Windows.UI.Composition.DesktopWindowContentBridge",
		"Windows.UI.Input.InputSite.WindowClass":
		return r.Top >= tb.Top+tb.Height()/2 && r.Bottom >= tb.Bottom-scaleDPIInt(420, dpi)
	default:
		return false
	}
}

func isContainerOrChromeChildClass(cls string) bool {
	switch cls {
	case "ReBarWindow32",
		"MSTaskSwWClass",
		"MSTaskListWClass",
		"Start",
		"WorkerW",
		"Address Band Root",
		"tooltips_class32",
		"SysShadow",
		"IME",
		"MSCTFIME UI":
		return true
	default:
		return false
	}
}

func isCompactTaskbarWidgetRect(r, tb rect, dpi uint32) bool {
	if r.Empty() || tb.Empty() {
		return false
	}
	tol := scaleDPIInt(6, dpi)
	minDim := scaleDPIInt(12, dpi)
	maxSpan := scaleDPIInt(380, dpi)

	if tb.Width() >= tb.Height() {
		limitW := tb.Width() / 3
		if maxSpan < limitW && maxSpan > 0 {
			limitW = maxSpan
		}
		return r.Width() >= minDim && r.Width() <= limitW &&
			r.Height() >= minDim && r.Height() <= tb.Height()+tol*2 &&
			r.Top >= tb.Top-tol && r.Bottom <= tb.Bottom+tol &&
			r.Right > tb.Left && r.Left < tb.Right
	}

	limitH := tb.Height() / 3
	if maxSpan < limitH && maxSpan > 0 {
		limitH = maxSpan
	}
	return r.Height() >= minDim && r.Height() <= limitH &&
		r.Width() >= minDim && r.Width() <= tb.Width()+tol*2 &&
		r.Left >= tb.Left-tol && r.Right <= tb.Right+tol &&
		r.Bottom > tb.Top && r.Top < tb.Bottom
}

func collectWin32TrayRect(shellTray, ignoreHWND uintptr, tb rect, dpi uint32, isRTL bool) (rect, bool, []rect) {
	var out rect
	var ok bool
	var widgets []rect
	selfPID := windows.GetCurrentProcessId()
	tbPID := getWindowProcessID(shellTray)

	var walk func(parent uintptr, depth int)
	walk = func(parent uintptr, depth int) {
		if depth > 4 || parent == 0 {
			return
		}
		child := uintptr(0)
		for i := 0; i < 64; i++ {
			child = findChildWindow(parent, child)
			if child == 0 {
				break
			}
			if child == ignoreHWND || !isWindowActuallyVisible(child) {
				continue
			}
			childPID := getWindowProcessID(child)
			if selfPID != 0 && childPID == selfPID {
				continue
			}
			r, rOK := getWindowRect(child)
			if rOK {
				cls := getWindowClassName(child)
				if isWin32TrayDescendant(cls, r, tb, dpi, isRTL) {
					out, ok = unionRect(out, ok, r, true)
				} else if childPID != 0 && childPID != tbPID && !isContainerOrChromeChildClass(cls) && !isTaskbarChromeClass(cls) && isCompactTaskbarWidgetRect(r, tb, dpi) {
					widgets = append(widgets, r)
				}
			}
			walk(child, depth+1)
		}
	}
	walk(shellTray, 0)

	if !ok {
		trayNotify := findWindowEx(shellTray, 0, "TrayNotifyWnd")
		if r, rOK := getWindowRect(trayNotify); rOK && !r.Empty() {
			return r, true, widgets
		}
	}
	return out, ok, widgets
}

// collectTopLevelTaskbarWidgets scans visible top-level third-party windows docked directly inside
// the taskbar band (e.g., Bluetooth battery monitors, CPU/GPU pills, Rainmeter widgets).
func collectTopLevelTaskbarWidgets(taskbarHWND, ignoreHWND uintptr, tb rect, dpi uint32) []rect {
	if tb.Empty() || procGetTopWindow.Find() != nil || procGetWindow.Find() != nil {
		return nil
	}
	selfPID := windows.GetCurrentProcessId()
	var widgets []rect

	cur, _, _ := procGetTopWindow.Call(0)
	for visited := 0; cur != 0 && visited < 512; visited++ {
		next, _, _ := procGetWindow.Call(cur, gwHwndNext)
		hwnd := cur
		cur = next

		if hwnd == taskbarHWND || hwnd == ignoreHWND {
			continue
		}
		if vis, _, _ := procIsWindowVisible.Call(hwnd); vis == 0 {
			continue
		}
		if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
			continue
		}
		if (getWindowExStyle(hwnd) & wsExTopmost) == 0 {
			continue
		}
		// Rect fast-path filters out ~99% of windows before querying DWM or OpenProcess.
		rawRect, rOK := getWindowRect(hwnd)
		if !rOK || !isCompactTaskbarWidgetRect(rawRect, tb, dpi) {
			continue
		}
		if isWindowCloaked(hwnd) {
			continue
		}
		pid := getWindowProcessID(hwnd)
		if selfPID != 0 && pid == selfPID {
			continue
		}
		cls := getWindowClassName(hwnd)
		exe := getProcessExeName(pid)
		if isTaskbarWidgetExcludedWindow(cls, exe) {
			continue
		}
		visRect, vOK := getWindowVisibleBounds(hwnd)
		if vOK {
			rawRect = visRect
		}
		if !isCompactTaskbarWidgetRect(rawRect, tb, dpi) {
			continue
		}
		widgets = append(widgets, rawRect)
	}
	return widgets
}

// QueryTaskbarInfo reads live Shell_TrayWnd and system tray bounds from Win32 + cached UIA.
func QueryTaskbarInfo() TaskbarInfo {
	return QueryTaskbarInfoWithExclusion(0)
}

// QueryTaskbarInfoWithExclusion queries live taskbar geometry while excluding the overlay HWND itself.
func QueryTaskbarInfoWithExclusion(ignoreHWND uintptr) TaskbarInfo {
	shellTray := findPrimaryTaskbarWindow()
	if shellTray == 0 {
		return TaskbarInfo{DPI: getSystemDPI()}
	}

	tbVisible, _, _ := procIsWindowVisible.Call(shellTray)
	tbRect, ok := getWindowRect(shellTray)
	if !ok || tbRect.Empty() {
		return TaskbarInfo{TaskbarHWND: shellTray, DPI: getWindowDPI(shellTray)}
	}

	dpi := getWindowDPI(shellTray)
	hMon, _, _ := procMonitorFromWindow.Call(shellTray, monitorDefaultToNearest)
	monRect := tbRect
	if hMon != 0 {
		var mi monitorInfo
		mi.CbSize = uint32(unsafe.Sizeof(mi))
		if ok, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi))); ok != 0 && !mi.RcMonitor.Empty() {
			monRect = mi.RcMonitor
		}
	}

	isRTL := (getWindowExStyle(shellTray) & wsExLayoutRTL) != 0
	win32TrayRect, win32OK, childWidgets := collectWin32TrayRect(shellTray, ignoreHWND, tbRect, dpi, isRTL)
	topWidgets := collectTopLevelTaskbarWidgets(shellTray, ignoreHWND, tbRect, dpi)
	thirdPartyWidgets := append(childWidgets, topWidgets...)

	uiaTrayRect, uiaOK := globalTrayProbe.Snapshot(shellTray, tbRect)
	trayRect, _ := unionRect(win32TrayRect, win32OK, uiaTrayRect, uiaOK)

	autoHide := isTaskbarAutoHide()
	hidden := tbVisible == 0
	if autoHide && !monRect.Empty() {
		edgeTol := scaleDPIInt(4, dpi)
		if tbRect.Width() >= tbRect.Height() {
			if tbRect.Top >= monRect.Bottom-edgeTol || tbRect.Bottom <= monRect.Top+edgeTol {
				hidden = true
			}
		} else {
			if tbRect.Right <= monRect.Left+edgeTol || tbRect.Left >= monRect.Right-edgeTol {
				hidden = true
			}
		}
	}

	fullscreen := isFullscreenWindowOnMonitor(hMon, monRect, shellTray)

	return TaskbarInfo{
		Valid:              true,
		TaskbarHWND:        shellTray,
		TaskbarRect:        tbRect,
		TrayRect:           trayRect,
		ThirdPartyWidgets:  thirdPartyWidgets,
		MonitorRect:        monRect,
		DPI:                dpi,
		RTL:                isRTL,
		AutoHide:           autoHide,
		TaskbarHidden:      hidden,
		FullscreenBlocking: fullscreen,
	}
}

type axisSpan struct {
	start int32
	end   int32
}

func avoidAxisObstacles(pos, span, gap, minPos, maxPos int32, pushForward bool, spans []axisSpan) int32 {
	if len(spans) == 0 {
		return pos
	}
	for pass := 0; pass < len(spans); pass++ {
		moved := false
		for _, ob := range spans {
			if ob.end <= ob.start {
				continue
			}
			if pos < ob.end+gap && pos+span > ob.start-gap {
				if pushForward {
					if next := ob.end + gap; next <= maxPos && next > pos {
						pos = next
						moved = true
					}
				} else {
					if next := ob.start - span - gap; next >= minPos && next < pos {
						pos = next
						moved = true
					}
				}
			}
		}
		if !moved {
			break
		}
	}
	return pos
}

func avoidHorizontalObstacles(x, overlayW, gap, minX, maxX int32, pushRight bool, obstacles []rect) int32 {
	if len(obstacles) == 0 {
		return x
	}
	spans := make([]axisSpan, 0, len(obstacles))
	for _, ob := range obstacles {
		if !ob.Empty() {
			spans = append(spans, axisSpan{start: ob.Left, end: ob.Right})
		}
	}
	return avoidAxisObstacles(x, overlayW, gap, minX, maxX, pushRight, spans)
}

func avoidVerticalObstacles(y, overlayH, gap, minY, maxY int32, pushDown bool, obstacles []rect) int32 {
	if len(obstacles) == 0 {
		return y
	}
	spans := make([]axisSpan, 0, len(obstacles))
	for _, ob := range obstacles {
		if !ob.Empty() {
			spans = append(spans, axisSpan{start: ob.Top, end: ob.Bottom})
		}
	}
	return avoidAxisObstacles(y, overlayH, gap, minY, maxY, pushDown, spans)
}

// ComputeOverlayBounds calculates the default docked screen position next to the system tray.
func ComputeOverlayBounds(info TaskbarInfo, overlayW, overlayH int32) (x, y int32, visible bool) {
	return ComputeOverlayBoundsWithConfig(info, overlayW, overlayH, config.Default())
}

// ComputeOverlayBoundsWithConfig computes the docked taskbar position honoring anchor placement,
// custom horizontal offset, and automatic avoidance of third-party taskbar widgets.
func ComputeOverlayBoundsWithConfig(info TaskbarInfo, overlayW, overlayH int32, cfg config.Config) (x, y int32, visible bool) {
	if !info.Valid || info.TaskbarHidden || info.FullscreenBlocking || info.TaskbarRect.Empty() {
		return 0, 0, false
	}

	tb := info.TaskbarRect
	gap := scaleDPIInt(4, info.DPI)
	offsetPx := scaleDPIInt(int32(config.ClampPositionOffsetX(cfg.PositionOffsetX)), info.DPI)
	posLeft := cfg.WidgetPosition == config.PositionLeft
	posCustom := cfg.WidgetPosition == config.PositionCustom

	if tb.Width() >= tb.Height() {
		// Standard horizontal taskbar (bottom or top).
		y = tb.Top + (tb.Height()-overlayH)/2
		minX := tb.Left + gap
		maxX := tb.Right - overlayW - gap

		if posCustom {
			x = tb.Left + offsetPx
			if x > maxX {
				x = maxX
			}
			if x < minX {
				x = minX
			}
			if x+overlayW > tb.Right {
				x = tb.Right - overlayW
				if x < tb.Left {
					x = tb.Left
				}
			}
			return x, y, true
		}

		if posLeft {
			if info.RTL {
				rightAnchor := tb.Right - overlayW - gap
				if !info.TrayRect.Empty() && info.TrayRect.Right < tb.Right {
					minX = info.TrayRect.Right + gap
				}
				x = rightAnchor
				x = avoidHorizontalObstacles(x, overlayW, gap, minX, rightAnchor, false, info.ThirdPartyWidgets)
			} else {
				if !info.TrayRect.Empty() && info.TrayRect.Left > tb.Left {
					maxX = info.TrayRect.Left - overlayW - gap
				}
				x = minX
				x = avoidHorizontalObstacles(x, overlayW, gap, minX, maxX, true, info.ThirdPartyWidgets)
			}
			x += offsetPx
			if x > tb.Right-overlayW-gap {
				x = tb.Right - overlayW - gap
			}
			if x < tb.Left+gap {
				x = tb.Left + gap
			}
			if x+overlayW > tb.Right {
				x = tb.Right - overlayW
				if x < tb.Left {
					x = tb.Left
				}
			}
			return x, y, true
		}

		if info.RTL {
			if !info.TrayRect.Empty() && info.TrayRect.Right < tb.Right {
				minX = info.TrayRect.Right + gap
				x = minX
			} else {
				fallbackTrayWidth := scaleDPIInt(240, info.DPI)
				x = tb.Left + fallbackTrayWidth + gap
			}
			x = avoidHorizontalObstacles(x, overlayW, gap, minX, maxX, true, info.ThirdPartyWidgets)
			x += offsetPx
			if x > tb.Right-overlayW-gap {
				x = tb.Right - overlayW - gap
			}
			if x < tb.Left+gap {
				x = tb.Left + gap
			}
			return x, y, true
		}

		if !info.TrayRect.Empty() && info.TrayRect.Left > tb.Left {
			maxX = info.TrayRect.Left - overlayW - gap
			x = maxX
		} else {
			fallbackTrayWidth := scaleDPIInt(240, info.DPI)
			x = tb.Right - fallbackTrayWidth - overlayW - gap
		}

		x = avoidHorizontalObstacles(x, overlayW, gap, minX, maxX, false, info.ThirdPartyWidgets)
		x += offsetPx

		if x < tb.Left+gap {
			x = tb.Left + gap
		}
		if x+overlayW > tb.Right-gap {
			x = tb.Right - overlayW - gap
		}
		if x+overlayW > tb.Right {
			x = tb.Right - overlayW
			if x < tb.Left {
				x = tb.Left
			}
		}
		return x, y, true
	}

	// Vertical taskbar (left or right edge).
	x = tb.Left + (tb.Width()-overlayW)/2
	if x+overlayW > tb.Right {
		x = tb.Right - overlayW
	}
	if x < tb.Left {
		x = tb.Left
	}
	minY := tb.Top + gap
	maxY := tb.Bottom - overlayH - gap
	if posCustom {
		y = tb.Top + offsetPx
		if y > maxY {
			y = maxY
		}
		if y < minY {
			y = minY
		}
		return x, y, true
	}
	if posLeft {
		if !info.TrayRect.Empty() && info.TrayRect.Top > tb.Top {
			maxY = info.TrayRect.Top - overlayH - gap
		}
		y = minY
		y = avoidVerticalObstacles(y, overlayH, gap, minY, maxY, true, info.ThirdPartyWidgets)
	} else {
		if !info.TrayRect.Empty() && info.TrayRect.Top > tb.Top {
			maxY = info.TrayRect.Top - overlayH - gap
			y = maxY
		} else {
			y = tb.Bottom - overlayH - scaleDPIInt(200, info.DPI)
		}
		y = avoidVerticalObstacles(y, overlayH, gap, minY, maxY, false, info.ThirdPartyWidgets)
	}
	y += offsetPx
	if y+overlayH > tb.Bottom-gap {
		y = tb.Bottom - overlayH - gap
	}
	if y < tb.Top+gap {
		y = tb.Top + gap
	}
	return x, y, true
}

// isWindowAbove checks whether targetHWND appears before refHWND in the top-level Z-order.
func isWindowAbove(targetHWND, refHWND uintptr) bool {
	if targetHWND == 0 || refHWND == 0 {
		return true
	}
	cur, _, _ := procGetTopWindow.Call(0)
	for cur != 0 {
		if cur == targetHWND {
			return true
		}
		if cur == refHWND {
			return false
		}
		cur, _, _ = procGetWindow.Call(cur, gwHwndNext)
	}
	return false
}
