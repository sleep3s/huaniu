package main

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

/* =========================================================
 * 音乐波纹：五种自绘可视化样式，均使用真实峰值包络与播放进度
 * ========================================================= */

// vizIndexAt maps one of n evenly spaced directions around the ring to the
// smoothed amplitude index, matching the original 72-bar ring layout.
func vizIndexAt(i, n int) int {
	raw := i * (2 * (vizBars - 1)) / n
	if raw > vizBars-1 {
		raw = 2*(vizBars-1) - raw
	}
	if raw < 0 {
		raw = 0
	}
	return raw
}

// vizAmp reads the smoothed amplitude (0..1) for direction k.
func (a *App) vizAmp(k int) float64 {
	if k < 0 {
		k = -k
	}
	if k >= vizBars {
		k = vizBars - 1
	}
	v := clamp01f(a.vizSmooth[k])
	if v < 0.02 {
		v = 0.02
	}
	return v
}

// paintViz draws the part of the stage behind the vinyl record according to
// the chosen visualizer style.
func (a *App) paintViz(p *ui.Painter, cx, cy, size float32, pal Palette, tsec float64) {
	switch a.vizKey.Peek() {
	case "ripple":
		a.paintRipple(p, cx, cy, size, pal, tsec)
	case "wave":
		a.paintWave(p, cx, cy, size, pal, tsec)
	case "dots":
		a.paintDots(p, cx, cy, size, pal, tsec)
	case "bars":
		a.paintSpectrumBars(p, cx, cy, size, pal, tsec)
	case "kline":
		a.paintKline(p, cx, cy, size, pal, tsec)
	default:
		a.paintRing(p, cx, cy, size, pal)
	}
}

// paintRing — 环形律动：72 根放射状律动条围绕唱片。
func (a *App) paintRing(p *ui.Painter, cx, cy, size float32, pal Palette) {
	const bars = 72
	const half = bars / 2
	r0 := size * 0.365
	maxLen := size * 0.105
	minLen := size * 0.014
	barW := float32(math.Max(2.3, float64(size)*0.0108))
	nan := float32(math.NaN())
	for g := 0; g < 4; g++ {
		pts := make([][2]float32, 0, bars*3/4)
		for i := 0; i < bars; i++ {
			if (i*4)/bars != g {
				continue
			}
			k := i
			if i > half {
				k = bars - i
			}
			if k > half {
				k = half
			}
			v := a.vizAmp(k)
			ang := -math.Pi/2 + float64(i)/float64(bars)*2*math.Pi
			cosA, sinA := math.Cos(ang), math.Sin(ang)
			length := float64(minLen) + v*float64(maxLen)
			pts = append(pts,
				[2]float32{float32(float64(cx) + cosA*float64(r0)), float32(float64(cy) + sinA*float64(r0))},
				[2]float32{float32(float64(cx) + cosA*(float64(r0)+length)), float32(float64(cy) + sinA*(float64(r0)+length))},
				[2]float32{nan, nan},
			)
		}
		col := pal.A.MixOklab(pal.B, float32(g)/3)
		p.StrokePolyline(pts, barW, col)
	}
}

// paintRipple — 声波涟漪：三圈随节奏起伏、向外扩散的闭合声波环。
func (a *App) paintRipple(p *ui.Painter, cx, cy, size float32, pal Palette, tsec float64) {
	const n = 96
	const rings = 3
	base0 := size * 0.365
	maxH := size * 0.085
	phase := tsec * 1.9
	for ring := 0; ring < rings; ring++ {
		baseR := base0 + float32(ring)*size*0.028
		pts := make([][2]float32, 0, n+1)
		for i := 0; i <= n; i++ {
			ii := i % n
			ang := -math.Pi/2 + float64(ii)/float64(n)*2*math.Pi
			k := vizIndexAt(ii, n)
			v := a.vizAmp(k)
			// 相位沿圆周流动，形成一圈圈向外推开的涟漪
			wob := math.Sin(float64(ii)/float64(n)*2*math.Pi*3-phase+float64(ring)*0.95) * float64(size) * 0.010
			rad := baseR + float32((v-0.32)*float64(maxH)) + float32(wob)
			pts = append(pts, [2]float32{
				cx + float32(math.Cos(ang))*rad,
				cy + float32(math.Sin(ang))*rad,
			})
		}
		col := pal.A.MixOklab(pal.B, float32(ring)/float32(rings-1))
		alpha := float32(0.92 - float64(ring)*0.24)
		p.StrokePolyline(pts, float32(2.8-float64(ring)*0.6), col.Alpha(alpha))
	}
}

