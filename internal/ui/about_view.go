package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"github.com/WhatsMySpeed/WhatsMySpeed/internal/config"
	"golang.org/x/sys/windows"
)

type updateCheckState int

const (
	updIdle updateCheckState = iota
	updChecking
	updUpToDate
	updAvailable
	updError
)

func parseSemverParts(raw string) ([3]int, bool) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	s = strings.TrimPrefix(s, "V")
	if idx := strings.IndexAny(s, "-+"); idx >= 0 {
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	if len(parts) < 2 || len(parts) > 4 {
		return [3]int{}, false
	}
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, err := strconv.Atoi(parts[i])
		if err != nil || n < 0 {
			return [3]int{}, false
		}
		out[i] = n
	}
	return out, true
}

// compareSemver returns -1 if a < b, 0 if a == b, and 1 if a > b.
func compareSemver(a, b string) (int, bool) {
	pa, okA := parseSemverParts(a)
	pb, okB := parseSemverParts(b)
	if !okA || !okB {
		return 0, false
	}
	for i := 0; i < 3; i++ {
		if pa[i] < pb[i] {
			return -1, true
		}
		if pa[i] > pb[i] {
			return 1, true
		}
	}
	return 0, true
}

type githubReleaseResp struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
}

func fetchLatestRelease(ctx context.Context, apiURL string) (tagName, htmlURL string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "WhatsMySpeed/"+config.AppVersion)

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	var payload githubReleaseResp
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", "", err
	}
	tag := strings.TrimSpace(payload.TagName)
	if tag == "" {
		return "", "", fmt.Errorf("empty release tag")
	}
	relURL := strings.TrimSpace(payload.HTMLURL)
	if !strings.HasPrefix(relURL, repoURL+"/") {
		relURL = releasesURL
	}
	return tag, relURL, nil
}

func (w *SettingsWindow) startUpdateCheck() {
	if config.IsPackaged() {
		openExternalURLWithFallback(w.hwnd, storeUpdatesURL, storeURL)
		return
	}

	w.updMu.Lock()
	if w.updState == updChecking {
		w.updMu.Unlock()
		return
	}
	if w.updState == updAvailable {
		target := w.updReleaseURL
		if target == "" {
			target = releasesURL
		}
		w.updMu.Unlock()
		openExternalURL(w.hwnd, target)
		return
	}
	if w.updState == updError {
		w.updMu.Unlock()
		openExternalURL(w.hwnd, releasesURL)
		return
	}
	w.updState = updChecking
	w.updLatestTag = ""
	w.updReleaseURL = ""
	w.updMu.Unlock()
	w.invalidate()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()

		tag, relURL, err := fetchLatestRelease(ctx, latestReleaseAPI)
		w.updMu.Lock()
		if err != nil {
			w.updState = updError
		} else if cmp, ok := compareSemver(config.AppVersion, tag); ok && cmp < 0 {
			w.updState = updAvailable
			w.updLatestTag = tag
			w.updReleaseURL = relURL
		} else {
			w.updState = updUpToDate
			w.updLatestTag = tag
			w.updReleaseURL = relURL
		}
		w.updMu.Unlock()

		if w.hwnd != 0 {
			_, _, _ = procPostMessageW.Call(w.hwnd, wmUpdateCheckDone, 0, 0)
		}
	}()
}

func gpCreateWrapStringFormat(hAlign, vAlign int32) (uintptr, error) {
	var fmtHandle uintptr
	status, _, _ := procGdipCreateStringFormat.Call(0, 0, uintptr(unsafe.Pointer(&fmtHandle)))
	if status != 0 || fmtHandle == 0 {
		return 0, fmt.Errorf("GdipCreateStringFormat failed with status %d", status)
	}
	_, _, _ = procGdipSetStringFormatAlign.Call(fmtHandle, uintptr(hAlign))
	_, _, _ = procGdipSetStringFormatLineAlign.Call(fmtHandle, uintptr(vAlign))
	return fmtHandle, nil
}

