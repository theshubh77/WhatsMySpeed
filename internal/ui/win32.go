package ui

import (
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wsPopup        = 0x80000000
	wsChild        = 0x40000000
	wsClipSiblings = 0x04000000
	wsOverlapped   = 0x00000000
	wsCaption      = 0x00C00000
	wsSysMenu      = 0x00080000
	wsMinimizeBox  = 0x00020000

	csVRedraw    = 0x0001
	csHRedraw    = 0x0002
	csDblClks    = 0x0008
	csDropShadow = 0x00020000

	wsExTopmost     = 0x00000008
	wsExTransparent = 0x00000020
	wsExToolWindow  = 0x00000080
	wsExLayered     = 0x00080000
	wsExLayoutRTL   = 0x00400000
	wsExNoActivate  = 0x08000000

	wmNull                  = 0x0000
	wmDestroy               = 0x0002
	wmSize                  = 0x0005
	wmActivate              = 0x0006
	wmKillFocus             = 0x0008
	wmPaint                 = 0x000F
	wmClose                 = 0x0010
	wmQueryEndSession       = 0x0011
	wmEraseBkgnd            = 0x0014
	wmEndSession            = 0x0016
	wmSettingChange         = 0x001A
	spiSetWorkArea          = 0x002F
	wmCancelMode            = 0x001F
	wmSetCursor             = 0x0020
	wmMouseActivate         = 0x0021
	wmContextMenu           = 0x007B
	wmDisplayChange         = 0x007E
	wmSetIcon               = 0x0080
	wmNcDestroy             = 0x0082
	wmSetFont               = 0x0030
	wmWindowPosChanging     = 0x0046
	wmWindowPosChanged      = 0x0047
	wmNotify                = 0x004E
	wmKeyDown               = 0x0100
	wmChar                  = 0x0102
	wmTimer                 = 0x0113
	wmMouseMove             = 0x0200
	wmLButtonDown           = 0x0201
	wmLButtonUp             = 0x0202
	wmLButtonDblClk         = 0x0203
	wmRButtonDown           = 0x0204
	wmRButtonUp             = 0x0205
	wmMouseWheel            = 0x020A
	wmCaptureChanged        = 0x0215
	wmPowerBroadcast        = 0x0218
	wmWTSSessionChange      = 0x02B1
	wmMouseLeave            = 0x02A3
	wmDpiChanged            = 0x02E0
	wmDpiChangedAfterParent = 0x02E3
	wmPrintClient           = 0x0318
	wmThemeChanged          = 0x031A
	wmDwmCompositionChanged = 0x031E
	wmUser                  = 0x0400
	wmApp                   = 0x8000

	nmCustomDrawCode = -12
	cddsPrePaint     = 0x00000001
	cdrfSkipDefault  = 0x00000004
	tmtTextColor     = 3803
	ttpStandard      = 1

	iccWin95Classes   = 0x000000FF
	ttsAlwaysTip      = 0x00000001
	ttsNoPrefix       = 0x00000002
	ttfTrack          = 0x00000020
	ttfAbsolute       = 0x00000080
	ttToolInfoV2Size  = 64
	ttmTrackActivate  = wmUser + 17
	ttmTrackPosition  = wmUser + 18
	ttmSetTipBkColor  = wmUser + 19
	ttmSetTipTextClr  = wmUser + 20
	ttmSetMaxTipWidth = wmUser + 24
	ttmSetMargin      = wmUser + 26
	ttmAddToolW       = wmUser + 50
	ttmUpdateTipTextW = wmUser + 57

	waInactive = 0

	vkBack   = 0x08
	vkReturn = 0x0D
	vkEscape = 0x1B

	mbYesNo         = 0x00000004
	mbIconWarning   = 0x00000030
	mbDefButton2    = 0x00000100
	mbSetForeground = 0x00010000
	idYes           = 6
	vkSpace         = 0x20
	vkLeft          = 0x25
	vkUp            = 0x26
	vkRight         = 0x27
	vkDown          = 0x28

	defaultCharset   = 1
	symbolCharset    = 2
	trueTypeFontType = 0x0004

	maNoActivate = 3

	pbtApmSuspend         = 0x0004
	pbtApmResumeSuspend   = 0x0007
	pbtApmResumeAutomatic = 0x0012
	pbtPowerSettingChange = 0x8013

	deviceNotifyWindowHandle = 0
	notifyForThisSession     = 0
	wtsConsoleConnect        = 0x1
	wtsRemoteConnect         = 0x3
	wtsSessionUnlock         = 0x8

	spiGetHighContrast = 0x0042
	hcfHighContrastOn  = 0x00000001
	colorWindow        = 5
	colorWindowText    = 8

	nullRegion = 1
	rgnError   = 0
	rgnDiff    = 4

	mdtEffectiveDPI = 0

	wmTrayCallback    = wmApp + 1
	wmSpeedTestUpdate = wmApp + 2
	wmSyncOverlay     = wmApp + 3
	wmShowDashboard   = wmApp + 4
	wmUpdateCheckDone = wmApp + 5
	wmRecoverOverlay  = wmApp + 6

	swHide         = 0
	swShowNormal   = 1
	swShowNoActive = 4
	swRestore      = 9

	iconSmall = 0
	iconBig   = 1

	hwndTop         = uintptr(0)  // (HWND)0
	hwndTopmost     = ^uintptr(0) // (HWND)-1
	hwndNoTopmost   = ^uintptr(1) // (HWND)-2
	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
	swpFrameChanged = 0x0020
	swpShowWindow   = 0x0040

	gwlStyle    = ^uintptr(15) // GWL_STYLE (-16)
	gwlExStyle  = ^uintptr(19) // GWL_EXSTYLE (-20)
	gwlpWndProc = ^uintptr(3)  // GWLP_WNDPROC (-4)

	gwHwndNext = 2

	monitorDefaultToNull    = 0
	monitorDefaultToNearest = 2

	smCxScreen    = 0
	smCyScreen    = 1
	smCxSmIcon    = 49
	smCySmIcon    = 50

	ulwAlpha   = 0x00000002
	acSrcOver  = 0x00
	acSrcAlpha = 0x01

	biRGB   = 0
	srcCopy = 0x00CC0020

	tmeLeave = 0x00000002

	abmGetState = 0x00000004
	absAutohide = 0x00000001

	dwmwaExtendedFrameBounds            = 9
	dwmwaCloaked                        = 14
	dwmwaUseImmersiveDarkModeBefore20H1 = 19
	dwmwaUseImmersiveDarkMode           = 20
	dwmwaWindowCornerPreference         = 33
	dwmwaBorderColor                    = 34
	dwmWcpRound                         = 2

	qunsBusy                 = 2
	qunsRunningD3DFullScreen = 3
	qunsPresentationMode     = 4

	winEventOutOfContext   = 0x0000
	winEventSkipOwnProcess = 0x0002

	eventSystemForeground     = 0x0003
	eventSystemCaptureEnd     = 0x0009
	eventObjectShow           = 0x8002
	eventObjectHide           = 0x8003
	eventObjectReorder        = 0x8004
	eventObjectLocationChange = 0x800B
	objidWindow               = 0

	gaParent = 1

	nimAdd    = 0x00000000
	nimModify = 0x00000001
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004

	colorMenu          = 4
	colorMenuText      = 7
	colorHighlight     = 13
	colorHighlightText = 14
	colorGrayText      = 17

	dpiAwarenessPerMonitorAwareV2 = ^uintptr(3) // -4
	dpiAwarenessPerMonitorAware   = ^uintptr(2) // -3

	idcArrow   = 32512
	idcSizeAll = 32646
	idcHand    = 32649

	lfFaceSize = 32

	ccRgbInit  = 0x00000001
	ccFullOpen = 0x00000002
)