// paintWave — 声波曲线：两条绕唱片流动的极坐标波形（主波形 + 回声细线）。
func (a *App) paintWave(p *ui.Painter, cx, cy, size float32, pal Palette, tsec float64) {
	const n = 100
	baseR := size * 0.368
	maxH := size * 0.088
	for layer := 0; layer < 2; layer++ {
		pts := make([][2]float32, 0, n+1)
		for i := 0; i <= n; i++ {
			ii := i % n
			ang := -math.Pi/2 + float64(ii)/float64(n)*2*math.Pi
			k := vizIndexAt(ii, n)
			v := a.vizAmp(k)
			off := float32((v-0.30)*float64(maxH)) * 0.86
			if layer == 1 {
				off = off*0.5 + size*0.026
			}
			rad := baseR + off
			pts = append(pts, [2]float32{
				cx + float32(math.Cos(ang))*rad,
				cy + float32(math.Sin(ang))*rad,
			})
		}
		if layer == 0 {
			p.StrokePolyline(pts, float32(math.Max(3.0, float64(size)*0.011)), pal.A.MixOklab(pal.B, 0.42))
		} else {
			p.StrokePolyline(pts, 1.4, pal.B.Alpha(0.38))
		}
	}
	// 高光峰值点
	for k := 4; k < vizBars-4; k += 5 {
		v := a.vizAmp(k)
		if v < 0.62 {
			continue
		}
		// 峰值方向：沿右半侧到下方均匀取点，与波形走向对应
		ang := -math.Pi/2 + float64(k)/float64(vizBars-1)*math.Pi*1.6
		rad := baseR + float32((v-0.30)*float64(maxH))*0.86
		px, py := cx+float32(math.Cos(ang))*rad, cy+float32(math.Sin(ang))*rad
		dr := float32(1.4 + v*1.8)
		p.Fill(ui.Rect{X: px - dr, Y: py - dr, W: dr * 2, H: dr * 2}, pal.B.Alpha(0.9), dr)
	}
}

// paintDots — 星环光点：两圈明灭呼吸的星点轨道。
func (a *App) paintDots(p *ui.Painter, cx, cy, size float32, pal Palette, tsec float64) {
	const n = 56
	baseR := size * 0.358
	maxH := size * 0.098
	// 淡淡的轨道细线
	p.Border(ui.Rect{X: cx - baseR, Y: cy - baseR, W: baseR * 2, H: baseR * 2}, pal.A.Alpha(0.16), 1, baseR)
	for i := 0; i < n; i++ {
		ang := -math.Pi/2 + float64(i)/float64(n)*2*math.Pi
		k := vizIndexAt(i, n)
		v := a.vizAmp(k)
		// 轻微闪烁，让静止时也有呼吸感
		tw := 0.86 + 0.14*math.Sin(tsec*1.7+float64(i)*0.9)
		rad := baseR + float32(v*float64(maxH)*0.82)
		col := pal.A.MixOklab(pal.B, float32(i%4)/3)
		dr := float32(math.Max(1.5, 1.3+v*4.8*tw))
		px, py := cx+float32(math.Cos(ang))*rad, cy+float32(math.Sin(ang))*rad
		p.Fill(ui.Rect{X: px - dr, Y: py - dr, W: dr * 2, H: dr * 2}, col.Alpha(float32(0.55+0.42*v)), dr)
		// 外圈小卫星点
		rad2 := rad + size*0.026
		dr2 := float32(1.1 + v*2.0)
		px2, py2 := cx+float32(math.Cos(ang))*rad2, cy+float32(math.Sin(ang))*rad2
		p.Fill(ui.Rect{X: px2 - dr2, Y: py2 - dr2, W: dr2 * 2, H: dr2 * 2}, col.Alpha(0.42), dr2)
	}
}