// drawCoffeeCupIcon renders a crisp vector coffee cup badge glyph using pure integer paths.
func drawCoffeeCupIcon(gfx, brush uintptr, x, y, sz int32) {
	if gfx == 0 || brush == 0 || sz <= 0 {
		return
	}
	cupPoly := []gpPointI{
		{X: 20, Y: 36},
		{X: 72, Y: 36},
		{X: 66, Y: 82},
		{X: 26, Y: 82},
	}
	gpFillScaledPolygon(gfx, brush, cupPoly, 100, x, y, sz, sz)

	// Handle loop on the right side of the cup
	handlePoly := []gpPointI{
		{X: 70, Y: 44},
		{X: 84, Y: 44},
		{X: 88, Y: 52},
		{X: 86, Y: 66},
		{X: 80, Y: 72},
		{X: 68, Y: 72},
		{X: 68, Y: 65},
		{X: 78, Y: 65},
		{X: 81, Y: 59},
		{X: 79, Y: 50},
		{X: 70, Y: 50},
	}
	gpFillScaledPolygon(gfx, brush, handlePoly, 100, x, y, sz, sz)

	// Saucer base
	saucerPoly := []gpPointI{
		{X: 16, Y: 86},
		{X: 76, Y: 86},
		{X: 73, Y: 93},
		{X: 19, Y: 93},
	}
	gpFillScaledPolygon(gfx, brush, saucerPoly, 100, x, y, sz, sz)

	// Subtle lid / steam strokes
	steam1 := []gpPointI{{X: 33, Y: 14}, {X: 39, Y: 14}, {X: 36, Y: 29}, {X: 30, Y: 29}}
	steam2 := []gpPointI{{X: 48, Y: 10}, {X: 54, Y: 10}, {X: 51, Y: 29}, {X: 45, Y: 29}}
	steam3 := []gpPointI{{X: 62, Y: 16}, {X: 67, Y: 16}, {X: 64, Y: 29}, {X: 59, Y: 29}}
	gpFillScaledPolygon(gfx, brush, steam1, 100, x, y, sz, sz)
	gpFillScaledPolygon(gfx, brush, steam2, 100, x, y, sz, sz)
	gpFillScaledPolygon(gfx, brush, steam3, 100, x, y, sz, sz)
}

// drawStarIcon renders a crisp 5-point star icon using pure integer polygon coordinates.
func drawStarIcon(gfx, brush uintptr, x, y, sz int32) {
	if gfx == 0 || brush == 0 || sz <= 0 {
		return
	}
	starPoly := make([]gpPointI, 10)
	const cx, cy = 50.0, 52.0
	const rOuter, rInner = 44.0, 19.0
	for i := 0; i < 10; i++ {
		r := rOuter
		if i%2 == 1 {
			r = rInner
		}
		ang := (-90.0 + float64(i)*36.0) * math.Pi / 180.0
		starPoly[i] = gpPointI{
			X: int32(math.Round(cx + r*math.Cos(ang))),
			Y: int32(math.Round(cy + r*math.Sin(ang))),
		}
	}
	gpFillScaledPolygon(gfx, brush, starPoly, 100, x, y, sz, sz)
}

