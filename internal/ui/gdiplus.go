package ui

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unsafe"

	"github.com/WhatsMySpeed/WhatsMySpeed/internal/config"
	"golang.org/x/sys/windows"
)

const (
	gpPixelFormat32bppPARGB = 0x000E200B

	gpSmoothingModeHighQuality            = 2
	gpInterpolationModeHighQualityBicubic = 7
	gpTextRenderingHintAntiAliasGridFit   = 3
	gpFillModeWinding                     = 1
	gpStringAlignmentNear                 = 0
	gpStringAlignmentCenter               = 1
	gpStringAlignmentFar                  = 2
	gpStringFormatFlagsNoWrap             = 0x00001000
	gpStringFormatFlagsNoClip             = 0x00004000
)

var (
	modGdiplus = windows.NewLazySystemDLL("gdiplus.dll")

	procGdiplusStartup                        = modGdiplus.NewProc("GdiplusStartup")
	procGdiplusShutdown                       = modGdiplus.NewProc("GdiplusShutdown")
	procGdipCreateBitmapFromScan0             = modGdiplus.NewProc("GdipCreateBitmapFromScan0")
	procGdipDisposeImage                      = modGdiplus.NewProc("GdipDisposeImage")
	procGdipCreateHICONFromBitmap             = modGdiplus.NewProc("GdipCreateHICONFromBitmap")
	procGdipGetImageGraphicsContext           = modGdiplus.NewProc("GdipGetImageGraphicsContext")
	procGdipCreateFromHDC                     = modGdiplus.NewProc("GdipCreateFromHDC")
	procGdipDeleteGraphics                    = modGdiplus.NewProc("GdipDeleteGraphics")
	procGdipGraphicsClear                     = modGdiplus.NewProc("GdipGraphicsClear")
	procGdipSetSmoothingMode                  = modGdiplus.NewProc("GdipSetSmoothingMode")
	procGdipSetInterpolationMode              = modGdiplus.NewProc("GdipSetInterpolationMode")
	procGdipSetTextRenderingHint              = modGdiplus.NewProc("GdipSetTextRenderingHint")
	procGdipCreateSolidFill                   = modGdiplus.NewProc("GdipCreateSolidFill")
	procGdipCreateLineBrushI                  = modGdiplus.NewProc("GdipCreateLineBrushI")
	procGdipDeleteBrush                       = modGdiplus.NewProc("GdipDeleteBrush")
	procGdipCreateFontFamilyFromName          = modGdiplus.NewProc("GdipCreateFontFamilyFromName")
	procGdipDeleteFontFamily                  = modGdiplus.NewProc("GdipDeleteFontFamily")
	procGdipCreateFontFromLogfontW            = modGdiplus.NewProc("GdipCreateFontFromLogfontW")
	procGdipDeleteFont                        = modGdiplus.NewProc("GdipDeleteFont")
	procGdipCreateStringFormat                = modGdiplus.NewProc("GdipCreateStringFormat")
	procGdipStringFormatGetGenericTypographic = modGdiplus.NewProc("GdipStringFormatGetGenericTypographic")
	procGdipCloneStringFormat                 = modGdiplus.NewProc("GdipCloneStringFormat")
	procGdipDeleteStringFormat                = modGdiplus.NewProc("GdipDeleteStringFormat")
	procGdipSetStringFormatAlign              = modGdiplus.NewProc("GdipSetStringFormatAlign")
	procGdipSetStringFormatLineAlign          = modGdiplus.NewProc("GdipSetStringFormatLineAlign")
	procGdipSetStringFormatFlags              = modGdiplus.NewProc("GdipSetStringFormatFlags")
	procGdipDrawString                        = modGdiplus.NewProc("GdipDrawString")
	procGdipMeasureString                     = modGdiplus.NewProc("GdipMeasureString")
	procGdipDrawImageRectI                    = modGdiplus.NewProc("GdipDrawImageRectI")
	procGdipCreatePath                        = modGdiplus.NewProc("GdipCreatePath")
	procGdipDeletePath                        = modGdiplus.NewProc("GdipDeletePath")
	procGdipStartPathFigure                   = modGdiplus.NewProc("GdipStartPathFigure")
	procGdipClosePathFigure                   = modGdiplus.NewProc("GdipClosePathFigure")
	procGdipAddPathLineI                      = modGdiplus.NewProc("GdipAddPathLineI")
	procGdipAddPathBeziersI                   = modGdiplus.NewProc("GdipAddPathBeziersI")
	procGdipFillPath                          = modGdiplus.NewProc("GdipFillPath")
	procGdipFillEllipseI                      = modGdiplus.NewProc("GdipFillEllipseI")
	procGdipCreateMatrix3I                    = modGdiplus.NewProc("GdipCreateMatrix3I")
	procGdipDeleteMatrix                      = modGdiplus.NewProc("GdipDeleteMatrix")
	procGdipTransformPath                     = modGdiplus.NewProc("GdipTransformPath")
	procGdipSetClipRectI                      = modGdiplus.NewProc("GdipSetClipRectI")
	procGdipResetClip                         = modGdiplus.NewProc("GdipResetClip")
)

