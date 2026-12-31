package main

import (
	"math"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const vizBars = 37

// stageSize is the square drawing area for the vinyl disc and visualizer.
const stageSize = 280

/* =========================================================
 * 正在播放
 * ========================================================= */

func (a *App) nowView() {
	ui.Row().Style(s.Dynamic(func() s.Attr {
		base := s.Of(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch), s.Direction(s.Horizontal), s.Gap(18))
		if a.panelCollapsed.Get() {
			// 折叠右侧面板后，把播放器居中，界面更紧凑
			return s.Of(base, s.Justify(s.Center))
		}
		return base
	})).Children(func() {
		a.nowLeft()
		ui.Show(func() bool { return !a.panelCollapsed.Get() }, a.rightPanel)
	})
}

func (a *App) nowLeft() {
	ui.Column().Style(s.Of(s.Width(372), s.NoShrink(true), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(7))).Children(func() {
		a.stage()

		// 曲目信息 + 收藏
		ui.Row().Style(s.Of(rowCenter, s.Width(s.Fill), s.Gap(10), s.Padding(0, 6))).Children(func() {
			ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(3))).Children(func() {
				ui.Text(a.currentTitleText).Style(s.Of(s.FontSize(23), s.FontWeight(s.Bold), s.TextColor(colText), s.SingleLine(true)))
				ui.Text(a.currentSubText).Style(s.Of(s.FontSize(12), s.TextColor(colDim), s.SingleLine(true)))
			})
			ui.Column().Style(s.Dynamic(func() s.Attr {
				base := s.Of(s.Width(40), s.Height(40), s.Radius(20), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
					s.BorderWidth(1), s.BorderColor(ov(0.10)), s.Background(ov(0.055)),
					s.Hover(s.Background(ov(0.10))), s.Pressed(s.Scale(0.94)))
				if a.currentLiked() {
					return s.Of(base, s.Background(s.RGBA(255, 77, 125, 0.16)), s.BorderColor(s.RGBA(255, 77, 125, 0.42)))
				}
				return base
			})).Role(ui.RoleButton).Label("喜欢").Tooltip("喜欢 / 取消喜欢 (L)").OnClick(func() {
				if id := a.currentID.Peek(); id != "" {
					a.toggleLike(id)
				}
			}).Children(func() {
				ui.Icon(func() *ui.SVG {
					if a.currentLiked() {
						return icoHeartFill
					}
					return icoHeart
				}).Style(s.Dynamic(func() s.Attr {
					col := colDim
					if a.currentLiked() {
						col = s.Hex("#ff5c88")
					}
					return s.Of(s.Width(18), s.Height(18), s.TextColor(col))
				}))
			})
		})

		// 进度
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Padding(0, 8), s.Gap(0))).Children(func() {
			ui.Slider(a.seek, 0, 1).Label("播放进度").Style(s.Width(s.Fill)).OnKey(func(ev ui.KeyEvent) bool {
				switch ev.Key {
				case ui.KeyLeft:
					a.seekBy(-5 * time.Second)
					return true
				case ui.KeyRight:
					a.seekBy(5 * time.Second)
					return true
				}
				return false
			}).OnPress(func(down bool) {
				if down {
					a.seekDrag.Store(true)
					a.seekGen.Add(1)
					return
				}
				gen := a.seekGen.Add(1)
				time.AfterFunc(130*time.Millisecond, func() {
					if a.win == nil || a.seekGen.Load() != gen {
						return
					}
					a.win.Update(func() {
						if a.seekGen.Load() != gen {
							return
						}
						a.seekDrag.Store(false)
						a.seekToFraction(a.seek.Peek())
					})
				})
			})
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Justify(s.SpaceBetween))).Children(func() {
				ui.Text(a.curTimeText).Style(s.Of(s.FontSize(11), s.TextColor(colFaint)))
				ui.Text(a.durTimeText).Style(s.Of(s.FontSize(11), s.TextColor(colFaint)))
			})
		})

		// 折叠右侧面板时，歌词直接显示在播放按钮上方
		ui.Show(func() bool { return a.panelCollapsed.Get() }, a.compactLyrics)

		a.transport()
		a.volumeRow()
	})
}

// setPanelCollapsed folds or unfolds the right lyrics / queue panel.
func (a *App) setPanelCollapsed(collapsed bool) {
	if a.panelCollapsed.Peek() == collapsed {
		return
	}
	a.panelCollapsed.Set(collapsed)
	a.saveConfig()
}

func (a *App) compactLyricCurrent() string {
	lines := a.lyrics.Get()
	if len(lines) == 0 {
		return ""
	}
	idx := a.lyricIdx.Get()
	if idx < 0 {
		return "♪ 前奏"
	}
	if idx >= len(lines) {
		idx = len(lines) - 1
	}
	return lines[idx].Text
}

func (a *App) compactLyricNext() string {
	lines := a.lyrics.Get()
	if len(lines) == 0 {
		return ""
	}
	idx := a.lyricIdx.Get()
	if idx < 0 {
		return lines[0].Text // 前奏时预告第一句
	}
	if idx+1 < len(lines) {
		return lines[idx+1].Text
	}
	return ""
}

