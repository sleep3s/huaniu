package main

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

/* =========================================================
 * 对话框：新建 / 重命名 / 删除歌曲库、添加到歌曲库、选歌、外观
 * ========================================================= */

func dialogTitleStyle() s.Attr {
	return s.Of(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
}

func dialogDescStyle() s.Attr {
	return s.Of(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.5))
}

func dialogFooterStyle() s.Attr {
	return s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.End), s.Gap(8), s.Width(s.Fill))
}

func (a *App) dialogBody(mode string, panel ui.Element) {
	switch {
	case mode == "newpl":
		a.dialogPlaylistName(panel, false, "")
	case strings.HasPrefix(mode, "rename:"):
		a.dialogPlaylistName(panel, true, strings.TrimPrefix(mode, "rename:"))
	case strings.HasPrefix(mode, "delpl:"):
		a.dialogDeletePlaylist(panel, strings.TrimPrefix(mode, "delpl:"))
	case strings.HasPrefix(mode, "addtrack:"):
		a.dialogAddTrack(panel, strings.TrimPrefix(mode, "addtrack:"))
	case strings.HasPrefix(mode, "addsongs:"):
		a.dialogAddSongs(panel, strings.TrimPrefix(mode, "addsongs:"))
	case mode == "appearance":
		a.dialogAppearance(panel)
	}
}

/* ---------------- 新建 / 重命名歌曲库 ---------------- */

func (a *App) dialogPlaylistName(panel ui.Element, renaming bool, plID string) {
	panel.Style(s.Width(420))
	title := "新建歌曲库"
	desc := "给歌曲库起个名字，创建后可以把喜欢的歌一首首加进来。"
	confirm := "创建"
	if renaming {
		title = "重命名歌曲库"
		desc = "换一个更容易记住的名字，里面的歌曲不会变动。"
		confirm = "保存"
	}
	ui.Text(title).Style(dialogTitleStyle())
	ui.Text(desc).Style(dialogDescStyle())
	ui.TextInput(a.plName).Placeholder("例如：通勤路上、深夜循环").
		MaxLength(24).OnSubmit(a.submitPlaylistDialog).Label("歌曲库名称").Style(s.Width(s.Fill))
	ui.Row().Style(dialogFooterStyle()).Children(func() {
		ui.Button("取消").OnClick(func() { a.dialog.Set("") })
		ui.PrimaryButton(confirm).OnClick(a.submitPlaylistDialog)
	})
}

func (a *App) submitPlaylistDialog() {
	mode := a.dialog.Peek()
	switch {
	case mode == "newpl":
		pl, errMsg := a.createPlaylist(a.plName.Peek())
		if errMsg != "" {
			a.toast(errMsg)
			return
		}
		a.dialog.Set("")
		a.view.Set("pl:" + pl.ID)
		a.toast("已创建歌曲库《" + pl.Name + "》")
	case strings.HasPrefix(mode, "rename:"):
		id := strings.TrimPrefix(mode, "rename:")
		if errMsg := a.renamePlaylist(id, a.plName.Peek()); errMsg != "" {
			a.toast(errMsg)
			return
		}
		a.dialog.Set("")
		if pl := a.playlistByIDPeek(id); pl != nil {
			a.toast("已重命名为《" + pl.Name + "》")
		}
	}
}

/* ---------------- 删除歌曲库确认 ---------------- */

func (a *App) dialogDeletePlaylist(panel ui.Element, plID string) {
	pl := a.playlistByIDPeek(plID)
	name := "歌曲库"
	if pl != nil {
		name = pl.Name
	}
	panel.Style(s.Width(420))
	ui.Text("删除歌曲库？").Style(dialogTitleStyle())
	ui.Text("《" + name + "》将从「我的歌曲库」中移除，里面的歌曲和磁盘上的文件都不会被删除。").Style(dialogDescStyle())
	ui.Row().Style(dialogFooterStyle()).Children(func() {
		ui.Button("取消").OnClick(func() { a.dialog.Set("") })
		ui.Button("删除歌曲库").OnClick(func() {
			a.dialog.Set("")
			a.deletePlaylist(plID)
		})
	})
}

/* ---------------- 添加到歌曲库（从单首歌曲发起） ---------------- */

