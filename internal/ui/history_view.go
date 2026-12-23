package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/WhatsMySpeed/WhatsMySpeed/internal/config"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/history"
	"github.com/WhatsMySpeed/WhatsMySpeed/internal/network"
)

type historyViewMode int

const (
	histModeHourly historyViewMode = iota
	histModeDaily
	histModeTests
)

const (
	historyDefaultRows   = 6
	historyChartHours    = 12
	historyChartDays     = 7
	historyChartTestRuns = 8
)

type historyChartBar struct {
	key         string
	axisLabel   string
	downVal     float64
	upVal       float64
	totalVal    float64
	hoverLabel  string
	hasActivity bool
}

type historyTableRow struct {
	c1 string
	c2 string
	c3 string
	c4 string
	c5 string
}

func (w *SettingsWindow) drawHomeHistoryCard(
	gfx uintptr,
	pal dashboardPalette,
	dpi uint32,
	marginX, cardW, cardY int32,
	scrollClip rect,
	cfg config.Config,
	bBorder, bFaintBorder, bCard, bBadge, bPill, bPillHover, bCyan, bLime, bMint, bText, bMuted, bAccentTxt, bTrack,
	fmtNear, fmtCenter, fmtTypo uintptr,
) int32 {
	s := func(px int32) int32 { return scaleDPIInt(px, dpi) }
	fmtFar, _ := gpCreateStringFormat(gpStringAlignmentFar, gpStringAlignmentCenter)
	if fmtFar != 0 {
		defer func() {
			_, _, _ = procGdipDeleteStringFormat.Call(fmtFar)
		}()
	}

	// Dummy use ensures bSwitchOff/bKnob come consistently via helper when needed.
	bSwitchOff, _ := gpCreateSolidBrush(pal.switchOffBG)
	bKnob, _ := gpCreateSolidBrush(pal.knobARGB)
	defer func() {
		if bSwitchOff != 0 {
			_, _, _ = procGdipDeleteBrush.Call(bSwitchOff)
		}
		if bKnob != 0 {
			_, _, _ = procGdipDeleteBrush.Call(bKnob)
		}
	}()

	var snap history.HistorySnapshot
	now := time.Now()
	if w.app != nil && w.app.history != nil {
		snap = w.app.history.Snapshot(now)
	}

	hasAnyData := len(snap.Hours) > 0 || len(snap.Days) > 0 || len(snap.Tests) > 0
	histEnabled := cfg.HistoryEnabled

	padX := s(16)
	innerX := marginX + padX
	innerW := cardW - padX*2

	headerH := s(36)
	ctrlH := s(36)
	pausedBannerH := s(32)
	kpiH := s(62)
	bars := w.buildHistoryChartBars(now, snap, cfg.SpeedUnit, w.historyMode)
	rows, colHeaders := w.buildHistoryRows(now, snap, cfg.SpeedUnit, w.historyMode)

	showChart := len(bars) > 0
	if w.historyMode == histModeTests && len(snap.Tests) == 0 {
		showChart = false
	} else if w.historyMode != histModeTests && !hasModeTraffic(w.historyMode, snap) {
		showChart = false
	}

	chartH := s(116)
	tableHeaderH := s(26)
	rowH := s(34)
	emptyBoxH := s(76)

	visibleCount := len(rows)
	if !w.historyExpanded && visibleCount > historyDefaultRows {
		visibleCount = historyDefaultRows
	}
	hasMoreToggle := len(rows) > historyDefaultRows
	moreBtnH := s(36)
	showPausedBanner := !histEnabled && len(rows) > 0

	// Compute total card height up front so rounded border & scroll metrics stay exact.
	cardH := s(16) + headerH + s(12) + ctrlH + s(14)
	if showPausedBanner {
		cardH += pausedBannerH + s(10)
	}
	cardH += kpiH + s(16)
	if len(rows) == 0 {
		cardH += emptyBoxH + s(16)
	} else {
		if showChart {
			cardH += chartH + s(12)
		}
		cardH += tableHeaderH + s(4) + int32(visibleCount)*rowH + s(10)
		if hasMoreToggle {
			cardH += s(4) + moreBtnH
		}
		cardH += s(16)
	}

	gpFillRoundedRect(gfx, bBorder, marginX, cardY, cardW, cardH, s(16))
	gpFillRoundedRect(gfx, bCard, marginX+1, cardY+1, cardW-2, cardH-2, s(15))

	// 1. Card Header Row: Title left + Record History toggle switch right
	curY := cardY + s(16)
	swW, swH, _ := toggleSwitchGeometry(dpi)
	toggleLabel := "Record History"
	if !histEnabled {
		toggleLabel = "History Paused"
	}
	lblWFloat, _ := gpMeasureString(gfx, w.fontSmall, fmtTypo, toggleLabel)
	toggleLabelW := int32(math.Ceil(float64(lblWFloat))) + s(4)
	toggleTotalW := swW + s(10) + toggleLabelW
	swX := innerX + innerW - toggleTotalW
	swY := curY + (headerH-swH)/2

	w.appendControlInView(uiControl{
		action:   actHistoryToggle,
		bounds:   rect{Left: swX, Top: curY, Right: innerX + innerW, Bottom: curY + headerH},
		isSwitch: true,
		selected: histEnabled,
	}, &scrollClip)

	titleW := swX - innerX - s(10)
	if titleW < s(140) {
		titleW = s(140)
	}
	titleStr := "DATA & SPEED HISTORY"
	titleMeasureF, _ := gpMeasureString(gfx, w.fontCaps, fmtTypo, titleStr)
	titleDrawW := titleW
	if cfg.NetworkAdapter != "" {
		adapterLbl := shortAdapterBadgeLabel(cfg)
		if adapterLbl != "" {
			pillTextMaxW := float32(titleW) - titleMeasureF - float32(s(28))
			if pillTextMaxW >= float32(s(36)) {
				fitLbl := fitTextToWidth(gfx, w.fontCaption, fmtTypo, adapterLbl, pillTextMaxW)
				lblWF, _ := gpMeasureString(gfx, w.fontCaption, fmtTypo, fitLbl)
				chipW := int32(math.Ceil(float64(lblWF))) + s(16)
				chipH := s(20)
				chipX := innerX + int32(math.Ceil(float64(titleMeasureF))) + s(14)
				chipY := curY + (headerH-chipH)/2
				if chipX+chipW <= swX-s(10) {
					gpFillRoundedRect(gfx, bBadge, chipX, chipY, chipW, chipH, chipH/2)
					gpDrawString(gfx, w.fontCaption, fmtCenter, bMuted, fitLbl, gpRectF{
						X: float32(chipX), Y: float32(chipY), Width: float32(chipW), Height: float32(chipH),
					})
					titleDrawW = chipX - innerX - s(2)
				}
			}
		}
	}
	gpDrawString(gfx, w.fontCaps, fmtTypo, bMuted, fitTextToWidth(gfx, w.fontCaps, fmtTypo, titleStr, float32(titleDrawW)), gpRectF{
		X: float32(innerX), Y: float32(curY), Width: float32(titleDrawW), Height: float32(headerH),
	})

	w.drawToggleSwitch(gfx, pal, dpi, swX, swY, histEnabled, w.hoveredAct == actHistoryToggle, w.histSwitchAnim.animating, w.histSwitchAnim.pos, bCyan, bPillHover, bSwitchOff, bKnob)
	toggleTxtBrush := bText
	if !histEnabled {
		toggleTxtBrush = bMuted
	}
	gpDrawString(gfx, w.fontSmall, fmtTypo, toggleTxtBrush, toggleLabel, gpRectF{
		X: float32(swX + swW + s(10)), Y: float32(curY), Width: float32(toggleLabelW + s(2)), Height: float32(headerH),
	})

	// 2. Mode Pills Row (Hourly | Daily | Tests + Clear) using unified 36px height and 15px fontSmall
	curY += headerH + s(12)
	clearW := s(86)
	clearGap := s(12)
	modesAreaW := innerW - clearW - clearGap
	modeGap := s(8)
	modeW := (modesAreaW - modeGap*2) / 3
	modes := []uiControl{
		{action: actHistModeHourly, label: "Hourly", selected: w.historyMode == histModeHourly},
		{action: actHistModeDaily, label: "Daily", selected: w.historyMode == histModeDaily},
		{action: actHistModeTests, label: "Tests", selected: w.historyMode == histModeTests},
	}
	mx := innerX
	for i := range modes {
		mw := modeW
		if i == len(modes)-1 {
			mw = innerX + modesAreaW - mx
		}
		modes[i].bounds = rect{Left: mx, Top: curY, Right: mx + mw, Bottom: curY + ctrlH}
		w.appendControlInView(modes[i], &scrollClip)
		txtBrush := bText
		var dy int32
		if modes[i].selected {
			dy = w.fillAnimatedRoundedRect(gfx, bCyan, pal.brandCyan, pal.brandCyan, pal.isLight, modes[i].action, "", dpi, modes[i].bounds.Left, modes[i].bounds.Top, modes[i].bounds.Width(), ctrlH, ctrlH/2)
			txtBrush = bAccentTxt
		} else {
			dy = w.fillAnimatedRoundedRect(gfx, bPill, pal.pillBG, pal.pillHoverBG, pal.isLight, modes[i].action, "", dpi, modes[i].bounds.Left, modes[i].bounds.Top, modes[i].bounds.Width(), ctrlH, ctrlH/2)
		}
		gpDrawString(gfx, w.fontSmall, fmtCenter, txtBrush, modes[i].label, gpRectF{
			X: float32(modes[i].bounds.Left), Y: float32(modes[i].bounds.Top + dy),
			Width: float32(modes[i].bounds.Width()), Height: float32(ctrlH),
		})
		mx += mw + modeGap
	}

	clearX := innerX + innerW - clearW
	clearCtrl := uiControl{
		action: actHistClear,
		bounds: rect{Left: clearX, Top: curY, Right: clearX + clearW, Bottom: curY + ctrlH},
		label:  "Clear",
	}
	clearTxt := bMuted
	var clearDy int32
	if hasAnyData {
		w.appendControlInView(clearCtrl, &scrollClip)
		clearTxt = bText
		clearDy = w.fillAnimatedRoundedRect(gfx, bPill, pal.pillBG, pal.pillHoverBG, pal.isLight, actHistClear, "", dpi, clearX, curY, clearW, ctrlH, ctrlH/2)
	} else {
		gpFillRoundedRect(gfx, bPill, clearX, curY, clearW, ctrlH, ctrlH/2)
	}
	gpDrawString(gfx, w.fontSmall, fmtCenter, clearTxt, "Clear", gpRectF{
		X: float32(clearX), Y: float32(curY + clearDy), Width: float32(clearW), Height: float32(ctrlH),
	})

	// 3. Optional Paused Banner when tracking is disabled over saved records
	curY += ctrlH + s(14)
	if showPausedBanner {
		gpFillRoundedRect(gfx, bBadge, innerX, curY, innerW, pausedBannerH, pausedBannerH/2)
		bannerMsg := fitTextToWidth(gfx, w.fontSmall, fmtTypo, "Recording paused - showing saved history", float32(innerW-s(24)))
		gpDrawString(gfx, w.fontSmall, fmtCenter, bMuted, bannerMsg, gpRectF{
			X: float32(innerX + s(12)), Y: float32(curY), Width: float32(innerW - s(24)), Height: float32(pausedBannerH),
		})
		curY += pausedBannerH + s(10)
	}

	// 4. Three KPI Summary Pills
	kpis := buildHistoryKPIs(snap, w.historyMode)
	kpiGap := s(8)
	kpiW := (innerW - kpiGap*2) / 3
	kx := innerX
	for i, kpi := range kpis {
		kw := kpiW
		if i == len(kpis)-1 {
			kw = innerX + innerW - kx
		}
		valBrush := bText
		switch kpi.tone {
		case 1:
			valBrush = bCyan
		case 2:
			valBrush = bLime
		}
		gpFillRoundedRect(gfx, bBadge, kx, curY, kw, kpiH, s(12))
		gpDrawString(gfx, w.fontCaps, fmtNear, bMuted, kpi.title, gpRectF{
			X: float32(kx + s(12)), Y: float32(curY + s(10)), Width: float32(kw - s(24)), Height: float32(s(16)),
		})
		gpDrawString(gfx, w.fontBody, fmtNear, valBrush, fitTextToWidth(gfx, w.fontBody, fmtTypo, kpi.value, float32(kw-s(24))), gpRectF{
			X: float32(kx + s(12)), Y: float32(curY + s(28)), Width: float32(kw - s(24)), Height: float32(s(24)),
		})
		kx += kw + kpiGap
	}
	curY += kpiH + s(16)

	// 5. Empty State when no entries exist for this mode
	if len(rows) == 0 {
		msg := "Waiting for active network traffic samples..."
		if !histEnabled {
			msg = "History recording is paused. Turn on Record History to track data usage."
		} else if w.historyMode == histModeDaily {
			msg = "No daily traffic history recorded yet."
		} else if w.historyMode == histModeTests {
			msg = "No speed tests recorded yet. Click Run Speed Test above."
		}
		gpFillRoundedRect(gfx, bBadge, innerX, curY, innerW, emptyBoxH, s(12))
		gpDrawString(gfx, w.fontSmall, fmtCenter, bMuted, fitTextToWidth(gfx, w.fontSmall, fmtTypo, msg, float32(innerW-s(24))), gpRectF{
			X: float32(innerX + s(12)), Y: float32(curY), Width: float32(innerW - s(24)), Height: float32(emptyBoxH),
		})
		return cardY + cardH
	}

	// 6. Mini activity / throughput bar chart (interactive bar hover inspection)
	if showChart {
		w.drawHistoryChartBox(
			gfx, s, innerX, curY, innerW, chartH, scrollClip, bars, w.historyMode,
			bBadge, bPillHover, bFaintBorder, bTrack, bCyan, bLime, bText, bMuted, fmtNear, fmtFar, fmtCenter, fmtTypo,
		)
		curY += chartH + s(12)
	}

	// 7. Scannable metrics table
	w.drawHistoryTable(
		gfx, s, innerX, curY, innerW, tableHeaderH, rowH, scrollClip, colHeaders, rows[:visibleCount],
		w.historyMode, bBadge, bFaintBorder, bCyan, bLime, bMint, bText, bMuted, fmtNear, fmtFar, fmtTypo,
	)
	curY += tableHeaderH + s(4) + int32(visibleCount)*rowH + s(10)

	// 8. Show More / Show Less pill using unified 36px height and 15px fontSmall
	if hasMoreToggle {
		curY += s(4)
		moreLabel := fmt.Sprintf("Show More (%d)", len(rows)-historyDefaultRows)
		if w.historyExpanded {
			moreLabel = "Show Less"
		}
		btnW := s(172)
		btnX := innerX + (innerW-btnW)/2
		moreCtrl := uiControl{
			action: actHistShowMore,
			bounds: rect{Left: btnX, Top: curY, Right: btnX + btnW, Bottom: curY + moreBtnH},
			label:  moreLabel,
		}
		w.appendControlInView(moreCtrl, &scrollClip)
		moreDy := w.fillAnimatedRoundedRect(gfx, bPill, pal.pillBG, pal.pillHoverBG, pal.isLight, actHistShowMore, "", dpi, btnX, curY, btnW, moreBtnH, moreBtnH/2)
		gpDrawString(gfx, w.fontSmall, fmtCenter, bText, moreLabel, gpRectF{
			X: float32(btnX), Y: float32(curY + moreDy), Width: float32(btnW), Height: float32(moreBtnH),
		})
	}

	return cardY + cardH
}

