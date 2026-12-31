package main

import (
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

/* =========================================================
 * 颜色与通用样式
 * ========================================================= */

var (
	fullStyle = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	rowCenter = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
)

func linearGradient(a, b s.Color) ui.LinearGradient {
	return ui.LinearGradient{Angle: 135, Oklab: true, Stops: []ui.GradientStop{{Color: a, At: 0}, {Color: b, At: 1}}}
}

func minf(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func clamp01f(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

/* =========================================================
 * 根视图：侧栏 + 主区域 + 拖放遮罩
 * ========================================================= */

func (a *App) rootView() {
	c := ui.Current()
	a.ctx = c
	a.refreshTheme()

	a.installWatchers()
	a.shortcuts()

	// 皮肤变化时整块重建界面（颜色为构建期静态样式）；对话框单独挂在根上。
	ui.DynamicOn(a.skinKey.Get, func(key string) {
		setSkinGlobals(skinByKey(key))
		a.chrome()
	})
	ui.DialogFor(a.dialog, func(mode string, panel ui.Element) {
		a.dialogBody(mode, panel)
	})
}

// installWatchers wires side effects that must exist once for the window's life.
func (a *App) installWatchers() {
	// 进度条：按住 / 拖动期间不跳转，松手且数值稳定后按最终位置跳转一次；
	// 键盘方向键等非拖动修改则立即按阈值跳转。
	ui.Watch(a.seek.Get, func(v, prev float64) {
		if a.seekDrag.Load() {
			a.seekGen.Add(1)
			return
		}
		if a.engine() != nil {
			a.seekToFractionIfFar(v)
		}
	})
	// 音量：滑块或快捷键修改后立即作用于引擎并持久化
	ui.Watch(a.volume.Get, func(v, prev float64) {
		a.applyVolumeNow()
		a.saveConfig()
	})
	// 搜索：在「正在播放」页输入搜索词时自动切到全部歌曲
	ui.Watch(a.query.Get, func(q, prev string) {
		if strings.TrimSpace(q) != "" && a.view.Peek() == "now" {
			a.view.Set("all")
		}
	})
}

// chrome builds the whole window body (sidebar + main area + drop overlay).
func (a *App) chrome() {
	ui.Row().Style(s.Of(fullStyle, s.Direction(s.Horizontal), s.Background(colBg))).
		OnFileDragOver(func(over bool) { a.dragOver.Set(over) }).
		OnFileDrop(a.handleDroppedFiles).
		Children(func() {
			a.sidebar()
			a.mainArea()
			ui.Show(a.dragOver, a.dropOverlay)
		})
}

func (a *App) shortcuts() {
	ui.Shortcut(0, ui.KeySpace, func() { a.togglePlay() })
	ui.Shortcut(0, ui.KeyLeft, func() { a.seekBy(-5 * time.Second) })
	ui.Shortcut(0, ui.KeyRight, func() { a.seekBy(5 * time.Second) })
	ui.Shortcut(0, ui.KeyUp, func() { a.nudgeVolume(0.05) })
	ui.Shortcut(0, ui.KeyDown, func() { a.nudgeVolume(-0.05) })
	ui.Shortcut(0, ui.KeyM, a.toggleMute)
	ui.Shortcut(0, ui.KeyS, a.toggleShuffle)
	ui.Shortcut(0, ui.KeyR, a.cycleRepeat)
	ui.Shortcut(0, ui.KeyL, func() {
		if id := a.currentID.Peek(); id != "" {
			a.toggleLike(id)
		}
	})
	ui.Shortcut(0, ui.KeyN, func() { a.next(true) })
	ui.Shortcut(0, ui.KeyP, a.prev)
	ui.Shortcut(ui.Cmd, ui.KeyF, func() { a.searchEl.Focus() })
	ui.Shortcut(0, ui.KeyEscape, func() {
		if a.view.Peek() != "now" {
			a.view.Set("now")
		}
	})
}

func (a *App) dropOverlay() {
	ui.Box().Style(s.Of(
		s.Position(s.Absolute), s.Top(0), s.Left(0), fullStyle,
		s.Background(curSkin.DropBackdrop), s.Align(s.Center), s.Justify(s.Center),
	)).Children(func() {
		ui.Column().Style(s.Dynamic(func() s.Attr {
			pal := a.accent.Get()
			return s.Of(
				s.Width(470), s.Padding(38, 34), s.Radius(26), s.Align(s.Center), s.Gap(10),
				s.Background(curSkin.DropCard),
				s.BorderWidth(1.5), s.BorderColor(pal.A.Alpha(0.7)), s.BorderStyle(s.Dashed),
			)
		})).Children(func() {
			ui.Column().Style(s.Of(s.Width(60), s.Height(60), s.Radius(30), s.Align(s.Center), s.Justify(s.Center),
				s.Dynamic(func() s.Attr {
					pal := a.accent.Get()
					return ui.GradientFill(linearGradient(pal.A, pal.B))
				}))).Children(func() {
				ui.Icon(icoPlus).Style(s.Of(s.Width(28), s.Height(28), s.TextColor(onAccent())))
			})
			ui.Text("松开鼠标，导入音乐").Style(s.Of(s.FontSize(20), s.FontWeight(s.Bold), s.TextColor(colText), s.Padding(8, 0, 0, 0)))
			ui.Text("支持 MP3 / FLAC / WAV / M4A / OGG 与同名 .lrc 歌词，也可以拖入整个文件夹").Style(s.Of(s.FontSize(12.5), s.TextColor(colDim), s.TextAlign(s.Center)))
		})
	})
}

/* =========================================================
 * 侧边栏
 * ========================================================= */

func (a *App) sidebar() {
	ui.Column().Style(s.Of(
		s.Width(232), s.NoShrink(true), s.Height(s.Fill),
		s.Padding(20, 16, 12, 16), s.Gap(13),
		s.Background(colSide), s.BorderWidth(0, 1, 0, 0), s.BorderColor(colLine),
	)).Children(func() {
		// 品牌
		ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(10), s.Padding(0, 4))).Children(func() {
			var mark ui.Element
			ui.Box().Ref(&mark).Style(s.Of(s.Width(40), s.Height(40))).Draw(a.drawBrandMark)
			ui.Effect(func() { a.accent.Get(); mark.Repaint() })
			ui.Column().Style(s.Of(s.Gap(1))).Children(func() {
				ui.Text(appName).Style(s.Of(s.FontSize(21), s.FontWeight(s.Bold), s.TextColor(colText)))
				ui.Text("HUANIU MUSIC").Style(s.Of(s.FontSize(8.5), s.FontWeight(s.Semibold), s.LetterSpacing(2.0), s.TextColor(colFaint)))
			})
		})

		// 导航
		ui.Column().Style(s.Of(s.Gap(3), s.Padding(6, 0, 4, 0))).Children(func() {
			a.navItem("now", icoDisc, "正在播放", "")
			a.navItem("all", icoMusic, "全部歌曲", "all")
			a.navItem("liked", icoHeart, "我的收藏", "liked")
		})

		// 我的歌曲库
		a.sidebarPlaylists()

		// 导入区
		ui.Column().Style(s.Of(s.Gap(5), s.Padding(4, 0, 0, 0))).Children(func() {
			ui.Text("本地曲库").Style(s.Of(s.FontSize(10.5), s.FontWeight(s.Semibold), s.LetterSpacing(1.8), s.TextColor(colFaint), s.Padding(0, 6, 4, 6)))
			a.importCard()
			a.importFolderRow()
			ui.Text("也可以把歌曲或文件夹直接拖进窗口").Style(s.Of(s.FontSize(11), s.TextColor(colFaint), s.Padding(0, 6)))
			ui.Show(func() bool { return a.scanNote.Get() != "" }, func() {
				ui.Text(a.scanNote).Style(s.Of(s.FontSize(11), s.TextColor(colFaint)))
			})
		})

		ui.Box().Style(s.Of(s.Grow(1), s.MinHeight(6)))
		a.miniPlayer()
		ui.Text("空格 播放/暂停 · ← → 快退/快进 5 秒").Style(s.Of(s.FontSize(10.5), s.TextColor(colFaint), s.Width(s.Fill), s.TextAlign(s.Center)))
	})
}

func (a *App) drawBrandMark(p *ui.Painter, r ui.Rect) {
	pal := a.accent.Peek()
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	rad := minf(r.W, r.H) / 2
	p.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}, s.Hex("#0a0b12"), rad)
	p.Border(ui.Rect{X: cx - rad + 1.4, Y: cy - rad + 1.4, W: rad*2 - 2.8, H: rad*2 - 2.8}, pal.A, 2.4, rad-1.4)
	p.Border(ui.Rect{X: cx - rad*0.8, Y: cy - rad*0.8, W: rad * 1.6, H: rad * 1.6}, s.RGBA(255, 255, 255, 0.14), 1, rad*0.8)
	p.Border(ui.Rect{X: cx - rad*0.63, Y: cy - rad*0.63, W: rad * 1.26, H: rad * 1.26}, s.RGBA(255, 255, 255, 0.08), 1, rad*0.63)
	lr := rad * 0.44
	p.FillGradient(ui.Rect{X: cx - lr, Y: cy - lr, W: lr * 2, H: lr * 2}, linearGradient(pal.A, pal.B), lr)
	hr := rad * 0.12
	p.Fill(ui.Rect{X: cx - hr, Y: cy - hr, W: hr * 2, H: hr * 2}, s.Hex("#0a0b12"), hr)
}