func (a *App) dialogAddTrack(panel ui.Element, trackID string) {
	t := a.trackByID(trackID)
	if t == nil {
		// 歌曲已经不在曲库：不在这里写信号（视图构建期间不能写），只给出提示和关闭按钮。
		panel.Style(s.Width(420))
		ui.Text("歌曲已不在曲库中").Style(dialogTitleStyle())
		ui.Text("这首歌可能已被移除，关闭这个窗口即可。").Style(dialogDescStyle())
		ui.Row().Style(dialogFooterStyle()).Children(func() {
			ui.Button("关闭").OnClick(func() { a.dialog.Set("") })
		})
		return
	}
	panel.Style(s.Width(460))
	ui.Text("添加到歌曲库").Style(dialogTitleStyle())
	ui.Text("《" + t.Title + "》 · " + t.Artist).Style(dialogDescStyle())
	ui.Row().Style(s.Of(s.Height(1), s.Width(s.Fill), s.Background(s.Palette.Border))).Children(func() {})

	ui.Show(func() bool { return len(a.pls.Get()) > 0 }, func() {
		ui.ScrollView().Style(s.Of(s.MaxHeight(250), s.Width(s.Fill))).Children(func() {
			ui.Column().Style(s.Of(s.Gap(4), s.Width(s.Fill))).Children(func() {
				rows := ui.NewMemoFunc(func() []playlistMenuPick { return a.playlistPicksForTrack(trackID) },
					func(x, y []playlistMenuPick) bool { return slices.Equal(x, y) })
				ui.For(rows, func(r playlistMenuPick) string { return r.ID }, func(r playlistMenuPick) {
					a.playlistPickRow(r, trackID)
				})
			})
		})
	}, func() {
		ui.Text("还没有歌曲库，在下面新建一个并加入这首歌。").Style(s.Of(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted)))
	})

	// 快速新建并加入
	ui.Row().Style(s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill))).Children(func() {
		ui.TextInput(a.quickNew).Placeholder("新建歌曲库名称").MaxLength(24).
			OnSubmit(func() { a.quickCreatePlaylistForTrack(trackID) }).Label("新建歌曲库").Style(s.Grow(1))
		ui.Button("新建并加入").OnClick(func() { a.quickCreatePlaylistForTrack(trackID) })
	})
	ui.Row().Style(dialogFooterStyle()).Children(func() {
		ui.PrimaryButton("完成").OnClick(func() { a.dialog.Set("") })
	})
}

func (a *App) playlistPickRow(r playlistMenuPick, trackID string) {
	base := s.Of(rowCenter, s.Height(46), s.Padding(0, 12), s.Radius(10), s.Gap(10), s.Width(s.Fill),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)))
	if r.Has {
		base = s.Of(base, s.BorderColor(s.Palette.Accent))
	}
	label := "加入 " + r.Name
	if r.Has {
		label = "已加入 " + r.Name
	}
	ui.Row().Style(base).Role(ui.RoleButton).Label(label).OnClick(func() {
		a.togglePlaylistTrack(r.ID, trackID)
	}).Children(func() {
		ui.Column().Style(s.Dynamic(func() s.Attr {
			circle := s.Of(s.Width(22), s.Height(22), s.Radius(11), s.Align(s.Center), s.Justify(s.Center),
				s.BorderWidth(1.5), s.BorderColor(s.Palette.BorderStrong))
			if r.Has {
				circle = s.Of(circle, s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent))
			}
			return circle
		})).Children(func() {
			if r.Has {
				ui.Icon(icoCheck).Style(s.Of(s.Width(13), s.Height(13), s.TextColor(s.Palette.AccentText)))
			}
		})
		ui.Text(r.Name).Style(s.Of(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(13.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text)))
		ui.Text(itoa(r.Count) + " 首").Style(s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted)))
		if r.Has {
			ui.Text("已加入").Style(s.Of(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent)))
		} else {
			ui.Text("加入").Style(s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted)))
		}
	})
}

func (a *App) quickCreatePlaylistForTrack(trackID string) {
	pl, errMsg := a.createPlaylist(a.quickNew.Peek(), trackID)
	if errMsg != "" {
		a.toast(errMsg)
		return
	}
	a.quickNew.Set("")
	a.toast("已创建《" + pl.Name + "》并加入 1 首歌曲")
}

/* ---------------- 添加音乐（从歌曲库发起，挑选曲库歌曲） ---------------- */