var (
	modUser32   = windows.NewLazySystemDLL("user32.dll")
	modGdi32    = windows.NewLazySystemDLL("gdi32.dll")
	modShell32  = windows.NewLazySystemDLL("shell32.dll")
	modKernel32 = windows.NewLazySystemDLL("kernel32.dll")
	modDwmapi   = windows.NewLazySystemDLL("dwmapi.dll")
	modOle32    = windows.NewLazySystemDLL("ole32.dll")
	modOleAut32 = windows.NewLazySystemDLL("oleaut32.dll")
	modComctl32 = windows.NewLazySystemDLL("comctl32.dll")
	modComdlg32 = windows.NewLazySystemDLL("comdlg32.dll")
	modUxtheme  = windows.NewLazySystemDLL("uxtheme.dll")
	modWtsapi32 = windows.NewLazySystemDLL("wtsapi32.dll")
	modShcore   = windows.NewLazySystemDLL("shcore.dll")

	procGetModuleHandleW              = modKernel32.NewProc("GetModuleHandleW")
	procGetCurrentProcess             = modKernel32.NewProc("GetCurrentProcess")
	procSetProcessWorkingSetSize      = modKernel32.NewProc("SetProcessWorkingSetSize")
	procSetLastError                  = modKernel32.NewProc("SetLastError")
	procRtlMoveMemory                 = modKernel32.NewProc("RtlMoveMemory")
	procRegisterApplicationRestart    = modKernel32.NewProc("RegisterApplicationRestart")
	procUnregisterApplicationRestart  = modKernel32.NewProc("UnregisterApplicationRestart")
	procSetProcessDpiAwarenessContext = modUser32.NewProc("SetProcessDpiAwarenessContext")
	procSetProcessDPIAware            = modUser32.NewProc("SetProcessDPIAware")
	procRegisterClassExW              = modUser32.NewProc("RegisterClassExW")
	procCreateWindowExW               = modUser32.NewProc("CreateWindowExW")
	procDestroyWindow                 = modUser32.NewProc("DestroyWindow")
	procDefWindowProcW                = modUser32.NewProc("DefWindowProcW")
	procGetMessageW                   = modUser32.NewProc("GetMessageW")
	procTranslateMessage              = modUser32.NewProc("TranslateMessage")
	procDispatchMessageW              = modUser32.NewProc("DispatchMessageW")
	procPostMessageW                  = modUser32.NewProc("PostMessageW")
	procPostQuitMessage               = modUser32.NewProc("PostQuitMessage")
	procRegisterWindowMessageW        = modUser32.NewProc("RegisterWindowMessageW")
	procLoadCursorW                   = modUser32.NewProc("LoadCursorW")
	procSetCursor                     = modUser32.NewProc("SetCursor")
	procShowWindow                    = modUser32.NewProc("ShowWindow")
	procIsWindow                      = modUser32.NewProc("IsWindow")
	procIsWindowVisible               = modUser32.NewProc("IsWindowVisible")
	procIsIconic                      = modUser32.NewProc("IsIconic")
	procSetWindowPos                  = modUser32.NewProc("SetWindowPos")
	procSetTimer                      = modUser32.NewProc("SetTimer")
	procKillTimer                     = modUser32.NewProc("KillTimer")
	procFindWindowW                   = modUser32.NewProc("FindWindowW")
	procFindWindowExW                 = modUser32.NewProc("FindWindowExW")
	procGetWindowRect                 = modUser32.NewProc("GetWindowRect")
	procGetClientRect                 = modUser32.NewProc("GetClientRect")
	procAdjustWindowRectEx            = modUser32.NewProc("AdjustWindowRectEx")
	procAdjustWindowRectExForDpi      = modUser32.NewProc("AdjustWindowRectExForDpi")
	procGetClassNameW                 = modUser32.NewProc("GetClassNameW")
	procGetForegroundWindow           = modUser32.NewProc("GetForegroundWindow")
	procSetForegroundWindow           = modUser32.NewProc("SetForegroundWindow")
	procAllowSetForegroundWindow      = modUser32.NewProc("AllowSetForegroundWindow")
	procGetTopWindow                  = modUser32.NewProc("GetTopWindow")
	procGetWindow                     = modUser32.NewProc("GetWindow")
	procSetParent                     = modUser32.NewProc("SetParent")
	procGetParent                     = modUser32.NewProc("GetParent")
	procGetAncestor                   = modUser32.NewProc("GetAncestor")
	procScreenToClient                = modUser32.NewProc("ScreenToClient")
	procMapWindowPoints               = modUser32.NewProc("MapWindowPoints")
	procGetWindowLongW                = modUser32.NewProc("GetWindowLongW")
	procSetWindowLongW                = modUser32.NewProc("SetWindowLongW")
	procSetWindowLongPtrW             = modUser32.NewProc("SetWindowLongPtrW")
	procCallWindowProcW               = modUser32.NewProc("CallWindowProcW")
	procWindowFromPoint               = modUser32.NewProc("WindowFromPoint")
	procGetWindowThreadProcessId      = modUser32.NewProc("GetWindowThreadProcessId")
	procSetWinEventHook               = modUser32.NewProc("SetWinEventHook")
	procUnhookWinEvent                = modUser32.NewProc("UnhookWinEvent")
	procMonitorFromWindow             = modUser32.NewProc("MonitorFromWindow")
	procMonitorFromPoint              = modUser32.NewProc("MonitorFromPoint")
	procGetMonitorInfoW               = modUser32.NewProc("GetMonitorInfoW")
	procGetDpiForWindow               = modUser32.NewProc("GetDpiForWindow")
	procGetDpiForSystem               = modUser32.NewProc("GetDpiForSystem")
	procGetSystemMetrics              = modUser32.NewProc("GetSystemMetrics")
	procGetSystemMetricsForDpi        = modUser32.NewProc("GetSystemMetricsForDpi")
	procGetDC                         = modUser32.NewProc("GetDC")
	procReleaseDC                     = modUser32.NewProc("ReleaseDC")
	procBeginPaint                    = modUser32.NewProc("BeginPaint")
	procEndPaint                      = modUser32.NewProc("EndPaint")
	procInvalidateRect                = modUser32.NewProc("InvalidateRect")
	procUpdateLayeredWindow           = modUser32.NewProc("UpdateLayeredWindow")
	procTrackMouseEvent               = modUser32.NewProc("TrackMouseEvent")
	procSetCapture                    = modUser32.NewProc("SetCapture")
	procReleaseCapture                = modUser32.NewProc("ReleaseCapture")
	procGetCursorPos                  = modUser32.NewProc("GetCursorPos")
	procDestroyIcon                   = modUser32.NewProc("DestroyIcon")
	procSendMessageW                  = modUser32.NewProc("SendMessageW")
	procSystemParametersInfoW         = modUser32.NewProc("SystemParametersInfoW")
	procGetSysColor                   = modUser32.NewProc("GetSysColor")
	procGetWindowRgn                  = modUser32.NewProc("GetWindowRgn")
	procGetWindowRgnBox               = modUser32.NewProc("GetWindowRgnBox")
	procSetWindowRgn                  = modUser32.NewProc("SetWindowRgn")
	procMessageBoxW                   = modUser32.NewProc("MessageBoxW")
	procRegisterPowerSettingNotification   = modUser32.NewProc("RegisterPowerSettingNotification")
	procUnregisterPowerSettingNotification = modUser32.NewProc("UnregisterPowerSettingNotification")

	procWTSRegisterSessionNotification   = modWtsapi32.NewProc("WTSRegisterSessionNotification")
	procWTSUnRegisterSessionNotification = modWtsapi32.NewProc("WTSUnRegisterSessionNotification")

	procGetDpiForMonitor = modShcore.NewProc("GetDpiForMonitor")

	procCreateCompatibleDC  = modGdi32.NewProc("CreateCompatibleDC")
	procDeleteDC            = modGdi32.NewProc("DeleteDC")
	procCreateDIBSection    = modGdi32.NewProc("CreateDIBSection")
	procCreateFontIndirectW = modGdi32.NewProc("CreateFontIndirectW")
	procSelectObject        = modGdi32.NewProc("SelectObject")
	procDeleteObject        = modGdi32.NewProc("DeleteObject")
	procBitBlt              = modGdi32.NewProc("BitBlt")
	procCreateRectRgn       = modGdi32.NewProc("CreateRectRgn")
	procCombineRgn          = modGdi32.NewProc("CombineRgn")
	procRectInRegion        = modGdi32.NewProc("RectInRegion")
	procEnumFontFamiliesExW = modGdi32.NewProc("EnumFontFamiliesExW")

	procShellNotifyIconW             = modShell32.NewProc("Shell_NotifyIconW")
	procSHAppBarMessage              = modShell32.NewProc("SHAppBarMessage")
	procSHQueryUserNotificationState = modShell32.NewProc("SHQueryUserNotificationState")
	procShellExecuteW                = modShell32.NewProc("ShellExecuteW")

	procDwmGetWindowAttribute = modDwmapi.NewProc("DwmGetWindowAttribute")
	procDwmSetWindowAttribute = modDwmapi.NewProc("DwmSetWindowAttribute")

	procCoInitializeEx       = modOle32.NewProc("CoInitializeEx")
	procCoUninitialize       = modOle32.NewProc("CoUninitialize")
	procCoCreateInstance     = modOle32.NewProc("CoCreateInstance")
	procSysFreeString        = modOleAut32.NewProc("SysFreeString")
	procSysStringLen         = modOleAut32.NewProc("SysStringLen")
	procInitCommonControlsEx = modComctl32.NewProc("InitCommonControlsEx")
	procChooseColorW         = modComdlg32.NewProc("ChooseColorW")
	procSetWindowTheme       = modUxtheme.NewProc("SetWindowTheme")
	procOpenThemeData        = modUxtheme.NewProc("OpenThemeData")
	procCloseThemeData       = modUxtheme.NewProc("CloseThemeData")
	procDrawThemeBackground  = modUxtheme.NewProc("DrawThemeBackground")
	procGetThemeColor        = modUxtheme.NewProc("GetThemeColor")
)