type historyKPI struct {
	title string
	value string
	tone  int // 0: primary, 1: cyan, 2: lime
}

func buildHistoryKPIs(snap history.HistorySnapshot, mode historyViewMode) [3]historyKPI {
	switch mode {
	case histModeDaily:
		return [3]historyKPI{
			{title: "TODAY USAGE", value: formatBytesString(snap.TodayDown + snap.TodayUp), tone: 0},
			{title: "90D DOWNLOAD", value: formatBytesString(snap.Total90dDown), tone: 1},
			{title: "90D UPLOAD", value: formatBytesString(snap.Total90dUp), tone: 2},
		}
	case histModeTests:
		bestDown := "--"
		if snap.BestTestDown > 0 {
			bestDown = formatSpeedtestMetric(snap.BestTestDown)
		}
		bestUp := "--"
		if snap.BestTestUp > 0 {
			bestUp = formatSpeedtestMetric(snap.BestTestUp)
		}
		return [3]historyKPI{
			{title: "SAVED TESTS", value: fmt.Sprintf("%d", len(snap.Tests)), tone: 0},
			{title: "BEST DOWNLOAD", value: bestDown, tone: 1},
			{title: "BEST UPLOAD", value: bestUp, tone: 2},
		}
	default:
		return [3]historyKPI{
			{title: "TODAY USAGE", value: formatBytesString(snap.TodayDown + snap.TodayUp), tone: 0},
			{title: "72H DOWNLOAD", value: formatBytesString(snap.Total72hDown), tone: 1},
			{title: "72H UPLOAD", value: formatBytesString(snap.Total72hUp), tone: 2},
		}
	}
}

