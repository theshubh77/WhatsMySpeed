package ui

import (
	"strings"
	"unsafe"

	"github.com/WhatsMySpeed/WhatsMySpeed/assets"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/config"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/network"
)

const (
	trayIconID uint32 = 1

	cmdOpenWindow      uint32 = 1000
	cmdShowBoth        uint32 = 1001
	cmdDownloadOnly    uint32 = 1002
	cmdUploadOnly      uint32 = 1003
	cmdHideSpeed       uint32 = 1004
	cmdUnitBytes       uint32 = 1005
	cmdUnitBits        uint32 = 1006
	cmdScaleAuto       uint32 = 1032
	cmdScaleKilo       uint32 = 1033
	cmdScaleMega       uint32 = 1034
	cmdScaleGiga       uint32 = 1035
	cmdDecAuto         uint32 = 1036
	cmdDec0            uint32 = 1037
	cmdDec1            uint32 = 1038
	cmdDec2            uint32 = 1039
	cmdRefresh1s       uint32 = 1040
	cmdRefresh2s       uint32 = 1041
	cmdRefresh3s       uint32 = 1042
	cmdRefresh5s       uint32 = 1043
	cmdArrowClassic    uint32 = 1007
	cmdLabelUD         uint32 = 1008
	cmdLabelWords      uint32 = 1009
	cmdArrowCaret      uint32 = 1027
	cmdArrowTriangle   uint32 = 1028
	cmdArrowFatFill    uint32 = 1029
	cmdLayoutStackU    uint32 = 1010
	cmdLayoutStackD    uint32 = 1011
	cmdLayoutInline    uint32 = 1012
	cmdLayoutComp      uint32 = 1013
	cmdRunSpeedTest    uint32 = 1014
	cmdAutoStart       uint32 = 1015
	cmdToggleHistory   uint32 = 1030
	cmdThemeSystem     uint32 = 1016
	cmdThemeDark       uint32 = 1017
	cmdThemeLight      uint32 = 1018
	cmdExit            uint32 = 1019
	cmdCustomizeWidget uint32 = 1020
	cmdOpenPosition    uint32 = 1026
	cmdOpenAbout       uint32 = 1031
	cmdPosTray         uint32 = 1021
	cmdPosLeft         uint32 = 1022
	cmdPosResetOffset  uint32 = 1023
	cmdPosCustom       uint32 = 1024
	cmdLockPosition    uint32 = 1025
	cmdAdapterBase     uint32 = 2000
	cmdAdapterMax      uint32 = 2099
	maxMenuAdapters           = int(cmdAdapterMax - cmdAdapterBase + 1)
)

// TrayManager owns the Shell_NotifyIconW icon and popup context menu.
type TrayManager struct {
	hwnd     uintptr
	hIcon    uintptr
	dpi      uint32
	isLight  bool
	trayARGB uint32
	added    bool
	lastTip  string
	menuFont string
}

// NewTrayManager creates a TrayManager bound to the message window hwnd.
func NewTrayManager(hwnd uintptr) *TrayManager {
	return &TrayManager{hwnd: hwnd}
}

func (t *TrayManager) buildNID(flags uint32, tip string) notifyIconDataW {
	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = t.hwnd
	nid.UID = trayIconID
	nid.UFlags = flags
	nid.UCallbackMessage = wmTrayCallback
	nid.HIcon = t.hIcon
	if tip != "" {
		copyUTF16Fixed(nid.SzTip[:], tip)
	}
	return nid
}