type gdiplusStartupInput struct {
	GdiplusVersion           uint32
	DebugEventCallback       uintptr
	SuppressBackgroundThread int32
	SuppressExternalCodecs   int32
}

type gpRectF struct {
	X      float32
	Y      float32
	Width  float32
	Height float32
}

type gpRectI struct {
	X      int32
	Y      int32
	Width  int32
	Height int32
}

type gpPointI struct {
	X int32
	Y int32
}

// StartupGDIPlus initializes the Windows GDI+ subsystem and returns a shutdown token.
func StartupGDIPlus() (uintptr, error) {
	var token uintptr
	input := gdiplusStartupInput{GdiplusVersion: 1}
	status, _, _ := procGdiplusStartup.Call(
		uintptr(unsafe.Pointer(&token)),
		uintptr(unsafe.Pointer(&input)),
		0,
	)
	if status != 0 {
		return 0, fmt.Errorf("GdiplusStartup failed with status %d", status)
	}
	return token, nil
}

// ShutdownGDIPlus shuts down GDI+ for the given startup token.
func ShutdownGDIPlus(token uintptr) {
	if token != 0 {
		_, _, _ = procGdiplusShutdown.Call(token)
	}
}

func gpIsFontFamilyAvailable(name string) bool {
	u16, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return false
	}
	var family uintptr
	status, _, _ := procGdipCreateFontFamilyFromName.Call(
		uintptr(unsafe.Pointer(u16)),
		0,
		uintptr(unsafe.Pointer(&family)),
	)
	if status != 0 || family == 0 {
		return false
	}
	_, _, _ = procGdipDeleteFontFamily.Call(family)
	return true
}

// ResolveTaskbarFontName selects the native Windows 11 Segoe UI Variable font when present,
// gracefully falling back to Segoe UI.
func ResolveTaskbarFontName() string {
	candidates := []string{
		"Segoe UI Variable Text",
		"Segoe UI Variable Small",
		"Segoe UI Variable",
		"Segoe UI",
	}
	for _, name := range candidates {
		if gpIsFontFamilyAvailable(name) {
			return name
		}
	}
	return "Segoe UI"
}

type enumFontCollector struct {
	seen map[string]struct{}
	list []string
}

var (
	enumFontMu    sync.Mutex
	enumFontCB    uintptr
	enumFontOnce  sync.Once
	activeFontCol *enumFontCollector
)

func initEnumFontCallback() {
	enumFontCB = windows.NewCallback(func(lpelfe, lpntme, fontType, lParam uintptr) uintptr {
		col := activeFontCol
		if col == nil || lpelfe == 0 {
			return 1
		}
		if (uint32(fontType) & trueTypeFontType) == 0 {
			return 1
		}
		var lf enumLogFontExW
		_, _, _ = procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&lf)), lpelfe, unsafe.Sizeof(lf))
		if lf.ElfLogFont.LfCharSet == symbolCharset {
			return 1
		}
		name := strings.TrimSpace(windows.UTF16ToString(lf.ElfLogFont.LfFaceName[:]))
		if name == "" || strings.HasPrefix(name, "@") {
			return 1
		}
		firstRune := []rune(name)[0]
		if len([]rune(name)) < 2 || (!unicode.IsLetter(firstRune) && !unicode.IsDigit(firstRune)) {
			return 1
		}
		low := strings.ToLower(name)
		if isIconOnlyFontFamily(low) {
			return 1
		}
		if _, ok := col.seen[low]; !ok {
			col.seen[low] = struct{}{}
			col.list = append(col.list, name)
		}
		return 1
	})
}