func hasModeTraffic(mode historyViewMode, snap history.HistorySnapshot) bool {
	if mode == histModeDaily {
		return len(snap.Days) > 0
	}
	return len(snap.Hours) > 0
}

func (w *SettingsWindow) buildHistoryChartBars(
	now time.Time,
	snap history.HistorySnapshot,
	unit config.SpeedUnit,
	mode historyViewMode,
) []historyChartBar {
	switch mode {
	case histModeHourly:
		if len(snap.Hours) == 0 {
			return nil
		}
		byKey := make(map[string]history.HourEntry, len(snap.Hours))
		for _, h := range snap.Hours {
			byKey[h.Key] = h
		}
		curHour := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), 0, 0, 0, now.Location())
		bars := make([]historyChartBar, 0, historyChartHours)
		for i := historyChartHours - 1; i >= 0; i-- {
			slotTime := curHour.Add(-time.Duration(i) * time.Hour)
			key := slotTime.Format(time.RFC3339)
			nextTime := slotTime.Add(time.Hour)
			rangeLabel := slotTime.Format("15:04") + "-" + nextTime.Format("15:04")
			axisLbl := ""
			if i == 0 {
				axisLbl = "Now"
			} else if i%2 == 1 {
				axisLbl = slotTime.Format("15h")
			}

			if e, ok := byKey[key]; ok {
				peak := math.Max(e.PeakDownloadBps, e.PeakUploadBps)
				hover := fmt.Sprintf("%s: D %s | U %s", rangeLabel, formatBytesString(e.DownloadBytes), formatBytesString(e.UploadBytes))
				if peak > 0 {
					hover += " (Peak " + formatRateForUnit(peak, unit) + ")"
				}
				bars = append(bars, historyChartBar{
					key:         key,
					axisLabel:   axisLbl,
					downVal:     float64(e.DownloadBytes),
					upVal:       float64(e.UploadBytes),
					totalVal:    float64(e.TotalBytes()),
					hoverLabel:  hover,
					hasActivity: e.TotalBytes() > 0,
				})
			} else {
				bars = append(bars, historyChartBar{
					key:        key,
					axisLabel:  axisLbl,
					hoverLabel: rangeLabel + ": 0 B (No traffic)",
				})
			}
		}
		return bars

	case histModeDaily:
		if len(snap.Days) == 0 {
			return nil
		}
		byDate := make(map[string]history.DayEntry, len(snap.Days))
		for _, d := range snap.Days {
			byDate[d.Date] = d
		}
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		bars := make([]historyChartBar, 0, historyChartDays)
		for i := historyChartDays - 1; i >= 0; i-- {
			dayTime := today.AddDate(0, 0, -i)
			dateKey := dayTime.Format("2006-01-02")
			axisLbl := dayTime.Format("Mon")
			if i == 0 {
				axisLbl = "Today"
			}
			if e, ok := byDate[dateKey]; ok {
				peak := math.Max(e.PeakDownloadBps, e.PeakUploadBps)
				hover := fmt.Sprintf("%s: D %s | U %s", dayTime.Format("Jan 02"), formatBytesString(e.DownloadBytes), formatBytesString(e.UploadBytes))
				if peak > 0 {
					hover += " (Peak " + formatRateForUnit(peak, unit) + ")"
				}
				bars = append(bars, historyChartBar{
					key:         dateKey,
					axisLabel:   axisLbl,
					downVal:     float64(e.DownloadBytes),
					upVal:       float64(e.UploadBytes),
					totalVal:    float64(e.TotalBytes()),
					hoverLabel:  hover,
					hasActivity: e.TotalBytes() > 0,
				})
			} else {
				bars = append(bars, historyChartBar{
					key:        dateKey,
					axisLabel:  axisLbl,
					hoverLabel: dayTime.Format("Jan 02") + ": 0 B (No traffic)",
				})
			}
		}
		return bars

	case histModeTests:
		if len(snap.Tests) == 0 {
			return nil
		}
		n := len(snap.Tests)
		if n > historyChartTestRuns {
			n = historyChartTestRuns
		}
		bars := make([]historyChartBar, 0, n)
		for i := n - 1; i >= 0; i-- {
			tr := snap.Tests[i]
			ts := parseHistoryTime(tr.Timestamp, tr.TimestampUnix, now.Location())
			key := fmt.Sprintf("test-%d-%d", tr.TimestampUnix, i)
			axisLbl := ts.Format("15:04")
			if ts.Format("2006-01-02") != now.Format("2006-01-02") {
				axisLbl = ts.Format("Jan 2")
			}
			hover := fmt.Sprintf("%s: D %.1f | U %.1f Mbps | %s ping", ts.Format("Jan 02 15:04"), tr.DownloadMbps, tr.UploadMbps, formatPingCompact(tr.PingMs))
			bars = append(bars, historyChartBar{
				key:         key,
				axisLabel:   axisLbl,
				downVal:     tr.DownloadMbps,
				upVal:       tr.UploadMbps,
				totalVal:    math.Max(tr.DownloadMbps, tr.UploadMbps),
				hoverLabel:  hover,
				hasActivity: true,
			})
		}
		return bars
	}
	return nil
}