// paintSpectrumBars — 频谱柱阵：舞台上下两侧对称的频谱柱。
func (a *App) paintSpectrumBars(p *ui.Painter, cx, cy, size float32, pal Palette, tsec float64) {
	const n = 28
	left := cx - size*0.44
	span := size * 0.88
	gap := size * 0.009
	bw := (span - gap*float32(n-1)) / float32(n)
	maxH := size * 0.098
	topBase := cy - size*0.5 + size*0.010
	botBase := cy + size*0.5 - size*0.010
	for i := 0; i < n; i++ {
		k := int(math.Round(float64(i) / float64(n-1) * float64(vizBars-1)))
		v := a.vizAmp(k)
		h := float32(math.Max(3.0, v*float64(maxH)))
		x := left + float32(i)*(bw+gap)
		t := float32(i) / float32(n-1)
		colTop := pal.A.MixOklab(pal.B, t)
		colBot := pal.B.MixOklab(pal.A, t)
		p.Fill(ui.Rect{X: x, Y: topBase, W: bw, H: h}, colTop.Alpha(0.92), bw/2)
		p.Fill(ui.Rect{X: x, Y: botBase - h, W: bw, H: h}, colBot.Alpha(0.92), bw/2)
	}
}

// klineCandle is one candlestick on a 0..1 price scale.
type klineCandle struct {
	open, close, high, low float32
}