func isIconOnlyFontFamily(lowerName string) bool {
	switch lowerName {
	case "segoe mdl2 assets", "segoe fluent icons", "holomdl2 assets", "wingdings", "wingdings 2", "wingdings 3", "webdings", "symbol", "marlett":
		return true
	default:
		return false
	}
}

func enumerateInstalledFontFamilies() []string {
	if procEnumFontFamiliesExW.Find() != nil {
		return nil
	}
	screenDC, _, _ := procGetDC.Call(0)
	if screenDC == 0 {
		return nil
	}
	defer procReleaseDC.Call(0, screenDC)

	enumFontOnce.Do(initEnumFontCallback)

	enumFontMu.Lock()
	defer enumFontMu.Unlock()

	col := &enumFontCollector{
		seen: make(map[string]struct{}, 128),
	}
	activeFontCol = col
	defer func() {
		activeFontCol = nil
	}()

	var lf logFontW
	lf.LfCharSet = defaultCharset
	_, _, _ = procEnumFontFamiliesExW.Call(
		screenDC,
		uintptr(unsafe.Pointer(&lf)),
		enumFontCB,
		0,
		0,
	)

	// Ensure optical Windows 11 taskbar subfamily stays selectable if installed.
	for _, opt := range []string{"Segoe UI Variable Text", "Segoe UI Variable Small"} {
		low := strings.ToLower(opt)
		if _, ok := col.seen[low]; !ok && gpIsFontFamilyAvailable(opt) {
			col.seen[low] = struct{}{}
			col.list = append(col.list, opt)
		}
	}

	sort.Slice(col.list, func(i, j int) bool {
		li := strings.ToLower(col.list[i])
		lj := strings.ToLower(col.list[j])
		if li != lj {
			return li < lj
		}
		return col.list[i] < col.list[j]
	})
	return col.list
}

// AvailableOverlayFontFamilies returns installed font family choices for the taskbar widget,
// prefixed with "Auto" for automatic OS-matched taskbar font selection.
func AvailableOverlayFontFamilies() []string {
	out := []string{"Auto"}
	installed := enumerateInstalledFontFamilies()
	if len(installed) > 0 {
		return append(out, installed...)
	}
	candidates := []string{
		"Segoe UI Variable Text",
		"Segoe UI",
		"Consolas",
		"Cascadia Mono",
		"Cascadia Code",
		"Roboto",
		"Calibri",
		"Tahoma",
		"Verdana",
		"Arial",
	}
	for _, c := range candidates {
		if gpIsFontFamilyAvailable(c) {
			out = append(out, c)
		}
	}
	return out
}

// FilterFontFamilies returns installed font options matching query case-insensitively.
func FilterFontFamilies(families []string, query string) []string {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		res := make([]string, len(families))
		copy(res, families)
		return res
	}
	res := make([]string, 0, len(families))
	for _, fam := range families {
		low := strings.ToLower(fam)
		if low == "auto" {
			if strings.Contains("auto default system", q) {
				res = append(res, fam)
			}
			continue
		}
		if strings.Contains(low, q) {
			res = append(res, fam)
		}
	}
	return res
}

// OrderedFontPickerChoices prioritizes popular UI and monospace fonts right under "Auto" when
// unfiltered, followed seamlessly by the remaining alphabetical installed fonts without duplicates.
func OrderedFontPickerChoices(families []string, query string) []string {
	if strings.TrimSpace(query) != "" {
		return FilterFontFamilies(families, query)
	}
	if len(families) == 0 {
		return nil
	}

	byLower := make(map[string]string, len(families))
	for _, f := range families {
		byLower[strings.ToLower(f)] = f
	}

	preferred := []string{
		"auto",
		"segoe ui variable text",
		"segoe ui",
		"cascadia code",
		"cascadia mono",
		"consolas",
		"inter",
		"jetbrains mono",
		"fira code",
		"roboto",
		"calibri",
		"verdana",
		"arial",
	}

	used := make(map[string]struct{}, len(families))
	out := make([]string, 0, len(families))
	for _, key := range preferred {
		if canonical, ok := byLower[key]; ok {
			out = append(out, canonical)
			used[key] = struct{}{}
		}
	}
	for _, f := range families {
		low := strings.ToLower(f)
		if _, done := used[low]; !done {
			out = append(out, f)
			used[low] = struct{}{}
		}
	}
	return out
}