func (a *App) dialogAddSongs(panel ui.Element, plID string) {
	panel.Style(s.Width(480))
	ui.Text(func() string {
		name := "歌曲库"
		if pl := a.playlistByID(plID); pl != nil {
			name = pl.Name
		}
		return "添加音乐到《" + name + "》"
	}).Style(dialogTitleStyle())
	ui.Text("点击歌曲即可加入或移出这个歌曲库。").Style(dialogDescStyle())
	ui.Row().Style(s.Of(s.Height(1), s.Width(s.Fill), s.Background(s.Palette.Border))).Children(func() {})

	ui.Show(func() bool { return len(a.tracks.Get()) > 0 }, func() {
		ui.ScrollView().Style(s.Of(s.MaxHeight(300), s.Width(s.Fill))).Children(func() {
			ui.Column().Style(s.Of(s.Gap(3), s.Width(s.Fill))).Children(func() {
				rows := ui.NewMemoFunc(func() []playlistPick { return a.picksForPlaylist(plID) },
					func(x, y []playlistPick) bool { return slices.Equal(x, y) })
				ui.For(rows, func(r playlistPick) string { return r.ID }, func(r playlistPick) {
					a.songPickRow(r, plID)
				})
			})
		})
	}, func() {
		ui.Text("曲库里还没有歌曲，先导入一些音乐吧。").Style(s.Of(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted)))
	})
	ui.Row().Style(s.Of(rowCenter, s.Gap(10), s.Width(s.Fill))).Children(func() {
		ui.Text(func() string {
			have := 0
			for _, r := range a.picksForPlaylist(plID) {
				if r.In {
					have++
				}
			}
			return "已选 " + itoa(have) + " / " + itoa(len(a.tracks.Get())) + " 首"
		}).Style(s.Of(s.Grow(1), s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
		ui.PrimaryButton("完成").OnClick(func() { a.dialog.Set("") })
	})
}

func (a *App) songPickRow(r playlistPick, plID string) {
	base := s.Of(rowCenter, s.Height(46), s.Padding(0, 10), s.Radius(10), s.Gap(10), s.Width(s.Fill),
		s.Hover(s.Background(s.Palette.SurfaceHover)))
	if r.In {
		base = s.Of(base, s.Background(s.Palette.Selection))
	}
	label := "选择 " + r.Title
	if r.In {
		label = "已选 " + r.Title
	}
	ui.Row().Style(base).Role(ui.RoleButton).Label(label).OnClick(func() {
		a.togglePlaylistTrack(plID, r.ID)
	}).Children(func() {
		ui.Column().Style(s.Dynamic(func() s.Attr {
			box := s.Of(s.Width(20), s.Height(20), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
				s.BorderWidth(1.5), s.BorderColor(s.Palette.BorderStrong))
			if r.In {
				box = s.Of(box, s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent))
			}
			return box
		})).Children(func() {
			if r.In {
				ui.Icon(icoCheck).Style(s.Of(s.Width(12), s.Height(12), s.TextColor(s.Palette.AccentText)))
			}
		})
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(1))).Children(func() {
			ui.Text(r.Title).Style(s.Of(s.FontSize(13.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true)))
			ui.Text(r.Artist).Style(s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true)))
		})
	})
}

/* ---------------- 外观：皮肤与音乐波纹 ---------------- */

func (a *App) dialogAppearance(panel ui.Element) {
	panel.Style(s.Width(540))
	ui.Row().Style(s.Of(rowCenter, s.Width(s.Fill), s.Gap(10))).Children(func() {
		ui.Text("外观与皮肤").Style(s.Of(dialogTitleStyle(), s.Grow(1)))
		ui.Text(func() string { return skinByKey(a.skinKey.Get()).Name }).Style(s.Of(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent)))
	})
	ui.Text("换一套配色或音乐波纹，点击立即生效并自动保存。").Style(dialogDescStyle())

	ui.Text("皮肤").Style(s.Of(s.FontSize(11), s.FontWeight(s.Semibold), s.LetterSpacing(1.4), s.TextColor(s.Palette.TextMuted)))
	for row := 0; row < 2; row++ {
		ui.Row().Style(s.Of(s.Direction(s.Horizontal), s.Gap(8), s.Width(s.Fill))).Children(func() {
			for col := 0; col < 4; col++ {
				sk := skins[row*4+col]
				a.skinCard(sk)
			}
		})
	}

	ui.Row().Style(s.Of(s.Height(1), s.Width(s.Fill), s.Background(s.Palette.Border))).Children(func() {})

	ui.Text("音乐波纹").Style(s.Of(s.FontSize(11), s.FontWeight(s.Semibold), s.LetterSpacing(1.4), s.TextColor(s.Palette.TextMuted)))
	for row := 0; row < len(vizDefs); row += 3 {
		end := row + 3
		if end > len(vizDefs) {
			end = len(vizDefs)
		}
		start := row
		ui.Row().Style(s.Of(s.Direction(s.Horizontal), s.Gap(8), s.Width(s.Fill))).Children(func() {
			for j := start; j < end; j++ {
				a.vizPill(vizDefs[j])
			}
		})
	}
	ui.Text(func() string {
		v := vizByKey(a.vizKey.Get())
		return "当前波纹：" + v.Name + " —— " + v.Desc
	}).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))

	ui.Row().Style(dialogFooterStyle()).Children(func() {
		ui.PrimaryButton("完成").OnClick(func() { a.dialog.Set("") })
	})
}