type point struct {
	X int32
	Y int32
}

type size struct {
	Cx int32
	Cy int32
}

type rect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

func (r rect) Width() int32  { return r.Right - r.Left }
func (r rect) Height() int32 { return r.Bottom - r.Top }
func (r rect) Empty() bool   { return r.Width() <= 0 || r.Height() <= 0 }
func (r rect) Contains(x, y int32) bool {
	return x >= r.Left && x < r.Right && y >= r.Top && y < r.Bottom
}

type paintStruct struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     rect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
	_           uint32
}

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type wndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type monitorInfo struct {
	CbSize    uint32
	RcMonitor rect
	RcWork    rect
	DwFlags   uint32
}

type blendFunction struct {
	BlendOp             byte
	BlendFlags          byte
	SourceConstantAlpha byte
	AlphaFormat         byte
}

type bitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type bitmapInfo struct {
	BmiHeader bitmapInfoHeader
	BmiColors [1]uint32
}

type trackMouseEventStruct struct {
	CbSize      uint32
	DwFlags     uint32
	HwndTrack   uintptr
	DwHoverTime uint32
}

type appBarData struct {
	CbSize           uint32
	_                uint32
	Hwnd             uintptr
	UCallbackMessage uint32
	UEdge            uint32
	Rc               rect
	LParam           uintptr
}