func clamp01f32(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// paintKline — 股票 K 线：一排红涨绿跌的蜡烛图，由最近约 11 秒的真实音频
// 峰值包络滚动生成；最新一根在左侧，整排蜡烛自左向右跑。水平参考线穿过
// 图表中部，虚线从左侧标出最新价。
func (a *App) paintKline(p *ui.Painter, cx, cy, size float32, pal Palette, tsec float64) {
	const n = 24
	left := cx - size*0.445
	w := size * 0.89
	top := cy + size*0.235
	hgt := size * 0.245
	playing := a.playing.Peek()
	reduce := p.ReduceMotion()
	pk := a.currentPeaks().snapshot()
	pos := a.playPosSec()

	candles := make([]klineCandle, n)
	if playing && len(pk) > 0 {
		const step = 0.45 // seconds covered by one candle
		prev := float32(-1)
		// 最新一根在最左（i=0），随时间推进整排蜡烛从左向右跑
		for i := 0; i < n; i++ {
			endT := pos - float64(i)*step
			startT := endT - step
			s0 := int(math.Floor(startT * peaksPerSec))
			s1 := int(math.Ceil(endT * peaksPerSec))
			if s1 <= 0 {
				// 曲目开头之前的时间：用温和起伏的合成蜡烛填满左侧
				o := prev
				if o < 0 {
					o = clamp01f32(float32(0.42 + 0.08*math.Sin(float64(i)*0.55)))
				}
				cl := clamp01f32(float32(0.42 + 0.11*math.Sin(tsec*0.6+float64(i)*0.55) + 0.05*math.Sin(tsec*1.2+float64(i)*1.1)))
				hi, lo := cl, cl
				if o > hi {
					hi = o
				}
				if o < lo {
					lo = o
				}
				wT := float32(0.02 + 0.03*math.Abs(math.Sin(float64(i)*0.9+tsec*0.8)))
				wB := float32(0.018 + 0.025*math.Abs(math.Cos(float64(i)*1.4+tsec*0.7)))
				candles[i] = klineCandle{o, cl, clamp01f32(hi + wT), clamp01f32(lo - wB)}
				prev = cl
				continue
			}
			if s0 < 0 {
				s0 = 0
			}
			if s1 > len(pk) {
				s1 = len(pk)
			}
			var sum, hiV, loV float64
			cnt := 0
			for j := s0; j < s1; j++ {
				v := math.Abs(float64(pk[j].Max))
				if m := math.Abs(float64(pk[j].Min)); m > v {
					v = m
				}
				if cnt == 0 || v > hiV {
					hiV = v
				}
				if cnt == 0 || v < loV {
					loV = v
				}
				sum += v
				cnt++
			}
			var avg, maxV, minV float64
			if cnt > 0 {
				avg, maxV, minV = sum/float64(cnt), hiV, loV
			} else if prev >= 0 {
				avg = math.Max(0, (float64(prev)-0.10)/2.35)
				maxV, minV = avg, avg
			}
			cl := clamp01f(0.10 + avg*2.35)
			hi := clamp01f(0.10 + maxV*2.6)
			lo := clamp01f(0.06 + minV*2.1)
			if prev < 0 {
				prev = float32(clamp01f(cl - 0.04 + 0.08*math.Sin(float64(i)*1.3)))
			}
			o := prev
			if hi < cl {
				hi = cl
			}
			if hi < float64(o) {
				hi = float64(o)
			}
			if lo > cl {
				lo = cl
			}
			if lo > float64(o) {
				lo = float64(o)
			}
			// 影线略高于/低于实体，让蜡烛形态更自然
			hi += 0.012 + 0.022*math.Abs(math.Sin(float64(i)*1.7+pos))
			lo -= 0.012 + 0.022*math.Abs(math.Cos(float64(i)*1.1+pos*0.6))
			candles[i] = klineCandle{o, float32(cl), clamp01f32(float32(hi)), clamp01f32(float32(lo))}
			prev = float32(cl)
		}
	} else {
		// 暂停待机：缓慢起伏的合成行情，暂停时也保留红绿交替的 K 线形态
		t := tsec
		if reduce {
			t = 1.4
		}
		prev := float32(0.44 + 0.10*math.Sin(t*0.7))
		for i := 0; i < n; i++ {
			cl := float32(0.44 + 0.15*math.Sin(t*0.8+float64(i)*0.52) + 0.07*math.Sin(t*1.25+float64(i)*1.07))
			cl = clamp01f32(cl)
			o := prev
			hi, lo := cl, cl
			if o > hi {
				hi = o
			}
			if o < lo {
				lo = o
			}
			wickT := float32(0.03 + 0.035*math.Abs(math.Sin(t*1.1+float64(i)*0.9)))
			wickB := float32(0.025 + 0.03*math.Abs(math.Cos(t*0.9+float64(i)*1.4)))
			candles[i] = klineCandle{o, cl, clamp01f32(hi + wickT), clamp01f32(lo - wickB)}
			prev = cl
		}
	}

	upCol := s.Hex("#ff4d5f")   // 红涨
	downCol := s.Hex("#17b978") // 绿跌

	// 水平参考线与上下边框
	midY := top + hgt*0.5
	p.Fill(ui.Rect{X: left, Y: top, W: w, H: 1}, ov(0.10), 0)
	p.Fill(ui.Rect{X: left, Y: top + hgt - 1, W: w, H: 1}, ov(0.10), 0)
	p.Fill(ui.Rect{X: left, Y: midY - 0.5, W: w, H: 1}, pal.A.Alpha(0.38), 0)
	p.Fill(ui.Rect{X: left - 4, Y: midY - 4, W: 2, H: 8}, pal.A.Alpha(0.55), 1)

	slotW := w / float32(n)
	bodyW := slotW * 0.56
	const padY = float32(0.04)
	yOf := func(v float32) float32 {
		v = clamp01f32(v)
		return top + padY + (hgt-2*padY)*(1-v)
	}

	// 最新一根在最左侧
	lastUp := candles[0].close >= candles[0].open
	lastY := yOf(candles[0].close)
	for i, c := range candles {
		xc := left + (float32(i)+0.5)*slotW
		col := downCol
		if c.close >= c.open {
			col = upCol
		}
		// 上下影线
		yHigh := yOf(c.high)
		yLow := yOf(c.low)
		if yLow-yHigh < 1 {
			yLow = yHigh + 1
		}
		p.Fill(ui.Rect{X: xc - 0.7, Y: yHigh, W: 1.4, H: yLow - yHigh}, col.Alpha(0.85), 0.7)
		// 实体（涨红跌绿）
		yTop, yBot := yOf(c.open), yOf(c.close)
		if yTop > yBot {
			yTop, yBot = yBot, yTop
		}
		if yBot-yTop < 1.8 {
			mid := (yTop + yBot) / 2
			yTop, yBot = mid-0.9, mid+0.9
		}
		p.Fill(ui.Rect{X: xc - bodyW/2, Y: yTop, W: bodyW, H: yBot - yTop}, col, 1.2)
	}

	// 最新价水平虚线 + 现价圆点
	lineCol := upCol
	if !lastUp {
		lineCol = downCol
	}
	for x := left; x < left+w-2; x += 7 {
		seg := float32(4)
		if x+seg > left+w {
			seg = left + w - x
		}
		if seg > 0 {
			p.Fill(ui.Rect{X: x, Y: lastY - 0.5, W: seg, H: 1}, lineCol.Alpha(0.55), 0)
		}
	}
	p.Fill(ui.Rect{X: left - 2.5, Y: lastY - 2.5, W: 5, H: 5}, lineCol, 2.5)
}