// compactLyrics is the folded-mode lyric strip shown right above the transport buttons.
func (a *App) compactLyrics() {
	ui.Column().Style(s.Of(
		s.Width(s.Fill), s.Padding(7, 12), s.Radius(14), s.Gap(2),
		s.Background(ov(0.05)), s.BorderWidth(1), s.BorderColor(colLine),
		s.Hover(s.Background(ov(0.075))), s.Pressed(s.Opacity(0.9)),
	)).Role(ui.RoleButton).Label("展开歌词与播放队列").Tooltip("展开右侧歌词 / 播放队列").OnClick(func() {
		a.setPanelCollapsed(false)
	}).Children(func() {
		ui.Row().Style(s.Of(rowCenter, s.Width(s.Fill), s.Gap(6))).Children(func() {
			ui.Icon(icoMic).Style(s.Of(s.Width(12), s.Height(12), s.TextColor(colFaint)))
			ui.Text("歌词").Style(s.Of(s.FontSize(10), s.FontWeight(s.Semibold), s.LetterSpacing(1.2), s.TextColor(colFaint)))
			ui.Box().Style(s.Grow(1))
			ui.Text(func() string {
				if len(a.lyrics.Get()) == 0 {
					return "展开面板导入歌词"
				}
				return "展开面板"
			}).Style(s.Of(s.FontSize(10.5), s.TextColor(colFaint)))
			ui.Icon(icoChevronRight).Style(s.Of(s.Width(12), s.Height(12), s.TextColor(colFaint)))
		})
		ui.Show(func() bool { return len(a.lyrics.Get()) > 0 }, func() {
			ui.Text(a.compactLyricCurrent).Style(s.Dynamic(func() s.Attr {
				pal := a.accent.Get()
				return s.Of(s.FontSize(17), s.FontWeight(s.Bold), s.TextColor(pal.A), s.SingleLine(true), s.Width(s.Fill), s.TextAlign(s.Center))
			}))
			ui.Text(a.compactLyricNext).Style(s.Of(s.FontSize(11.5), s.TextColor(colFaint), s.SingleLine(true), s.Width(s.Fill), s.TextAlign(s.Center)))
		}, func() {
			ui.Text("暂无歌词").Style(s.Of(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(colDim), s.Width(s.Fill), s.TextAlign(s.Center)))
			ui.Text(func() string {
				if a.currentID.Get() == "" {
					return "从曲库选择一首歌开始播放"
				}
				return "把 .lrc 文件拖进窗口，或展开面板导入"
			}).Style(s.Of(s.FontSize(11.5), s.TextColor(colFaint), s.SingleLine(true), s.Width(s.Fill), s.TextAlign(s.Center)))
		})
	})
}

func (a *App) stage() {
	var stageBox ui.Element
	ui.Box().Ref(&stageBox).Style(s.Of(s.Width(stageSize), s.Height(stageSize), s.NoShrink(true))).Draw(a.drawStage)
	ui.Effect(func() {
		_ = a.accent.Get()
		_ = a.currentID.Get()
		_ = a.tracks.Get()
		_ = a.vizKey.Get()
		stageBox.Repaint()
	})
}

func (a *App) currentCoverPeek() ui.ImageSource {
	id := a.currentID.Peek()
	for _, t := range a.all {
		if t.ID == id {
			return t.cover
		}
	}
	return nil
}

func (a *App) currentPeaks() *peaksEntry {
	id := a.currentID.Peek()
	for _, t := range a.all {
		if t.ID == id {
			return a.peaksFor(t)
		}
	}
	return nil
}