// ResolveOverlayFontSpec maps configured font family and Regular/Medium/Bold weight
// into an exact GDI+ family name and LOGFONT weight (using dedicated Semibold/Medium
// Windows sub-families where available so GDI+ renders Medium distinctly from Regular and Bold).
func ResolveOverlayFontSpec(customFamily string, weight config.FontWeight) (faceName string, logWeight int32) {
	base := config.NormalizeFontFamily(customFamily)
	if base == "" || !gpIsFontFamilyAvailable(base) {
		base = ResolveTaskbarFontName()
	}

	switch weight {
	case config.WeightRegular:
		return base, 400
	case config.WeightMedium:
		variants := []string{
			base + " Semibold",
			base + " SemiBold",
			base + " Medium",
		}
		if strings.HasPrefix(base, "Segoe UI Variable") {
			variants = append(variants, "Segoe UI Variable Text Semibold", "Segoe UI Semibold")
		} else if strings.HasPrefix(base, "Segoe UI") {
			variants = append(variants, "Segoe UI Semibold")
		}
		for _, v := range variants {
			if len([]rune(v)) <= config.MaxFontFamilyLen && gpIsFontFamilyAvailable(v) {
				return v, 400
			}
		}
		return base, 600
	default:
		return base, 700
	}
}

func gpCreateFontPx(hdc uintptr, family string, pixelHeight int32, weight int32) (uintptr, error) {
	return gpCreateFontPxStyled(hdc, family, pixelHeight, weight, false)
}

func gpCreateFontPxStyled(hdc uintptr, family string, pixelHeight int32, weight int32, italic bool) (uintptr, error) {
	var lf logFontW
	lf.LfHeight = -pixelHeight
	lf.LfWeight = weight
	if italic {
		lf.LfItalic = 1
	}
	lf.LfCharSet = 1 // DEFAULT_CHARSET
	lf.LfQuality = 4 // ANTIALIASED_QUALITY
	copyUTF16Fixed(lf.LfFaceName[:], family)

	var gpFont uintptr
	status, _, _ := procGdipCreateFontFromLogfontW.Call(
		hdc,
		uintptr(unsafe.Pointer(&lf)),
		uintptr(unsafe.Pointer(&gpFont)),
	)
	if status != 0 || gpFont == 0 {
		return 0, fmt.Errorf("GdipCreateFontFromLogfontW(%q) failed with status %d", family, status)
	}
	return gpFont, nil
}

func gpSetClipRect(graphics uintptr, r rect) {
	if graphics == 0 || r.Empty() {
		return
	}
	_, _, _ = procGdipSetClipRectI.Call(
		graphics,
		uintptr(r.Left),
		uintptr(r.Top),
		uintptr(r.Width()),
		uintptr(r.Height()),
		0, // CombineModeReplace
	)
}

func gpResetClip(graphics uintptr) {
	if graphics != 0 {
		_, _, _ = procGdipResetClip.Call(graphics)
	}
}

func gpCreateSolidBrush(argb uint32) (uintptr, error) {
	var brush uintptr
	status, _, _ := procGdipCreateSolidFill.Call(uintptr(argb), uintptr(unsafe.Pointer(&brush)))
	if status != 0 || brush == 0 {
		return 0, fmt.Errorf("GdipCreateSolidFill failed with status %d", status)
	}
	return brush, nil
}

func gpCreateLinearBrushI(x1, y1, x2, y2 int32, color1, color2 uint32) (uintptr, error) {
	p1 := gpPointI{X: x1, Y: y1}
	p2 := gpPointI{X: x2, Y: y2}
	var brush uintptr
	// WrapModeTileFlipX (1) is required by GDI+ (WrapModeClamp is rejected by linear gradient brushes).
	status, _, _ := procGdipCreateLineBrushI.Call(
		uintptr(unsafe.Pointer(&p1)),
		uintptr(unsafe.Pointer(&p2)),
		uintptr(color1),
		uintptr(color2),
		1,
		uintptr(unsafe.Pointer(&brush)),
	)
	if status != 0 || brush == 0 {
		return 0, fmt.Errorf("GdipCreateLineBrushI failed with status %d", status)
	}
	return brush, nil
}