type highContrastW struct {
	CbSize            uint32
	DwFlags           uint32
	LpszDefaultScheme uintptr
}

type initCommonControlsExStruct struct {
	DwSize uint32
	DwICC  uint32
}

type ttToolInfoW struct {
	CbSize     uint32
	UFlags     uint32
	Hwnd       uintptr
	UID        uintptr
	Rect       rect
	Hinst      uintptr
	LpszText   *uint16
	LParam     uintptr
	LpReserved uintptr
}

type nmHdr struct {
	HwndFrom uintptr
	IDFrom   uintptr
	Code     int32
	_        uint32
}

type nmCustomDraw struct {
	Hdr         nmHdr
	DwDrawStage uint32
	_           uint32
	Hdc         uintptr
	Rc          rect
	DwItemSpec  uintptr
	UItemState  uint32
	_           uint32
	LItemlParam uintptr
}

type windowPos struct {
	Hwnd            uintptr
	HwndInsertAfter uintptr
	X               int32
	Y               int32
	Cx              int32
	Cy              int32
	Flags           uint32
	_               uint32
}

type menuItemInfoW struct {
	CbSize        uint32
	FMask         uint32
	FType         uint32
	FState        uint32
	WID           uint32
	HSubMenu      uintptr
	HbmpChecked   uintptr
	HbmpUnchecked uintptr
	DwItemData    uintptr
	DwTypeData    *uint16
	Cch           uint32
	HbmpItem      uintptr
}

// notifyIconDataW matches Windows NOTIFYICONDATAW (976 bytes on amd64).
type notifyIconDataW struct {
	CbSize           uint32
	_                uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	_                uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         windows.GUID
	HBalloonIcon     uintptr
}

type logFontW struct {
	LfHeight         int32
	LfWidth          int32
	LfEscapement     int32
	LfOrientation    int32
	LfWeight         int32
	LfItalic         byte
	LfUnderline      byte
	LfStrikeOut      byte
	LfCharSet        byte
	LfOutPrecision   byte
	LfClipPrecision  byte
	LfQuality        byte
	LfPitchAndFamily byte
	LfFaceName       [lfFaceSize]uint16
}

type enumLogFontExW struct {
	ElfLogFont  logFontW
	ElfFullName [64]uint16
	ElfStyle    [32]uint16
	ElfScript   [32]uint16
}