// drawStage paints the rotating vinyl record wrapped by an audio-reactive ring of
// bars driven by the track's real peak envelope and the playback position.
func (a *App) drawStage(p *ui.Painter, r ui.Rect) {
	pal := a.accent.Peek()
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	size := minf(r.W, r.H)
	now := p.Now()
	playing := a.playing.Peek()
	reduce := p.ReduceMotion()
	viz := a.vizKey.Peek()

	// K 线样式只把唱片缩小，圆心仍保持在舞台与背景光晕中心
	discCX, discCY, discR := cx, cy, size*0.30
	if viz == "kline" {
		discR = size * 0.205
	}

	// 背景光晕：始终以舞台中心（即碟片圆心）为中心
	p.FillRadialGradient(r, ui.RadialGradient{Radius: size * 0.56, Stops: []ui.GradientStop{
		{Color: pal.A.Alpha(0.26), At: 0},
		{Color: pal.A.Alpha(0), At: 1},
	}}, 0)

	// ---- 采样并平滑各方向振幅（真实峰值包络 + 播放位置） ----
	const bars = 72
	const half = bars / 2
	pk := a.currentPeaks().snapshot()
	pos := a.playPosSec()
	tsec := float64(now.UnixNano()%int64(time.Hour)) / 1e9

	for k := 0; k <= half; k++ {
		var target float64
		if playing {
			amp := 0.0
			if len(pk) > 0 {
				idx := int(pos*peaksPerSec) + k*2
				if idx >= 0 && idx < len(pk) {
					v := math.Abs(float64(pk[idx].Max))
					if m := math.Abs(float64(pk[idx].Min)); m > v {
						v = m
					}
					amp = math.Min(1, v*1.35)
				}
			} else {
				amp = 0.34 + 0.22*math.Sin(pos*5.2+float64(k)*0.55) + 0.12*math.Sin(pos*2.1+float64(k)*0.23)
			}
			target = 0.10 + amp*0.9
			if reduce {
				target = 0.4
			}
		} else {
			target = 0.075 + 0.055*math.Sin(tsec*1.15+float64(k)*0.34) + 0.03*math.Sin(tsec*0.72+float64(k)*0.86)
			if reduce {
				target = 0.14
			}
		}
		if k < len(a.vizSmooth) {
			cur := a.vizSmooth[k]
			speed := 0.42
			if target <= cur {
				speed = 0.09
			}
			cur += (target - cur) * speed
			a.vizSmooth[k] = cur
		}
	}

	a.paintViz(p, cx, cy, size, pal, tsec)

	// ---- 黑胶唱片 ----
	angle := 0.0
	if playing && !reduce {
		angle = math.Mod(float64(now.UnixNano())/1e9*20, 360) // 约 18 秒一圈
	}
	discRect := ui.Rect{X: discCX - discR, Y: discCY - discR, W: discR * 2, H: discR * 2}
	// 阴影与碟片同心（不偏移），浅色皮肤用更淡的柔光，避免看起来像另一张偏位的背景碟片
	shadowAlpha := float32(0.46)
	if !curSkin.Dark {
		shadowAlpha = 0.20
	}
	p.Shadow(discRect, discR, 0, 0, 24, 0, s.RGBA(0, 0, 0, shadowAlpha))
	p.Fill(discRect, s.Hex("#0d0e17"), discR)
	for i := 0; i < 4; i++ {
		rr := discR * (0.70 + float32(i)*0.075)
		p.Border(ui.Rect{X: discCX - rr, Y: discCY - rr, W: rr * 2, H: rr * 2}, s.RGBA(255, 255, 255, 0.055), 1, rr)
	}

	coverR := discR * 0.62
	coverRect := ui.Rect{X: discCX - coverR, Y: discCY - coverR, W: coverR * 2, H: coverR * 2}
	if src := a.currentCoverPeek(); src != nil {
		p.Transform(ui.Rotation(float32(angle)).Around(discCX, discCY), func() {
			p.Clip(coverRect, coverR, func() {
				p.Image(src, coverRect, ui.Cover)
			})
		})
	} else {
		p.Fill(coverRect, s.Hex("#181a2b"), coverR)
	}
	p.Border(ui.Rect{X: coverRect.X - 1, Y: coverRect.Y - 1, W: coverRect.W + 2, H: coverRect.H + 2}, s.RGBA(0, 0, 0, 0.55), 2.4, coverR+1)
	p.Border(ui.Rect{X: coverRect.X + 0.5, Y: coverRect.Y + 0.5, W: coverRect.W - 1, H: coverRect.H - 1}, s.RGBA(255, 255, 255, 0.10), 1, coverR)

	// 中心孔
	hr := discR * 0.085
	p.Fill(ui.Rect{X: discCX - hr, Y: discCY - hr, W: hr * 2, H: hr * 2}, s.Hex("#05060b"), hr)
	p.Border(ui.Rect{X: discCX - hr*0.72, Y: discCY - hr*0.72, W: hr * 1.44, H: hr * 1.44}, s.RGBA(255, 255, 255, 0.22), 1, hr*0.72)

	// 光盘高光：外圈黑胶纹路上随唱片转动的一道细弧光（不遮挡封面）
	if !reduce {
		p.Transform(ui.Rotation(float32(angle)+30).Around(discCX, discCY), func() {
			p.Fill(ui.Rect{X: discCX - discR*0.66, Y: discCY - discR*0.645, W: discR * 0.16, H: discR * 0.05}, s.RGBA(255, 255, 255, 0.12), discR*0.025)
		})
	}

	if playing {
		p.AnimationFrameRate(30)
	} else {
		p.RepaintAfter(70 * time.Millisecond)
	}
}

func (a *App) transport() {
	ui.Row().Style(s.Of(s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(0))).Children(func() {
		a.toggleControl(func() *ui.SVG { return icoShuffle }, func() bool { return a.shuffle.Get() }, a.toggleShuffle, "随机播放 (S)")
		a.circleControl(40, func() *ui.SVG { return icoPrev }, 18, colText, a.prev, "上一首 (P)")
		// 播放 / 暂停大按钮
		ui.Column().Style(s.Dynamic(func() s.Attr {
			pal := a.accent.Get()
			return s.Of(
				s.Width(56), s.Height(56), s.Radius(28), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
				ui.GradientFill(linearGradient(pal.A, pal.B)),
				s.Shadow(s.BoxShadow{Y: 7, Blur: 20, Color: pal.A.Alpha(0.45)}),
				s.Hover(s.Opacity(0.9)), s.Pressed(s.Scale(0.94)),
			)
		})).Role(ui.RoleButton).Label("播放或暂停").Tooltip("播放 / 暂停 (空格)").OnClick(a.togglePlay).Children(func() {
			ui.Icon(func() *ui.SVG {
				if a.playing.Get() {
					return icoPause
				}
				return icoPlay
			}).Style(s.Of(s.Width(24), s.Height(24), s.TextColor(onAccent())))
		})
		a.circleControl(40, func() *ui.SVG { return icoNext }, 18, colText, func() { a.next(true) }, "下一首 (N)")
		a.toggleControl(func() *ui.SVG {
			if a.repeat.Get() == "one" {
				return icoRepeatOne
			}
			return icoRepeat
		}, func() bool { return a.repeat.Get() != "off" }, a.cycleRepeat, "循环模式 (R)")
	})
}

