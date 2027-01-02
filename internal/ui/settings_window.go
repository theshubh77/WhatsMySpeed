package ui

import (
	"context"
	"fmt"
	"math"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/WhatsMySpeed/WhatsMySpeed/assets"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/config"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/network"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/speedtest"
	"golang.org/x/sys/windows"
)

const (
	settingsClassName = "WhatsMySpeedDashboardWindow"
	sponsorURL        = "https://github.com/sponsors/theshubh77"
	buyMeACoffeeURL   = "https://buymeacoffee.com/theshubh77"
	repoURL           = "https://github.com/theshubh77/WhatsMySpeed"
	storeURL          = "https://apps.microsoft.com/store/detail/9NJJNDC6VC3Q?cid=DevShareMCLPCS"
	storeReviewURL    = "ms-windows-store://review/?ProductId=9NJJNDC6VC3Q"
	storeUpdatesURL   = "ms-windows-store://downloadsandupdates"
	releasesURL       = repoURL + "/releases/latest"
	latestReleaseAPI  = "https://api.github.com/repos/theshubh77/WhatsMySpeed/releases/latest"
	changelogURL      = repoURL + "/blob/main/CHANGELOG.md"
	privacyURL        = repoURL + "/blob/main/PRIVACY.md"
	linkedinURL       = "https://www.linkedin.com/in/theshubh77"

	baseWindowW        = 636
	baseWindowH        = 668
	timerAnimID        = 10
	animIntervalMs     = 10
	switchAnimDuration = 0.16
)

type settingsTab int

const (
	tabGeneral settingsTab = iota
	tabCustomize
	tabPosition
	tabAbout
)

type labelArrowBitmapPair struct {
	style      config.ArrowStyle
	upBmp      uintptr
	upBuf      []byte
	downBmp    uintptr
	downBuf    []byte
	selUpBmp   uintptr
	selUpBuf   []byte
	selDownBmp uintptr
	selDownBuf []byte
}

type controlAction int

const (
	actNone controlAction = iota
	actSpeedTestToggle
	actTabGeneral
	actTabCustomize
	actTabPosition
	actTabAbout
	actPreviewDarkBg
	actPreviewLightBg
	actPageScrollbar
	actThemeLight
	actThemeDark
	actThemeSystem
	actModeBoth
	actModeDownload
	actModeUpload
	actModeHide
	actLabelDropdown
	actLabelOption
	actLabelDropdownDismiss
	actLabelArrows
	actLabelUD
	actLabelWords
	actLayoutStackU
	actLayoutStackD
	actLayoutInline
	actLayoutCompact
	actUnitBytes
	actUnitBits
	actCustomizeAdvancedToggle
	actScaleAuto
	actScaleKilo
	actScaleMega
	actScaleGiga
	actDecAuto
	actDec0
	actDec1
	actDec2
	actAdapterDropdown
	actAdapterOption
	actAdapterDropdownDismiss
	actAdapterScrollbar
	actLabelScrollbar
	actSampleRate1
	actSampleRate2
	actSampleRate3
	actSampleRate5
	actValueAnimDropdown
	actValueAnimOption
	actValueAnimDropdownDismiss
	actValueAnimScrollbar
	actPosTray
	actPosLeft
	actPosCustom
	actLockPosition
	actOffsetMinus
	actOffsetReset
	actOffsetPlus
	actResetPosition
	actFontDropdown
	actFontOption
	actFontDropdownDismiss
	actFontSearchFocus
	actFontSearchClear
	actFontScrollbar
	actFontSizeReset
	actSliderFontSize
	actSliderOpacity
	actSliderItemSpacing
	actItemSpacingReset
	actSliderLabelGap
	actLabelGapReset
	actWeightRegular
	actWeightMedium
	actWeightBold
	actFontItalic
	actPillToggle
	actColorTargetBoth
	actColorTargetIcon
	actColorTargetValue
	actDownloadColorOption
	actDownloadColorPicker
	actUploadColorOption
	actUploadColorPicker
	actResetCustom
	actAutoStart
	actTrayIconToggle
	actHistoryToggle
	actHistModeHourly
	actHistModeDaily
	actHistModeTests
	actHistClear
	actHistShowMore
	actHistBar
	actConfirmYes
	actConfirmNo
	actConfirmDismiss
	actSupportBMC
	actSupportClose
	actSupportDismiss
	actSupportDontShowToggle
	actGitHub
	actSponsor
	actLinkedIn
	actAboutCoffee
	actAboutRate
	actAboutCheckUpdate
	actAboutChangelog
	actAboutPrivacy
)

type uiControl struct {
	action   controlAction
	bounds   rect
	label    string
	dataStr  string
	dataInt  int
	selected bool
	disabled bool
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
	app            *App
	hwnd           uintptr
	hwndAtomic     atomic.Uintptr
	classReg       bool
	hIconSmall     uintptr
	hIconBig       uintptr
	dpi            uint32
	clientW        int32
	clientH        int32
	hoveredAct     controlAction
	hoveredDataStr string
	hoveredBounds  rect
	tooltipReady   bool
	tracking       bool
	activeTab      settingsTab
	fontFamilies   []string
	controls       []uiControl

	activeSlider       controlAction
	activeSliderBounds rect
	fontPickerOpen     bool
	fontSearch         string
	fontPickerScroll   int
	fontScrollAnim     dropdownScrollState
	hoveredFontIdx     int
	fontTriggerBounds  rect
	fontScrollTrack    rect
	fontScrollDragging bool
	fontPickerVisible  int
	fontPickerTotal    int
	fontSideLocked     bool
	fontOpenAbove      bool

	labelPickerOpen       bool
	labelPickerScroll     int
	labelScrollAnim       dropdownScrollState
	labelPickerVisible    int
	labelPickerTotal      int
	labelSideLocked       bool
	labelOpenAbove        bool
	hoveredLabelIdx       int
	labelTriggerBounds    rect
	labelScrollTrack      rect
	labelScrollDragging   bool
	adapterPickerOpen     bool
	adapterChoices        []network.AdapterInfo
	adapterTriggerBounds  rect
	adapterScrollTrack    rect
	adapterScrollDragging bool
	hoveredAdapterIdx     int
	adapterPickerScroll   int
	adapterScrollAnim     dropdownScrollState
	adapterPickerVisible  int
	adapterPickerTotal    int
	adapterSideLocked     bool
	adapterOpenAbove      bool
	valueAnimPickerOpen   bool
	valueAnimTriggerBounds rect
	valueAnimScrollTrack  rect
	valueAnimScrollDragging bool
	hoveredValueAnimIdx   int
	valueAnimPickerScroll int
	valueAnimScrollAnim   dropdownScrollState
	valueAnimPickerVisible int
	valueAnimPickerTotal  int
	valueAnimSideLocked   bool
	valueAnimOpenAbove    bool

	previewAnimActive  bool
	previewAnimType    config.ValueAnimation
	previewAnimStart   time.Time
	previewAnimPos     float64
	previewAnimFlip    bool
	previewPrevUpBps   float64
	previewPrevDnBps   float64
	previewNextUpBps   float64
	previewNextDnBps   float64
	previewPrevUpFmt   network.FormattedSpeed
	previewPrevDnFmt   network.FormattedSpeed
	previewNextUpFmt   network.FormattedSpeed
	previewNextDnFmt   network.FormattedSpeed
	previewHasLast     bool
	previewLastUpBps   float64
	previewLastDnBps   float64
	previewLastUpFmt   network.FormattedSpeed
	previewLastDnFmt   network.FormattedSpeed
	previewLastScale   config.SpeedScale
	previewLastDec     config.SpeedDecimals
	previewLastUnit       config.SpeedUnit
	previewMetricsValid   bool
	previewMetricsKey     previewMetricsKey
	previewMetrics        layoutMetrics
	previewResValid       bool
	previewResKey         previewRenderKey
	previewFont           uintptr
	previewFmtNear        uintptr
	previewUpBmp          uintptr
	previewUpBuf          []byte
	previewDownBmp        uintptr
	previewDownBuf        []byte
	previewDownValBrush   uintptr
	previewUpValBrush     uintptr
	previewDownIndBrush   uintptr
	previewUpIndBrush     uintptr
	previewBgOverride     int
	labelArrowCache       []labelArrowBitmapPair
	customizeAdvancedOpen bool

	historyMode           historyViewMode
	historyExpanded       bool
	pendingConfirm        confirmKind
	supportPromptOpen     bool
	supportPromptDontShow bool
	supportPromptTimerOn  bool
	supportPromptAnim     tweenState

	pageScroll         [4]int32
	pageMaxScroll      [4]int32
	pageScrollTrack    rect
	pageScrollDragging bool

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
	aboutLogoBmp      uintptr
	aboutLogoBuf      []byte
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
	ghSponsorBmp      uintptr
	ghSponsorBuf      []byte
	bmcBmp            uintptr
	bmcBuf            []byte
	bmcBtnBmp         uintptr
	bmcBtnBuf         []byte
	bmcBtnW           int32
	bmcBtnH           int32
	bmcBtnDPI         uint32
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
	caretLeftBmp      uintptr
	caretLeftBuf      []byte
	caretRightBmp     uintptr
	caretRightBuf     []byte
	switchOnBmp       uintptr
	switchOnBuf       []byte
	switchOffBmp      uintptr
	switchOffBuf      []byte
	switchOffHoverBmp uintptr
	switchOffHoverBuf []byte
	switchAnimBuf     []byte
	themeSlideBuf     []byte
	navSlideBuf       []byte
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

	updMu         sync.Mutex
	updCancel     context.CancelFunc
	updState      updateCheckState
	updLatestTag  string
	updReleaseURL string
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
	themeAnimating   bool
	navTabAnim       tweenState
	tabEnterAnim     tweenState
	histSwitchAnim   tweenState
	pillSwitchAnim   tweenState
	lockSwitchAnim   tweenState
	traySwitchAnim   tweenState
	advancedAnim     tweenState
	tooltipAnim      tweenState
	lastTipText      string
	lastTipAnchor    rect
	hoverFade        tweenState
	prevHoverAct     controlAction
	prevHoverDataStr string
	prevHoverFade    tweenState
	pressedAct       controlAction
	colorPickerOpen bool
	pressedDataStr   string
	pressFade        tweenState
}

// NewSettingsWindow creates a SettingsWindow bound to app.
func NewSettingsWindow(app *App) *SettingsWindow {
	initPos := 0.0
	initTheme := 2.0
	initHist := 1.0
	initPill := 0.0
	initLock := 0.0
	initTray := 1.0
	if app != nil {
		if app.cfg.StartWithWindows {
			initPos = 1.0
		}
		initTheme = themeIdxFromMode(app.cfg.Theme)
		initHist = togglePosFromBool(app.cfg.HistoryEnabled)
		initPill = togglePosFromBool(app.cfg.WidgetStyle == config.StylePill)
		initLock = togglePosFromBool(app.cfg.LockPosition)
		initTray = togglePosFromBool(!app.cfg.HideTrayIcon)
	}
	return &SettingsWindow{
		app: app,
		stProgress: speedtest.Progress{
			Phase: speedtest.PhaseIdle,
		},
		hoveredFontIdx:      -1,
		hoveredLabelIdx:     -1,
		hoveredAdapterIdx:   -1,
		hoveredValueAnimIdx: -1,
		stGaugeScaleMax:   1000,
		switchPos:       initPos,
		switchFrom:      initPos,
		switchTarget:    initPos,
		themePos:        initTheme,
		themeFrom:       initTheme,
		themeTarget:     initTheme,
		tabEnterAnim:    tweenState{pos: 1, from: 1, target: 1},
		histSwitchAnim:  tweenState{pos: initHist, from: initHist, target: initHist},
		pillSwitchAnim:  tweenState{pos: initPill, from: initPill, target: initPill},
		lockSwitchAnim:  tweenState{pos: initLock, from: initLock, target: initLock},
		traySwitchAnim:  tweenState{pos: initTray, from: initTray, target: initTray},
	}
}

func (w *SettingsWindow) isWindowLightTheme() bool {
	return resolveThemeIsLight(w.app.cfg.Theme)
}

// Show displays and focuses the WhatsMySpeed window.
func (w *SettingsWindow) Show(startSpeedTest bool) {
	if startSpeedTest {
		w.showWithTab(true, tabGeneral)
		return
	}
	w.showWithTab(false, w.activeTab)
}

// ShowHome opens and focuses the WhatsMySpeed window directly on the Home tab.
func (w *SettingsWindow) ShowHome() {
	w.showWithTab(false, tabGeneral)
}

// ShowCustomize opens and focuses the WhatsMySpeed window directly on the Customize tab.
func (w *SettingsWindow) ShowCustomize() {
	w.showWithTab(false, tabCustomize)
}

// ShowPosition opens and focuses the WhatsMySpeed window directly on the Position tab.
func (w *SettingsWindow) ShowPosition() {
	w.showWithTab(false, tabPosition)
}

// ShowAbout opens and focuses the WhatsMySpeed window directly on the About tab.
func (w *SettingsWindow) ShowAbout() {
	w.showWithTab(false, tabAbout)
}