type chooseColorW struct {
	LStructSize    uint32
	HwndOwner      uintptr
	HInstance      uintptr
	RgbResult      uint32
	LpCustColors   *[16]uint32
	Flags          uint32
	LCustData      uintptr
	LpfnHook       uintptr
	LpTemplateName *uint16
}

var chooseColorCustom [16]uint32 = [16]uint32{
	0x00EEEE22, 0x0035E6A3, 0x00F6823B, 0x008571FB,
	0x0024BFBB, 0x00FC84C0, 0x00D4ED5E, 0x00FFFFFF,
	0x0090740E, 0x000F7C4D, 0x00D84E1D, 0x003C12BE,
	0x000953B4, 0x00A8216B, 0x00A9B4C0, 0x001A1A1A,
}

func pickCustomColorDialog(hwnd uintptr, initialARGB uint32) (string, bool) {
	if procChooseColorW.Find() != nil {
		return "", false
	}
	r := (initialARGB >> 16) & 0xFF
	g := (initialARGB >> 8) & 0xFF
	b := initialARGB & 0xFF
	cc := chooseColorW{
		LStructSize:  uint32(unsafe.Sizeof(chooseColorW{})),
		HwndOwner:    hwnd,
		RgbResult:    r | (g << 8) | (b << 16),
		LpCustColors: &chooseColorCustom,
		Flags:        ccRgbInit | ccFullOpen,
	}
	ok, _, _ := procChooseColorW.Call(uintptr(unsafe.Pointer(&cc)))
	if ok == 0 {
		return "", false
	}
	cr := cc.RgbResult
	rr := cr & 0xFF
	gg := (cr >> 8) & 0xFF
	bb := (cr >> 16) & 0xFF
	return fmt.Sprintf("#%02X%02X%02X", rr, gg, bb), true
}

// EnableDPIAwareness configures Per-Monitor V2 DPI scaling for crisp rendering across monitors.
func EnableDPIAwareness() {
	if err := procSetProcessDpiAwarenessContext.Find(); err == nil {
		r1, _, _ := procSetProcessDpiAwarenessContext.Call(dpiAwarenessPerMonitorAwareV2)
		if r1 != 0 {
			return
		}
		r1, _, _ = procSetProcessDpiAwarenessContext.Call(dpiAwarenessPerMonitorAware)
		if r1 != 0 {
			return
		}
	}
	if err := procSetProcessDPIAware.Find(); err == nil {
		_, _, _ = procSetProcessDPIAware.Call()
	}
}

func getModuleHandle() uintptr {
	r1, _, _ := procGetModuleHandleW.Call(0)
	return r1
}

func getWindowDPI(hwnd uintptr) uint32 {
	if hwnd != 0 && procGetDpiForWindow.Find() == nil {
		if dpi, _, _ := procGetDpiForWindow.Call(hwnd); dpi > 0 {
			return uint32(dpi)
		}
	}
	return getSystemDPI()
}

func getSystemDPI() uint32 {
	if procGetDpiForSystem.Find() == nil {
		if dpi, _, _ := procGetDpiForSystem.Call(); dpi > 0 {
			return uint32(dpi)
		}
	}
	return 96
}

func getSmallIconMetrics(dpi uint32) (int32, int32) {
	if procGetSystemMetricsForDpi.Find() == nil {
		cx, _, _ := procGetSystemMetricsForDpi.Call(smCxSmIcon, uintptr(dpi))
		cy, _, _ := procGetSystemMetricsForDpi.Call(smCySmIcon, uintptr(dpi))
		if cx > 0 && cy > 0 {
			return int32(cx), int32(cy)
		}
	}
	cx, _, _ := procGetSystemMetrics.Call(smCxSmIcon)
	cy, _, _ := procGetSystemMetrics.Call(smCySmIcon)
	if cx <= 0 {
		cx = 16
	}
	if cy <= 0 {
		cy = 16
	}
	return int32(cx), int32(cy)
}

func scaleDPIInt(px int32, dpi uint32) int32 {
	if dpi == 0 {
		dpi = 96
	}
	v := (int64(px)*int64(dpi) + 48) / 96
	if v < 1 && px > 0 {
		return 1
	}
	return int32(v)
}

func copyUTF16Fixed(dst []uint16, s string) {
	u16, err := windows.UTF16FromString(s)
	if err != nil {
		return
	}
	n := copy(dst, u16)
	if n > 0 && n == len(dst) {
		dst[len(dst)-1] = 0
	}
}

func loWord(v uintptr) uint16 { return uint16(v & 0xFFFF) }

func isWindowActuallyVisible(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	v, _, _ := procIsWindowVisible.Call(hwnd)
	return v != 0
}

func isWindowHandleValid(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	v, _, _ := procIsWindow.Call(hwnd)
	return v != 0
}

func isDescendantWindow(ancestor, hwnd uintptr) bool {
	if ancestor == 0 || hwnd == 0 {
		return false
	}
	if hwnd == ancestor {
		return true
	}
	cur := hwnd
	for i := 0; i < 12 && cur != 0; i++ {
		if cur == ancestor {
			return true
		}
		parent, _, _ := procGetAncestor.Call(cur, gaParent)
		if parent == 0 {
			parent = getParentWindow(cur)
		}
		cur = parent
	}
	return false
}