func gpCreateStringFormat(hAlign, vAlign int32) (uintptr, error) {
	var fmtHandle uintptr
	status, _, _ := procGdipCreateStringFormat.Call(0, 0, uintptr(unsafe.Pointer(&fmtHandle)))
	if status != 0 || fmtHandle == 0 {
		return 0, fmt.Errorf("GdipCreateStringFormat failed with status %d", status)
	}
	_, _, _ = procGdipSetStringFormatAlign.Call(fmtHandle, uintptr(hAlign))
	_, _, _ = procGdipSetStringFormatLineAlign.Call(fmtHandle, uintptr(vAlign))
	_, _, _ = procGdipSetStringFormatFlags.Call(
		fmtHandle,
		uintptr(gpStringFormatFlagsNoWrap|gpStringFormatFlagsNoClip),
	)
	return fmtHandle, nil
}

// gpCreateTypographicStringFormat clones GDI+ GenericTypographic so text measurements and draws
// have zero leading/trailing overhang padding for tight inline icon+text runs.
func gpCreateTypographicStringFormat(hAlign, vAlign int32) (uintptr, error) {
	var baseFmt uintptr
	status, _, _ := procGdipStringFormatGetGenericTypographic.Call(uintptr(unsafe.Pointer(&baseFmt)))
	if status != 0 || baseFmt == 0 {
		return gpCreateStringFormat(hAlign, vAlign)
	}
	var fmtHandle uintptr
	status, _, _ = procGdipCloneStringFormat.Call(baseFmt, uintptr(unsafe.Pointer(&fmtHandle)))
	if status != 0 || fmtHandle == 0 {
		return gpCreateStringFormat(hAlign, vAlign)
	}
	_, _, _ = procGdipSetStringFormatAlign.Call(fmtHandle, uintptr(hAlign))
	_, _, _ = procGdipSetStringFormatLineAlign.Call(fmtHandle, uintptr(vAlign))
	_, _, _ = procGdipSetStringFormatFlags.Call(
		fmtHandle,
		uintptr(0x00000004|0x00001000|0x00002000|0x00004000), // NoFitBlackBox | NoWrap | LineLimit | NoClip
	)
	return fmtHandle, nil
}

func gpMeasureString(graphics, font, strFmt uintptr, text string) (float32, float32) {
	u16, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return 0, 0
	}
	layout := gpRectF{Width: 1000, Height: 1000}
	var bounds gpRectF
	status, _, _ := procGdipMeasureString.Call(
		graphics,
		uintptr(unsafe.Pointer(u16)),
		^uintptr(0), // -1 = null-terminated
		font,
		uintptr(unsafe.Pointer(&layout)),
		strFmt,
		uintptr(unsafe.Pointer(&bounds)),
		0,
		0,
	)
	if status != 0 {
		return 0, 0
	}
	return bounds.Width, bounds.Height
}

func gpDrawString(graphics, font, strFmt, brush uintptr, text string, bounds gpRectF) {
	u16, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	_, _, _ = procGdipDrawString.Call(
		graphics,
		uintptr(unsafe.Pointer(u16)),
		^uintptr(0),
		font,
		uintptr(unsafe.Pointer(&bounds)),
		strFmt,
		brush,
	)
}