func (a *App) navItem(view string, icon *ui.SVG, label, countKind string) {
	base := s.Of(rowCenter, s.Height(42), s.Padding(0, 12), s.Radius(12), s.Gap(10), s.Hover(s.Background(ov(0.05))))
	ui.Row().Style(s.Dynamic(func() s.Attr {
		if a.view.Get() == view {
			pal := a.accent.Get()
			return s.Of(base, s.Background(pal.A.Alpha(0.18)), s.Hover(s.Background(pal.A.Alpha(0.25))))
		}
		return base
	})).Role(ui.RoleButton).Label(label).OnClick(func() { a.setView(view) }).Children(func() {
		ui.Icon(icon).Style(s.Dynamic(func() s.Attr {
			col := colFaint
			if a.view.Get() == view {
				col = colText
			}
			return s.Of(s.Width(18), s.Height(18), s.TextColor(col))
		}))
		ui.Text(label).Style(s.Dynamic(func() s.Attr {
			col := colDim
			fw := s.Medium
			if a.view.Get() == view {
				col = colText
				fw = s.Semibold
			}
			return s.Of(s.Grow(1), s.SingleLine(true), s.FontSize(14), s.FontWeight(fw), s.TextColor(col))
		}))
		switch countKind {
		case "all":
			ui.Text(func() string { return itoa(a.countAll()) }).Style(navCountStyle())
		case "liked":
			ui.Text(func() string { return itoa(a.countLiked()) }).Style(navCountStyle())
		default:
			var bars ui.Element
			ui.Box().Ref(&bars).Style(s.Of(s.Width(18), s.Height(15))).Draw(a.drawMiniBars)
			ui.Effect(func() { a.playing.Get(); bars.Repaint() })
		}
	})
}