func monitorWorkAreaForWindow(hwnd uintptr) (rect, bool) {
	if hwnd == 0 {
		return rect{}, false
	}
	hMon, _, _ := procMonitorFromWindow.Call(hwnd, monitorDefaultToNearest)
	if hMon == 0 {
		return rect{}, false
	}
	var mi monitorInfo
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	if ok, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi))); ok != 0 && !mi.RcWork.Empty() {
		return mi.RcWork, true
	}
	return rect{}, false
}

func monitorWorkAreaForPoint(pt point) (rect, bool) {
	packed := uintptr(uint32(pt.X)) | (uintptr(uint32(pt.Y)) << 32)
	hMon, _, _ := procMonitorFromPoint.Call(packed, monitorDefaultToNearest)
	if hMon == 0 {
		return rect{}, false
	}
	var mi monitorInfo
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	if ok, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi))); ok != 0 && !mi.RcWork.Empty() {
		return mi.RcWork, true
	}
	return rect{}, false
}

func windowFromPoint(pt point) uintptr {
	if procWindowFromPoint.Find() != nil {
		return 0
	}
	packed := uintptr(uint32(pt.X)) | (uintptr(uint32(pt.Y)) << 32)
	hwnd, _, _ := procWindowFromPoint.Call(packed)
	return hwnd
}

func monitorBoundsForPoint(pt point) (rect, bool) {
	packed := uintptr(uint32(pt.X)) | (uintptr(uint32(pt.Y)) << 32)
	hMon, _, _ := procMonitorFromPoint.Call(packed, monitorDefaultToNearest)
	if hMon == 0 {
		return rect{}, false
	}
	var mi monitorInfo
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	if ok, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi))); ok != 0 && !mi.RcMonitor.Empty() {
		return mi.RcMonitor, true
	}
	return rect{}, false
}

func monitorBoundsForWindow(hwnd uintptr) (rect, bool) {
	if hwnd == 0 {
		return rect{}, false
	}
	hMon, _, _ := procMonitorFromWindow.Call(hwnd, monitorDefaultToNearest)
	if hMon == 0 {
		return rect{}, false
	}
	var mi monitorInfo
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	if ok, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi))); ok != 0 && !mi.RcMonitor.Empty() {
		return mi.RcMonitor, true
	}
	return rect{}, false
}

func argbToCOLORREF(argb uint32) uint32 {
	r := (argb >> 16) & 0xFF
	g := (argb >> 8) & 0xFF
	b := argb & 0xFF
	return (b << 16) | (g << 8) | r
}

func copyRectFromLParam(lParam uintptr) (rect, bool) {
	if lParam == 0 || procRtlMoveMemory.Find() != nil {
		return rect{}, false
	}
	var r rect
	_, _, _ = procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&r)), lParam, unsafe.Sizeof(r))
	return r, true
}

func copyNMCustomDrawFromLParam(lParam uintptr) (nmCustomDraw, bool) {
	if lParam == 0 || procRtlMoveMemory.Find() != nil {
		return nmCustomDraw{}, false
	}
	var nm nmCustomDraw
	_, _, _ = procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&nm)), lParam, unsafe.Sizeof(nm))
	return nm, true
}

var guidConsoleDisplayState = windows.GUID{
	Data1: 0x6fe69556,
	Data2: 0x704a,
	Data3: 0x47a0,
	Data4: [8]byte{0x8f, 0x24, 0xc2, 0x8d, 0x93, 0x6f, 0xda, 0x47},
}

type powerBroadcastSettingHeader struct {
	PowerSetting windows.GUID
	DataLength   uint32
}

// parseConsoleDisplayState extracts the DWORD display state (0=off, 1=on, 2=dimmed)
// from a PBT_POWERSETTINGCHANGE lParam when it carries GUID_CONSOLE_DISPLAY_STATE.
func parseConsoleDisplayState(lParam uintptr) (uint32, bool) {
	if lParam == 0 || procRtlMoveMemory.Find() != nil {
		return 0, false
	}
	var hdr powerBroadcastSettingHeader
	hdrSize := unsafe.Sizeof(hdr)
	_, _, _ = procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&hdr)), lParam, hdrSize)
	if hdr.PowerSetting != guidConsoleDisplayState || hdr.DataLength < 4 {
		return 0, false
	}
	var state uint32
	_, _, _ = procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&state)), lParam+hdrSize, unsafe.Sizeof(state))
	return state, true
}

func getDPIForPoint(pt point) uint32 {
	packed := uintptr(uint32(pt.X)) | (uintptr(uint32(pt.Y)) << 32)
	if procMonitorFromPoint.Find() == nil && procGetDpiForMonitor.Find() == nil {
		hMon, _, _ := procMonitorFromPoint.Call(packed, monitorDefaultToNearest)
		if hMon != 0 {
			var dpiX, dpiY uint32
			hr, _, _ := procGetDpiForMonitor.Call(hMon, mdtEffectiveDPI, uintptr(unsafe.Pointer(&dpiX)), uintptr(unsafe.Pointer(&dpiY)))
			if hr == 0 && dpiX > 0 {
				return dpiX
			}
		}
	}
	return 0
}

