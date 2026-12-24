package ui

import (
	"math"
	"strings"

	"github.com/WhatsMySpeed/WhatsMySpeed/internal/config"
)

const (
	tabContentAnimDuration = 0.18
	accordionOpenDuration  = 0.18
	accordionCloseDuration = 0.14
	tooltipOpenDuration    = 0.14
	tooltipCloseDuration   = 0.10
	hoverAnimDuration      = 0.10
	pressAnimDuration      = 0.09

	motionEaseX1 = 0.2
	motionEaseY1 = 0.0
	motionEaseX2 = 0.0
	motionEaseY2 = 1.0
)

type tweenState struct {
	pos       float64
	from      float64
	target    float64
	elapsed   float64
	dur       float64
	animating bool
}

// dropdownScrollState smoothly interpolates vertical list scroll offset (in rows)
// using exponential easing so rapid mouse-wheel ticks blend seamlessly.
type dropdownScrollState struct {
	pos       float64
	target    float64
	animating bool
}

func (ds *dropdownScrollState) snap(val float64) {
	ds.pos = val
	ds.target = val
	ds.animating = false
}

func (ds *dropdownScrollState) clamp(maxVal float64) {
	if maxVal < 0 {
		maxVal = 0
	}
	if ds.target < 0 {
		ds.target = 0
	} else if ds.target > maxVal {
		ds.target = maxVal
	}
	if ds.pos < 0 {
		ds.pos = 0
	} else if ds.pos > maxVal {
		ds.pos = maxVal
	}
	if math.Abs(ds.target-ds.pos) < 0.004 {
		ds.pos = ds.target
		ds.animating = false
	}
}

func (ds *dropdownScrollState) setTarget(val, maxVal float64, animate bool) {
	if maxVal < 0 {
		maxVal = 0
	}
	if val < 0 {
		val = 0
	} else if val > maxVal {
		val = maxVal
	}
	if !animate {
		ds.snap(val)
		return
	}
	ds.target = val
	if math.Abs(ds.target-ds.pos) < 0.004 {
		ds.pos = ds.target
		ds.animating = false
		return
	}
	ds.animating = true
}

func (ds *dropdownScrollState) step(dt float64) (done bool) {
	if !ds.animating {
		return true
	}
	alpha := 1.0 - math.Exp(-dt/0.065)
	ds.pos += (ds.target - ds.pos) * alpha
	if math.Abs(ds.target-ds.pos) < 0.004 {
		ds.pos = ds.target
		ds.animating = false
		return true
	}
	return false
}

func (tw *tweenState) snap(val float64) {
	tw.pos = val
	tw.from = val
	tw.target = val
	tw.elapsed = 0
	tw.dur = 0
	tw.animating = false
}

func (tw *tweenState) setTarget(val, dur float64, animate bool) {
	if !animate || dur <= 0 {
		tw.snap(val)
		return
	}
	if val == tw.target {
		return
	}
	tw.from = tw.pos
	tw.target = val
	tw.elapsed = 0
	tw.dur = dur
	tw.animating = true
}

// setTargetScaled matches the theme switcher's distance-scaled timing so short
// jumps feel brisk and multi-tab jumps feel unhurried.
func (tw *tweenState) setTargetScaled(val, baseDur float64, animate bool) {
	if !animate || baseDur <= 0 {
		tw.snap(val)
		return
	}
	if val == tw.target {
		return
	}
	dist := math.Abs(val - tw.pos)
	dur := baseDur
	if dist > 1.2 {
		dur = baseDur * 1.25
	} else if dist < 0.45 {
		dur = baseDur * 0.45
	} else if dist < 1.0 {
		dur = baseDur * dist
	}
	tw.setTarget(val, dur, true)
}

func (tw *tweenState) step(dt float64) (done bool) {
	if !tw.animating {
		return true
	}
	tw.elapsed += dt
	dur := tw.dur
	if dur <= 0 {
		dur = switchAnimDuration
	}
	u := tw.elapsed / dur
	if u >= 1.0 {
		tw.pos = tw.target
		tw.from = tw.target
		tw.elapsed = 0
		tw.animating = false
		return true
	}
	eased := cubicBezierEase(u, motionEaseX1, motionEaseY1, motionEaseX2, motionEaseY2)
	tw.pos = tw.from + (tw.target-tw.from)*eased
	return false
}