func navCountStyle() s.Attr {
	return s.Of(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colFaint), s.Background(ov(0.07)), s.Padding(2, 7), s.Radius(999))
}

func (a *App) sidebarPlaylists() {
	ui.Column().Style(s.Of(s.Gap(3), s.Padding(2, 0, 0, 0))).Children(func() {
		ui.Row().Style(s.Of(rowCenter, s.Padding(0, 6, 0, 2), s.Gap(6))).Children(func() {
			ui.Text("我的歌曲库").Style(s.Of(s.Grow(1), s.FontSize(10.5), s.FontWeight(s.Semibold), s.LetterSpacing(1.8), s.TextColor(colFaint)))
			ui.Column().Style(s.Of(s.Width(24), s.Height(24), s.Radius(12), s.Align(s.Center), s.Justify(s.Center),
				s.Hover(s.Background(ov(0.09))), s.Pressed(s.Scale(0.92)))).
				Role(ui.RoleButton).Label("新建歌曲库").Tooltip("新建歌曲库").OnClick(a.openNewPlaylistDialog).Children(func() {
				ui.Icon(icoPlus).Style(s.Of(s.Width(14), s.Height(14), s.TextColor(colDim)))
			})
		})
		ui.Show(func() bool { return len(a.pls.Get()) > 0 }, func() {
			ui.ScrollView().Style(s.Of(s.MaxHeight(120))).Children(func() {
				ui.Column().Style(s.Of(s.Gap(2))).Children(func() {
					pls := ui.NewMemoFunc(func() []*Playlist { return a.pls.Get() }, slicesEqualPtrs)
					ui.For(pls, func(pl *Playlist) string { return pl.ID }, func(pl *Playlist) { a.playlistItem(pl) })
				})
			})
		}, func() {
			ui.Text("点 + 新建歌曲库，把喜欢的歌收进来").Style(s.Of(s.FontSize(11), s.TextColor(colFaint), s.Padding(0, 6)))
		})
	})
}