func isTaskbarRegionClippingChild(taskbarHWND uintptr, localChild rect) bool {
	if taskbarHWND == 0 || localChild.Empty() || procGetWindowRgnBox.Find() != nil {
		return false
	}
	var rgnBox rect
	boxType, _, _ := procGetWindowRgnBox.Call(taskbarHWND, uintptr(unsafe.Pointer(&rgnBox)))
	if boxType == rgnError {
		return false
	}
	if boxType == nullRegion {
		return true
	}
	if procCreateRectRgn.Find() == nil && procGetWindowRgn.Find() == nil {
		hRgn, _, _ := procCreateRectRgn.Call(0, 0, 0, 0)
		if hRgn != 0 {
			defer procDeleteObject.Call(hRgn)
			rType, _, _ := procGetWindowRgn.Call(taskbarHWND, hRgn)
			if rType != rgnError {
				if procCombineRgn.Find() == nil {
					childRgn, _, _ := procCreateRectRgn.Call(uintptr(localChild.Left), uintptr(localChild.Top), uintptr(localChild.Right), uintptr(localChild.Bottom))
					diffRgn, _, _ := procCreateRectRgn.Call(0, 0, 0, 0)
					if childRgn != 0 && diffRgn != 0 {
						defer procDeleteObject.Call(childRgn)
						defer procDeleteObject.Call(diffRgn)
						res, _, _ := procCombineRgn.Call(diffRgn, childRgn, hRgn, rgnDiff)
						if res != rgnError {
							return res != nullRegion
						}
					} else {
						if childRgn != 0 {
							_, _, _ = procDeleteObject.Call(childRgn)
						}
						if diffRgn != 0 {
							_, _, _ = procDeleteObject.Call(diffRgn)
						}
					}
				}
				if procRectInRegion.Find() == nil {
					inRgn, _, _ := procRectInRegion.Call(hRgn, uintptr(unsafe.Pointer(&localChild)))
					return inRgn == 0
				}
			}
		}
	}
	return localChild.Right <= rgnBox.Left || localChild.Left >= rgnBox.Right ||
		localChild.Bottom <= rgnBox.Top || localChild.Top >= rgnBox.Bottom
}

func getWindowStyle(hwnd uintptr) uint32 {
	if hwnd == 0 {
		return 0
	}
	v, _, _ := procGetWindowLongW.Call(hwnd, gwlStyle)
	return uint32(v)
}

func getWindowExStyle(hwnd uintptr) uint32 {
	if hwnd == 0 {
		return 0
	}
	v, _, _ := procGetWindowLongW.Call(hwnd, gwlExStyle)
	return uint32(v)
}

func setWindowStyle(hwnd uintptr, style uint32) {
	if hwnd != 0 {
		_, _, _ = procSetWindowLongW.Call(hwnd, gwlStyle, uintptr(style))
	}
}

func setWindowExStyle(hwnd uintptr, exStyle uint32) {
	if hwnd != 0 {
		_, _, _ = procSetWindowLongW.Call(hwnd, gwlExStyle, uintptr(exStyle))
	}
}

func getParentWindow(hwnd uintptr) uintptr {
	if hwnd == 0 {
		return 0
	}
	p, _, _ := procGetParent.Call(hwnd)
	return p
}

func getTopChildWindow(parent uintptr) uintptr {
	if parent == 0 {
		return 0
	}
	c, _, _ := procGetTopWindow.Call(parent)
	return c
}

func screenToClientPoint(parent uintptr, x, y int32) (int32, int32, bool) {
	if parent == 0 {
		return x, y, false
	}
	pt := point{X: x, Y: y}
	ok, _, _ := procScreenToClient.Call(parent, uintptr(unsafe.Pointer(&pt)))
	return pt.X, pt.Y, ok != 0
}

// mapScreenRectToClientOrigin uses MapWindowPoints on the full rect so mirrored
// RTL (WS_EX_LAYOUTRTL) parents return the logical origin instead of shifting by w.
func mapScreenRectToClientOrigin(parent uintptr, x, y, w, h int32) (int32, int32, bool) {
	if parent == 0 {
		return x, y, false
	}
	if procMapWindowPoints.Find() == nil {
		rc := rect{Left: x, Top: y, Right: x + w, Bottom: y + h}
		if procSetLastError.Find() == nil {
			_, _, _ = procSetLastError.Call(0)
		}
		mapped, _, err := procMapWindowPoints.Call(0, parent, uintptr(unsafe.Pointer(&rc)), 2)
		if mapped != 0 || err == windows.ERROR_SUCCESS {
			return rc.Left, rc.Top, true
		}
	}
	return screenToClientPoint(parent, x, y)
}

func getWindowProcessID(hwnd uintptr) uint32 {
	if hwnd == 0 {
		return 0
	}
	var pid uint32
	_, _, _ = procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return pid
}

func getProcessExeName(pid uint32) string {
	if pid == 0 {
		return ""
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)

	var buf [512]uint16
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err != nil || size == 0 {
		return ""
	}
	full := windows.UTF16ToString(buf[:size])
	if idx := strings.LastIndexAny(full, `\/`); idx >= 0 {
		full = full[idx+1:]
	}
	return strings.ToLower(full)
}

func setWindowImmersiveDarkMode(hwnd uintptr, dark bool) bool {
	if hwnd == 0 || procDwmSetWindowAttribute.Find() != nil {
		return false
	}
	var darkVal uint32
	if dark {
		darkVal = 1
	}
	// Windows 10 2004+ and Windows 11 use attribute 20; Windows 10 1809-1909 use attribute 19.
	if hr, _, _ := procDwmSetWindowAttribute.Call(hwnd, dwmwaUseImmersiveDarkMode, uintptr(unsafe.Pointer(&darkVal)), 4); hr == 0 {
		return true
	}
	hr, _, _ := procDwmSetWindowAttribute.Call(hwnd, dwmwaUseImmersiveDarkModeBefore20H1, uintptr(unsafe.Pointer(&darkVal)), 4)
	return hr == 0
}