func (w *SettingsWindow) syncAllControlAnimations(animate bool) {
	w.syncSwitchState(animate)
	w.syncThemeState(animate)
	w.syncTabState(animate)
	w.syncSecondaryToggles(animate)
	if !animate {
		w.tabEnterAnim.snap(1.0)
		w.advancedAnim.snap(togglePosFromBool(w.customizeAdvancedOpen))
		w.supportPromptAnim.snap(togglePosFromBool(w.supportPromptOpen))
		w.tooltipAnim.snap(0.0)
		w.fontScrollAnim.snap(float64(w.fontPickerScroll))
		w.adapterScrollAnim.snap(float64(w.adapterPickerScroll))
		w.labelScrollAnim.snap(float64(w.labelPickerScroll))
		w.valueAnimScrollAnim.snap(float64(w.valueAnimPickerScroll))
		w.lastTipText = ""
		w.lastTipAnchor = rect{}
		w.hoverFade.snap(0.0)
		w.prevHoverAct = actNone
		w.prevHoverDataStr = ""
		w.prevHoverFade.snap(0.0)
		w.pressedAct = actNone
		w.pressedDataStr = ""
		w.pressFade.snap(0.0)
	}
}

func (w *SettingsWindow) setCustomizeAdvancedOpen(open, animate bool) {
	w.customizeAdvancedOpen = open
	target := togglePosFromBool(open)
	dur := accordionCloseDuration
	if open {
		dur = accordionOpenDuration
	}
	if !animate || !w.isVisible() {
		w.advancedAnim.snap(target)
		return
	}
	if target == w.advancedAnim.target && w.advancedAnim.animating {
		return
	}
	if target == w.advancedAnim.pos && !w.advancedAnim.animating {
		return
	}
	w.advancedAnim.setTarget(target, dur, true)
	w.startAnimTimer()
}

func (w *SettingsWindow) advancedAnimProgress() float64 {
	if w.advancedAnim.animating {
		return clamp01(w.advancedAnim.pos)
	}
	if w.customizeAdvancedOpen {
		return 1.0
	}
	return 0.0
}

func clamp01(v float64) float64 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

func rotatedChevronPolygon(progress float64) []gpPointI {
	p := clamp01(progress)
	angle := p * math.Pi
	cosA := math.Cos(angle)
	sinA := math.Sin(angle)
	base := [6][2]float64{
		{18, 34},
		{50, 66},
		{82, 34},
		{90, 42},
		{50, 82},
		{10, 42},
	}
	const cx, cy = 50.0, 56.0
	pts := make([]gpPointI, len(base))
	for i, pt := range base {
		dx := pt[0] - cx
		dy := pt[1] - cy
		rx := cx + dx*cosA - dy*sinA
		ry := 50.0 + dx*sinA + dy*cosA
		pts[i] = gpPointI{X: int32(math.Round(rx)), Y: int32(math.Round(ry))}
	}
	return pts
}

func drawRotatingChevron(gfx, brush uintptr, boxX, boxY, boxSz int32, progress float64) {
	if gfx == 0 || brush == 0 || boxSz <= 0 {
		return
	}
	gpFillScaledPolygon(gfx, brush, rotatedChevronPolygon(progress), 100, boxX, boxY, boxSz, boxSz)
}

func (w *SettingsWindow) syncTabState(animate bool) {
	want := float64(w.activeTab)
	if !animate || !w.isVisible() {
		w.navTabAnim.snap(want)
		w.tabEnterAnim.snap(1.0)
		return
	}
	if want == w.navTabAnim.target {
		return
	}
	w.navTabAnim.setTargetScaled(want, switchAnimDuration, true)
	w.tabEnterAnim.snap(0.0)
	w.tabEnterAnim.setTarget(1.0, tabContentAnimDuration, true)
	w.startAnimTimer()
}