func gpFillRoundedRect(graphics, brush uintptr, x, y, w, h, r int32) {
	if w <= 0 || h <= 0 {
		return
	}
	if r <= 0 {
		var path uintptr
		if st, _, _ := procGdipCreatePath.Call(gpFillModeWinding, uintptr(unsafe.Pointer(&path))); st != 0 {
			return
		}
		defer procGdipDeletePath.Call(path)
		_, _, _ = procGdipAddPathLineI.Call(path, uintptr(x), uintptr(y), uintptr(x+w), uintptr(y))
		_, _, _ = procGdipAddPathLineI.Call(path, uintptr(x+w), uintptr(y), uintptr(x+w), uintptr(y+h))
		_, _, _ = procGdipAddPathLineI.Call(path, uintptr(x+w), uintptr(y+h), uintptr(x), uintptr(y+h))
		_, _, _ = procGdipClosePathFigure.Call(path)
		_, _, _ = procGdipFillPath.Call(graphics, brush, path)
		return
	}

	d := r * 2
	if d > w {
		d = w
	}
	if d > h {
		d = h
	}

	var path uintptr
	if st, _, _ := procGdipCreatePath.Call(gpFillModeWinding, uintptr(unsafe.Pointer(&path))); st != 0 {
		return
	}
	defer procGdipDeletePath.Call(path)

	_, _, _ = procGdipStartPathFigure.Call(path)
	// Note: GdipAddPathArcI takes float32 angles by value on x64 only in the last 2 parameters.
	// On Win64 ABI those two float32s would go in XMM registers, so instead draw rounded corners
	// via cubic Bezier approximations using pure integer GdipAddPathBeziersI (kappa = 0.55228475).
	r = d / 2
	k := (r*5523 + 5000) / 10000
	x0, y0, x1, y1 := x, y, x+w, y+h

	addCorner := func(p0, c1, c2, p3 gpPointI) {
		pts := [4]gpPointI{p0, c1, c2, p3}
		_, _, _ = procGdipAddPathBeziersI.Call(path, uintptr(unsafe.Pointer(&pts[0])), 4)
	}

	// Top-left corner -> top edge -> top-right corner
	addCorner(
		gpPointI{x0, y0 + r},
		gpPointI{x0, y0 + r - k},
		gpPointI{x0 + r - k, y0},
		gpPointI{x0 + r, y0},
	)
	if x1-r > x0+r {
		_, _, _ = procGdipAddPathLineI.Call(path, uintptr(x0+r), uintptr(y0), uintptr(x1-r), uintptr(y0))
	}
	addCorner(
		gpPointI{x1 - r, y0},
		gpPointI{x1 - r + k, y0},
		gpPointI{x1, y0 + r - k},
		gpPointI{x1, y0 + r},
	)
	if y1-r > y0+r {
		_, _, _ = procGdipAddPathLineI.Call(path, uintptr(x1), uintptr(y0+r), uintptr(x1), uintptr(y1-r))
	}
	addCorner(
		gpPointI{x1, y1 - r},
		gpPointI{x1, y1 - r + k},
		gpPointI{x1 - r + k, y1},
		gpPointI{x1 - r, y1},
	)
	if x1-r > x0+r {
		_, _, _ = procGdipAddPathLineI.Call(path, uintptr(x1-r), uintptr(y1), uintptr(x0+r), uintptr(y1))
	}
	addCorner(
		gpPointI{x0 + r, y1},
		gpPointI{x0 + r - k, y1},
		gpPointI{x0, y1 - r + k},
		gpPointI{x0, y1 - r},
	)
	_, _, _ = procGdipClosePathFigure.Call(path)
	_, _, _ = procGdipFillPath.Call(graphics, brush, path)
}

func gpFillScaledPolygon(graphics, brush uintptr, pts []gpPointI, srcSize, destX, destY, destW, destH int32) {
	if len(pts) < 3 || srcSize <= 0 || destW <= 0 || destH <= 0 || brush == 0 {
		return
	}
	var path uintptr
	if st, _, _ := procGdipCreatePath.Call(gpFillModeWinding, uintptr(unsafe.Pointer(&path))); st != 0 || path == 0 {
		return
	}
	defer procGdipDeletePath.Call(path)

	_, _, _ = procGdipStartPathFigure.Call(path)
	for i := 0; i < len(pts); i++ {
		next := pts[(i+1)%len(pts)]
		_, _, _ = procGdipAddPathLineI.Call(
			path,
			uintptr(pts[i].X), uintptr(pts[i].Y),
			uintptr(next.X), uintptr(next.Y),
		)
	}
	_, _, _ = procGdipClosePathFigure.Call(path)

	srcRect := gpRectI{X: 0, Y: 0, Width: srcSize, Height: srcSize}
	dstPlg := [3]gpPointI{
		{X: destX, Y: destY},
		{X: destX + destW, Y: destY},
		{X: destX, Y: destY + destH},
	}
	var matrix uintptr
	st, _, _ := procGdipCreateMatrix3I.Call(
		uintptr(unsafe.Pointer(&srcRect)),
		uintptr(unsafe.Pointer(&dstPlg[0])),
		uintptr(unsafe.Pointer(&matrix)),
	)
	if st == 0 && matrix != 0 {
		_, _, _ = procGdipTransformPath.Call(path, matrix)
		_, _, _ = procGdipDeleteMatrix.Call(matrix)
	}
	_, _, _ = procGdipFillPath.Call(graphics, brush, path)
}