func (w *SettingsWindow) buildHistoryRows(
	now time.Time,
	snap history.HistorySnapshot,
	unit config.SpeedUnit,
	mode historyViewMode,
) ([]historyTableRow, [5]string) {
	todayStr := now.Format("2006-01-02")
	yestStr := now.AddDate(0, 0, -1).Format("2006-01-02")

	switch mode {
	case histModeDaily:
		headers := [5]string{"DATE", "DOWN", "UP", "TOTAL", "PEAK"}
		rows := make([]historyTableRow, 0, len(snap.Days))
		for _, d := range snap.Days {
			label := d.Date
			switch d.Date {
			case todayStr:
				label = "Today"
			case yestStr:
				label = "Yesterday"
			default:
				if parsed, err := time.ParseInLocation("2006-01-02", d.Date, now.Location()); err == nil {
					label = parsed.Format("Jan 02, 2006")
				}
			}
			peak := math.Max(d.PeakDownloadBps, d.PeakUploadBps)
			rows = append(rows, historyTableRow{
				c1: label,
				c2: formatBytesString(d.DownloadBytes),
				c3: formatBytesString(d.UploadBytes),
				c4: formatBytesString(d.TotalBytes()),
				c5: formatRateForUnit(peak, unit),
			})
		}
		return rows, headers

	case histModeTests:
		headers := [5]string{"TIME", "DOWN", "UP", "PING", "DATA USED"}
		rows := make([]historyTableRow, 0, len(snap.Tests))
		for _, tr := range snap.Tests {
			ts := parseHistoryTime(tr.Timestamp, tr.TimestampUnix, now.Location())
			rows = append(rows, historyTableRow{
				c1: formatDayClockLabel(ts, todayStr, yestStr),
				c2: formatSpeedtestMetric(tr.DownloadMbps),
				c3: formatSpeedtestMetric(tr.UploadMbps),
				c4: formatPingCompact(tr.PingMs),
				c5: formatBytesString(tr.DownloadBytes + tr.UploadBytes),
			})
		}
		return rows, headers

	default:
		headers := [5]string{"TIME", "DOWN", "UP", "TOTAL", "PEAK"}
		rows := make([]historyTableRow, 0, len(snap.Hours))
		for _, h := range snap.Hours {
			ts := parseHistoryTime(h.Key, h.StartUnix, now.Location())
			peak := math.Max(h.PeakDownloadBps, h.PeakUploadBps)
			rows = append(rows, historyTableRow{
				c1: formatDayClockLabel(ts, todayStr, yestStr),
				c2: formatBytesString(h.DownloadBytes),
				c3: formatBytesString(h.UploadBytes),
				c4: formatBytesString(h.TotalBytes()),
				c5: formatRateForUnit(peak, unit),
			})
		}
		return rows, headers
	}
}