func (w *SettingsWindow) syncSecondaryToggles(animate bool) {
	histOn := true
	pillOn := false
	lockOn := false
	if w.app != nil {
		histOn = w.app.cfg.HistoryEnabled
		pillOn = w.app.cfg.WidgetStyle == config.StylePill
		lockOn = w.app.cfg.LockPosition
	}
	doAnim := animate && w.isVisible()
	w.histSwitchAnim.setTargetScaled(togglePosFromBool(histOn), switchAnimDuration, doAnim)
	w.pillSwitchAnim.setTargetScaled(togglePosFromBool(pillOn), switchAnimDuration, doAnim)
	w.lockSwitchAnim.setTargetScaled(togglePosFromBool(lockOn), switchAnimDuration, doAnim)
	if doAnim && (w.histSwitchAnim.animating || w.pillSwitchAnim.animating || w.lockSwitchAnim.animating) {
		w.startAnimTimer()
	}
}

func controlMatches(a controlAction, aData string, b controlAction, bData string) bool {
	if a == actNone || a != b {
		return false
	}
	if bData == "" {
		return true
	}
	return strings.EqualFold(aData, bData)
}

func (w *SettingsWindow) setHoverTarget(act controlAction, dataStr string) {
	if act == w.hoveredAct && strings.EqualFold(dataStr, w.hoveredDataStr) {
		return
	}
	if !w.isVisible() {
		w.hoveredAct = act
		w.hoveredDataStr = dataStr
		w.prevHoverAct = actNone
		w.prevHoverDataStr = ""
		if act == actNone {
			w.hoverFade.snap(0.0)
		} else {
			w.hoverFade.snap(1.0)
		}
		w.prevHoverFade.snap(0.0)
		return
	}

	if w.hoveredAct != actNone && w.hoverFade.pos > 0.02 {
		w.prevHoverAct = w.hoveredAct
		w.prevHoverDataStr = w.hoveredDataStr
		w.prevHoverFade.snap(w.hoverFade.pos)
		w.prevHoverFade.setTarget(0.0, hoverAnimDuration, true)
	} else {
		w.prevHoverAct = actNone
		w.prevHoverDataStr = ""
		w.prevHoverFade.snap(0.0)
	}

	w.hoveredAct = act
	w.hoveredDataStr = dataStr
	if act != actNone {
		w.hoverFade.snap(0.0)
		w.hoverFade.setTarget(1.0, hoverAnimDuration, true)
	} else {
		w.hoverFade.snap(0.0)
	}
	w.startAnimTimer()
}

func (w *SettingsWindow) setPressedTarget(act controlAction, dataStr string) {
	if act == actNone {
		if w.pressedAct == actNone {
			return
		}
		if !w.isVisible() {
			w.pressedAct = actNone
			w.pressedDataStr = ""
			w.pressFade.snap(0.0)
			return
		}
		w.pressFade.setTarget(0.0, pressAnimDuration, true)
		w.startAnimTimer()
		return
	}

	w.pressedAct = act
	w.pressedDataStr = dataStr
	if !w.isVisible() {
		w.pressFade.snap(1.0)
		return
	}
	w.pressFade.setTarget(1.0, pressAnimDuration, true)
	w.startAnimTimer()
}

func (w *SettingsWindow) hasActiveAnimations() bool {
	return w.switchAnimating ||
		w.themeAnimating ||
		w.navTabAnim.animating ||
		w.tabEnterAnim.animating ||
		w.histSwitchAnim.animating ||
		w.pillSwitchAnim.animating ||
		w.lockSwitchAnim.animating ||
		w.advancedAnim.animating ||
		w.supportPromptAnim.animating ||
		w.tooltipAnim.animating ||
		w.fontScrollAnim.animating ||
		w.adapterScrollAnim.animating ||
		w.labelScrollAnim.animating ||
		w.valueAnimScrollAnim.animating ||
		w.previewAnimActive ||
		w.hoverFade.animating ||
		w.prevHoverFade.animating ||
		w.pressFade.animating
}

func (w *SettingsWindow) controlHoverFactor(act controlAction, dataStr string) float64 {
	if act == actNone {
		return 0
	}
	best := 0.0
	if controlMatches(w.hoveredAct, w.hoveredDataStr, act, dataStr) {
		if w.hoverFade.animating || w.hoverFade.pos > 0 {
			best = w.hoverFade.pos
		} else {
			best = 1.0
		}
	}
	if w.prevHoverFade.pos > best && controlMatches(w.prevHoverAct, w.prevHoverDataStr, act, dataStr) {
		best = w.prevHoverFade.pos
	}
	if best < 0 {
		return 0
	}
	if best > 1 {
		return 1
	}
	return best
}