func (a *App) playlistItem(pl *Playlist) {
	viewID := "pl:" + pl.ID
	base := s.Of(rowCenter, s.Height(38), s.Padding(0, 10), s.Radius(10), s.Gap(9), s.Hover(s.Background(ov(0.055))))
	ui.Row().Style(s.Dynamic(func() s.Attr {
		if a.view.Get() == viewID {
			pal := a.accent.Get()
			return s.Of(base, s.Background(pal.A.Alpha(0.18)), s.Hover(s.Background(pal.A.Alpha(0.25))))
		}
		return base
	})).Role(ui.RoleButton).Label("歌曲库 " + pl.Name).Tooltip(pl.Name).OnClick(func() { a.setView(viewID) }).Children(func() {
		ui.Icon(icoLibrary).Style(s.Dynamic(func() s.Attr {
			col := colFaint
			if a.view.Get() == viewID {
				col = colText
			}
			return s.Of(s.Width(16), s.Height(16), s.TextColor(col))
		}))
		ui.Text(func() string { return pl.Name }).Style(s.Dynamic(func() s.Attr {
			col := colDim
			fw := s.Medium
			if a.view.Get() == viewID {
				col = colText
				fw = s.Semibold
			}
			return s.Of(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(13.5), s.FontWeight(fw), s.TextColor(col))
		}))
		ui.Text(func() string { return itoa(a.playlistCount(pl.ID)) }).Style(navCountStyle())
	})
}

// drawMiniBars paints a tiny equalizer: animated while playing, static otherwise.
func (a *App) drawMiniBars(p *ui.Painter, r ui.Rect) {
	playing := a.playing.Peek()
	pal := a.accent.Peek()
	now := float64(p.Now().UnixNano()%int64(time.Hour)) / 1e9
	n := 4
	gap := float32(2)
	bw := (r.W - gap*float32(n-1)) / float32(n)
	for i := 0; i < n; i++ {
		h := r.H * 0.3
		if playing {
			h = r.H * float32(0.28+0.68*math.Abs(math.Sin(now*4.6+float64(i)*1.15)))
			p.RepaintAfter(70 * time.Millisecond)
		} else {
			h = r.H * float32(0.24+0.16*float64(i%3))
		}
		x := r.X + float32(i)*(bw+gap)
		p.Fill(ui.Rect{X: x, Y: r.Y + r.H - h, W: bw, H: h}, pal.A, bw/2)
	}
}

func (a *App) importCard() {
	ui.Row().Style(s.Dynamic(func() s.Attr {
		pal := a.accent.Get()
		return s.Of(rowCenter, s.Gap(10), s.Padding(11), s.Radius(15),
			s.BorderWidth(1), s.BorderStyle(s.Dashed), s.BorderColor(pal.A.Alpha(0.5)),
			s.Background(pal.A.Alpha(0.16)), s.Hover(s.Background(pal.A.Alpha(0.25))), s.Pressed(s.Opacity(0.85)))
	})).Role(ui.RoleButton).Label("导入音乐").Tooltip("导入音乐文件").OnClick(a.importDialog).Children(func() {
		ui.Column().Style(s.Of(s.Width(34), s.Height(34), s.Radius(10), s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				pal := a.accent.Get()
				return ui.GradientFill(linearGradient(pal.A, pal.B))
			}))).Children(func() {
			ui.Icon(icoPlus).Style(s.Of(s.Width(19), s.Height(19), s.TextColor(onAccent())))
		})
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
			ui.Text("导入音乐").Style(s.Of(s.FontSize(13.5), s.FontWeight(s.Semibold), s.TextColor(colText)))
			ui.Text("MP3 · FLAC · WAV · LRC").Style(s.Of(s.FontSize(10), s.TextColor(colFaint), s.SingleLine(true)))
		})
	})
}

func (a *App) importFolderRow() {
	ui.Row().Style(s.Of(rowCenter, s.Height(36), s.Gap(8), s.Padding(0, 10), s.Radius(10), s.Hover(s.Background(ov(0.06))))).
		Role(ui.RoleButton).Label("导入整个文件夹").Tooltip("导入整个文件夹").OnClick(a.importFolderDialog).Children(func() {
		ui.Icon(icoFolderPlus).Style(s.Of(s.Width(16), s.Height(16), s.TextColor(colDim)))
		ui.Text("导入整个文件夹").Style(s.Of(s.FontSize(12.5), s.TextColor(colDim)))
	})
}

func (a *App) importFolderDialog() {
	go func() {
		files, err := dialogOpenFolder(a.win)
		if err != nil || len(files) == 0 {
			return
		}
		a.win.Update(func() { a.importPaths(files) })
	}()
}