func (w *SettingsWindow) drawHistoryChartBox(
	gfx uintptr,
	s func(int32) int32,
	x, y, cw, ch int32,
	scrollClip rect,
	bars []historyChartBar,
	mode historyViewMode,
	bBadge, bPillHover, bFaintBorder, bTrack, bCyan, bLime, bText, bMuted, fmtNear, fmtFar, fmtCenter, fmtTypo uintptr,
) {
	if y+ch < scrollClip.Top || y > scrollClip.Bottom {
		return
	}
	gpFillRoundedRect(gfx, bBadge, x, y, cw, ch, s(12))

	title := "LAST 12 HOURS"
	if mode == histModeDaily {
		title = "LAST 7 DAYS"
	} else if mode == histModeTests {
		title = "RECENT SPEED TESTS"
	}

	var hovered *historyChartBar
	if w.hoveredAct == actHistBar && w.hoveredDataStr != "" {
		for i := range bars {
			if strings.EqualFold(bars[i].key, w.hoveredDataStr) {
				hovered = &bars[i]
				break
			}
		}
	}

	hdrY := y + s(8)
	hdrH := s(18)
	gpDrawString(gfx, w.fontCaps, fmtNear, bMuted, title, gpRectF{
		X: float32(x + s(12)), Y: float32(hdrY), Width: float32(s(140)), Height: float32(hdrH),
	})

	if hovered != nil {
		rightX := x + s(148)
		rightW := cw - s(160)
		gpDrawString(gfx, w.fontCaps, fmtFar, bText, fitTextToWidth(gfx, w.fontCaps, fmtTypo, hovered.hoverLabel, float32(rightW)), gpRectF{
			X: float32(rightX), Y: float32(hdrY), Width: float32(rightW), Height: float32(hdrH),
		})
	} else if fmtTypo != 0 {
		upLabel := "Up"
		downLabel := "Down"
		upW, _ := gpMeasureString(gfx, w.fontCaps, fmtTypo, upLabel)
		downW, _ := gpMeasureString(gfx, w.fontCaps, fmtTypo, downLabel)
		upTextW := int32(math.Ceil(float64(upW))) + s(2)
		downTextW := int32(math.Ceil(float64(downW))) + s(2)
		rightEnd := x + cw - s(12)
		dotSz := s(7)

		upTextX := rightEnd - upTextW
		gpDrawString(gfx, w.fontCaps, fmtTypo, bMuted, upLabel, gpRectF{
			X: float32(upTextX), Y: float32(hdrY), Width: float32(upTextW), Height: float32(hdrH),
		})
		upDotX := upTextX - dotSz - s(5)
		gpFillRoundedRect(gfx, bLime, upDotX, hdrY+(hdrH-dotSz)/2, dotSz, dotSz, dotSz/2)

		downTextX := upDotX - s(12) - downTextW
		gpDrawString(gfx, w.fontCaps, fmtTypo, bMuted, downLabel, gpRectF{
			X: float32(downTextX), Y: float32(hdrY), Width: float32(downTextW), Height: float32(hdrH),
		})
		downDotX := downTextX - dotSz - s(5)
		gpFillRoundedRect(gfx, bCyan, downDotX, hdrY+(hdrH-dotSz)/2, dotSz, dotSz, dotSz/2)
	}

	plotX := x + s(12)
	plotW := cw - s(24)
	plotY := y + s(32)
	plotH := s(54)
	baseY := plotY + plotH
	axisY := baseY + s(4)
	axisH := s(18)

	gpFillRoundedRect(gfx, bFaintBorder, plotX, baseY, plotW, 1, 0)

	maxVal := 1.0
	for _, b := range bars {
		if b.totalVal > maxVal {
			maxVal = b.totalVal
		}
	}

	n := int32(len(bars))
	if n == 0 {
		return
	}
	slotGap := s(4)
	slotW := (plotW - slotGap*(n-1)) / n
	sx := plotX
	for i := range bars {
		sw := slotW
		if i == len(bars)-1 {
			sw = plotX + plotW - sx
		}
		bar := bars[i]
		hitBounds := rect{Left: sx, Top: plotY - s(2), Right: sx + sw, Bottom: axisY + axisH}
		w.appendControlInView(uiControl{
			action:  actHistBar,
			bounds:  hitBounds,
			dataStr: bar.key,
		}, &scrollClip)

		isHover := hovered != nil && strings.EqualFold(hovered.key, bar.key)
		if isHover {
			gpFillRoundedRect(gfx, bPillHover, sx, plotY-s(2), sw, plotH+axisH+s(4), s(6))
		}

		if mode == histModeTests {
			pairGap := s(2)
			barW := (sw - s(8) - pairGap) / 2
			if barW > s(14) {
				barW = s(14)
			} else if barW < s(4) {
				barW = s(4)
			}
			totalPairW := barW*2 + pairGap
			leftX := sx + (sw-totalPairW)/2
			dH := scaledBarHeight(bar.downVal, maxVal, plotH, s(4))
			uH := scaledBarHeight(bar.upVal, maxVal, plotH, s(4))
			gpFillRoundedRect(gfx, bCyan, leftX, baseY-dH, barW, dH, minInt32(s(3), barW/2))
			gpFillRoundedRect(gfx, bLime, leftX+barW+pairGap, baseY-uH, barW, uH, minInt32(s(3), barW/2))
		} else {
			barW := sw - s(10)
			if barW > s(22) {
				barW = s(22)
			} else if barW < s(8) {
				barW = s(8)
			}
			bx := sx + (sw-barW)/2
			rad := minInt32(s(4), barW/2)
			if !bar.hasActivity {
				idleH := s(3)
				gpFillRoundedRect(gfx, bTrack, bx, baseY-idleH, barW, idleH, idleH/2)
			} else {
				totH := scaledBarHeight(bar.totalVal, maxVal, plotH, s(5))
				upH := int32(0)
				if bar.upVal > 0 && bar.totalVal > 0 {
					upH = int32(math.Round((bar.upVal / bar.totalVal) * float64(totH)))
					if upH < s(2) {
						upH = s(2)
					}
				}
				downH := totH - upH
				if bar.downVal > 0 && downH < s(2) {
					downH = s(2)
					if upH > s(2) {
						upH = totH - downH
					}
				}
				gap := int32(0)
				if upH > 0 && downH > 0 {
					gap = 1
					if downH > s(3) {
						downH--
					} else if upH > s(3) {
						upH--
					}
				}
				if downH > 0 {
					gpFillRoundedRect(gfx, bCyan, bx, baseY-downH, barW, downH, rad)
				}
				if upH > 0 {
					upY := baseY - downH - gap - upH
					gpFillRoundedRect(gfx, bLime, bx, upY, barW, upH, rad)
				}
			}
		}

		if bar.axisLabel != "" {
			axColor := bMuted
			if isHover {
				axColor = bText
			}
			gpDrawString(gfx, w.fontCaps, fmtCenter, axColor, bar.axisLabel, gpRectF{
				X: float32(sx - s(4)), Y: float32(axisY), Width: float32(sw + s(8)), Height: float32(axisH),
			})
		}

		sx += sw + slotGap
	}
}