// SyncIcon ensures the system tray icon is registered and sized for the current DPI.
func (t *TrayManager) SyncIcon(dpi uint32, colors ThemeColors, forceReadd bool) error {
	needNewIcon := t.hIcon == 0 || t.dpi != dpi || t.isLight != colors.IsLight || t.trayARGB != colors.TrayIconARGB
	var oldIcon uintptr

	if needNewIcon {
		w, h := getSmallIconMetrics(dpi)
		newIcon, err := CreatePNGHICON(assets.AppLogoPNG, w, h)
		if err != nil {
			newIcon, err = CreateTrayHICON(assets.IconGaugeBold, dpi, colors.TrayIconARGB)
			if err != nil {
				return err
			}
		}
		oldIcon = t.hIcon
		t.hIcon = newIcon
		t.dpi = dpi
		t.isLight = colors.IsLight
		t.trayARGB = colors.TrayIconARGB
	}

	if !t.added || forceReadd {
		tip := t.lastTip
		if tip == "" {
			tip = config.AppName
		}
		nid := t.buildNID(nifMessage|nifIcon|nifTip, tip)
		ok, _, _ := procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
		t.added = ok != 0
	} else if needNewIcon {
		nid := t.buildNID(nifIcon, "")
		ok, _, _ := procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
		if ok == 0 {
			tip := t.lastTip
			if tip == "" {
				tip = config.AppName
			}
			addNid := t.buildNID(nifMessage|nifIcon|nifTip, tip)
			addOK, _, _ := procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&addNid)))
			t.added = addOK != 0
		}
	}

	if oldIcon != 0 {
		_, _, _ = procDestroyIcon.Call(oldIcon)
	}
	return nil
}

// UpdateTooltip updates the tray hover tooltip when text changes.
func (t *TrayManager) UpdateTooltip(tip string) {
	if !t.added || tip == t.lastTip {
		return
	}
	nid := t.buildNID(nifTip, tip)
	ok, _, _ := procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
	if ok != 0 {
		t.lastTip = tip
		return
	}
	t.added = false
	t.lastTip = tip
	_ = t.SyncIcon(t.dpi, ThemeColors{IsLight: t.isLight, TrayIconARGB: t.trayARGB}, true)
}

// DismissMenu closes any open context menu immediately.
func (t *TrayManager) DismissMenu() {
	dismissActivePopupMenu()
}

// Remove deletes the system tray icon and frees its HICON resource.
func (t *TrayManager) Remove() {
	t.DismissMenu()
	if t.added {
		nid := t.buildNID(0, "")
		_, _, _ = procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
		t.added = false
	}
	if t.hIcon != 0 {
		_, _, _ = procDestroyIcon.Call(t.hIcon)
		t.hIcon = 0
	}
}

func resetPositionDefaults(cfg config.Config) config.Config {
	def := config.Default()
	cfg.WidgetPosition = def.WidgetPosition
	cfg.LockPosition = def.LockPosition
	cfg.PositionOffsetX = def.PositionOffsetX
	return cfg
}

func buildContextMenuItems(cfg config.Config, autoStart bool) []menuItemSpec {
	items, _ := buildContextMenuItemsWithAdapters(cfg, autoStart, nil)
	return items
}