func (a *App) miniPlayer() {
	ui.Show(func() bool { return a.currentID.Get() != "" && a.current() != nil }, func() {
		ui.Row().Style(s.Of(rowCenter, s.Gap(8), s.Padding(9), s.Radius(14), s.Background(ov(0.055)), s.BorderWidth(1), s.BorderColor(colLine))).Children(func() {
			ui.Row().Style(s.Of(rowCenter, s.Grow(1), s.MinWidth(0), s.Gap(9))).Role(ui.RoleButton).Label("回到正在播放").OnClick(func() { a.setView("now") }).Children(func() {
				ui.Box().Style(s.Of(s.Width(38), s.Height(38), s.Radius(9), s.Overflow(s.Clip), s.NoShrink(true), s.Background(s.Hex(curSkin.SurfaceAlt)))).Children(func() {
					ui.Image(a.currentCover).Fit(ui.Cover).Style(fullStyle)
				})
				ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
					ui.Text(a.currentTitleText).Style(s.Of(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(colText), s.SingleLine(true)))
					ui.Text(func() string {
						if t := a.current(); t != nil {
							return t.Artist
						}
						return ""
					}).Style(s.Of(s.FontSize(11), s.TextColor(colFaint), s.SingleLine(true)))
				})
			})
			ui.Column().Style(s.Of(s.Width(30), s.Height(30), s.Radius(15), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Background(ov(0.10)), s.Hover(s.Background(ov(0.18))))).
				Role(ui.RoleButton).Label("播放或暂停").Tooltip("播放 / 暂停").OnClick(a.togglePlay).Children(func() {
				ui.Icon(func() *ui.SVG {
					if a.playing.Get() {
						return icoPause
					}
					return icoPlay
				}).Style(s.Of(s.Width(14), s.Height(14), s.TextColor(colText)))
			})
		})
	})
}

/* =========================================================
 * 主区域与顶栏
 * ========================================================= */

func (a *App) mainArea() {
	ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Padding(16, 24, 18, 24), s.Gap(12))).Children(func() {
		a.topbar()
		ui.Show(func() bool { return a.view.Get() == "now" }, a.nowView, a.listView)
	})
}

func (a *App) topbar() {
	ui.Row().Style(s.Of(rowCenter, s.Height(48), s.Gap(10))).Children(func() {
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(3))).Children(func() {
			ui.Text(a.viewTitleText).Style(s.Of(s.FontSize(22), s.FontWeight(s.Bold), s.TextColor(colText), s.SingleLine(true)))
			ui.Text(a.viewSubText).Style(s.Of(s.FontSize(12), s.TextColor(colFaint), s.SingleLine(true)))
		})
		ui.Show(func() bool { return a.isPlaylistView() }, func() {
			ui.Row().Style(s.Of(rowCenter, s.Gap(6), s.NoShrink(true))).Children(func() {
				a.topButton(icoPlus, "添加音乐", "添加音乐", true, func() {
					if pl := a.currentPlaylistPeek(); pl != nil {
						a.openAddSongsDialog(pl.ID)
					}
				})
				a.topButton(icoPencil, "重命名歌曲库", "", false, a.openRenamePlaylistDialog)
				a.topButton(icoTrash, "删除歌曲库", "", false, a.openDeletePlaylistDialog)
			})
		})
		ui.Show(func() bool { return a.view.Get() == "now" && a.panelCollapsed.Get() }, func() {
			a.topButton(icoPanel, "展开歌词面板", "展开歌词", true, func() { a.setPanelCollapsed(false) })
		})
		a.topButton(icoPalette, "外观与皮肤", "外观", true, func() { a.dialog.Set("appearance") })
		ui.SearchField(a.query).Placeholder("搜索歌曲、艺人或专辑").Label("搜索").Ref(&a.searchEl).Style(s.Of(s.Width(260), s.NoShrink(true)))
	})
}

func (a *App) topButton(icon *ui.SVG, label, text string, showText bool, on func()) {
	base := s.Of(rowCenter, s.Height(34), s.Radius(10), s.Gap(6), s.NoShrink(true),
		s.Background(ov(0.055)), s.BorderWidth(1), s.BorderColor(colLine),
		s.Hover(s.Background(ov(0.10))), s.Pressed(s.Opacity(0.85)))
	if showText {
		base = s.Of(base, s.Padding(0, 11))
	} else {
		base = s.Of(base, s.Width(34), s.Padding(0), s.Justify(s.Center))
	}
	ui.Row().Style(base).Role(ui.RoleButton).Label(label).Tooltip(label).OnClick(on).Children(func() {
		ui.Icon(icon).Style(s.Of(s.Width(15), s.Height(15), s.TextColor(colDim)))
		if showText {
			ui.Text(text).Style(s.Of(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(colDim)))
		}
	})
}