func (a *App) skinCard(sk Skin) {
	ui.Column().Style(s.Dynamic(func() s.Attr {
		selected := a.skinKey.Get() == sk.Key
		base := s.Of(s.Grow(1), s.MinWidth(0), s.Gap(5), s.Padding(7), s.Radius(12),
			s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Scale(0.985)))
		if selected {
			return s.Of(base, s.BorderWidth(1.8), s.BorderColor(s.Palette.Accent),
				s.Shadow(s.BoxShadow{Y: 3, Blur: 12, Color: s.RGBA(0, 0, 0, 0.18)}))
		}
		return base
	})).Role(ui.RoleButton).Label("皮肤 " + sk.Name).Tooltip(sk.Name + " · " + sk.Desc).OnClick(func() {
		a.applySkin(sk.Key)
	}).Children(func() {
		ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(42), s.Radius(8), s.Overflow(s.Clip), s.NoShrink(true))).
			Draw(drawSkinSwatch(sk))
		ui.Text(sk.Name).Style(s.Of(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true)))
		ui.Text(sk.Desc).Style(s.Of(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true)))
	})
}

func drawSkinSwatch(sk Skin) func(*ui.Painter, ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, s.Hex(sk.Bg), 0)
		// 左侧侧栏示意
		sideW := r.W * 0.27
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: sideW, H: r.H}, s.Hex(sk.Side), 0)
		// 侧栏上的两行文字示意
		p.Fill(ui.Rect{X: r.X + sideW*0.2, Y: r.Y + r.H*0.30, W: sideW * 0.56, H: 3}, s.Hex(sk.Text).Alpha(0.85), 1.5)
		p.Fill(ui.Rect{X: r.X + sideW*0.2, Y: r.Y + r.H*0.32 + 7, W: sideW * 0.38, H: 2.4}, s.Hex(sk.Dim).Alpha(0.7), 1.2)
		// 右侧强调色唱片
		cx, cy := r.X+r.W*0.64, r.Y+r.H*0.5
		rad := minf(r.H*0.30, r.W*0.13)
		p.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}, s.Hex(sk.Bg), rad)
		p.FillGradient(ui.Rect{X: cx - rad*0.72, Y: cy - rad*0.72, W: rad * 1.44, H: rad * 1.44},
			linearGradient(s.Hex(sk.HexA), s.Hex(sk.HexB)), rad*0.72)
		p.Fill(ui.Rect{X: cx - rad*0.16, Y: cy - rad*0.16, W: rad * 0.32, H: rad * 0.32}, s.Hex(sk.Bg), rad*0.16)
	}
}

func (a *App) vizPill(v vizDef) {
	ui.Column().Style(s.Dynamic(func() s.Attr {
		selected := a.vizKey.Get() == v.Key
		base := s.Of(s.Grow(1), s.MinWidth(0), s.Height(46), s.Justify(s.Center), s.Padding(0, 12), s.Radius(11), s.Gap(1),
			s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Scale(0.97)))
		if selected {
			pal := a.accent.Get()
			return s.Of(base, s.Background(pal.A.Alpha(0.16)), s.BorderColor(pal.A))
		}
		return base
	})).Role(ui.RoleButton).Label("音乐波纹 " + v.Name).Tooltip(v.Desc).OnClick(func() {
		a.applyViz(v.Key)
	}).Children(func() {
		ui.Text(v.Name).Style(s.Dynamic(func() s.Attr {
			col := s.Palette.Text
			fw := s.Medium
			if a.vizKey.Get() == v.Key {
				col = a.accent.Get().A
				fw = s.Semibold
			}
			return s.Of(s.FontSize(12.5), s.FontWeight(fw), s.TextColor(col), s.SingleLine(true))
		}))
		ui.Text(v.Desc).Style(s.Of(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true)))
	})
}

/* ---------------- 打开对话框的入口 ---------------- */

func (a *App) openNewPlaylistDialog() {
	a.plName.Set("")
	a.dialog.Set("newpl")
}

func (a *App) openRenamePlaylistDialog() {
	pl := a.currentPlaylistPeek()
	if pl == nil {
		return
	}
	a.plName.Set(pl.Name)
	a.dialog.Set("rename:" + pl.ID)
}

func (a *App) openDeletePlaylistDialog() {
	pl := a.currentPlaylistPeek()
	if pl == nil {
		return
	}
	a.dialog.Set("delpl:" + pl.ID)
}

func (a *App) openAddSongsDialog(plID string) {
	a.dialog.Set("addsongs:" + plID)
}

func (a *App) openAddToPlaylistDialog(trackID string) {
	a.quickNew.Set("")
	a.dialog.Set("addtrack:" + trackID)
}