func (a *App) circleControl(size float32, iconFn func() *ui.SVG, iconSize float32, iconCol s.Color, on func(), tip string) {
	ui.Column().Style(s.Of(s.Width(size), s.Height(size), s.Radius(size/2), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Hover(s.Background(ov(0.075))), s.Pressed(s.Scale(0.93)))).
		Role(ui.RoleButton).Label(tip).Tooltip(tip).OnClick(on).Children(func() {
		ui.Icon(iconFn).Style(s.Of(s.Width(iconSize), s.Height(iconSize), s.TextColor(iconCol)))
	})
}

func (a *App) toggleControl(iconFn func() *ui.SVG, activeFn func() bool, on func(), tip string) {
	ui.Column().Style(s.Dynamic(func() s.Attr {
		base := s.Of(s.Width(38), s.Height(38), s.Radius(19), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			s.Hover(s.Background(ov(0.075))), s.Pressed(s.Scale(0.92)))
		if activeFn() {
			return s.Of(base, s.Background(a.accent.Get().A.Alpha(0.17)))
		}
		return base
	})).Role(ui.RoleButton).Label(tip).Tooltip(tip).OnClick(on).Children(func() {
		ui.Icon(iconFn).Style(s.Dynamic(func() s.Attr {
			col := colDim
			if activeFn() {
				col = a.accent.Get().A
			}
			return s.Of(s.Width(18), s.Height(18), s.TextColor(col))
		}))
	})
}

func (a *App) volumeRow() {
	ui.Row().Style(s.Of(rowCenter, s.Width(s.Fill), s.Justify(s.Center), s.Gap(8), s.Padding(0, 8))).Children(func() {
		ui.Column().Style(s.Of(s.Width(30), s.Height(30), s.Radius(15), s.Align(s.Center), s.Justify(s.Center),
			s.Hover(s.Background(ov(0.075))))).Role(ui.RoleButton).Label("静音").Tooltip("静音 (M)").OnClick(a.toggleMute).Children(func() {
			ui.Icon(func() *ui.SVG {
				if a.muted.Get() || a.volume.Get() <= 0.001 {
					return icoVolumeMute
				}
				if a.volume.Get() < 0.5 {
					return icoVolumeLow
				}
				return icoVolume
			}).Style(s.Of(s.Width(16), s.Height(16), s.TextColor(colDim)))
		})
		ui.Slider(a.volume, 0, 1).Label("音量").Style(s.Width(156))
		ui.Text(func() string {
			if a.muted.Get() {
				return "静音"
			}
			return itoa(int(math.Round(a.volume.Get() * 100)))
		}).Style(s.Of(s.Width(30), s.FontSize(11), s.TextColor(colFaint), s.TextAlign(s.End)))
	})
}

/* =========================================================
 * 右侧面板：歌词 / 播放队列
 * ========================================================= */

func (a *App) rightPanel() {
	ui.Column().Style(s.Of(
		s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Radius(22), s.Padding(12, 12, 8, 12), s.Gap(6),
		s.Background(ov(0.045)), s.BorderWidth(1), s.BorderColor(colLine),
	)).Children(func() {
		ui.Row().Style(s.Of(rowCenter, s.Gap(6), s.Padding(4, 6, 0, 6))).Children(func() {
			a.panelTab("lyrics", icoMic, "歌词", "")
			a.panelTab("queue", icoQueue, "播放队列", "all")
			ui.Box().Style(s.Grow(1))
			ui.Column().Style(s.Of(s.Width(28), s.Height(28), s.Radius(14), s.Align(s.Center), s.Justify(s.Center),
				s.Hover(s.Background(ov(0.08))), s.Pressed(s.Scale(0.92)))).
				Role(ui.RoleButton).Label("折叠歌词面板").Tooltip("折叠面板，歌词显示在播放按钮上方").OnClick(func() {
				a.setPanelCollapsed(true)
			}).Children(func() {
				ui.Icon(icoChevronRight).Style(s.Of(s.Width(15), s.Height(15), s.TextColor(colFaint)))
			})
		})
		ui.Show(func() bool { return a.panel.Get() == "lyrics" }, a.lyricsPanel, a.queuePanel)
	})
}