func (w *SettingsWindow) drawHistoryTable(
	gfx uintptr,
	s func(int32) int32,
	x, y, cw, hdrH, rowH int32,
	scrollClip rect,
	headers [5]string,
	rows []historyTableRow,
	mode historyViewMode,
	bBadge, bFaintBorder, bCyan, bLime, bMint, bText, bMuted, fmtNear, fmtFar, fmtTypo uintptr,
) {
	alignFar := fmtFar
	if alignFar == 0 {
		alignFar = fmtNear
	}

	inL := x + s(10)
	inW := cw - s(20)
	var colW [5]int32
	if mode == histModeTests {
		colW = [5]int32{s(128), s(108), s(108), s(78), inW - s(422)}
	} else {
		colW = [5]int32{s(124), s(100), s(100), s(100), inW - s(424)}
	}

	if y+hdrH >= scrollClip.Top && y <= scrollClip.Bottom {
		cx := inL
		for i, title := range headers {
			af := alignFar
			if i == 0 {
				af = fmtNear
			}
			gpDrawString(gfx, w.fontCaps, af, bMuted, title, gpRectF{
				X: float32(cx + s(2)), Y: float32(y), Width: float32(colW[i] - s(4)), Height: float32(hdrH),
			})
			cx += colW[i]
		}
		gpFillRoundedRect(gfx, bFaintBorder, x, y+hdrH, cw, 1, 0)
	}

	ry := y + hdrH + s(4)
	c5Brush := bMint
	if mode == histModeTests {
		c5Brush = bText
	}
	c4Brush := bText
	if mode == histModeTests {
		c4Brush = bMint
	}

	for idx, r := range rows {
		if ry+rowH >= scrollClip.Top && ry <= scrollClip.Bottom {
			if idx%2 == 1 {
				gpFillRoundedRect(gfx, bBadge, x, ry, cw, rowH, s(8))
			}
			vals := [5]string{r.c1, r.c2, r.c3, r.c4, r.c5}
			brushes := [5]uintptr{bText, bCyan, bLime, c4Brush, c5Brush}
			cx := inL
			for i := 0; i < 5; i++ {
				af := alignFar
				if i == 0 {
					af = fmtNear
				}
				txt := fitTextToWidth(gfx, w.fontSmall, fmtTypo, vals[i], float32(colW[i]-s(6)))
				gpDrawString(gfx, w.fontSmall, af, brushes[i], txt, gpRectF{
					X: float32(cx + s(2)), Y: float32(ry), Width: float32(colW[i] - s(4)), Height: float32(rowH),
				})
				cx += colW[i]
			}
		}
		ry += rowH
	}
}