func (w *SettingsWindow) drawAboutScrollableContent(
	gfx uintptr,
	pal dashboardPalette,
	isLight bool,
	dpi uint32,
	marginX, cardW, startY int32,
	scrollClip rect,
	bBorder, bFaintBorder, bCard, bBadge, bPill, bPillHover, bCyan, bText, bMuted, bAccentTxt, fmtNear, fmtCenter, fmtTypo uintptr,
) int32 {
	s := func(px int32) int32 { return scaleDPIInt(px, dpi) }

	drawCard := func(x, y, cw, ch, r int32) {
		gpFillRoundedRect(gfx, bBorder, x, y, cw, ch, r)
		gpFillRoundedRect(gfx, bCard, x+1, y+1, cw-2, ch-2, r-1)
	}

	fmtWrap, _ := gpCreateWrapStringFormat(gpStringAlignmentNear, gpStringAlignmentNear)
	defer func() {
		if fmtWrap != 0 {
			_, _, _ = procGdipDeleteStringFormat.Call(fmtWrap)
		}
	}()

	padX := s(18)
	innerW := cardW - padX*2

	// Card 1: App identity and short friendly description
	heroH := s(134)
	drawCard(marginX, startY, cardW, heroH, s(16))

	logoSz := s(54)
	logoX := marginX + padX
	logoY := startY + s(14)
	heroBmp := w.aboutLogoBmp
	if heroBmp == 0 {
		heroBmp = w.logoBmp
	}
	if heroBmp != 0 {
		_, _, _ = procGdipDrawImageRectI.Call(gfx, heroBmp, uintptr(logoX), uintptr(logoY), uintptr(logoSz), uintptr(logoSz))
	}

	tx := logoX + logoSz + s(16)
	tw := marginX + cardW - padX - tx

	titleY := startY + s(14)
	titleH := s(28)
	titleWFloat, _ := gpMeasureString(gfx, w.fontTitle, fmtTypo, config.AppName)
	titleW := int32(math.Ceil(float64(titleWFloat)))
	gpDrawString(gfx, w.fontTitle, fmtTypo, bText, config.AppName, gpRectF{
		X:      float32(tx),
		Y:      float32(titleY),
		Width:  float32(tw),
		Height: float32(titleH),
	})

	verText := "v" + config.AppVersion
	verWFloat, _ := gpMeasureString(gfx, w.fontCaps, fmtTypo, verText)
	verW := int32(math.Ceil(float64(verWFloat))) + s(22)
	verH := s(24)
	verX := tx + titleW + s(10)
	verY := titleY + (titleH-verH)/2
	if verX+verW <= tx+tw {
		gpFillRoundedRect(gfx, bBadge, verX, verY, verW, verH, verH/2)
		gpDrawString(gfx, w.fontCaps, fmtCenter, bCyan, verText, gpRectF{
			X:      float32(verX),
			Y:      float32(verY),
			Width:  float32(verW),
			Height: float32(verH),
		})
	}

	subY := titleY + titleH + s(3)
	gpDrawString(gfx, w.fontSmall, fmtTypo, bMuted, "Simple, lightweight speed monitor for Windows", gpRectF{
		X:      float32(tx),
		Y:      float32(subY),
		Width:  float32(tw),
		Height: float32(s(22)),
	})

	descY := startY + s(78)
	desc := "See live upload and download speeds right on your taskbar, run a quick speed test in one click, and keep your usage history private on your PC."
	gpDrawString(gfx, w.fontCaption, fmtWrap, bMuted, desc, gpRectF{
		X:      float32(marginX + padX),
		Y:      float32(descY),
		Width:  float32(innerW),
		Height: float32(s(46)),
	})

	// Card 2: Support badges (GitHub Sponsors and Buy Me a Coffee)
	supY := startY + heroH + s(10)
	supH := s(110)
	drawCard(marginX, supY, cardW, supH, s(16))

	gpDrawString(gfx, w.fontCaps, fmtTypo, bMuted, "SUPPORT", gpRectF{
		X:      float32(marginX + padX),
		Y:      float32(supY + s(10)),
		Width:  float32(s(160)),
		Height: float32(s(18)),
	})
	gpDrawString(gfx, w.fontCaption, fmtTypo, bMuted, "Help keep WhatsMySpeed free and actively improved.", gpRectF{
		X:      float32(marginX + padX),
		Y:      float32(supY + s(32)),
		Width:  float32(innerW),
		Height: float32(s(20)),
	})

	badgeY := supY + s(58)
	badgeH := s(40)
	badgeGap := s(12)
	badgeW := (innerW - badgeGap) / 2
	badgeR := s(12)

	// Badge 1: GitHub Sponsors
	spFill := uint32(0x26EA4AAA)
	spBorder := uint32(0x70EA4AAA)
	if isLight {
		spFill = 0x18DB2777
		spBorder = 0x60DB2777
	}
	if w.hoveredAct == actSponsor {
		spFill = uint32(0x38EA4AAA)
		if isLight {
			spFill = 0x26DB2777
		}
	}
	spRect := rect{Left: marginX + padX, Top: badgeY, Right: marginX + padX + badgeW, Bottom: badgeY + badgeH}
	w.appendControlInView(uiControl{action: actSponsor, bounds: spRect, label: "GitHub Sponsors"}, &scrollClip)
	if bSpBorder, err := gpCreateSolidBrush(spBorder); err == nil {
		gpFillRoundedRect(gfx, bSpBorder, spRect.Left, spRect.Top, badgeW, badgeH, badgeR)
		_, _, _ = procGdipDeleteBrush.Call(bSpBorder)
	}
	if bSpFill, err := gpCreateSolidBrush(spFill); err == nil {
		gpFillRoundedRect(gfx, bSpFill, spRect.Left+1, spRect.Top+1, badgeW-2, badgeH-2, badgeR-1)
		_, _, _ = procGdipDeleteBrush.Call(bSpFill)
	}
	spIconSz := s(18)
	spLabel := "GitHub Sponsors"
	spTxtWF, _ := gpMeasureString(gfx, w.fontSmall, fmtTypo, spLabel)
	spTxtW := int32(math.Ceil(float64(spTxtWF)))
	spTotalW := spIconSz + s(8) + spTxtW
	spStartX := spRect.Left + (badgeW-spTotalW)/2
	if w.heartBmp != 0 {
		_, _, _ = procGdipDrawImageRectI.Call(gfx, w.heartBmp, uintptr(spStartX), uintptr(spRect.Top+(badgeH-spIconSz)/2), uintptr(spIconSz), uintptr(spIconSz))
	}
	gpDrawString(gfx, w.fontSmall, fmtTypo, bText, spLabel, gpRectF{
		X:      float32(spStartX + spIconSz + s(8)),
		Y:      float32(spRect.Top),
		Width:  float32(spTxtW + s(4)),
		Height: float32(badgeH),
	})

	// Badge 2: Buy Me a Coffee (official warm yellow style)
	bmcFill := uint32(0xFFFFDD00)
	bmcBorder := uint32(0xFFE0C200)
	if w.hoveredAct == actAboutCoffee {
		bmcFill = 0xFFFFE433
	}
	bmcRect := rect{Left: spRect.Right + badgeGap, Top: badgeY, Right: marginX + padX + innerW, Bottom: badgeY + badgeH}
	bmcW := bmcRect.Width()
	w.appendControlInView(uiControl{action: actAboutCoffee, bounds: bmcRect, label: "Buy Me a Coffee"}, &scrollClip)
	if bBmcBorder, err := gpCreateSolidBrush(bmcBorder); err == nil {
		gpFillRoundedRect(gfx, bBmcBorder, bmcRect.Left, bmcRect.Top, bmcW, badgeH, badgeR)
		_, _, _ = procGdipDeleteBrush.Call(bBmcBorder)
	}
	if bBmcFill, err := gpCreateSolidBrush(bmcFill); err == nil {
		gpFillRoundedRect(gfx, bBmcFill, bmcRect.Left+1, bmcRect.Top+1, bmcW-2, badgeH-2, badgeR-1)
		_, _, _ = procGdipDeleteBrush.Call(bBmcFill)
	}
	if bBmcInk, err := gpCreateSolidBrush(0xFF111827); err == nil {
		cupSz := s(20)
		bmcLabel := "Buy Me a Coffee"
		bmcTxtWF, _ := gpMeasureString(gfx, w.fontSmall, fmtTypo, bmcLabel)
		bmcTxtW := int32(math.Ceil(float64(bmcTxtWF)))
		bmcTotalW := cupSz + s(8) + bmcTxtW
		bmcStartX := bmcRect.Left + (bmcW-bmcTotalW)/2
		drawCoffeeCupIcon(gfx, bBmcInk, bmcStartX, bmcRect.Top+(badgeH-cupSz)/2, cupSz)
		gpDrawString(gfx, w.fontSmall, fmtTypo, bBmcInk, bmcLabel, gpRectF{
			X:      float32(bmcStartX + cupSz + s(8)),
			Y:      float32(bmcRect.Top),
			Width:  float32(bmcTxtW + s(4)),
			Height: float32(badgeH),
		})
		_, _, _ = procGdipDeleteBrush.Call(bBmcInk)
	}

	// Card 3: Open source, rating, and updates
	moreY := supY + supH + s(10)
	rowH := s(54)
	moreH := rowH * 3
	drawCard(marginX, moreY, cardW, moreH, s(16))

	w.updMu.Lock()
	uState := w.updState
	uTag := w.updLatestTag
	w.updMu.Unlock()

	updSub := "Current version: v" + config.AppVersion
	updBtn := "Check Update"
	updSelected := false
	updSubBrush := bMuted
	if config.IsPackaged() {
		updSub = "Updates are managed by Microsoft Store"
		updBtn = "Open Store"
	} else {
		switch uState {
		case updChecking:
			updSub = "Checking for updates..."
			updBtn = "Checking..."
		case updUpToDate:
			updSub = "You are on the latest version (v" + config.AppVersion + ")"
			updBtn = "Up to Date"
		case updAvailable:
			updSub = "New version available: " + uTag
			updBtn = "Download"
			updSelected = true
			updSubBrush = bCyan
		case updError:
			updSub = "Could not check right now. Open Releases page."
			updBtn = "Releases"
		}
	}

	type aboutActionRow struct {
		title    string
		sub      string
		subBrush uintptr
		btnLabel string
		act      controlAction
		selected bool
		showStar bool
	}
	rows := []aboutActionRow{
		{
			title:    "Open Source",
			sub:      "Free and open source under the MIT License",
			subBrush: bMuted,
			btnLabel: "View Source",
			act:      actGitHub,
		},
		{
			title:    "Enjoying WhatsMySpeed?",
			sub:      "Leave a quick rating on the Microsoft Store",
			subBrush: bMuted,
			btnLabel: "Rate App",
			act:      actAboutRate,
			showStar: true,
		},
		{
			title:    "Updates",
			sub:      updSub,
			subBrush: updSubBrush,
			btnLabel: updBtn,
			act:      actAboutCheckUpdate,
			selected: updSelected,
		},
	}

	btnW := s(136)
	btnH := s(34)
	textW := innerW - btnW - s(14)
	for i, row := range rows {
		ry := moreY + int32(i)*rowH
		if i > 0 {
			gpFillRoundedRect(gfx, bFaintBorder, marginX+padX, ry, innerW, 1, 0)
		}
		gpDrawString(gfx, w.fontSmall, fmtTypo, bText, row.title, gpRectF{
			X:      float32(marginX + padX),
			Y:      float32(ry + s(9)),
			Width:  float32(textW),
			Height: float32(s(19)),
		})
		gpDrawString(gfx, w.fontCaption, fmtTypo, row.subBrush, row.sub, gpRectF{
			X:      float32(marginX + padX),
			Y:      float32(ry + s(27)),
			Width:  float32(textW),
			Height: float32(s(18)),
		})

		bx := marginX + padX + innerW - btnW
		by := ry + (rowH-btnH)/2
		bRect := rect{Left: bx, Top: by, Right: bx + btnW, Bottom: by + btnH}
		w.appendControlInView(uiControl{action: row.act, bounds: bRect, label: row.btnLabel, selected: row.selected}, &scrollClip)

		pillBrush := bPill
		txtBrush := bText
		if row.selected {
			pillBrush = bCyan
			txtBrush = bAccentTxt
		} else if w.hoveredAct == row.act {
			pillBrush = bPillHover
		}
		gpFillRoundedRect(gfx, pillBrush, bx, by, btnW, btnH, btnH/2)

		if row.showStar {
			starColor := uint32(0xFFFBBF24)
			if isLight {
				starColor = 0xFFD97706
			}
			if bStar, err := gpCreateSolidBrush(starColor); err == nil {
				starSz := s(15)
				lblWF, _ := gpMeasureString(gfx, w.fontSmall, fmtTypo, row.btnLabel)
				lblW := int32(math.Ceil(float64(lblWF)))
				totalW := starSz + s(6) + lblW
				sx := bx + (btnW-totalW)/2
				drawStarIcon(gfx, bStar, sx, by+(btnH-starSz)/2, starSz)
				gpDrawString(gfx, w.fontSmall, fmtTypo, txtBrush, row.btnLabel, gpRectF{
					X:      float32(sx + starSz + s(6)),
					Y:      float32(by),
					Width:  float32(lblW + s(4)),
					Height: float32(btnH),
				})
				_, _, _ = procGdipDeleteBrush.Call(bStar)
				continue
			}
		}

		gpDrawString(gfx, w.fontSmall, fmtCenter, txtBrush, row.btnLabel, gpRectF{
			X:      float32(bx),
			Y:      float32(by),
			Width:  float32(btnW),
			Height: float32(btnH),
		})
	}

	_ = pal
	return moreY + moreH
}

func openExternalURLWithFallback(hwnd uintptr, primaryURL, fallbackURL string) {
	verbPtr, _ := windows.UTF16PtrFromString("open")
	urlPtr, _ := windows.UTF16PtrFromString(primaryURL)
	r1, _, _ := procShellExecuteW.Call(
		hwnd,
		uintptr(unsafe.Pointer(verbPtr)),
		uintptr(unsafe.Pointer(urlPtr)),
		0, 0, swShowNormal,
	)
	if r1 <= 32 && fallbackURL != "" {
		openExternalURL(hwnd, fallbackURL)
	}
}