func buildContextMenuItemsWithAdapters(cfg config.Config, autoStart bool, adapters []network.AdapterInfo) ([]menuItemSpec, []network.AdapterInfo) {
	choices := buildAdapterPickerChoices(cfg, adapters)
	if len(choices) > maxMenuAdapters {
		selectedIdx := -1
		if cfg.NetworkAdapter != "" {
			for i, ch := range choices {
				if strings.EqualFold(config.NormalizeAdapterGUID(ch.GUID), config.NormalizeAdapterGUID(cfg.NetworkAdapter)) {
					selectedIdx = i
					break
				}
			}
		}
		if selectedIdx >= maxMenuAdapters {
			selected := choices[selectedIdx]
			choices = append(choices[:maxMenuAdapters-1], selected)
		} else {
			choices = choices[:maxMenuAdapters]
		}
	}

	adapterItems := make([]menuItemSpec, 0, len(choices))
	normSaved := config.NormalizeAdapterGUID(cfg.NetworkAdapter)
	for i, ch := range choices {
		label := ch.DisplayName()
		if ch.GUID == "" {
			label = "Auto (All Active)"
		} else if !ch.Connected && adapters != nil {
			label += " (Offline)"
		}
		adapterItems = append(adapterItems, menuItemSpec{
			id:      cmdAdapterBase + uint32(i),
			text:    label,
			isRadio: true,
			checked: strings.EqualFold(config.NormalizeAdapterGUID(ch.GUID), normSaved),
		})
	}

	rate := config.NormalizeSampleRateSec(cfg.SampleRateSec)
	items := []menuItemSpec{
		{id: cmdOpenWindow, text: "Open WhatsMySpeed", isDefault: true},
		{id: cmdRunSpeedTest, text: "Run Speed Test"},
		{id: cmdCustomizeWidget, text: "Customize..."},
		{isSep: true},
		{id: cmdShowBoth, text: "Show Both", isRadio: true, checked: cfg.DisplayMode == config.ModeBoth},
		{id: cmdDownloadOnly, text: "Download Only", isRadio: true, checked: cfg.DisplayMode == config.ModeDownload},
		{id: cmdUploadOnly, text: "Upload Only", isRadio: true, checked: cfg.DisplayMode == config.ModeUpload},
		{id: cmdHideSpeed, text: "Hide Speed", isRadio: true, checked: cfg.DisplayMode == config.ModeHide},
		{isSep: true},
		{
			text: "Layout",
			children: []menuItemSpec{
				{id: cmdLayoutStackU, text: "Upload on Top", isRadio: true, checked: cfg.Layout == config.LayoutStackedUp},
				{id: cmdLayoutStackD, text: "Download on Top", isRadio: true, checked: cfg.Layout == config.LayoutStackedDown},
				{id: cmdLayoutInline, text: "Inline (Side by Side)", isRadio: true, checked: cfg.Layout == config.LayoutInline},
				{id: cmdLayoutComp, text: "Compact", isRadio: true, checked: cfg.Layout == config.LayoutCompact},
			},
		},
		{
			text: "Label Style",
			children: []menuItemSpec{
				{id: cmdArrowClassic, text: "Line Arrows", isRadio: true, checked: cfg.LabelStyle == config.LabelArrows && cfg.ArrowStyle == config.ArrowClassic},
				{id: cmdArrowCaret, text: "Angle Chevrons", isRadio: true, checked: cfg.LabelStyle == config.LabelArrows && cfg.ArrowStyle == config.ArrowCaret},
				{id: cmdArrowTriangle, text: "Solid Triangles", isRadio: true, checked: cfg.LabelStyle == config.LabelArrows && cfg.ArrowStyle == config.ArrowTriangle},
				{id: cmdArrowFatFill, text: "Bold Arrows", isRadio: true, checked: cfg.LabelStyle == config.LabelArrows && cfg.ArrowStyle == config.ArrowFatFill},
				{isSep: true},
				{id: cmdLabelUD, text: "U / D (Short Letters)", isRadio: true, checked: cfg.LabelStyle == config.LabelUD},
				{id: cmdLabelWords, text: "Up / Down (Full Words)", isRadio: true, checked: cfg.LabelStyle == config.LabelWords},
			},
		},
		{
			text: "Position",
			children: []menuItemSpec{
				{id: cmdPosTray, text: "Near Tray", isRadio: true, checked: cfg.WidgetPosition == config.PositionNearTray},
				{id: cmdPosLeft, text: "Left Side", isRadio: true, checked: cfg.WidgetPosition == config.PositionLeft},
				{id: cmdPosCustom, text: "Custom", isRadio: true, checked: cfg.WidgetPosition == config.PositionCustom},
				{isSep: true},
				{id: cmdLockPosition, text: "Lock Drag", checked: cfg.LockPosition},
				{id: cmdPosResetOffset, text: "Reset Position"},
				{isSep: true},
				{id: cmdOpenPosition, text: "Position Settings..."},
			},
		},
		{
			text: "Theme",
			children: []menuItemSpec{
				{id: cmdThemeSystem, text: "System (Auto)", isRadio: true, checked: cfg.Theme == config.ThemeSystem},
				{id: cmdThemeDark, text: "Dark", isRadio: true, checked: cfg.Theme == config.ThemeDark},
				{id: cmdThemeLight, text: "Light", isRadio: true, checked: cfg.Theme == config.ThemeLight},
			},
		},
		{isSep: true},
		{
			text: "Speed Unit",
			children: []menuItemSpec{
				{id: cmdUnitBytes, text: "Bytes/s (KB/s, MB/s)", isRadio: true, checked: cfg.SpeedUnit == config.UnitBytes},
				{id: cmdUnitBits, text: "Bits/s (Kbps, Mbps)", isRadio: true, checked: cfg.SpeedUnit == config.UnitBits},
				{isSep: true},
				{id: cmdScaleAuto, text: "Lock: Auto", isRadio: true, checked: cfg.SpeedScale == config.ScaleAuto},
				{id: cmdScaleKilo, text: "Lock to " + unitTierLabel(cfg.SpeedUnit, config.ScaleKilo), isRadio: true, checked: cfg.SpeedScale == config.ScaleKilo},
				{id: cmdScaleMega, text: "Lock to " + unitTierLabel(cfg.SpeedUnit, config.ScaleMega), isRadio: true, checked: cfg.SpeedScale == config.ScaleMega},
				{id: cmdScaleGiga, text: "Lock to " + unitTierLabel(cfg.SpeedUnit, config.ScaleGiga), isRadio: true, checked: cfg.SpeedScale == config.ScaleGiga},
				{isSep: true},
				{id: cmdDecAuto, text: "Decimals: Auto", isRadio: true, checked: cfg.SpeedDecimals == config.DecimalsAuto},
				{id: cmdDec0, text: "Decimals: 0", isRadio: true, checked: cfg.SpeedDecimals == config.Decimals0},
				{id: cmdDec1, text: "Decimals: 0.1", isRadio: true, checked: cfg.SpeedDecimals == config.Decimals1},
				{id: cmdDec2, text: "Decimals: 0.12", isRadio: true, checked: cfg.SpeedDecimals == config.Decimals2},
			},
		},
		{
			text: "Refresh Rate",
			children: []menuItemSpec{
				{id: cmdRefresh1s, text: "1s (Default)", isRadio: true, checked: rate == 1},
				{id: cmdRefresh2s, text: "2s", isRadio: true, checked: rate == 2},
				{id: cmdRefresh3s, text: "3s", isRadio: true, checked: rate == 3},
				{id: cmdRefresh5s, text: "5s", isRadio: true, checked: rate == 5},
			},
		},
		{
			text:     "Network Adapter",
			children: adapterItems,
		},
		{isSep: true},
		{id: cmdToggleHistory, text: "Record History", checked: cfg.HistoryEnabled},
		{id: cmdAutoStart, text: "Start with Windows", checked: autoStart},
		{isSep: true},
		{id: cmdOpenAbout, text: "About..."},
		{id: cmdExit, text: "Exit"},
	}
	return items, choices
}