func scaledBarHeight(val, maxVal float64, maxH, minH int32) int32 {
	if val <= 0 || maxVal <= 0 {
		return minH
	}
	h := int32(math.Round((val / maxVal) * float64(maxH)))
	if h < minH {
		return minH
	}
	if h > maxH {
		return maxH
	}
	return h
}

func minInt32(a, b int32) int32 {
	if a < b {
		return a
	}
	return b
}

func formatBytesString(total uint64) string {
	return network.FormatBytes(total).String()
}

func formatRateForUnit(bytesPerSec float64, unit config.SpeedUnit) string {
	if bytesPerSec <= 0 {
		return "--"
	}
	if unit == config.UnitBits {
		return network.FormatSpeedBits(bytesPerSec).String()
	}
	return network.FormatSpeed(bytesPerSec).String()
}

func formatPingCompact(pingMs float64) string {
	if pingMs <= 0 {
		return "--"
	}
	if pingMs < 10 {
		return fmt.Sprintf("%.1f ms", pingMs)
	}
	return fmt.Sprintf("%.0f ms", pingMs)
}

func parseHistoryTime(raw string, unixSec int64, loc *time.Location) time.Time {
	if raw != "" {
		if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
			return parsed.In(loc)
		}
	}
	if unixSec > 0 {
		return time.Unix(unixSec, 0).In(loc)
	}
	return time.Now().In(loc)
}

func formatDayClockLabel(t time.Time, todayStr, yestStr string) string {
	dayStr := t.Format("2006-01-02")
	switch dayStr {
	case todayStr:
		return "Today " + t.Format("15:04")
	case yestStr:
		return "Yest " + t.Format("15:04")
	default:
		return t.Format("Jan 02 15:04")
	}
}