// RegisterAppRestart registers cmdLine with Windows Restart Manager so updates, patches,
// or unexpected crashes relaunch WhatsMySpeed quietly in the taskbar/tray.
func RegisterAppRestart(cmdLine string) error {
	if procRegisterApplicationRestart.Find() != nil {
		return nil
	}
	ptr, err := windows.UTF16PtrFromString(cmdLine)
	if err != nil {
		return err
	}
	hr, _, _ := procRegisterApplicationRestart.Call(uintptr(unsafe.Pointer(ptr)), 0)
	if int32(hr) < 0 {
		return fmt.Errorf("RegisterApplicationRestart failed: HRESULT 0x%08x", uint32(hr))
	}
	return nil
}

// UnregisterAppRestart removes the Restart Manager registration on intentional user exit.
func UnregisterAppRestart() {
	if procUnregisterApplicationRestart.Find() != nil {
		return
	}
	_, _, _ = procUnregisterApplicationRestart.Call()
}

func getWindowVisibleBounds(hwnd uintptr) (rect, bool) {
	if hwnd == 0 {
		return rect{}, false
	}
	if procDwmGetWindowAttribute.Find() == nil {
		var r rect
		hr, _, _ := procDwmGetWindowAttribute.Call(
			hwnd,
			dwmwaExtendedFrameBounds,
			uintptr(unsafe.Pointer(&r)),
			unsafe.Sizeof(r),
		)
		if hr == 0 && !r.Empty() {
			return r, true
		}
	}
	return getWindowRect(hwnd)
}

func queryUserNotificationState() (uint32, bool) {
	if procSHQueryUserNotificationState.Find() != nil {
		return 0, false
	}
	var state uint32
	hr, _, _ := procSHQueryUserNotificationState.Call(uintptr(unsafe.Pointer(&state)))
	if hr != 0 {
		return 0, false
	}
	return state, true
}

// isTaskbarChromeClass reports whether className is a Windows shell/IME/tooltip window class
// that is never an application window or standalone third-party widget.
func isTaskbarChromeClass(className string) bool {
	switch className {
	case "Progman",
		"WorkerW",
		"Shell_TrayWnd",
		"Shell_SecondaryTrayWnd",
		"Windows.UI.Core.CoreWindow",
		"XamlExplorerHostIslandWindow",
		"TopLevelWindowForOverflowXamlIsland",
		"ControlCenterWindow",
		"NotificationCenterWindow",
		"Shell_InputSwitchTopLevelWindow",
		"MultitaskingViewFrame",
		"TaskSwitcherWnd",
		"ForegroundStaging",
		"NotifyIconOverflowWindow",
		"TaskListThumbnailWnd",
		"WinUIDesktopWin32WindowClass",
		"Windows.UI.Composition.DesktopWindowContentBridge",
		"Windows.UI.Input.InputSite.WindowClass",
		"Xaml_WindowedPopupClass",
		"TaskbarFrame",
		"PopupHost",
		"SIBTranslucentLayer",
		"DV2ControlHost",
		"tooltips_class32",
		"SysShadow",
		"IME",
		"MSCTFIME UI":
		return true
	default:
		low := strings.ToLower(className)
		return strings.Contains(low, "tooltip") || strings.Contains(low, "popup") || strings.Contains(low, "shadow")
	}
}

// isTaskbarWidgetExcludedWindow reports whether a top-level window is Windows taskbar/shell chrome
// or a taskbar-wide styling overlay (such as TranslucentTB/RoundedTB) rather than a third-party widget.
func isTaskbarWidgetExcludedWindow(className, exeName string) bool {
	if isTaskbarChromeClass(className) {
		return true
	}
	switch strings.ToLower(exeName) {
	case "explorer.exe",
		"startmenuexperiencehost.exe",
		"searchhost.exe",
		"searchapp.exe",
		"shellexperiencehost.exe",
		"shellhost.exe",
		"textinputhost.exe",
		"lockapp.exe",
		"translucenttb.exe",
		"roundedtb.exe",
		"f.lux.exe":
		return true
	default:
		return false
	}
}

// isShellOrFlyoutWindow reports whether a window belongs to the Windows desktop,
// taskbar, Alt+Tab switcher, Start/Search, tray overflow, or shell flyouts that
// should never hide the taskbar speed meter.
func isShellOrFlyoutWindow(className, exeName string) bool {
	if isTaskbarWidgetExcludedWindow(className, exeName) {
		return true
	}

	switch strings.ToLower(exeName) {
	case "widgets.exe",
		"widgetboard.exe",
		"wallpaper32.exe",
		"wallpaper64.exe",
		"webwallpaper32.exe",
		"lively.exe",
		"rainmeter.exe",
		"twinkle tray.exe",
		"monitorian.exe":
		return true
	}
	return false
}

// trimProcessWorkingSet asks Windows to move cold, unreferenced startup or closed-window
// pages out of the active working set without altering active allocations.
func trimProcessWorkingSet() {
	if procGetCurrentProcess.Find() != nil || procSetProcessWorkingSetSize.Find() != nil {
		return
	}
	hProc, _, _ := procGetCurrentProcess.Call()
	if hProc == 0 {
		return
	}
	const trimAll = ^uintptr(0)
	_, _, _ = procSetProcessWorkingSetSize.Call(hProc, trimAll, trimAll)
}