// ShowContextMenu displays the custom DPI-scaled popup menu at the cursor position
// and returns the selected command ID (or 0 if dismissed).
func (t *TrayManager) ShowContextMenu(cfg config.Config, autoStart bool) uint32 {
	cmd, _ := t.ShowContextMenuWithAdapters(cfg, autoStart)
	return cmd
}

// ShowContextMenuWithAdapters displays the popup menu with live network adapters
// and returns both the selected command ID and the adapter choice slice backing dynamic IDs.
func (t *TrayManager) ShowContextMenuWithAdapters(cfg config.Config, autoStart bool) (uint32, []network.AdapterInfo) {
	var pt point
	_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	dpi := t.dpi
	if dpi == 0 {
		dpi = getSystemDPI()
	}
	if tb := findPrimaryTaskbarWindow(); tb != 0 {
		if tbDPI := getWindowDPI(tb); tbDPI > 0 {
			dpi = tbDPI
		}
	}
	if t.menuFont == "" {
		t.menuFont = ResolveTaskbarFontName()
	}

	var adapters []network.AdapterInfo
	if list, err := network.ListAdapters(); err == nil {
		adapters = list
	}
	items, choices := buildContextMenuItemsWithAdapters(cfg, autoStart, adapters)
	pal := resolveMenuPalette(cfg)

	// Foreground host first so SetForegroundWindow on the popup menu always succeeds.
	if t.hwnd != 0 {
		_, _, _ = procSetForegroundWindow.Call(t.hwnd)
	}
	return showCustomPopupMenu(t.hwnd, pt, dpi, t.menuFont, pal, items), choices
}