func (a *App) panelTab(panel string, icon *ui.SVG, label, countKind string) {
	base := s.Of(rowCenter, s.Height(36), s.Padding(0, 14), s.Radius(11), s.Gap(7), s.Hover(s.Background(ov(0.055))))
	ui.Row().Style(s.Dynamic(func() s.Attr {
		if a.panel.Get() == panel {
			return s.Of(base, s.Background(ov(0.09)))
		}
		return base
	})).Role(ui.RoleButton).Label(label).OnClick(func() { a.panel.Set(panel) }).Children(func() {
		ui.Icon(icon).Style(s.Dynamic(func() s.Attr {
			col := colFaint
			if a.panel.Get() == panel {
				col = colText
			}
			return s.Of(s.Width(16), s.Height(16), s.TextColor(col))
		}))
		ui.Text(label).Style(s.Dynamic(func() s.Attr {
			col := colFaint
			if a.panel.Get() == panel {
				col = colText
			}
			return s.Of(s.FontSize(13.5), s.FontWeight(s.Semibold), s.TextColor(col))
		}))
		if countKind == "all" {
			ui.Text(func() string { return itoa(a.countAll()) }).Style(s.Of(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(colFaint), s.Background(ov(0.08)), s.Padding(1, 7), s.Radius(999)))
		}
	})
}

func lyricSliceEqual(x, y []LyricLine) bool {
	if len(x) != len(y) {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}

func (a *App) activeLyricIndex() int {
	idx := a.lyricIdx.Get()
	lines := a.lyrics.Get()
	if idx < 0 || idx >= len(lines) {
		return -1
	}
	return idx
}

func (a *App) isActiveLyric(l LyricLine) bool {
	idx := a.activeLyricIndex()
	if idx < 0 {
		return false
	}
	cur := a.lyrics.Get()[idx]
	return cur.At == l.At && cur.Text == l.Text
}

func (a *App) isPastLyric(l LyricLine) bool {
	idx := a.activeLyricIndex()
	if idx < 0 {
		return false
	}
	return l.At < a.lyrics.Get()[idx].At
}

func (a *App) seekToLyric(l LyricLine) {
	a.seekTo(l.At + 10*time.Millisecond)
	if p := a.engine(); p != nil && !p.Playing() {
		a.resume()
	}
}

func (a *App) lyricsPanel() {
	ui.Show(func() bool { return len(a.lyrics.Get()) > 0 }, func() {
		sc := ui.NewScrollState()
		ui.ScrollView().TrackScroll(sc).Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.Column().Style(s.Of(s.Padding(22, 18, 80, 22), s.Gap(6))).Children(func() {
				lines := ui.NewMemoFunc(func() []LyricLine { return a.lyrics.Get() }, lyricSliceEqual)
				ui.For(lines, func(l LyricLine) string {
					return itoa(int(l.At/time.Millisecond)) + "|" + l.Text
				}, func(l LyricLine) {
					ui.Text(l.Text).Style(
						s.Of(s.FontSize(19), s.FontWeight(s.Semibold), s.LineHeight(1.5), s.Radius(8), s.Padding(3, 6),
							s.Hover(s.Background(ov(0.04)))),
						s.Dynamic(func() s.Attr {
							pal := a.accent.Get()
							if a.isActiveLyric(l) {
								return s.Of(s.FontSize(22), s.FontWeight(s.Bold), s.TextColor(pal.A))
							}
							if a.isPastLyric(l) {
								return s.TextColor(ov(0.28))
							}
							return s.TextColor(ov(0.55))
						}),
					).Role(ui.RoleButton).Label(l.Text).OnClick(func() { a.seekToLyric(l) })
				})
			})
		})
		// 让当前歌词保持在面板上部：按行高估算滚动位置
		ui.Watch(func() int { return a.lyricIdx.Get() }, func(idx, prev int) {
			if idx < 0 {
				sc.ScrollTo(0, 0, ui.Smooth)
				return
			}
			y := float32(idx)*42 - 120
			if y < 0 {
				y = 0
			}
			sc.ScrollTo(0, y, ui.Smooth)
		})
	}, a.lyricsEmptyState)
}

func (a *App) lyricsEmptyState() {
	ui.Show(func() bool { return a.currentID.Get() != "" }, func() {
		a.emptyPanel(icoMic, "暂无歌词", "导入 .lrc 歌词文件，播放时逐行高亮", "导入 LRC 歌词", icoPlus, a.lrcDialog)
	}, func() {
		a.emptyPanel(icoMic, "选择一首歌曲", "从曲库中点选一首歌，这里会显示同步歌词。", "", nil, nil)
	})
}

func (a *App) queuePanel() {
	ui.Show(func() bool { return len(a.tracks.Get()) > 0 }, func() {
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.Column().Style(s.Of(s.Padding(8, 4, 14, 4), s.Gap(2))).Children(func() {
				items := ui.NewMemoFunc(func() []*Track { return a.tracks.Get() }, func(x, y []*Track) bool { return slices.Equal(x, y) })
				ui.For(items, func(t *Track) string { return t.ID }, func(t *Track) { a.queueRow(t) })
			})
		})
	}, func() {
		a.emptyPanel(icoQueue, "队列是空的", "导入一些音乐，它们会按顺序出现在播放队列里。", "导入音乐", icoPlus, a.importDialog)
	})
}