func (w *SettingsWindow) controlPressFactor(act controlAction, dataStr string) float64 {
	if act == actNone || !controlMatches(w.pressedAct, w.pressedDataStr, act, dataStr) {
		return 0
	}
	v := w.pressFade.pos
	if v <= 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (w *SettingsWindow) buttonPressOffsetY(dpi uint32, act controlAction, dataStr string) int32 {
	p := w.controlPressFactor(act, dataStr)
	if p < 0.35 {
		return 0
	}
	return scaleDPIInt(1, dpi)
}

func pressShadeARGB(baseARGB uint32, isLight bool, amount float64) uint32 {
	if amount <= 0 {
		return baseARGB
	}
	target := uint32(0xFF000000)
	if !isLight {
		target = 0xFFFFFFFF
	}
	t := 0.10 * amount
	if isLight {
		t = 0.08 * amount
	}
	return (baseARGB & 0xFF000000) | (lerpARGB(baseARGB, target, t) & 0x00FFFFFF)
}

func (w *SettingsWindow) mixButtonFill(baseARGB, hoverARGB uint32, isLight bool, act controlAction, dataStr string) uint32 {
	col := baseARGB
	if hf := w.controlHoverFactor(act, dataStr); hf > 0.001 {
		col = lerpARGB(baseARGB, hoverARGB, hf)
	}
	if pf := w.controlPressFactor(act, dataStr); pf > 0.001 {
		col = pressShadeARGB(col, isLight, pf)
	}
	return col
}

// fillAnimatedRoundedRect fills a rounded pill using smoothly interpolated hover and press colors
// and returns the subtle vertical press nudge to apply to its label/icon.
func (w *SettingsWindow) fillAnimatedRoundedRect(
	gfx uintptr,
	fallbackBrush uintptr,
	baseARGB, hoverARGB uint32,
	isLight bool,
	act controlAction,
	dataStr string,
	dpi uint32,
	x, y, bw, bh, r int32,
) int32 {
	hf := w.controlHoverFactor(act, dataStr)
	pf := w.controlPressFactor(act, dataStr)
	dy := w.buttonPressOffsetY(dpi, act, dataStr)
	if hf <= 0.001 && pf <= 0.001 && fallbackBrush != 0 {
		gpFillRoundedRect(gfx, fallbackBrush, x, y+dy, bw, bh, r)
		return dy
	}
	col := w.mixButtonFill(baseARGB, hoverARGB, isLight, act, dataStr)
	if br, err := gpCreateSolidBrush(col); err == nil {
		gpFillRoundedRect(gfx, br, x, y+dy, bw, bh, r)
		_, _, _ = procGdipDeleteBrush.Call(br)
	} else if fallbackBrush != 0 {
		gpFillRoundedRect(gfx, fallbackBrush, x, y+dy, bw, bh, r)
	}
	return dy
}

// renderSegmentedSlidePixels renders an N-segment capsule's hover highlight and smoothly gliding
// active selection pill using 8x8 supersampled SDF coverage with subtle stretch mid-transition.
func renderSegmentedSlidePixels(
	buf []byte,
	areaW, h, segW, segGap int32,
	segCount, hoverIdx int,
	hoverARGB, activeARGB uint32,
	pos, glide float64,
) {
	if areaW <= 0 || h <= 0 || segW <= 0 || segCount <= 0 || len(buf) < int(areaW)*int(h)*4 {
		return
	}
	maxPos := float64(segCount - 1)
	if pos < 0 {
		pos = 0
	} else if pos > maxPos {
		pos = maxPos
	}
	if glide < 0 {
		glide = 0
	} else if glide > 1 {
		glide = 1
	}

	const sub = 8
	const subF = float64(sub)
	const invSamples = 1.0 / float64(sub*sub)

	stride := float64(segW + segGap)
	cy := float64(h) / 2.0
	r := cy
	baseLeft := pos*stride + r
	baseRight := pos*stride + float64(segW) - r
	stretch := glide * float64(segW) * 0.06
	aLeft := math.Max(r, baseLeft-stretch)
	aRight := math.Min(float64(areaW)-r, baseRight+stretch)

	hasHover := hoverIdx >= 0 && hoverIdx < segCount
	hLeft := float64(hoverIdx)*stride + r
	hRight := float64(hoverIdx)*stride + float64(segW) - r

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
