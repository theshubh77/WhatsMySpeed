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
	badgeR := s(8)

	// Badge 1: Official GitHub Sponsors badge (#EA4AAA with white official heart icon)
	spFill := w.mixButtonFill(0xFFEA4AAA, 0xFFEF5EB5, false, actSponsor, "")
	spBorder := uint32(0xFFD63B98)
	spDy := w.buttonPressOffsetY(dpi, actSponsor, "")
	spRect := rect{Left: marginX + padX, Top: badgeY, Right: marginX + padX + badgeW, Bottom: badgeY + badgeH}
	w.appendControlInView(uiControl{action: actSponsor, bounds: spRect, label: "GitHub Sponsors"}, &scrollClip)
	if bSpBorder, err := gpCreateSolidBrush(spBorder); err == nil {
		gpFillRoundedRect(gfx, bSpBorder, spRect.Left, spRect.Top+spDy, badgeW, badgeH, badgeR)
		_, _, _ = procGdipDeleteBrush.Call(bSpBorder)
	}
	if bSpFill, err := gpCreateSolidBrush(spFill); err == nil {
		gpFillRoundedRect(gfx, bSpFill, spRect.Left+1, spRect.Top+spDy+1, badgeW-2, badgeH-2, badgeR-1)
		_, _, _ = procGdipDeleteBrush.Call(bSpFill)
	}
	if bSpInk, err := gpCreateSolidBrush(0xFFFFFFFF); err == nil {
		spIconSz := s(19)
		spLabel := "GitHub Sponsors"
		spTxtWF, _ := gpMeasureString(gfx, w.fontSmall, fmtTypo, spLabel)
		spTxtW := int32(math.Ceil(float64(spTxtWF)))
		spTotalW := spIconSz + s(9) + spTxtW
		spStartX := spRect.Left + (badgeW-spTotalW)/2
		spIconBmp := w.ghSponsorBmp
		if spIconBmp == 0 {
			spIconBmp = w.heartBmp
		}
		if spIconBmp != 0 {
			_, _, _ = procGdipDrawImageRectI.Call(gfx, spIconBmp, uintptr(spStartX), uintptr(spRect.Top+spDy+(badgeH-spIconSz)/2), uintptr(spIconSz), uintptr(spIconSz))
		}
		gpDrawString(gfx, w.fontSmall, fmtTypo, bSpInk, spLabel, gpRectF{
			X:      float32(spStartX + spIconSz + s(9)),
			Y:      float32(spRect.Top + spDy),
			Width:  float32(spTxtW + s(4)),
			Height: float32(badgeH),
		})
		_, _, _ = procGdipDeleteBrush.Call(bSpInk)
	}

	// Badge 2: Buy Me a Coffee button from documonk (bmc-button.svg)
	bmcFill := w.mixButtonFill(0xFFFFDD00, 0xFFFFE53B, true, actAboutCoffee, "")
	bmcBorder := uint32(0xFFE5C600)
	bmcDy := w.buttonPressOffsetY(dpi, actAboutCoffee, "")
	bmcRect := rect{Left: spRect.Right + badgeGap, Top: badgeY, Right: marginX + padX + innerW, Bottom: badgeY + badgeH}
	bmcBtnW := bmcRect.Width()
	w.appendControlInView(uiControl{action: actAboutCoffee, bounds: bmcRect, label: "Buy Me a Coffee"}, &scrollClip)
	if bBmcBorder, err := gpCreateSolidBrush(bmcBorder); err == nil {
		gpFillRoundedRect(gfx, bBmcBorder, bmcRect.Left, bmcRect.Top+bmcDy, bmcBtnW, badgeH, badgeR)
		_, _, _ = procGdipDeleteBrush.Call(bBmcBorder)
	}
	if bBmcFill, err := gpCreateSolidBrush(bmcFill); err == nil {
		gpFillRoundedRect(gfx, bBmcFill, bmcRect.Left+1, bmcRect.Top+bmcDy+1, bmcBtnW-2, badgeH-2, badgeR-1)
		_, _, _ = procGdipDeleteBrush.Call(bBmcFill)
	}
	if w.bmcBmp != 0 {
		bmcImgH := s(28)
		bmcImgW := int32(math.Round(float64(bmcImgH) * 904.0 / 204.0))
		ix := bmcRect.Left + (bmcBtnW-bmcImgW)/2
		iy := bmcRect.Top + bmcDy + (badgeH-bmcImgH)/2
		_, _, _ = procGdipDrawImageRectI.Call(gfx, w.bmcBmp, uintptr(ix), uintptr(iy), uintptr(bmcImgW), uintptr(bmcImgH))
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
	updBtn := "Check Now"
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

		txtBrush := bText
		var dy int32
		if row.selected {
			dy = w.fillAnimatedRoundedRect(gfx, bCyan, pal.brandCyan, pal.brandCyan, isLight, row.act, "", dpi, bx, by, btnW, btnH, btnH/2)
			txtBrush = bAccentTxt
		} else {
			dy = w.fillAnimatedRoundedRect(gfx, bPill, pal.pillBG, pal.pillHoverBG, isLight, row.act, "", dpi, bx, by, btnW, btnH, btnH/2)
		}

		gpDrawString(gfx, w.fontSmall, fmtCenter, txtBrush, row.btnLabel, gpRectF{
			X:      float32(bx),
			Y:      float32(by + dy),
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