func (w *SettingsWindow) showWithTab(startSpeedTest bool, tab settingsTab) {
	w.activeTab = tab
	w.pendingConfirm = confirmNone
	if startSpeedTest && w.supportPromptOpen {
		w.supportPromptOpen = false
		w.supportPromptDontShow = false
		w.supportPromptAnim.snap(0.0)
		w.releaseSupportBMCBitmap()
	}
	if w.hwnd == 0 {
		if err := w.create(); err != nil {
			return
		}
	}
	if tab == tabCustomize && w.customizeAdvancedOpen && len(w.adapterChoices) == 0 {
		if list, err := network.ListAdapters(); err == nil {
			w.adapterChoices = list
			w.syncSavedAdapterName(list)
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

	w.syncAllControlAnimations(false)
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
	w.scheduleSupportPrompt()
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
	w.syncAllControlAnimations(true)
	w.applyTitleBarTheme()
	if w.isVisible() {
		w.invalidate()
	}
}

// NotifySampleUpdated refreshes the live header readout and drives Live Preview animations when visible.
func (w *SettingsWindow) NotifySampleUpdated() {
	if !w.isVisible() {
		return
	}
	w.syncPreviewAnimationOnSample()
	w.invalidate()
}

func (w *SettingsWindow) stopPreviewAnim() {
	w.previewAnimActive = false
	w.previewAnimPos = 1.0
}

// previewMetricsKey caches real taskbar layout metrics for the Live Preview card.
type previewMetricsKey struct {
	dpi           uint32
	tbW           int32
	tbH           int32
	displayMode   config.DisplayMode
	layout        config.OverlayLayout
	labelStyle    config.LabelStyle
	arrowStyle    config.ArrowStyle
	speedUnit     config.SpeedUnit
	speedScale    config.SpeedScale
	speedDecimals config.SpeedDecimals
	fontFamily    string
	fontWeight    config.FontWeight
	fontItalic    bool
	fontSize      int
	widgetPadding config.WidgetPadding
	itemSpacing   int
	labelGap      int
}

func (w *SettingsWindow) resolvePreviewMetrics(dpi uint32, cfg config.Config) layoutMetrics {
	tbW := scaleDPIInt(1920, dpi)
	tbH := scaleDPIInt(48, dpi)
	if w.app != nil && w.app.lastTaskbarWidth > w.app.lastTaskbarHeight && w.app.lastTaskbarHeight > 0 {
		tbW = w.app.lastTaskbarWidth
		tbH = w.app.lastTaskbarHeight
	}
	key := previewMetricsKey{
		dpi:           dpi,
		tbW:           tbW,
		tbH:           tbH,
		displayMode:   cfg.DisplayMode,
		layout:        cfg.Layout,
		labelStyle:    cfg.LabelStyle,
		arrowStyle:    cfg.ArrowStyle,
		speedUnit:     cfg.SpeedUnit,
		speedScale:    cfg.SpeedScale,
		speedDecimals: cfg.SpeedDecimals,
		fontFamily:    cfg.FontFamily,
		fontWeight:    cfg.FontWeight,
		fontItalic:    cfg.FontItalic,
		fontSize:      cfg.FontSize,
		widgetPadding: cfg.WidgetPadding,
		itemSpacing:   cfg.ItemSpacing,
		labelGap:      cfg.LabelGap,
	}
	if w.previewMetricsValid && w.previewMetricsKey == key {
		return w.previewMetrics
	}
	var m layoutMetrics
	if w.app != nil {
		m = w.app.computeMetrics(dpi, tbW, tbH)
	}
	w.previewMetricsKey = key
	w.previewMetrics = m
	w.previewMetricsValid = true
	return m
}

type previewRenderKey struct {
	fontFace    string
	fontWeight  int32
	fontItalic  bool
	fontPx      int32
	arrowStyle  config.ArrowStyle
	iconSize    int32
	labelStyle  config.LabelStyle
	downValARGB uint32
	upValARGB   uint32
	downARGB    uint32
	upARGB      uint32
}

func (w *SettingsWindow) releasePreviewRenderResources() {
	if w.previewFont != 0 {
		_, _, _ = procGdipDeleteFont.Call(w.previewFont)
		w.previewFont = 0
	}
	if w.previewFmtNear != 0 {
		_, _, _ = procGdipDeleteStringFormat.Call(w.previewFmtNear)
		w.previewFmtNear = 0
	}
	for _, b := range []*uintptr{&w.previewUpBmp, &w.previewDownBmp} {
		if *b != 0 {
			_, _, _ = procGdipDisposeImage.Call(*b)
			*b = 0
		}
	}
	w.previewUpBuf, w.previewDownBuf = nil, nil
	for _, br := range []*uintptr{&w.previewDownValBrush, &w.previewUpValBrush, &w.previewDownIndBrush, &w.previewUpIndBrush} {
		if *br != 0 {
			_, _, _ = procGdipDeleteBrush.Call(*br)
			*br = 0
		}
	}
	w.previewResValid = false
	w.previewResKey = previewRenderKey{}
}

func (w *SettingsWindow) ensurePreviewRenderResources(key previewRenderKey) bool {
	if w.previewResValid && w.previewResKey == key && w.previewFont != 0 && w.previewFmtNear != 0 {
		return true
	}
	w.releasePreviewRenderResources()

	screenDC, _, _ := procGetDC.Call(0)
	if screenDC != 0 {
		defer procReleaseDC.Call(0, screenDC)
	}
	font, fErr := gpCreateFontPxStyled(screenDC, key.fontFace, key.fontPx, key.fontWeight, key.fontItalic)
	if fErr != nil || font == 0 {
		font, _ = gpCreateFontPxStyled(screenDC, "Segoe UI", key.fontPx, key.fontWeight, key.fontItalic)
	}
	if font == 0 {
		return false
	}
	fmtNear, _ := gpCreateTypographicStringFormat(gpStringAlignmentNear, gpStringAlignmentCenter)
	if fmtNear == 0 {
		_, _, _ = procGdipDeleteFont.Call(font)
		return false
	}

	w.previewFont = font
	w.previewFmtNear = fmtNear
	w.previewDownValBrush, _ = gpCreateSolidBrush(key.downValARGB)
	w.previewUpValBrush, _ = gpCreateSolidBrush(key.upValARGB)
	w.previewDownIndBrush, _ = gpCreateSolidBrush(key.downARGB)
	w.previewUpIndBrush, _ = gpCreateSolidBrush(key.upARGB)
	if key.labelStyle == config.LabelArrows && key.iconSize > 0 {
		upAsset, downAsset := PhosphorArrowAssetPaths(key.arrowStyle)
		w.previewUpBmp, w.previewUpBuf, _ = RasterizeSVGToBitmap(upAsset, key.iconSize, key.iconSize, key.upARGB)
		w.previewDownBmp, w.previewDownBuf, _ = RasterizeSVGToBitmap(downAsset, key.iconSize, key.iconSize, key.downARGB)
	}
	w.previewResKey = key
	w.previewResValid = true
	return true
}

func (w *SettingsWindow) currentPreviewSampleBps() (dlBps, ulBps float64) {
	if w.app != nil && (w.app.currentSample.DownloadBytesPerSec > 0 || w.app.currentSample.UploadBytesPerSec > 0) {
		return w.app.currentSample.DownloadBytesPerSec, w.app.currentSample.UploadBytesPerSec
	}
	return 24_800_000.0, 6_400_000.0
}

func (w *SettingsWindow) syncPreviewAnimationOnSample() {
	if w.app == nil {
		return
	}
	cfg := w.app.cfg
	if cfg.DisplayMode == config.ModeHide {
		w.stopPreviewAnim()
		w.previewHasLast = false
		return
	}
	dlBps, ulBps := w.currentPreviewSampleBps()
	dlFmt := w.app.formatRate(dlBps)
	ulFmt := w.app.formatRate(ulBps)
	anim := config.NormalizeValueAnimation(cfg.ValueAnimation)

	sameFmtOpts := w.previewHasLast &&
		w.previewLastScale == cfg.SpeedScale &&
		w.previewLastDec == cfg.SpeedDecimals &&
		w.previewLastUnit == cfg.SpeedUnit
	canAnimate := w.activeTab == tabCustomize &&
		cfg.DisplayMode != config.ModeHide &&
		anim != config.ValueAnimOff &&
		sameFmtOpts

	if canAnimate {
		upChg := ulFmt != w.previewLastUpFmt
		dnChg := dlFmt != w.previewLastDnFmt
		if cfg.DisplayMode == config.ModeDownload {
			upChg = false
		} else if cfg.DisplayMode == config.ModeUpload {
			dnChg = false
		}
		if upChg || dnChg {
			w.previewAnimType = anim
			w.previewPrevUpBps = w.previewLastUpBps
			w.previewPrevDnBps = w.previewLastDnBps
			w.previewPrevUpFmt = w.previewLastUpFmt
			w.previewPrevDnFmt = w.previewLastDnFmt
			w.previewNextUpBps = ulBps
			w.previewNextDnBps = dlBps
			w.previewNextUpFmt = ulFmt
			w.previewNextDnFmt = dlFmt
			w.previewAnimStart = time.Now()
			w.previewAnimPos = 0.0
			w.previewAnimActive = true
			w.startAnimTimer()
		}
	}

	w.previewLastUpBps = ulBps
	w.previewLastDnBps = dlBps
	w.previewLastUpFmt = ulFmt
	w.previewLastDnFmt = dlFmt
	w.previewLastScale = cfg.SpeedScale
	w.previewLastDec = cfg.SpeedDecimals
	w.previewLastUnit = cfg.SpeedUnit
	w.previewHasLast = true
}

func (w *SettingsWindow) triggerPreviewAnimationDemo(anim config.ValueAnimation) {
	if w.app == nil {
		return
	}
	norm := config.NormalizeValueAnimation(anim)
	if norm == config.ValueAnimOff || w.app.cfg.DisplayMode == config.ModeHide {
		w.stopPreviewAnim()
		return
	}
	toDl, toUl := w.currentPreviewSampleBps()
	// Alternate rise/drop deltas on repeat picks so Smart Flip clearly demonstrates both directions.
	w.previewAnimFlip = !w.previewAnimFlip
	fromDl := toDl * 0.38
	fromUl := toUl * 0.42
	if w.previewAnimFlip {
		fromDl = toDl * 1.72
		fromUl = toUl * 1.65
	}
	if fromDl < 1_000_000 {
		fromDl = 4_200_000
	}
	if fromUl < 400_000 {
		fromUl = 1_800_000
	}
	w.previewAnimType = norm
	w.previewPrevDnBps = fromDl
	w.previewPrevUpBps = fromUl
	w.previewPrevDnFmt = w.app.formatRate(fromDl)
	w.previewPrevUpFmt = w.app.formatRate(fromUl)
	w.previewNextDnBps = toDl
	w.previewNextUpBps = toUl
	w.previewNextDnFmt = w.app.formatRate(toDl)
	w.previewNextUpFmt = w.app.formatRate(toUl)
	if w.previewPrevDnFmt == w.previewNextDnFmt {
		alt := toDl * 2.4
		if alt < 12_500_000 {
			alt = 12_500_000
		}
		w.previewPrevDnBps = alt
		w.previewPrevDnFmt = w.app.formatRate(alt)
	}
	if w.previewPrevUpFmt == w.previewNextUpFmt {
		alt := toUl * 2.4
		if alt < 3_600_000 {
			alt = 3_600_000
		}
		w.previewPrevUpBps = alt
		w.previewPrevUpFmt = w.app.formatRate(alt)
	}
	w.previewAnimStart = time.Now()
	w.previewAnimPos = 0.0
	w.previewAnimActive = true
	w.previewLastDnBps = toDl
	w.previewLastUpBps = toUl
	w.previewLastDnFmt = w.previewNextDnFmt
	w.previewLastUpFmt = w.previewNextUpFmt
	w.previewLastScale = w.app.cfg.SpeedScale
	w.previewLastDec = w.app.cfg.SpeedDecimals
	w.previewLastUnit = w.app.cfg.SpeedUnit
	w.previewHasLast = true
	w.startAnimTimer()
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
	w.stopSupportPromptTimer()
	w.stopPreviewAnim()
	w.stopAnimTimer()
	w.CancelSpeedTest()
	w.updMu.Lock()
	updCancel := w.updCancel
	w.updCancel = nil
	w.updMu.Unlock()
	if updCancel != nil {
		updCancel()
	}
	w.releaseSupportBMCBitmap()
	w.releaseDrawResources()
	if w.hwnd != 0 {
		h := w.hwnd
		w.hwndAtomic.Store(0)
		w.hwnd = 0
		_, _, _ = procDestroyWindow.Call(h)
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
	w.hwndAtomic.Store(hwnd)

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
	setWindowImmersiveDarkMode(w.hwnd, !w.isWindowLightTheme())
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
		if w.adapterScrollDragging {
			w.scrollAdapterPickerToY(y)
			return 0
		}
		if w.labelScrollDragging {
			w.scrollLabelPickerToY(y)
			return 0
		}
		if w.valueAnimScrollDragging {
			w.scrollValueAnimPickerToY(y)
			return 0
		}
		if w.pageScrollDragging {
			w.scrollPageToY(y)
			return 0
		}
		ctrl := w.hitTestControl(x, y)
		act := actNone
		dataStr := ""
		var hoverBounds rect
		hoverFontIdx := -1
		hoverLabelIdx := -1
		hoverAdapterIdx := -1
		hoverValueAnimIdx := -1
		if ctrl != nil {
			act = ctrl.action
			dataStr = ctrl.dataStr
			hoverBounds = ctrl.bounds
			switch act {
			case actFontOption:
				hoverFontIdx = ctrl.dataInt
			case actLabelOption:
				hoverLabelIdx = ctrl.dataInt
			case actAdapterOption:
				hoverAdapterIdx = ctrl.dataInt
			case actValueAnimOption:
				hoverValueAnimIdx = ctrl.dataInt
			}
		}
		if act != w.hoveredAct || !strings.EqualFold(dataStr, w.hoveredDataStr) || hoverBounds != w.hoveredBounds || hoverFontIdx != w.hoveredFontIdx || hoverLabelIdx != w.hoveredLabelIdx || hoverAdapterIdx != w.hoveredAdapterIdx || hoverValueAnimIdx != w.hoveredValueAnimIdx {
			w.setHoverTarget(act, dataStr)
			w.hoveredBounds = hoverBounds
			w.hoveredFontIdx = hoverFontIdx
			w.hoveredLabelIdx = hoverLabelIdx
			w.hoveredAdapterIdx = hoverAdapterIdx
			w.hoveredValueAnimIdx = hoverValueAnimIdx
			w.scheduleTooltipForHover(act, dataStr, hoverBounds)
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
		w.resetTooltipHover()
		w.setPressedTarget(actNone, "")
		if w.hoveredAct != actNone || w.hoveredDataStr != "" || !w.hoveredBounds.Empty() || w.hoveredFontIdx != -1 || w.hoveredLabelIdx != -1 || w.hoveredAdapterIdx != -1 || w.hoveredValueAnimIdx != -1 {
			w.setHoverTarget(actNone, "")
			w.hoveredBounds = rect{}
			w.hoveredFontIdx = -1
			w.hoveredLabelIdx = -1
			w.hoveredAdapterIdx = -1
			w.hoveredValueAnimIdx = -1
			w.invalidate()
		}
		return 0

	case wmSetCursor:
		if loWord(lParam) == 1 && (w.isHoveredActionInteractive() || w.activeSlider != actNone || w.fontScrollDragging || w.labelScrollDragging || w.adapterScrollDragging || w.valueAnimScrollDragging || w.pageScrollDragging) {
			hHand, _, _ := procLoadCursorW.Call(0, idcHand)
			if hHand != 0 {
				_, _, _ = procSetCursor.Call(hHand)
				return 1
			}
		}

	case wmLButtonDown:
		w.resetTooltipHover()
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		if ctrl := w.hitTestControl(x, y); ctrl != nil {
			if ctrl.disabled {
				return 0
			}
			if ctrl.action == actSliderFontSize || ctrl.action == actSliderOpacity || ctrl.action == actSliderItemSpacing || ctrl.action == actSliderLabelGap {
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
			if ctrl.action == actLabelScrollbar {
				w.labelScrollDragging = true
				w.labelScrollTrack = ctrl.bounds
				_, _, _ = procSetCapture.Call(w.hwnd)
				w.scrollLabelPickerToY(y)
				return 0
			}
			if ctrl.action == actAdapterScrollbar {
				w.adapterScrollDragging = true
				w.adapterScrollTrack = ctrl.bounds
				_, _, _ = procSetCapture.Call(w.hwnd)
				w.scrollAdapterPickerToY(y)
				return 0
			}
			if ctrl.action == actValueAnimScrollbar {
				w.valueAnimScrollDragging = true
				w.valueAnimScrollTrack = ctrl.bounds
				_, _, _ = procSetCapture.Call(w.hwnd)
				w.scrollValueAnimPickerToY(y)
				return 0
			}
			if ctrl.action == actPageScrollbar {
				w.pageScrollDragging = true
				w.pageScrollTrack = ctrl.bounds
				_, _, _ = procSetCapture.Call(w.hwnd)
				w.scrollPageToY(y)
				return 0
			}
			w.setPressedTarget(ctrl.action, ctrl.dataStr)
			w.invalidate()
		}
		return 0

	case wmLButtonUp:
		prevPressedAct := w.pressedAct
		prevPressedData := w.pressedDataStr
		w.setPressedTarget(actNone, "")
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
		if w.labelScrollDragging {
			w.labelScrollDragging = false
			_, _, _ = procReleaseCapture.Call()
			return 0
		}
		if w.adapterScrollDragging {
			w.adapterScrollDragging = false
			_, _, _ = procReleaseCapture.Call()
			return 0
		}
		if w.valueAnimScrollDragging {
			w.valueAnimScrollDragging = false
			_, _, _ = procReleaseCapture.Call()
			return 0
		}
		if w.pageScrollDragging {
			w.pageScrollDragging = false
			_, _, _ = procReleaseCapture.Call()
			return 0
		}
		if ctrl := w.hitTestControl(x, y); ctrl != nil {
			if ctrl.disabled || ctrl.action != prevPressedAct || ctrl.dataStr != prevPressedData {
				return 0
			}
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
		w.labelScrollDragging = false
		w.adapterScrollDragging = false
		w.valueAnimScrollDragging = false
		w.pageScrollDragging = false
		w.setPressedTarget(actNone, "")
		return 0

	case wmMouseWheel:
		w.resetTooltipHover()
		if w.pendingConfirm != confirmNone || w.supportPromptOpen {
			return 0
		}
		delta := int16((wParam >> 16) & 0xFFFF)
		if delta != 0 {
			step := 1
			if delta < 0 {
				step = -1
			}
			if w.activeTab == tabCustomize && w.fontPickerOpen {
				w.scrollFontPickerByDelta(-float64(delta) / 120.0 * 1.5)
				return 0
			}
			if w.activeTab == tabCustomize && w.adapterPickerOpen {
				w.scrollAdapterPickerByDelta(-float64(delta) / 120.0 * 1.0)
				return 0
			}
			if w.activeTab == tabCustomize && w.labelPickerOpen {
				w.scrollLabelPickerByDelta(-float64(delta) / 120.0 * 1.0)
				return 0
			}
			if w.activeTab == tabCustomize && w.valueAnimPickerOpen {
				w.scrollValueAnimPickerByDelta(-float64(delta) / 120.0 * 1.0)
				return 0
			}
			dpi := layoutDPIForClient(w.clientW, w.clientH, w.dpi)
			notchPx := float64(scaleDPIInt(24, dpi))
			movePx := int32(math.Round(-float64(delta) / 120.0 * notchPx))
			if movePx == 0 {
				movePx = -int32(step)
			}
			if w.stepPageScroll(movePx) {
				return 0
			}
		}

	case wmKeyDown:
		if w.pendingConfirm != confirmNone {
			switch uint32(wParam) {
			case vkEscape:
				w.handleAction(actConfirmNo)
			case vkReturn:
				w.handleAction(actConfirmYes)
			}
			return 0
		}
		if w.supportPromptOpen {
			if uint32(wParam) == vkEscape {
				w.handleAction(actSupportClose)
			}
			return 0
		}
		if w.labelPickerOpen {
			switch uint32(wParam) {
			case vkEscape:
				w.closeLabelPicker()
				w.invalidate()
				return 0
			case vkDown:
				w.scrollLabelPickerByDelta(1)
				return 0
			case vkUp:
				w.scrollLabelPickerByDelta(-1)
				return 0
			}
		}
		if w.valueAnimPickerOpen {
			switch uint32(wParam) {
			case vkEscape:
				w.closeValueAnimPicker()
				w.invalidate()
				return 0
			case vkDown:
				w.scrollValueAnimPickerByDelta(1)
				return 0
			case vkUp:
				w.scrollValueAnimPickerByDelta(-1)
				return 0
			}
		}
		if w.adapterPickerOpen {
			switch uint32(wParam) {
			case vkEscape:
				w.closeAdapterPicker()
				w.invalidate()
				return 0
			case vkDown:
				w.stepAdapterPickerScroll(1)
				return 0
			case vkUp:
				w.stepAdapterPickerScroll(-1)
				return 0
			}
		}
		if w.fontPickerOpen {
			switch uint32(wParam) {
			case vkEscape:
				w.closeFontPicker(false)
				w.invalidate()
				return 0
			case vkBack:
				if len(w.fontSearch) > 0 {
					runes := []rune(w.fontSearch)
					w.fontSearch = string(runes[:len(runes)-1])
					w.fontPickerScroll = 0
					w.fontScrollAnim.snap(0)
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
		if w.pendingConfirm != confirmNone || w.supportPromptOpen {
			return 0
		}
		if w.fontPickerOpen {
			ch := rune(wParam)
			if ch >= 32 && ch != 127 {
				if len([]rune(w.fontSearch)) < 32 {
					w.fontSearch += string(ch)
					w.fontPickerScroll = 0
					w.fontScrollAnim.snap(0)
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
			if !running && !w.hasActiveAnimations() {
				w.animGaugeFrac, w.animDisplay = targetGaugeStateScaled(p, scaleMax)
				w.stopAnimTimer()
			}
			return 0
		}
		w.startAnimTimer()
		w.invalidate()
		return 0

	case wmUpdateCheckDone:
		w.invalidate()
		return 0

	case wmTimer:
		switch wParam {
		case timerAnimID:
			w.stepAnimation()
		case timerDashTooltipID:
			w.stopTooltipTimer()
			if w.hoveredAct != actNone && !w.tooltipSuppressed() {
				w.activateTooltip(w.hoveredAct, w.hoveredDataStr, w.hoveredBounds)
				w.invalidate()
			}
		case timerSupportPromptID:
			w.onSupportPromptTimer()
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
		if (w.activeSlider != actNone || (w.app != nil && w.app.dirtyConfig)) && w.app != nil {
			w.app.ApplyConfig(w.app.cfg)
		}
		w.stopSupportPromptTimer()
		if w.supportPromptOpen {
			w.dismissSupportPrompt(false)
		}
		w.resetTooltipHover()
		w.hoveredAct = actNone
		w.hoveredDataStr = ""
		w.hoveredBounds = rect{}
		w.hoveredFontIdx = -1
		w.hoveredLabelIdx = -1
		w.hoveredAdapterIdx = -1
		w.hoveredValueAnimIdx = -1
		w.tracking = false
		w.activeSlider = actNone
		w.fontPickerOpen = false
		w.fontSearch = ""
		w.fontScrollDragging = false
		w.fontSideLocked = false
		w.labelPickerOpen = false
		w.labelScrollDragging = false
		w.labelSideLocked = false
		w.adapterPickerOpen = false
		w.adapterScrollDragging = false
		w.adapterSideLocked = false
		w.adapterChoices = nil
		w.valueAnimPickerOpen = false
		w.valueAnimScrollDragging = false
		w.valueAnimSideLocked = false
		w.stopPreviewAnim()
		w.pageScrollDragging = false
		w.pendingConfirm = confirmNone
		w.syncAllControlAnimations(false)
		w.stopAnimTimer()
		w.CancelSpeedTest()
		_, _, _ = procShowWindow.Call(w.hwnd, swHide)
		w.fontFamilies = nil
		w.controls = nil
		w.releaseDrawResources()
		debug.FreeOSMemory()
		trimProcessWorkingSet()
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
	case actSliderItemSpacing:
		next.ItemSpacing = sliderValueFromX(b, knobR, 0, config.MaxItemSpacing, x)
	case actSliderLabelGap:
		next.LabelGap = sliderValueFromX(b, knobR, 0, config.MaxLabelGap, x)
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

func (w *SettingsWindow) stepPageScroll(delta int32) bool {
	tab := int(w.activeTab)
	if tab < 0 || tab >= len(w.pageScroll) {
		return false
	}
	maxScroll := w.pageMaxScroll[tab]
	if maxScroll <= 0 {
		if w.pageScroll[tab] != 0 {
			w.pageScroll[tab] = 0
			w.invalidate()
			return true
		}
		return false
	}
	next := w.pageScroll[tab] + delta
	if next < 0 {
		next = 0
	} else if next > maxScroll {
		next = maxScroll
	}
	if next != w.pageScroll[tab] {
		w.pageScroll[tab] = next
		w.invalidate()
	}
	return true
}

func (w *SettingsWindow) scrollPageToY(y int32) {
	tab := int(w.activeTab)
	if tab < 0 || tab >= len(w.pageScroll) || w.pageScrollTrack.Empty() {
		return
	}
	maxScroll := w.pageMaxScroll[tab]
	if maxScroll <= 0 {
		return
	}
	t := float64(y-w.pageScrollTrack.Top) / float64(w.pageScrollTrack.Height())
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	next := int32(math.Round(t * float64(maxScroll)))
	if next < 0 {
		next = 0
	} else if next > maxScroll {
		next = maxScroll
	}
	if next != w.pageScroll[tab] {
		w.pageScroll[tab] = next
		w.invalidate()
	}
}

func (w *SettingsWindow) closeFontPicker(clearSearch bool) {
	w.fontPickerOpen = false
	w.fontSideLocked = false
	w.fontScrollDragging = false
	w.hoveredFontIdx = -1
	w.fontScrollAnim.snap(float64(w.fontPickerScroll))
	if clearSearch {
		w.fontSearch = ""
	}
}

func (w *SettingsWindow) isHoveredActionInteractive() bool {
	switch w.hoveredAct {
	case actNone, actConfirmDismiss, actSupportDismiss,
		actLabelDropdownDismiss, actAdapterDropdownDismiss,
		actValueAnimDropdownDismiss, actFontDropdownDismiss, actFontSearchFocus:
		return false
	}
	for i := len(w.controls) - 1; i >= 0; i-- {
		c := w.controls[i]
		if c.action == w.hoveredAct && c.dataStr == w.hoveredDataStr {
			return !c.disabled
		}
	}
	return true
}

func (w *SettingsWindow) closeLabelPicker() {
	w.labelPickerOpen = false
	w.labelSideLocked = false
	w.labelScrollDragging = false
	w.hoveredLabelIdx = -1
	w.labelScrollAnim.snap(float64(w.labelPickerScroll))
}

func (w *SettingsWindow) closeAdapterPicker() {
	w.adapterPickerOpen = false
	w.adapterSideLocked = false
	w.adapterScrollDragging = false
	w.hoveredAdapterIdx = -1
	w.adapterScrollAnim.snap(float64(w.adapterPickerScroll))
}

func (w *SettingsWindow) closeValueAnimPicker() {
	w.valueAnimPickerOpen = false
	w.valueAnimSideLocked = false
	w.valueAnimScrollDragging = false
	w.hoveredValueAnimIdx = -1
	w.valueAnimScrollAnim.snap(float64(w.valueAnimPickerScroll))
}

func (w *SettingsWindow) scrollValueAnimPickerToY(y int32) {
	if w.valueAnimScrollTrack.Empty() {
		return
	}
	maxScroll := fontPickerMaxScroll(w.valueAnimPickerTotal, w.valueAnimPickerVisible)
	if maxScroll <= 0 {
		w.valueAnimPickerScroll = 0
		w.valueAnimScrollAnim.snap(0)
		return
	}
	t := float64(y-w.valueAnimScrollTrack.Top) / float64(w.valueAnimScrollTrack.Height())
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	target := math.Round(t * float64(maxScroll))
	next := int(target)
	w.valueAnimPickerScroll = next
	w.valueAnimScrollAnim.snap(target)
	w.hoveredValueAnimIdx = -1
	w.invalidate()
}

func (w *SettingsWindow) scrollValueAnimPickerByDelta(delta float64) {
	maxScroll := float64(fontPickerMaxScroll(w.valueAnimPickerTotal, w.valueAnimPickerVisible))
	if maxScroll <= 0 {
		w.valueAnimPickerScroll = 0
		w.valueAnimScrollAnim.snap(0)
		return
	}
	target := w.valueAnimScrollAnim.target + delta
	prevTarget := w.valueAnimScrollAnim.target
	w.valueAnimScrollAnim.setTarget(target, maxScroll, w.isVisible())
	w.valueAnimPickerScroll = int(math.Round(w.valueAnimScrollAnim.target))
	if w.valueAnimScrollAnim.target != prevTarget {
		w.hoveredValueAnimIdx = -1
	}
	if w.valueAnimScrollAnim.animating {
		w.startAnimTimer()
	}
	w.invalidate()
}

func (w *SettingsWindow) syncSavedAdapterName(list []network.AdapterInfo) {
	if w.app == nil || w.app.cfg.NetworkAdapter == "" {
		return
	}
	for _, a := range list {
		if strings.EqualFold(a.GUID, w.app.cfg.NetworkAdapter) {
			name := config.NormalizeAdapterName(a.DisplayName())
			if name != "" && name != w.app.cfg.NetworkAdapterName {
				next := w.app.cfg
				next.NetworkAdapterName = name
				w.app.ApplyConfig(next)
			}
			return
		}
	}
}

func (w *SettingsWindow) scrollFontPickerByDelta(delta float64) {
	maxScroll := float64(fontPickerMaxScroll(w.fontPickerTotal, w.fontPickerVisible))
	if maxScroll <= 0 {
		w.fontPickerScroll = 0
		w.fontScrollAnim.snap(0)
		return
	}
	target := w.fontScrollAnim.target + delta
	prevTarget := w.fontScrollAnim.target
	w.fontScrollAnim.setTarget(target, maxScroll, w.isVisible())
	w.fontPickerScroll = int(math.Round(w.fontScrollAnim.target))
	if w.fontScrollAnim.target != prevTarget {
		w.hoveredFontIdx = -1
	}
	if w.fontScrollAnim.animating {
		w.startAnimTimer()
	}
	w.invalidate()
}

func (w *SettingsWindow) stepFontPickerScroll(delta int) {
	w.scrollFontPickerByDelta(float64(delta))
}

func (w *SettingsWindow) scrollLabelPickerByDelta(delta float64) {
	maxScroll := float64(fontPickerMaxScroll(w.labelPickerTotal, w.labelPickerVisible))
	if maxScroll <= 0 {
		w.labelPickerScroll = 0
		w.labelScrollAnim.snap(0)
		return
	}
	target := w.labelScrollAnim.target + delta
	prevTarget := w.labelScrollAnim.target
	w.labelScrollAnim.setTarget(target, maxScroll, w.isVisible())
	w.labelPickerScroll = int(math.Round(w.labelScrollAnim.target))
	if w.labelScrollAnim.target != prevTarget {
		w.hoveredLabelIdx = -1
	}
	if w.labelScrollAnim.animating {
		w.startAnimTimer()
	}
	w.invalidate()
}

func (w *SettingsWindow) scrollLabelPickerToY(y int32) {
	if w.labelScrollTrack.Empty() {
		return
	}
	maxScroll := fontPickerMaxScroll(w.labelPickerTotal, w.labelPickerVisible)
	if maxScroll <= 0 {
		return
	}
	t := float64(y-w.labelScrollTrack.Top) / float64(w.labelScrollTrack.Height())
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	target := t * float64(maxScroll)
	w.labelScrollAnim.snap(target)
	next := clampFontPickerScroll(int(math.Round(target)), w.labelPickerTotal, w.labelPickerVisible)
	if next != w.labelPickerScroll || math.Abs(w.labelScrollAnim.pos-target) > 0.001 {
		w.labelPickerScroll = next
		w.invalidate()
	}
}

func (w *SettingsWindow) scrollAdapterPickerToY(y int32) {
	if w.adapterScrollTrack.Empty() {
		return
	}
	maxScroll := fontPickerMaxScroll(w.adapterPickerTotal, w.adapterPickerVisible)
	if maxScroll <= 0 {
		return
	}
	t := float64(y-w.adapterScrollTrack.Top) / float64(w.adapterScrollTrack.Height())
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	target := t * float64(maxScroll)
	w.adapterScrollAnim.snap(target)
	next := clampFontPickerScroll(int(math.Round(target)), w.adapterPickerTotal, w.adapterPickerVisible)
	if next != w.adapterPickerScroll || math.Abs(w.adapterScrollAnim.pos-target) > 0.001 {
		w.adapterPickerScroll = next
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
	target := t * float64(maxScroll)
	w.fontScrollAnim.snap(target)
	next := clampFontPickerScroll(int(math.Round(target)), w.fontPickerTotal, w.fontPickerVisible)
	if next != w.fontPickerScroll || math.Abs(w.fontScrollAnim.pos-target) > 0.001 {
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

func resolveInitialColorARGB(val string, isUpload, isLight bool) uint32 {
	if argb, ok := ParseHexColorARGB(config.NormalizeColorValue(val)); ok {
		return argb
	}
	if isUpload {
		if isLight {
			return 0xFF4D7C0F
		}
		return 0xFFA3E635
	}
	if isLight {
		return 0xFF0E7490
	}
	return 0xFF22D3EE
}

func (w *SettingsWindow) handleControlAction(c *uiControl) {
	if c == nil {
		return
	}
	if w.app != nil {
		switch c.action {
		case actFontOption:
			cfg := w.app.cfg
			cfg.FontFamily = config.NormalizeFontFamily(c.dataStr)
			w.closeFontPicker(true)
			w.app.ApplyConfig(cfg)
			w.invalidate()
			return
		case actLabelOption:
			cfg := w.app.cfg
			parts := strings.SplitN(c.dataStr, ":", 2)
			if len(parts) >= 1 && config.ValidLabelStyle(config.LabelStyle(parts[0])) {
				cfg.LabelStyle = config.LabelStyle(parts[0])
			}
			if cfg.LabelStyle == config.LabelArrows && len(parts) == 2 && config.ValidArrowStyle(config.ArrowStyle(parts[1])) {
				cfg.ArrowStyle = config.ArrowStyle(parts[1])
			}
			w.closeLabelPicker()
			w.app.ApplyConfig(cfg)
			w.invalidate()
			return
		case actAdapterOption:
			cfg := w.app.cfg
			guid := config.NormalizeAdapterGUID(c.dataStr)
			cfg.NetworkAdapter = guid
			if guid == "" {
				cfg.NetworkAdapterName = ""
			} else {
				cfg.NetworkAdapterName = config.NormalizeAdapterName(c.label)
			}
			w.closeAdapterPicker()
			w.app.ApplyConfig(cfg)
			w.invalidate()
			return
		case actValueAnimOption:
			cfg := w.app.cfg
			anim := config.NormalizeValueAnimation(config.ValueAnimation(c.dataStr))
			cfg.ValueAnimation = anim
			w.closeValueAnimPicker()
			w.app.ApplyConfig(cfg)
			w.triggerPreviewAnimationDemo(anim)
			w.invalidate()
			return
		case actDownloadColorOption:
			cfg := w.app.cfg
			cfg.DownloadColor = config.NormalizeColorValue(c.dataStr)
			w.app.ApplyConfig(cfg)
			w.invalidate()
			return
		case actUploadColorOption:
			cfg := w.app.cfg
			cfg.UploadColor = config.NormalizeColorValue(c.dataStr)
			w.app.ApplyConfig(cfg)
			w.invalidate()
			return
		}
	}
	w.handleAction(c.action)
}

func (w *SettingsWindow) handleAction(act controlAction) {
	cfg := w.app.cfg
	switch act {
	case actTabGeneral:
		w.closeFontPicker(false)
		w.closeLabelPicker()
		w.closeAdapterPicker()
		w.closeValueAnimPicker()
		w.stopPreviewAnim()
		w.previewHasLast = false
		w.pendingConfirm = confirmNone
		if w.activeTab != tabGeneral {
			w.activeTab = tabGeneral
			w.syncTabState(true)
			w.invalidate()
		}
		return
	case actTabCustomize:
		w.closeLabelPicker()
		w.closeAdapterPicker()
		w.closeValueAnimPicker()
		w.pendingConfirm = confirmNone
		if w.activeTab != tabCustomize {
			w.activeTab = tabCustomize
			w.syncTabState(true)
			w.invalidate()
		}
		return
	case actTabPosition:
		w.closeFontPicker(false)
		w.closeLabelPicker()
		w.closeAdapterPicker()
		w.closeValueAnimPicker()
		w.stopPreviewAnim()
		w.previewHasLast = false
		w.pendingConfirm = confirmNone
		if w.activeTab != tabPosition {
			w.activeTab = tabPosition
			w.syncTabState(true)
			w.invalidate()
		}
		return
	case actTabAbout:
		w.closeFontPicker(false)
		w.closeLabelPicker()
		w.closeAdapterPicker()
		w.closeValueAnimPicker()
		w.stopPreviewAnim()
		w.previewHasLast = false
		w.pendingConfirm = confirmNone
		if w.activeTab != tabAbout {
			w.activeTab = tabAbout
			w.syncTabState(true)
			w.invalidate()
		}
		return
	case actPreviewDarkBg:
		w.previewBgOverride = 1
		w.invalidate()
		return
	case actPreviewLightBg:
		w.previewBgOverride = 2
		w.invalidate()
		return
	case actLabelDropdown:
		if w.labelPickerOpen {
			w.closeLabelPicker()
		} else {
			w.closeFontPicker(false)
			w.closeAdapterPicker()
			w.closeValueAnimPicker()
			w.labelPickerOpen = true
			w.labelSideLocked = false
			w.labelPickerScroll = 0
			w.labelScrollAnim.snap(0)
			w.hoveredLabelIdx = -1
		}
		w.invalidate()
		return
	case actLabelDropdownDismiss:
		if w.labelPickerOpen {
			w.closeLabelPicker()
			w.invalidate()
		}
		return
	case actAdapterDropdown:
		if w.adapterPickerOpen {
			w.closeAdapterPicker()
		} else {
			w.closeLabelPicker()
			w.closeFontPicker(false)
			w.closeValueAnimPicker()
			w.adapterPickerOpen = true
			w.adapterSideLocked = false
			if list, err := network.ListAdapters(); err == nil {
				w.adapterChoices = list
				w.syncSavedAdapterName(list)
			}
			w.adapterPickerScroll = 0
			w.adapterScrollAnim.snap(0)
			w.hoveredAdapterIdx = -1
		}
		w.invalidate()
		return
	case actAdapterDropdownDismiss:
		if w.adapterPickerOpen {
			w.closeAdapterPicker()
			w.invalidate()
		}
		return
	case actValueAnimDropdown:
		if w.valueAnimPickerOpen {
			w.closeValueAnimPicker()
		} else {
			w.closeLabelPicker()
			w.closeAdapterPicker()
			w.closeFontPicker(false)
			w.valueAnimPickerOpen = true
			w.valueAnimSideLocked = false
			w.valueAnimPickerScroll = 0
			normCur := config.NormalizeValueAnimation(cfg.ValueAnimation)
			for idx, sp := range allValueAnimSpecs() {
				if sp.anim == normCur && idx >= 7 {
					w.valueAnimPickerScroll = idx - 6
					break
				}
			}
			w.valueAnimScrollAnim.snap(float64(w.valueAnimPickerScroll))
			w.hoveredValueAnimIdx = -1
		}
		w.invalidate()
		return
	case actValueAnimDropdownDismiss:
		if w.valueAnimPickerOpen {
			w.closeValueAnimPicker()
			w.invalidate()
		}
		return
	case actFontDropdown:
		if w.fontPickerOpen {
			w.closeFontPicker(false)
		} else {
			w.closeLabelPicker()
			w.closeAdapterPicker()
			w.closeValueAnimPicker()
			w.fontPickerOpen = true
			w.fontSideLocked = false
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
			w.fontScrollAnim.snap(float64(w.fontPickerScroll))
			w.hoveredFontIdx = -1
		}
		w.invalidate()
		return
	case actFontDropdownDismiss:
		if w.fontPickerOpen {
			w.closeFontPicker(true)
			w.invalidate()
		}
		return
	case actFontSearchFocus:
		return
	case actFontSearchClear:
		w.fontSearch = ""
		w.fontPickerScroll = 0
		w.fontScrollAnim.snap(0)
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
	case actCustomizeAdvancedToggle:
		nextOpen := !w.customizeAdvancedOpen
		if nextOpen {
			if list, err := network.ListAdapters(); err == nil {
				w.adapterChoices = list
				w.syncSavedAdapterName(list)
			}
		} else {
			w.closeAdapterPicker()
			w.closeValueAnimPicker()
		}
		w.setCustomizeAdvancedOpen(nextOpen, true)
		w.invalidate()
		return
	case actScaleAuto:
		cfg.SpeedScale = config.ScaleAuto
	case actScaleKilo:
		cfg.SpeedScale = config.ScaleKilo
	case actScaleMega:
		cfg.SpeedScale = config.ScaleMega
	case actScaleGiga:
		cfg.SpeedScale = config.ScaleGiga
	case actDecAuto:
		cfg.SpeedDecimals = config.DecimalsAuto
	case actDec0:
		cfg.SpeedDecimals = config.Decimals0
	case actDec1:
		cfg.SpeedDecimals = config.Decimals1
	case actDec2:
		cfg.SpeedDecimals = config.Decimals2
	case actSampleRate1:
		cfg.SampleRateSec = 1
	case actSampleRate2:
		cfg.SampleRateSec = 2
	case actSampleRate3:
		cfg.SampleRateSec = 3
	case actSampleRate5:
		cfg.SampleRateSec = 5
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
		if cfg.WidgetPosition != config.PositionCustom && w.app != nil {
			if w.app.hasLastCustomOffset {
				cfg.PositionOffsetX = config.ClampPositionOffsetX(w.app.lastCustomOffset)
			} else {
				cfg.PositionOffsetX = w.app.captureCurrentCustomOffset()
			}
		}
		cfg.WidgetPosition = config.PositionCustom
		if w.app != nil {
			w.app.lastCustomOffset = cfg.PositionOffsetX
			w.app.hasLastCustomOffset = true
		}
	case actLockPosition:
		cfg.LockPosition = !cfg.LockPosition
	case actOffsetMinus:
		cfg.PositionOffsetX = config.ClampPositionOffsetX(cfg.PositionOffsetX - 8)
		if cfg.WidgetPosition == config.PositionCustom && w.app != nil {
			w.app.lastCustomOffset = cfg.PositionOffsetX
			w.app.hasLastCustomOffset = true
		}
	case actOffsetPlus:
		cfg.PositionOffsetX = config.ClampPositionOffsetX(cfg.PositionOffsetX + 8)
		if cfg.WidgetPosition == config.PositionCustom && w.app != nil {
			w.app.lastCustomOffset = cfg.PositionOffsetX
			w.app.hasLastCustomOffset = true
		}
	case actOffsetReset:
		cfg.PositionOffsetX = 0
		if cfg.WidgetPosition == config.PositionCustom && w.app != nil {
			w.app.lastCustomOffset = 0
			w.app.hasLastCustomOffset = true
		}
	case actResetPosition:
		w.requestConfirm(confirmResetPosition)
		return
	case actFontSizeReset:
		cfg.FontSize = 0
	case actItemSpacingReset:
		cfg.ItemSpacing = config.AutoSpacing
	case actLabelGapReset:
		cfg.LabelGap = config.AutoSpacing
	case actWeightRegular:
		cfg.FontWeight = config.WeightRegular
	case actWeightMedium:
		cfg.FontWeight = config.WeightMedium
	case actWeightBold:
		cfg.FontWeight = config.WeightBold
	case actFontItalic:
		cfg.FontItalic = !cfg.FontItalic
	case actPillToggle:
		if cfg.WidgetStyle == config.StylePill {
			cfg.WidgetStyle = config.StyleSeamless
		} else {
			cfg.WidgetStyle = config.StylePill
		}
	case actColorTargetBoth:
		cfg.ColorTarget = config.ColorTargetBoth
	case actColorTargetIcon:
		cfg.ColorTarget = config.ColorTargetIcon
	case actColorTargetValue:
		cfg.ColorTarget = config.ColorTargetValue
	case actDownloadColorPicker:
		initARGB := resolveInitialColorARGB(cfg.DownloadColor, false, w.previewSurfaceIsLight(w.isWindowLightTheme()))
		w.colorPickerOpen = true
		hex, ok := pickCustomColorDialog(w.hwnd, initARGB)
		w.colorPickerOpen = false
		if ok && w.app != nil && !w.app.userClosing && w.app.hostHWND != 0 {
			next := w.app.cfg
			next.DownloadColor = config.NormalizeColorValue(hex)
			w.app.ApplyConfig(next)
		}
		return
	case actUploadColorPicker:
		initARGB := resolveInitialColorARGB(cfg.UploadColor, true, w.previewSurfaceIsLight(w.isWindowLightTheme()))
		w.colorPickerOpen = true
		hex, ok := pickCustomColorDialog(w.hwnd, initARGB)
		w.colorPickerOpen = false
		if ok && w.app != nil && !w.app.userClosing && w.app.hostHWND != 0 {
			next := w.app.cfg
			next.UploadColor = config.NormalizeColorValue(hex)
			w.app.ApplyConfig(next)
		}
		return
	case actResetCustom:
		w.requestConfirm(confirmResetCustom)
		return
	case actAutoStart:
		cfg.StartWithWindows = !cfg.StartWithWindows
	case actTrayIconToggle:
		if cfg.DisplayMode == config.ModeHide {
			return
		}
		cfg.HideTrayIcon = !cfg.HideTrayIcon
	case actHistoryToggle:
		if cfg.HistoryEnabled && w.app != nil && w.app.history != nil {
			_ = w.app.history.Flush()
		}
		cfg.HistoryEnabled = !cfg.HistoryEnabled
	case actHistModeHourly:
		w.historyMode = histModeHourly
		w.historyExpanded = false
		w.pageScroll[w.activeTab] = 0
		w.invalidate()
		return
	case actHistModeDaily:
		w.historyMode = histModeDaily
		w.historyExpanded = false
		w.pageScroll[w.activeTab] = 0
		w.invalidate()
		return
	case actHistModeTests:
		w.historyMode = histModeTests
		w.historyExpanded = false
		w.pageScroll[w.activeTab] = 0
		w.invalidate()
		return
	case actHistClear:
		if w.hasHistoryData() {
			w.requestConfirm(confirmClearHistory)
		}
		return
	case actConfirmNo, actConfirmDismiss:
		if w.pendingConfirm != confirmNone {
			w.pendingConfirm = confirmNone
			w.hoveredAct = actNone
			w.invalidate()
		}
		return
	case actConfirmYes:
		kind := w.pendingConfirm
		w.pendingConfirm = confirmNone
		w.hoveredAct = actNone
		w.applyConfirmedAction(kind)
		return
	case actSupportDontShowToggle:
		if w.supportPromptOpen {
			w.supportPromptDontShow = !w.supportPromptDontShow
			w.invalidate()
		}
		return
	case actSupportClose, actSupportDismiss:
		w.dismissSupportPrompt(false)
		return
	case actSupportBMC:
		w.dismissSupportPrompt(true)
		return
	case actHistShowMore:
		w.historyExpanded = !w.historyExpanded
		w.invalidate()
		return
	case actHistBar:
		return
	case actGitHub:
		openExternalURL(w.hwnd, repoURL)
		return
	case actSponsor:
		openExternalURL(w.hwnd, sponsorURL)
		return
	case actLinkedIn:
		openExternalURL(w.hwnd, linkedinURL)
		return
	case actAboutCoffee:
		openExternalURL(w.hwnd, buyMeACoffeeURL)
		return
	case actAboutRate:
		openExternalURLWithFallback(w.hwnd, storeReviewURL, storeURL)
		return
	case actAboutCheckUpdate:
		w.startUpdateCheck()
		return
	case actAboutChangelog:
		openExternalURL(w.hwnd, changelogURL)
		return
	case actAboutPrivacy:
		openExternalURL(w.hwnd, privacyURL)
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

func formatOffsetLabel(offset int) string {
	if offset == 0 {
		return "0 px"
	}
	if offset > 0 {
		return fmt.Sprintf("+%d px", offset)
	}
	return fmt.Sprintf("%d px", offset)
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

	navDone := w.navTabAnim.step(dt)
	enterDone := w.tabEnterAnim.step(dt)
	histDone := w.histSwitchAnim.step(dt)
	pillDone := w.pillSwitchAnim.step(dt)
	lockDone := w.lockSwitchAnim.step(dt)
	trayDone := w.traySwitchAnim.step(dt)
	advDone := w.advancedAnim.step(dt)
	supportDone := w.supportPromptAnim.step(dt)
	tipDone := w.tooltipAnim.step(dt)
	if tipDone && w.tooltipAnim.pos <= 0.005 && !w.tooltipReady {
		w.lastTipText = ""
		w.lastTipAnchor = rect{}
	}
	fontScrollDone := w.fontScrollAnim.step(dt)
	adapterScrollDone := w.adapterScrollAnim.step(dt)
	labelScrollDone := w.labelScrollAnim.step(dt)
	valueAnimScrollDone := w.valueAnimScrollAnim.step(dt)
	previewAnimDone := true
	if w.previewAnimActive {
		dur := valueAnimDuration(w.previewAnimType)
		if dur <= 0 || w.activeTab != tabCustomize || (w.app != nil && w.app.cfg.DisplayMode == config.ModeHide) {
			w.stopPreviewAnim()
		} else {
			u := float64(time.Since(w.previewAnimStart)) / float64(dur)
			if u >= 1.0 || u < 0 {
				w.stopPreviewAnim()
			} else {
				w.previewAnimPos = clamp01(u)
				previewAnimDone = false
			}
		}
	}
	hoverDone := w.hoverFade.step(dt)
	prevHoverDone := w.prevHoverFade.step(dt)
	if prevHoverDone && w.prevHoverFade.pos <= 0.001 {
		w.prevHoverAct = actNone
		w.prevHoverDataStr = ""
	}
	pressDone := w.pressFade.step(dt)
	if pressDone && w.pressFade.pos <= 0.001 {
		w.pressedAct = actNone
		w.pressedDataStr = ""
	}

	if !w.isVisible() {
		w.syncAllControlAnimations(false)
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
	if gaugeDone && switchDone && themeDone && navDone && enterDone && histDone && pillDone && lockDone && trayDone && advDone && supportDone && tipDone && fontScrollDone && adapterScrollDone && labelScrollDone && valueAnimScrollDone && previewAnimDone && hoverDone && prevHoverDone && pressDone {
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
		defer func() {
			if r := recover(); r != nil {
				config.LogRecoveredPanic("speedtest", r)
				w.stMu.Lock()
				w.stRunning = false
				w.stCancel = nil
				w.stMu.Unlock()
				if h := w.hwndAtomic.Load(); h != 0 {
					_, _, _ = procPostMessageW.Call(h, wmSpeedTestUpdate, 0, 0)
				}
			}
		}()
		res := speedtest.Run(ctx, speedtest.DefaultOptions(), func(p speedtest.Progress) {
			w.stMu.Lock()
			w.stProgress = p
			w.stMu.Unlock()
			if h := w.hwndAtomic.Load(); h != 0 {
				_, _, _ = procPostMessageW.Call(h, wmSpeedTestUpdate, 0, 0)
			}
		})

		w.stMu.Lock()
		w.stRunning = false
		w.stCancel = nil
		w.stProgress = res
		w.stMu.Unlock()
		if w.app != nil && w.app.historyEnabledAtomic.Load() && w.app.history != nil && res.Phase == speedtest.PhaseDone {
			w.app.history.RecordSpeedTest(time.Now(), res)
			_ = w.app.history.Flush()
		}
		if h := w.hwndAtomic.Load(); h != 0 {
			_, _, _ = procPostMessageW.Call(h, wmSpeedTestUpdate, 0, 0)
		}
		debug.FreeOSMemory()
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
		w.fontTitle, _ = gpCreateFontPx(screenDC, fam, scaleDPIInt(25, dpi), 700)
		w.fontBody, _ = gpCreateFontPx(screenDC, fam, scaleDPIInt(16, dpi), 600)
		w.fontSmall, _ = gpCreateFontPx(screenDC, fam, scaleDPIInt(15, dpi), 600)
		w.fontCaption, _ = gpCreateFontPx(screenDC, fam, scaleDPIInt(15, dpi), 500)
		w.fontCaps, _ = gpCreateFontPx(screenDC, fam, scaleDPIInt(13, dpi), 700)
		w.fontGaugeHero, _ = gpCreateFontPx(screenDC, fam, scaleDPIInt(54, dpi), 700)
		w.fontGaugeUnit, _ = gpCreateFontPx(screenDC, fam, scaleDPIInt(17, dpi), 600)
		w.fontPillMetric, _ = gpCreateFontPx(screenDC, fam, scaleDPIInt(15, dpi), 700)

		pal := getDashboardPalette(isLight)

		logoPx := scaleDPIInt(44, dpi)
		w.logoBmp, w.logoBuf, _ = DecodePNGToBitmap(assets.AppLogoMarkPNG, logoPx, logoPx)
		if w.logoBmp == 0 {
			w.logoBmp, w.logoBuf, _ = DecodePNGToBitmap(assets.AppLogoPNG, logoPx, logoPx)
		}
		if w.logoBmp == 0 {
			w.logoBmp, w.logoBuf, _ = RasterizeSVGToBitmap(assets.IconGaugeBold, logoPx, logoPx, pal.brandCyan)
		}

		aboutLogoPx := scaleDPIInt(68, dpi)
		w.aboutLogoBmp, w.aboutLogoBuf, _ = DecodePNGToBitmap(assets.AppLogoMarkPNG, aboutLogoPx, aboutLogoPx)
		if w.aboutLogoBmp == 0 {
			w.aboutLogoBmp, w.aboutLogoBuf, _ = DecodePNGToBitmap(assets.AppLogoPNG, aboutLogoPx, aboutLogoPx)
		}
		if w.aboutLogoBmp == 0 {
			w.aboutLogoBmp, w.aboutLogoBuf, _ = RasterizeSVGToBitmap(assets.IconGaugeBold, aboutLogoPx, aboutLogoPx, pal.brandCyan)
		}

		thPx := scaleDPIInt(20, dpi)
		w.thIconPx = thPx
		w.sunBmp, w.sunBuf, _ = RasterizeSVGToBitmap(assets.IconSunBold, thPx, thPx, pal.textMuted)
		w.sunSelBmp, w.sunSelBuf, _ = RasterizeSVGToBitmap(assets.IconSunBold, thPx, thPx, pal.accentText)
		w.moonBmp, w.moonBuf, _ = RasterizeSVGToBitmap(assets.IconMoonBold, thPx, thPx, pal.textMuted)
		w.moonSelBmp, w.moonSelBuf, _ = RasterizeSVGToBitmap(assets.IconMoonBold, thPx, thPx, pal.accentText)
		w.monBmp, w.monBuf, _ = RasterizeSVGToBitmap(assets.IconMonitorBold, thPx, thPx, pal.textMuted)
		w.monSelBmp, w.monSelBuf, _ = RasterizeSVGToBitmap(assets.IconMonitorBold, thPx, thPx, pal.accentText)

		ghPx := scaleDPIInt(18, dpi)
		w.githubBmp, w.githubBuf, _ = RasterizeSVGToBitmap(assets.IconGitHubLogoBold, ghPx, ghPx, pal.textPrimary)
		htPx := scaleDPIInt(18, dpi)
		w.heartBmp, w.heartBuf, _ = RasterizeSVGToBitmap(assets.IconHeartBold, htPx, htPx, pal.heartPink)
		spBadgePx := scaleDPIInt(19, dpi)
		w.ghSponsorBmp, w.ghSponsorBuf, _ = RasterizeSVGToBitmap(assets.IconGitHubSponsors, spBadgePx, spBadgePx, 0xFFFFFFFF)
		bmcH := scaleDPIInt(28, dpi)
		bmcW := int32(math.Round(float64(bmcH) * 904.0 / 204.0))
		w.bmcBmp, w.bmcBuf, _ = DecodePNGToBitmap(assets.BMCWordmarkPNG, bmcW, bmcH)
		mhPx := scaleDPIInt(18, dpi)
		w.madeHeartBmp, w.madeHeartBuf, _ = RasterizeSVGToGradientBitmap(assets.IconHeartFill, mhPx, mhPx, pal.brandCyan, pal.brandLime)

		smallArrowPx := scaleDPIInt(16, dpi)
		w.dlSmallBmp, w.dlSmallBuf, _ = RasterizeSVGToBitmap(assets.IconArrowDownBold, smallArrowPx, smallArrowPx, pal.brandCyan)
		w.ulSmallBmp, w.ulSmallBuf, _ = RasterizeSVGToBitmap(assets.IconArrowUpBold, smallArrowPx, smallArrowPx, pal.brandLime)

		metricArrowPx := scaleDPIInt(18, dpi)
		w.dlMetricBmp, w.dlMetricBuf, _ = RasterizeSVGToBitmap(assets.IconArrowDownBold, metricArrowPx, metricArrowPx, pal.brandCyan)
		w.ulMetricBmp, w.ulMetricBuf, _ = RasterizeSVGToBitmap(assets.IconArrowUpBold, metricArrowPx, metricArrowPx, pal.brandLime)

		caretPx := scaleDPIInt(16, dpi)
		w.caretLeftBmp, w.caretLeftBuf, _ = RasterizeSVGToBitmap(assets.IconCaretLeftBold, caretPx, caretPx, pal.textPrimary)
		w.caretRightBmp, w.caretRightBuf, _ = RasterizeSVGToBitmap(assets.IconCaretRightBold, caretPx, caretPx, pal.textPrimary)

		labelArrowPx := scaleDPIInt(15, dpi)
		for _, spec := range AllArrowStyleSpecs() {
			upSVG, downSVG := PhosphorArrowAssetPaths(spec.Style)
			upBmp, upBuf, _ := RasterizeSVGToBitmap(upSVG, labelArrowPx, labelArrowPx, pal.brandLime)
			downBmp, downBuf, _ := RasterizeSVGToBitmap(downSVG, labelArrowPx, labelArrowPx, pal.brandCyan)
			selUpBmp, selUpBuf, _ := RasterizeSVGToBitmap(upSVG, labelArrowPx, labelArrowPx, pal.accentText)
			selDownBmp, selDownBuf, _ := RasterizeSVGToBitmap(downSVG, labelArrowPx, labelArrowPx, pal.accentText)
			w.labelArrowCache = append(w.labelArrowCache, labelArrowBitmapPair{
				style:      spec.Style,
				upBmp:      upBmp,
				upBuf:      upBuf,
				downBmp:    downBmp,
				downBuf:    downBuf,
				selUpBmp:   selUpBmp,
				selUpBuf:   selUpBuf,
				selDownBmp: selDownBmp,
				selDownBuf: selDownBuf,
			})
		}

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
		dy := w.buttonPressOffsetY(dpi, c.action, c.dataStr)
		if c.selected && c.isButton {
			gradBrush, err := gpCreateLinearBrushI(
				c.bounds.Left, c.bounds.Top+dy,
				c.bounds.Right, c.bounds.Bottom+dy,
				pal.brandCyan, pal.brandLime,
			)
			if err == nil {
				gpFillRoundedRect(gfx, gradBrush, c.bounds.Left, c.bounds.Top+dy, c.bounds.Width(), c.bounds.Height(), r)
				_, _, _ = procGdipDeleteBrush.Call(gradBrush)
			} else {
				gpFillRoundedRect(gfx, bCyan, c.bounds.Left, c.bounds.Top+dy, c.bounds.Width(), c.bounds.Height(), r)
			}
			if hf := w.controlHoverFactor(c.action, c.dataStr); hf > 0.001 {
				if br, bErr := gpCreateSolidBrush(scaleARGBAlpha(0xFFFFFFFF, 0.08*hf)); bErr == nil {
					gpFillRoundedRect(gfx, br, c.bounds.Left, c.bounds.Top+dy, c.bounds.Width(), c.bounds.Height(), r)
					_, _, _ = procGdipDeleteBrush.Call(br)
				}
			}
			gpDrawString(gfx, w.fontBody, fmtCenter, bAccentTxt, c.label, gpRectF{
				X: float32(c.bounds.Left), Y: float32(c.bounds.Top + dy),
				Width: float32(c.bounds.Width()), Height: float32(c.bounds.Height()),
			})
			return
		}

		txtBrush := bText
		if c.selected {
			dy = w.fillAnimatedRoundedRect(gfx, bCyan, pal.brandCyan, pal.brandCyan, isLight, c.action, c.dataStr, dpi, c.bounds.Left, c.bounds.Top, c.bounds.Width(), c.bounds.Height(), r)
			txtBrush = bAccentTxt
		} else {
			dy = w.fillAnimatedRoundedRect(gfx, bPill, pal.pillBG, pal.pillHoverBG, isLight, c.action, c.dataStr, dpi, c.bounds.Left, c.bounds.Top, c.bounds.Width(), c.bounds.Height(), r)
		}

		if c.iconBmp != 0 && c.label != "" {
			// Icon + text capsule (e.g. GitHub, Sponsor)
			iconSz := c.iconSize
			gap := s(8)
			totalIconArea := iconSz + gap
			startX := c.bounds.Left + s(16)
			iconY := c.bounds.Top + dy + (c.bounds.Height()-iconSz)/2
			_, _, _ = procGdipDrawImageRectI.Call(gfx, c.iconBmp, uintptr(startX), uintptr(iconY), uintptr(iconSz), uintptr(iconSz))
			gpDrawString(gfx, w.fontSmall, fmtNear, txtBrush, c.label, gpRectF{
				X: float32(startX + totalIconArea), Y: float32(c.bounds.Top + dy),
				Width: float32(c.bounds.Width() - s(24) - totalIconArea), Height: float32(c.bounds.Height()),
			})
			return
		}

		if c.iconBmp != 0 {
			iconSz := c.iconSize
			ix := c.bounds.Left + (c.bounds.Width()-iconSz)/2
			iy := c.bounds.Top + dy + (c.bounds.Height()-iconSz)/2
			_, _, _ = procGdipDrawImageRectI.Call(gfx, c.iconBmp, uintptr(ix), uintptr(iy), uintptr(iconSz), uintptr(iconSz))
			return
		}

		gpDrawString(gfx, w.fontSmall, fmtCenter, txtBrush, c.label, gpRectF{
			X: float32(c.bounds.Left), Y: float32(c.bounds.Top + dy),
			Width: float32(c.bounds.Width()), Height: float32(c.bounds.Height()),
		})
	}

	marginX := s(18)
	cardW := width - marginX*2

	// 1. Minimal Header (Big Logo + App Name + Live Speed Pill + Light/Dark/System Theme Capsule)
	hdrY := s(14)
	iconSz := s(44)
	if w.logoBmp != 0 {
		_, _, _ = procGdipDrawImageRectI.Call(gfx, w.logoBmp, uintptr(marginX), uintptr(hdrY), uintptr(iconSz), uintptr(iconSz))
	}

	// Theme 3-icon capsule on far right
	themeSegW := s(32)
	themeCapPad := s(4)
	themeCapW := themeSegW*3 + themeCapPad*2
	themeCapH := s(38)
	themeCapX := width - marginX - themeCapW
	themeCapY := hdrY + (iconSz-themeCapH)/2
	gpFillRoundedRect(gfx, bBadge, themeCapX, themeCapY, themeCapW, themeCapH, themeCapH/2)

	thIconSz := s(19)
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
		trimMeta := cachedArrowTrimMetrics(config.ArrowClassic, iconSz)
		visIconW := trimMeta.tightW
		if visIconW <= 0 {
			visIconW = iconSz
		}
		totalW := textW
		if iconBmp != 0 {
			totalW += visIconW + gap
		}
		startX := bx + (bw-totalW)/2
		if startX < bx+s(4) {
			startX = bx + s(4)
		}
		if iconBmp != 0 {
			iy := by + (bh-iconSz)/2
			ix := startX - trimMeta.downTrimL + (visIconW-trimMeta.downVisW)/2
			_, _, _ = procGdipDrawImageRectI.Call(gfx, iconBmp, uintptr(ix), uintptr(iy), uintptr(iconSz), uintptr(iconSz))
			startX += visIconW + gap
		}
		gpDrawString(gfx, font, fmtTypo, brush, text, gpRectF{
			X: float32(startX), Y: float32(by), Width: float32(textW + s(4)), Height: float32(bh),
		})
	}

	liveBadgeW := s(206)
	liveBadgeH := s(38)
	liveBadgeX := themeCapX - s(8) - liveBadgeW
	liveBadgeY := themeCapY
	titleX := marginX + iconSz + s(10)
	gpDrawString(gfx, w.fontTitle, fmtTypo, bText, config.AppName, gpRectF{
		X: float32(titleX), Y: float32(hdrY), Width: float32(liveBadgeX - titleX - s(4)), Height: float32(iconSz),
	})
	gpFillRoundedRect(gfx, bBadge, liveBadgeX, liveBadgeY, liveBadgeW, liveBadgeH, liveBadgeH/2)

	dlLive := w.app.formatRate(w.app.currentSample.DownloadBytesPerSec).String()
	ulLive := w.app.formatRate(w.app.currentSample.UploadBytesPerSec).String()
	halfBadgeW := (liveBadgeW - s(12)) / 2
	smallArrowSz := s(16)
	drawCenteredIconText(liveBadgeX+s(6), liveBadgeY, halfBadgeW, liveBadgeH, w.dlSmallBmp, smallArrowSz, s(3), w.fontSmall, bCyan, dlLive)
	drawCenteredIconText(liveBadgeX+s(6)+halfBadgeW, liveBadgeY, halfBadgeW, liveBadgeH, w.ulSmallBmp, smallArrowSz, s(3), w.fontSmall, bLime, ulLive)

	w.stMu.Lock()
	stProg := w.stProgress
	stRunning := w.stRunning
	stScaleMax := w.syncGaugeScaleLocked(stProg)
	w.stMu.Unlock()

	cfg := w.app.cfg

	// 2. Minimal Top Navigation Capsule ([Home | Customize | Position | About] + contextual Reset)
	navY := s(66)
	navH := s(38)
	navCapPad := s(3)
	navTabW := s(102)
	navTabGap := s(4)
	navTabs := []uiControl{
		{action: actTabGeneral, label: "Home", selected: w.activeTab == tabGeneral},
		{action: actTabCustomize, label: "Customize", selected: w.activeTab == tabCustomize},
		{action: actTabPosition, label: "Position", selected: w.activeTab == tabPosition},
		{action: actTabAbout, label: "About", selected: w.activeTab == tabAbout},
	}
	navAreaW := navTabW*int32(len(navTabs)) + navTabGap*int32(len(navTabs)-1)
	navCapW := navAreaW + navCapPad*2
	gpFillRoundedRect(gfx, bBadge, marginX, navY, navCapW, navH, navH/2)

	navTabH := navH - navCapPad*2
	navHoverIdx := -1
	for i := range navTabs {
		tx := marginX + navCapPad + int32(i)*(navTabW+navTabGap)
		navTabs[i].bounds = rect{Left: tx, Top: navY + navCapPad, Right: tx + navTabW, Bottom: navY + navCapPad + navTabH}
		w.controls = append(w.controls, navTabs[i])
		if !navTabs[i].selected && w.hoveredAct == navTabs[i].action {
			navHoverIdx = i
		}
	}

	activeNavPos := float64(w.activeTab)
	navGlide := 0.0
	if w.navTabAnim.animating {
		activeNavPos = w.navTabAnim.pos
		if span := math.Abs(w.navTabAnim.target - w.navTabAnim.from); span > 0.001 {
			prog := math.Abs(w.navTabAnim.pos-w.navTabAnim.from) / span
			navGlide = math.Sin(math.Pi * prog)
		}
	}
	navSlideH := navTabH
	needNavBytes := int(navAreaW) * int(navSlideH) * 4
	if len(w.navSlideBuf) != needNavBytes {
		w.navSlideBuf = make([]byte, needNavBytes)
	}
	renderSegmentedSlidePixels(w.navSlideBuf, navAreaW, navSlideH, navTabW, navTabGap, len(navTabs), navHoverIdx, pal.pillHoverBG, pal.brandCyan, activeNavPos, navGlide)
	var navSlideBmp uintptr
	if st, _, _ := procGdipCreateBitmapFromScan0.Call(
		uintptr(navAreaW), uintptr(navSlideH), uintptr(navAreaW*4),
		gpPixelFormat32bppPARGB, uintptr(unsafe.Pointer(&w.navSlideBuf[0])), uintptr(unsafe.Pointer(&navSlideBmp)),
	); st == 0 && navSlideBmp != 0 {
		_, _, _ = procGdipDrawImageRectI.Call(gfx, navSlideBmp, uintptr(marginX+navCapPad), uintptr(navY+navCapPad), uintptr(navAreaW), uintptr(navSlideH))
		_, _, _ = procGdipDisposeImage.Call(navSlideBmp)
	}
	for i := range navTabs {
		overlap := 1.0 - math.Abs(activeNavPos-float64(i))
		if overlap < 0 {
			overlap = 0
		} else if overlap > 1 {
			overlap = 1
		}
		dy := w.buttonPressOffsetY(dpi, navTabs[i].action, "")
		lblCol := lerpARGB(pal.textPrimary, pal.accentText, overlap)
		if bNavTxt, err := gpCreateSolidBrush(lblCol); err == nil {
			gpDrawString(gfx, w.fontSmall, fmtCenter, bNavTxt, navTabs[i].label, gpRectF{
				X: float32(navTabs[i].bounds.Left), Y: float32(navTabs[i].bounds.Top + dy),
				Width: float32(navTabs[i].bounds.Width()), Height: float32(navTabs[i].bounds.Height()),
			})
			_, _, _ = procGdipDeleteBrush.Call(bNavTxt)
		}
	}
	if stRunning && w.activeTab != tabGeneral {
		dotSz := s(6)
		dotX := marginX + navCapPad + navTabW - s(14)
		dotY := navY + (navH-dotSz)/2
		gpFillRoundedRect(gfx, bCyan, dotX, dotY, dotSz, dotSz, dotSz/2)
	}

	if w.activeTab == tabCustomize || w.activeTab == tabPosition {
		actH := s(36)
		actY := navY + (navH-actH)/2
		resetW := s(86)
		resetX := marginX + cardW - resetW
		resetAct := actResetCustom
		if w.activeTab == tabPosition {
			resetAct = actResetPosition
		}
		resetCtrl := uiControl{
			action: resetAct,
			bounds: rect{Left: resetX, Top: actY, Right: resetX + resetW, Bottom: actY + actH},
			label:  "Reset",
		}
		w.controls = append(w.controls, resetCtrl)
		drawPill(resetCtrl)
	}

	contentY := s(112)
	scrollViewTop := contentY
	if w.activeTab == tabCustomize {
		// Sticky Live Widget Preview (renders ONLY the styled widget + Dark/Light BG toggle)
		prevY := contentY
		prevH := s(100)
		drawCard(marginX, prevY, cardW, prevH, s(16))
		w.drawCustomizePreviewCard(gfx, pal, dpi, marginX, prevY, cardW, prevH, cfg, bBorder, bPill, bPillHover, bCyan, bText, bMuted, bAccentTxt, fmtNear, fmtCenter, fmtTypo)
		scrollViewTop = prevY + prevH + s(10)
	}

	scrollViewBottom := height - s(14)
	if scrollViewBottom < scrollViewTop+s(60) {
		scrollViewBottom = scrollViewTop + s(60)
	}
	scrollClip := rect{Left: 0, Top: scrollViewTop, Right: width, Bottom: scrollViewBottom}

	scrollY := w.pageScroll[w.activeTab]
	if scrollY < 0 {
		scrollY = 0
		w.pageScroll[w.activeTab] = 0
	} else if maxKnown := w.pageMaxScroll[w.activeTab]; maxKnown >= 0 && scrollY > maxKnown {
		// Pre-clamp against the last known max scroll to avoid rendering an out-of-bounds frame.
		if w.pageMaxScroll[w.activeTab] > 0 {
			scrollY = maxKnown
		}
	}
	baseContentStartY := scrollViewTop - scrollY
	tabOffsetY := int32(0)
	if w.tabEnterAnim.animating {
		tabOffsetY = int32(math.Round(float64(s(10)) * (1.0 - w.tabEnterAnim.pos)))
	}
	contentStartY := baseContentStartY + tabOffsetY

	gpSetClipRect(gfx, scrollClip)

	var bottomCardEnd int32
	switch w.activeTab {
	case tabCustomize:
		bottomCardEnd = w.drawCustomizeScrollableContent(
			gfx, pal, dpi, marginX, cardW, contentStartY, scrollClip, cfg,
			bBorder, bCard, bPill, bPillHover, bCyan, bTrack, bSwitchOff, bKnob, bText, bMuted, bAccentTxt,
			fmtNear, fmtCenter, fmtTypo,
		)
	case tabPosition:
		bottomCardEnd = w.drawPositionScrollableContent(
			gfx, pal, dpi, marginX, cardW, contentStartY, scrollClip, cfg,
			bBorder, bCard, bPill, bPillHover, bCyan, bSwitchOff, bKnob, bText, bMuted, bAccentTxt,
			fmtNear, fmtCenter, fmtTypo,
		)
	case tabAbout:
		bottomCardEnd = w.drawAboutScrollableContent(
			gfx, pal, isLight, dpi, marginX, cardW, contentStartY, scrollClip,
			bBorder, bFaintBorder, bCard, bBadge, bPill, bPillHover, bCyan, bText, bMuted, bAccentTxt,
			fmtNear, fmtCenter, fmtTypo,
		)
	default:
		// Main Screen (General): Clean Speedometer Gauge Card
		stCardY := contentStartY
		stCardH := s(336)
		drawCard(marginX, stCardY, cardW, stCardH, s(16))

		gaugeCX := float64(width) / 2.0
		gaugeCY := float64(stCardY + s(118))
		rOuter := float64(s(108))
		rInner := float64(s(90))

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
			X: float32(gaugeCX) - float32(s(104)), Y: float32(gaugeCY) - float32(s(29)),
			Width: float32(s(208)), Height: float32(s(58)),
		})
		if heroUnit != "" {
			gpDrawString(gfx, w.fontGaugeUnit, fmtCenter, bMuted, heroUnit, gpRectF{
				X: float32(gaugeCX) - float32(s(92)), Y: float32(gaugeCY) + float32(s(30)),
				Width: float32(s(184)), Height: float32(s(24)),
			})
		}

		metricY := stCardY + s(222)
		metricH := s(36)
		metricGap := s(10)
		metricPad := s(20)
		metricW := (cardW - metricPad*2 - metricGap*2) / 3

		pingTxt := "Ping --"
		if stProg.PingMs > 0 {
			pingTxt = fmt.Sprintf("Ping %.0f ms", stProg.PingMs)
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
				drawCenteredIconText(px, metricY, metricW, metricH, mp.iconBmp, metricArrowSz, s(4), w.fontPillMetric, mp.brush, mp.text)
			} else {
				gpDrawString(gfx, w.fontPillMetric, fmtCenter, mp.brush, mp.text, gpRectF{
					X: float32(px + s(4)), Y: float32(metricY), Width: float32(metricW - s(8)), Height: float32(metricH),
				})
			}
		}

		btnW := s(204)
		btnH := s(44)
		btnX := (width - btnW) / 2
		btnY := stCardY + s(274)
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
		w.appendControlInView(stBtn, &scrollClip)
		drawPill(stBtn)

		histY := stCardY + stCardH + s(14)
		bottomCardEnd = w.drawHomeHistoryCard(
			gfx, pal, dpi, marginX, cardW, histY, scrollClip, cfg,
			bBorder, bFaintBorder, bCard, bBadge, bPill, bPillHover, bCyan, bLime, bMint, bText, bMuted, bAccentTxt, bTrack,
			fmtNear, fmtCenter, fmtTypo,
		)
	}

	// 4. Clean Footer Row (inside scrollable viewport so lower controls never feel stuffed)
	footY := bottomCardEnd + s(12)
	footTopH := s(54)
	footBotH := s(38)
	footH := footTopH + footBotH
	drawCard(marginX, footY, cardW, footH, s(16))

	autoStart := cfg.StartWithWindows
	swW, swH, _ := toggleSwitchGeometry(dpi)
	swX := marginX + s(16)
	swY := footY + (footTopH-swH)/2

	w.appendControlInView(uiControl{
		action:   actAutoStart,
		bounds:   rect{Left: swX, Top: swY, Right: swX + s(230), Bottom: swY + swH},
		isSwitch: true,
		selected: autoStart,
	}, &scrollClip)

	w.drawToggleSwitch(gfx, pal, dpi, swX, swY, autoStart, w.hoveredAct == actAutoStart, w.switchAnimating, w.switchPos, bCyan, bPillHover, bSwitchOff, bKnob)

	pillFootH := s(36)
	pillFootY := footY + (footTopH-pillFootH)/2

	autoLabelX := swX + swW + s(12)
	var autoLabelW int32
	if w.activeTab == tabAbout {
		btnH := s(34)
		btnY := footY + (footTopH-btnH)/2
		privW := s(136)
		privX := marginX + cardW - s(18) - privW
		privCtrl := uiControl{
			action: actAboutPrivacy,
			bounds: rect{Left: privX, Top: btnY, Right: privX + privW, Bottom: btnY + btnH},
			label:  "Privacy Policy",
		}
		w.appendControlInView(privCtrl, &scrollClip)
		drawPill(privCtrl)

		chgW := s(136)
		chgX := privX - s(8) - chgW
		chgCtrl := uiControl{
			action: actAboutChangelog,
			bounds: rect{Left: chgX, Top: btnY, Right: chgX + chgW, Bottom: btnY + btnH},
			label:  "Changelog",
		}
		w.appendControlInView(chgCtrl, &scrollClip)
		drawPill(chgCtrl)
		autoLabelW = chgX - s(10) - autoLabelX
	} else {
		spW := s(128)
		spX := marginX + cardW - s(16) - spW
		spCtrl := uiControl{
			action:   actSponsor,
			bounds:   rect{Left: spX, Top: pillFootY, Right: spX + spW, Bottom: pillFootY + pillFootH},
			label:    "Sponsor",
			iconBmp:  w.heartBmp,
			iconSize: s(18),
		}
		w.appendControlInView(spCtrl, &scrollClip)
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
		w.appendControlInView(ghCtrl, &scrollClip)
		drawPill(ghCtrl)
		autoLabelW = ghX - s(10) - autoLabelX
	}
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
	mhSz := s(20)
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
	w.appendControlInView(uiControl{
		action: actLinkedIn,
		bounds: linkBounds,
		label:  partAuthor,
	}, &scrollClip)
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

	gpResetClip(gfx)

	totalContentH := (footY + footH - tabOffsetY) - baseContentStartY + s(4)
	viewH := scrollClip.Height()
	maxScroll := totalContentH - viewH
	if maxScroll < 0 {
		maxScroll = 0
	}
	w.pageMaxScroll[w.activeTab] = maxScroll
	if w.pageScroll[w.activeTab] > maxScroll {
		w.pageScroll[w.activeTab] = maxScroll
		w.invalidate()
	}
	if maxScroll > 0 && viewH > s(24) {
		sbTop := scrollClip.Top + s(4)
		sbBot := scrollClip.Bottom - s(4)
		sbH := sbBot - sbTop
		sbVisW := s(5)
		sbVisX := width - s(11)
		hitTrack := rect{Left: width - s(16), Top: sbTop, Right: width - s(2), Bottom: sbBot}
		w.pageScrollTrack = hitTrack
		w.controls = append(w.controls, uiControl{action: actPageScrollbar, bounds: hitTrack})
		gpFillRoundedRect(gfx, bBadge, sbVisX, sbTop, sbVisW, sbH, sbVisW/2)

		thumbH := sbH * viewH / totalContentH
		if thumbH < s(32) {
			thumbH = s(32)
		}
		if thumbH > sbH {
			thumbH = sbH
		}
		thumbTravel := sbH - thumbH
		thumbY := sbTop
		if thumbTravel > 0 {
			curScroll := scrollY
			if curScroll > maxScroll {
				curScroll = maxScroll
			}
			thumbY += thumbTravel * curScroll / maxScroll
		}
		thumbBrush := bMuted
		if w.pageScrollDragging || w.hoveredAct == actPageScrollbar {
			thumbBrush = bCyan
		}
		gpFillRoundedRect(gfx, thumbBrush, sbVisX, thumbY, sbVisW, thumbH, sbVisW/2)
	} else {
		w.pageScrollTrack = rect{}
	}

	w.drawDashboardTooltip(gfx, width, height, dpi, marginX, isLight, fmtCenter, fmtTypo)

	if w.activeTab == tabCustomize && w.labelPickerOpen {
		w.drawLabelPickerPopover(gfx, pal, width, height, dpi, cfg, bCard, bCyan, bBorder, bPillHover, bText, bAccentTxt, fmtNear, fmtTypo)
	}
	if w.activeTab == tabCustomize && w.adapterPickerOpen {
		w.drawAdapterPickerPopover(gfx, pal, width, height, dpi, cfg, bCard, bCyan, bBorder, bBadge, bPillHover, bText, bMuted, bAccentTxt, fmtNear, fmtCenter, fmtTypo)
	}
	if w.activeTab == tabCustomize && w.valueAnimPickerOpen {
		w.drawValueAnimPickerPopover(gfx, pal, width, height, dpi, cfg, bCard, bCyan, bBorder, bPillHover, bText, bMuted, bAccentTxt, fmtNear, fmtTypo)
	}
	if w.activeTab == tabCustomize && w.fontPickerOpen {
		w.drawFontPickerPopover(gfx, pal, width, height, dpi, bCard, bCyan, bBorder, bBadge, bPillHover, bText, bMuted, bAccentTxt, fmtNear, fmtCenter, fmtTypo)
	}
	if w.pendingConfirm != confirmNone {
		w.drawConfirmModal(gfx, pal, width, height, dpi, bBorder, bCard, bPill, bPillHover, bText, bMuted, fmtNear, fmtCenter)
	} else if w.supportPromptOpen {
		w.drawSupportModal(gfx, pal, width, height, dpi, bBorder, bFaintBorder, bCard, bPill, bPillHover, bCyan, bText, bMuted, bAccentTxt, fmtCenter, fmtTypo)
	}
}

func (w *SettingsWindow) hasHistoryData() bool {
	if w.app == nil || w.app.history == nil {
		return false
	}
	snap := w.app.history.Snapshot(time.Now())
	return len(snap.Hours) > 0 || len(snap.Days) > 0 || len(snap.Tests) > 0
}

func (w *SettingsWindow) requestConfirm(kind confirmKind) {
	w.resetTooltipHover()
	w.closeFontPicker(false)
	w.closeLabelPicker()
	w.closeAdapterPicker()
	w.closeValueAnimPicker()
	w.hoveredAct = actNone
	w.hoveredDataStr = ""
	w.hoveredBounds = rect{}
	w.hoveredFontIdx = -1
	w.hoveredLabelIdx = -1
	w.hoveredAdapterIdx = -1
	w.hoveredValueAnimIdx = -1
	w.pendingConfirm = kind
	w.invalidate()
}

func (w *SettingsWindow) applyConfirmedAction(kind confirmKind) {
	switch kind {
	case confirmClearHistory:
		if w.app != nil && w.app.history != nil {
			_ = w.app.history.Clear()
		}
		w.historyExpanded = false
		w.invalidate()
	case confirmResetPosition:
		if w.app == nil {
			return
		}
		cfg := resetPositionDefaults(w.app.cfg)
		w.app.lastCustomOffset = 0
		w.app.hasLastCustomOffset = false
		w.app.ApplyConfig(cfg)
	case confirmResetCustom:
		if w.app == nil {
			return
		}
		cfg := w.app.cfg
		def := config.Default()
		cfg.DisplayMode = def.DisplayMode
		cfg.LabelStyle = def.LabelStyle
		cfg.ArrowStyle = def.ArrowStyle
		cfg.Layout = def.Layout
		cfg.SpeedUnit = def.SpeedUnit
		cfg.SpeedScale = def.SpeedScale
		cfg.SpeedDecimals = def.SpeedDecimals
		cfg.SampleRateSec = def.SampleRateSec
		cfg.ValueAnimation = def.ValueAnimation
		cfg.NetworkAdapter = def.NetworkAdapter
		cfg.NetworkAdapterName = def.NetworkAdapterName
		cfg.HideTrayIcon = def.HideTrayIcon
		cfg.FontFamily = def.FontFamily
		cfg.FontWeight = def.FontWeight
		cfg.FontItalic = def.FontItalic
		cfg.FontSize = def.FontSize
		cfg.WidgetPadding = def.WidgetPadding
		cfg.WidgetStyle = def.WidgetStyle
		cfg.WidgetOpacity = def.WidgetOpacity
		cfg.ItemSpacing = def.ItemSpacing
		cfg.LabelGap = def.LabelGap
		cfg.WidgetColor = def.WidgetColor
		cfg.DownloadColor = def.DownloadColor
		cfg.UploadColor = def.UploadColor
		cfg.ColorTarget = def.ColorTarget
		w.closeFontPicker(true)
		w.closeLabelPicker()
		w.closeAdapterPicker()
		w.closeValueAnimPicker()
		w.stopPreviewAnim()
		w.setCustomizeAdvancedOpen(false, false)
		w.app.ApplyConfig(cfg)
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
		&w.logoBmp, &w.aboutLogoBmp, &w.sunBmp, &w.sunSelBmp,
		&w.moonBmp, &w.moonSelBmp, &w.monBmp, &w.monSelBmp,
		&w.githubBmp, &w.heartBmp, &w.ghSponsorBmp, &w.bmcBmp, &w.madeHeartBmp,
		&w.dlSmallBmp, &w.ulSmallBmp, &w.dlMetricBmp, &w.ulMetricBmp,
		&w.caretLeftBmp, &w.caretRightBmp,
		&w.switchOnBmp, &w.switchOffBmp, &w.switchOffHoverBmp,
	} {
		if *b != 0 {
			_, _, _ = procGdipDisposeImage.Call(*b)
			*b = 0
		}
	}
	w.logoBuf, w.aboutLogoBuf = nil, nil
	w.sunBuf, w.sunSelBuf = nil, nil
	w.moonBuf, w.moonSelBuf = nil, nil
	w.monBuf, w.monSelBuf = nil, nil
	w.githubBuf, w.heartBuf, w.ghSponsorBuf, w.bmcBuf, w.madeHeartBuf = nil, nil, nil, nil, nil
	w.dlSmallBuf, w.ulSmallBuf = nil, nil
	w.dlMetricBuf, w.ulMetricBuf = nil, nil
	w.caretLeftBuf, w.caretRightBuf = nil, nil
	w.switchOnBuf, w.switchOffBuf, w.switchOffHoverBuf = nil, nil, nil
	w.switchAnimBuf = nil
	w.themeSlideBuf, w.navSlideBuf, w.themeIconBlendBuf = nil, nil, nil
	for i := range w.labelArrowCache {
		for _, b := range []*uintptr{
			&w.labelArrowCache[i].upBmp,
			&w.labelArrowCache[i].downBmp,
			&w.labelArrowCache[i].selUpBmp,
			&w.labelArrowCache[i].selDownBmp,
		} {
			if *b != 0 {
				_, _, _ = procGdipDisposeImage.Call(*b)
				*b = 0
			}
		}
	}
	w.releasePreviewRenderResources()
	w.labelArrowCache = nil
	w.releaseSupportBMCBitmap()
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

// renderThemeSlidePixels delegates to renderSegmentedSlidePixels with zero inter-segment gap.
func renderThemeSlidePixels(buf []byte, areaW, h, segW int32, hoverIdx int, hoverARGB, activeARGB uint32, pos, glide float64) {
	renderSegmentedSlidePixels(buf, areaW, h, segW, 0, 3, hoverIdx, hoverARGB, activeARGB, pos, glide)
}

func (w *SettingsWindow) releaseDrawResources() {
	w.releaseDIB()
	w.releaseFontAndIconResources()
}

func (w *SettingsWindow) drawToggleSwitch(
	gfx uintptr,
	pal dashboardPalette,
	dpi uint32,
	swX, swY int32,
	isOn, hovered, animating bool,
	animPos float64,
	bCyan, bPillHover, bSwitchOff, bKnob uintptr,
) {
	swW, swH, swPad := toggleSwitchGeometry(dpi)
	if animating {
		if animPos < 0 {
			animPos = 0
		} else if animPos > 1 {
			animPos = 1
		}
		offTrack := pal.switchOffBG
		if hovered {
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
		return
	}

	swBmp := w.switchOffBmp
	if isOn {
		swBmp = w.switchOnBmp
	} else if hovered && w.switchOffHoverBmp != 0 {
		swBmp = w.switchOffHoverBmp
	}
	if swBmp != 0 {
		_, _, _ = procGdipDrawImageRectI.Call(gfx, swBmp, uintptr(swX), uintptr(swY), uintptr(swW), uintptr(swH))
		return
	}

	trackBrush := bSwitchOff
	knobD := swH - 2*swPad
	knobX := swX + swPad
	if isOn {
		trackBrush = bCyan
		knobX = swX + swW - swPad - knobD
	} else if hovered {
		trackBrush = bPillHover
	}
	gpFillRoundedRect(gfx, trackBrush, swX, swY, swW, swH, swH/2)
	gpFillRoundedRect(gfx, bKnob, knobX, swY+swPad, knobD, knobD, knobD/2)
}