func (a *App) queueRow(t *Track) {
	ui.Row().Style(s.Dynamic(func() s.Attr {
		base := s.Of(rowCenter, s.Height(52), s.Padding(0, 6), s.Radius(12), s.Gap(4), s.Hover(s.Background(ov(0.055))))
		if a.currentID.Get() == t.ID {
			pal := a.accent.Get()
			return s.Of(base, s.Background(pal.A.Alpha(0.16)), s.Hover(s.Background(pal.A.Alpha(0.22))))
		}
		return base
	})).Children(func() {
		ui.Row().Style(s.Of(rowCenter, s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Gap(9))).
			Role(ui.RoleButton).Label(t.Title).OnClick(func() { a.playOrToggle(t.ID) }).Children(func() {
			ui.Column().Style(s.Of(s.Width(22), s.Height(20), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))).Children(func() {
				ui.Show(func() bool { return a.currentID.Get() == t.ID }, func() {
					var eq ui.Element
					ui.Box().Ref(&eq).Style(s.Of(s.Width(16), s.Height(14))).Draw(a.drawEqBars)
					ui.Effect(func() { a.playing.Get(); eq.Repaint() })
				}, func() {
					ui.Text(func() string { return itoa(a.trackIndex(t.ID) + 1) }).Style(s.Of(s.FontSize(11), s.TextColor(colFaint)))
				})
			})
			ui.Box().Style(s.Of(s.Width(38), s.Height(38), s.Radius(9), s.Overflow(s.Clip), s.NoShrink(true), s.Background(s.Hex(curSkin.SurfaceAlt)))).Children(func() {
				ui.Image(func() ui.ImageSource { return t.cover }).Fit(ui.Cover).Style(fullStyle)
			})
			ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
				ui.Text(t.Title).Style(s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(colText), s.SingleLine(true)))
				ui.Text(t.Artist + " · " + t.Album).Style(s.Of(s.FontSize(11), s.TextColor(colFaint), s.SingleLine(true)))
			})
			ui.Text(func() string {
				if d := t.Duration(); d > 0 {
					return formatClock(d)
				}
				return "--:--"
			}).Style(s.Of(s.FontSize(11), s.TextColor(colFaint)))
		})
		if !t.Demo {
			ui.Column().Style(s.Of(s.Width(26), s.Height(26), s.Radius(13), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Hover(s.Background(ov(0.10))))).
				Role(ui.RoleButton).Label("移除 " + t.Title).Tooltip("从曲库移除").OnClick(func() { a.removeTrack(t.ID) }).Children(func() {
				ui.Icon(icoX).Style(s.Of(s.Width(13), s.Height(13), s.TextColor(colFaint)))
			})
		}
	})
}

// drawEqBars paints the small animated equalizer used for the current track.
func (a *App) drawEqBars(p *ui.Painter, r ui.Rect) {
	playing := a.playing.Peek()
	pal := a.accent.Peek()
	now := float64(p.Now().UnixNano()%int64(time.Hour)) / 1e9
	n := 4
	gap := float32(2)
	bw := (r.W - gap*float32(n-1)) / float32(n)
	for i := 0; i < n; i++ {
		h := r.H * 0.3
		if playing {
			h = r.H * float32(0.26+0.70*math.Abs(math.Sin(now*4.8+float64(i)*1.05)))
			p.RepaintAfter(70 * time.Millisecond)
		} else {
			h = r.H * float32(0.26+0.16*float64(i%3))
		}
		x := r.X + float32(i)*(bw+gap)
		p.Fill(ui.Rect{X: x, Y: r.Y + r.H - h, W: bw, H: h}, pal.A, bw/2)
	}
}

/* =========================================================
 * 曲库列表
 * ========================================================= */

func (a *App) listView() {
	ui.Column().Style(s.Of(
		s.Grow(1), s.MinHeight(0), s.Radius(22), s.Padding(0, 0, 8, 0), s.Overflow(s.Clip),
		s.Background(ov(0.04)), s.BorderWidth(1), s.BorderColor(colLine),
	)).Children(func() {
		// 表头
		ui.Row().Style(s.Of(rowCenter, s.Height(42), s.Padding(0, 38, 0, 16), s.Gap(12), s.BorderWidth(0, 0, 1, 0), s.BorderColor(ov(0.07)))).Children(func() {
			ui.Text("#").Style(s.Of(s.Width(30), s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(colFaint), s.TextAlign(s.Center)))
			ui.Text("标题").Style(s.Of(s.Grow(1), s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(colFaint), s.LetterSpacing(0.6)))
			ui.Text("艺人").Style(s.Of(s.Width(130), s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(colFaint), s.LetterSpacing(0.6)))
			ui.Text("专辑").Style(s.Of(s.Width(140), s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(colFaint), s.LetterSpacing(0.6)))
			ui.Text("时长").Style(s.Of(s.Width(48), s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(colFaint), s.LetterSpacing(0.6)))
			ui.Box().Style(s.Width(96))
		})
		ui.Show(func() bool { return len(a.visibleTracks()) > 0 }, func() {
			ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
				ui.Column().Style(s.Of(s.Padding(8, 8, 14, 8), s.Gap(2))).Children(func() {
					shown := ui.NewMemoFunc(func() []*Track { return a.visibleTracks() }, func(x, y []*Track) bool { return slices.Equal(x, y) })
					ui.For(shown, func(t *Track) string { return t.ID }, func(t *Track) { a.trackRow(t) })
				})
			})
		}, a.listEmptyState)
	})
}

func (a *App) trackRow(t *Track) {
	ui.Row().Style(s.Dynamic(func() s.Attr {
		base := s.Of(rowCenter, s.Height(56), s.Padding(0, 12, 0, 8), s.Radius(12), s.Gap(12), s.Hover(s.Background(ov(0.055))))
		if a.currentID.Get() == t.ID {
			pal := a.accent.Get()
			return s.Of(base, s.Background(pal.A.Alpha(0.16)), s.Hover(s.Background(pal.A.Alpha(0.22))))
		}
		return base
	})).Children(func() {
		// 整块可点击区域：序号、封面标题、艺人、专辑、时长（喜欢 / 移除按钮是兄弟节点，不冒泡）
		ui.Row().Style(s.Of(rowCenter, s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Gap(12))).
			Role(ui.RoleButton).Label(t.Title).OnClick(func() { a.playOrToggle(t.ID) }).Children(func() {
			ui.Column().Style(s.Of(s.Width(30), s.Height(24), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))).Children(func() {
				ui.Show(func() bool { return a.currentID.Get() == t.ID }, func() {
					var eq ui.Element
					ui.Box().Ref(&eq).Style(s.Of(s.Width(16), s.Height(14))).Draw(a.drawEqBars)
					ui.Effect(func() { a.playing.Get(); eq.Repaint() })
				}, func() {
					ui.Text(func() string { return itoa(a.trackIndex(t.ID) + 1) }).Style(s.Of(s.FontSize(12), s.TextColor(colFaint)))
				})
			})
			ui.Row().Style(s.Of(rowCenter, s.Grow(1), s.MinWidth(0), s.Gap(11))).Children(func() {
				ui.Box().Style(s.Of(s.Width(40), s.Height(40), s.Radius(9), s.Overflow(s.Clip), s.NoShrink(true), s.Background(s.Hex(curSkin.SurfaceAlt)))).Children(func() {
					ui.Image(func() ui.ImageSource { return t.cover }).Fit(ui.Cover).Style(fullStyle)
				})
				ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
					ui.Row().Style(s.Of(rowCenter, s.Gap(7), s.MinWidth(0))).Children(func() {
						ui.Text(t.Title).Style(s.Of(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(colText), s.SingleLine(true), s.MinWidth(0), s.Grow(1)))
						if t.Demo {
							ui.Text("示例").Style(s.Of(s.FontSize(9.5), s.FontWeight(s.Semibold), s.TextColor(colDim), s.Background(ov(0.09)), s.Padding(1, 6), s.Radius(6)))
						}
					})
					ui.Text(t.Artist).Style(s.Of(s.FontSize(11.5), s.TextColor(colFaint), s.SingleLine(true)))
				})
			})
			ui.Text(t.Artist).Style(s.Of(s.Width(130), s.NoShrink(true), s.FontSize(13), s.TextColor(colDim), s.SingleLine(true)))
			ui.Text(t.Album).Style(s.Of(s.Width(140), s.NoShrink(true), s.FontSize(13), s.TextColor(colDim), s.SingleLine(true)))
			ui.Text(func() string {
				if d := t.Duration(); d > 0 {
					return formatClock(d)
				}
				return "--:--"
			}).Style(s.Of(s.Width(48), s.NoShrink(true), s.FontSize(12), s.TextColor(colFaint)))
		})
		// 喜欢 / 添加到歌曲库 / 移除（从歌曲库或曲库）
		ui.Row().Style(s.Of(rowCenter, s.Width(96), s.NoShrink(true), s.Gap(2), s.Justify(s.End))).Children(func() {
			ui.Column().Style(s.Of(s.Width(28), s.Height(28), s.Radius(14), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(ov(0.10))))).
				Role(ui.RoleButton).Label("喜欢 " + t.Title).Tooltip("喜欢 (L)").OnClick(func() { a.toggleLike(t.ID) }).Children(func() {
				ui.Icon(func() *ui.SVG {
					if t.liked.Get() {
						return icoHeartFill
					}
					return icoHeart
				}).Style(s.Dynamic(func() s.Attr {
					col := colFaint
					if t.liked.Get() {
						col = s.Hex("#ff5c88")
					}
					return s.Of(s.Width(15), s.Height(15), s.TextColor(col))
				}))
			})
			ui.Column().Style(s.Of(s.Width(28), s.Height(28), s.Radius(14), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(ov(0.10))))).
				Role(ui.RoleButton).Label("添加到歌曲库 " + t.Title).Tooltip("添加到歌曲库").OnClick(func() { a.openAddToPlaylistDialog(t.ID) }).Children(func() {
				ui.Icon(icoPlus).Style(s.Of(s.Width(15), s.Height(15), s.TextColor(colFaint)))
			})
			ui.Show(func() bool { return a.isPlaylistView() }, func() {
				ui.Column().Style(s.Of(s.Width(28), s.Height(28), s.Radius(14), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(ov(0.10))))).
					Role(ui.RoleButton).Label("从歌曲库移除 " + t.Title).Tooltip("从歌曲库移除").OnClick(func() {
					if pl := a.currentPlaylistPeek(); pl != nil {
						a.removeTrackFromPlaylist(pl.ID, t.ID)
					}
				}).Children(func() {
					ui.Icon(icoX).Style(s.Of(s.Width(14), s.Height(14), s.TextColor(colFaint)))
				})
			}, func() {
				if !t.Demo {
					ui.Column().Style(s.Of(s.Width(28), s.Height(28), s.Radius(14), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(ov(0.10))))).
						Role(ui.RoleButton).Label("移除 " + t.Title).Tooltip("从曲库移除").OnClick(func() { a.removeTrack(t.ID) }).Children(func() {
						ui.Icon(icoTrash).Style(s.Of(s.Width(15), s.Height(15), s.TextColor(colFaint)))
					})
				}
			})
		})
	})
}

func (a *App) listEmptyState() {
	ui.Show(func() bool { return strings.TrimSpace(a.query.Get()) != "" }, func() {
		a.emptyPanel(icoSearch, "没有找到相关歌曲", "换一个关键词试试，或清空搜索框查看全部歌曲。", "清空搜索", icoX, func() {
			a.query.Set("")
		})
	}, func() {
		ui.Show(func() bool { return a.view.Get() == "liked" }, func() {
			a.emptyPanel(icoHeart, "还没有喜欢的歌曲", "点击歌曲旁的爱心，把常听的歌收藏到这里。", "去全部歌曲看看", icoMusic, func() {
				a.view.Set("all")
			})
		}, func() {
			ui.Show(func() bool { return a.isPlaylistView() }, func() {
				a.emptyPanel(icoLibrary, "这个歌曲库还是空的", "点击「添加音乐」挑选歌曲；也可以在「全部歌曲」里点歌曲右侧的 + 加入。", "添加音乐", icoPlus, func() {
					if pl := a.currentPlaylistPeek(); pl != nil {
						a.openAddSongsDialog(pl.ID)
					}
				})
			}, func() {
				a.emptyPanel(icoMusic, "曲库还是空的", "导入本地音乐文件，或把歌曲、整个文件夹直接拖进窗口。", "导入音乐", icoPlus, a.importDialog)
			})
		})
	})
}

func (a *App) playOrToggle(id string) {
	if a.currentID.Peek() == id {
		a.togglePlay()
		return
	}
	a.selectTrack(id, true)
}

func (a *App) trackIndex(id string) int {
	for i, t := range a.all {
		if t.ID == id {
			return i
		}
	}
	return 0
}

/* =========================================================
 * 空状态与通用小按钮
 * ========================================================= */

func (a *App) emptyPanel(icon *ui.SVG, title, desc, btnLabel string, btnIcon *ui.SVG, onBtn func()) {
	ui.Column().Style(s.Of(s.Grow(1), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Padding(26, 20))).Children(func() {
		ui.Column().Style(s.Of(s.Width(82), s.Height(82), s.Radius(41), s.Align(s.Center), s.Justify(s.Center),
			s.BorderWidth(1), s.BorderColor(ov(0.10)),
			s.Dynamic(func() s.Attr {
				pal := a.accent.Get()
				return ui.GradientFill(ui.RadialGradient{Stops: []ui.GradientStop{
					{Color: pal.A.Alpha(0.42), At: 0},
					{Color: ov(0.04), At: 1},
				}})
			}))).Children(func() {
			ui.Icon(icon).Style(s.Of(s.Width(32), s.Height(32), s.TextColor(colText)))
		})
		ui.Text(title).Style(s.Of(s.FontSize(17), s.FontWeight(s.Bold), s.TextColor(colText), s.Padding(8, 0, 0, 0)))
		ui.Text(desc).Style(s.Of(s.FontSize(12.5), s.TextColor(colFaint), s.MaxWidth(330), s.TextAlign(s.Center), s.LineHeight(1.6)))
		if btnLabel != "" && onBtn != nil {
			ui.Row().Style(s.Of(rowCenter, s.Gap(7), s.Height(36), s.Padding(0, 16), s.Radius(18), s.Background(ov(0.08)),
				s.BorderWidth(1), s.BorderColor(ov(0.16)), s.Hover(s.Background(ov(0.14))), s.Pressed(s.Opacity(0.85)), s.Margin(8, 0, 0, 0))).
				Role(ui.RoleButton).Label(btnLabel).OnClick(onBtn).Children(func() {
				if btnIcon != nil {
					ui.Icon(btnIcon).Style(s.Of(s.Width(15), s.Height(15), s.TextColor(colText)))
				}
				ui.Text(btnLabel).Style(s.Of(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(colText)))
			})
		}
	})
}
