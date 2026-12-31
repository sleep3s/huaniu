package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPlaylistModel(t *testing.T) {
	a := newTestApp(t)

	if _, err := a.createPlaylist("   "); err == "" {
		t.Fatal("empty name should be rejected")
	}
	pl, err := a.createPlaylist(" 通勤路上 ", "demo:evening-radio")
	if err != "" || pl == nil {
		t.Fatalf("create failed: %q", err)
	}
	if pl.Name != "通勤路上" {
		t.Fatalf("name = %q", pl.Name)
	}
	if got := a.playlistCount(pl.ID); got != 1 {
		t.Fatalf("count = %d, want 1", got)
	}
	if _, err := a.createPlaylist("通勤路上"); err == "" {
		t.Fatal("duplicate name should be rejected")
	}
	if _, err := a.createPlaylist(strings.Repeat("长", 25)); err == "" {
		t.Fatal("too long name should be rejected")
	}

	added, changed := a.togglePlaylistTrack(pl.ID, "demo:lost-star")
	if !changed || !added {
		t.Fatalf("toggle add: added=%v changed=%v", added, changed)
	}
	if got := a.playlistCount(pl.ID); got != 2 {
		t.Fatalf("count = %d, want 2", got)
	}
	added, changed = a.togglePlaylistTrack(pl.ID, "demo:lost-star")
	if !changed || added {
		t.Fatalf("toggle remove: added=%v changed=%v", added, changed)
	}
	// toggling an unknown track / playlist is a no-op
	if _, changed := a.togglePlaylistTrack(pl.ID, "missing"); changed {
		t.Fatal("unknown track must not change playlist")
	}
	if _, changed := a.togglePlaylistTrack("missing", "demo:lost-star"); changed {
		t.Fatal("unknown playlist must not change")
	}

	// rename
	if err := a.renamePlaylist(pl.ID, "夜跑歌单"); err != "" {
		t.Fatalf("rename: %q", err)
	}
	if got := a.playlistByIDPeek(pl.ID).Name; got != "夜跑歌单" {
		t.Fatalf("renamed = %q", got)
	}
	if err := a.renamePlaylist(pl.ID, "  "); err == "" {
		t.Fatal("rename to empty should be rejected")
	}

	// playlist view filtering + search
	a.view.Set("pl:" + pl.ID)
	if got := len(a.visibleTracks()); got != 1 {
		t.Fatalf("visible in playlist = %d, want 1", got)
	}
	if got := a.visibleTracks()[0].ID; got != "demo:evening-radio" {
		t.Fatalf("visible track = %q", got)
	}
	a.query.Set("迷途")
	if got := len(a.visibleTracks()); got != 0 {
		t.Fatalf("filtered = %d, want 0", got)
	}
	a.query.Set("")

	// removed library track gets pruned from playlists
	a.pruneTrackFromPlaylists("demo:evening-radio")
	if got := a.playlistCount(pl.ID); got != 0 {
		t.Fatalf("after prune count = %d, want 0", got)
	}

	a.deletePlaylist(pl.ID)
	if a.playlistByIDPeek(pl.ID) != nil || len(a.playlists) != 0 {
		t.Fatal("playlist should be deleted")
	}
	if a.view.Peek() != "all" {
		t.Fatalf("view = %q, want all after deleting current playlist", a.view.Peek())
	}
}

func TestSkinsAndVisualizers(t *testing.T) {
	a := newTestApp(t)

	if len(skins) < 8 {
		t.Fatalf("expected at least 8 skins, got %d", len(skins))
	}
	hasLight, hasDark := false, false
	for _, sk := range skins {
		if sk.Dark {
			hasDark = true
		} else {
			hasLight = true
		}
	}
	if !hasDark || !hasLight {
		t.Fatal("skins should include both dark and light themes")
	}

	a.applySkin("aurora")
	if a.skinKey.Peek() != "aurora" || curSkin.Key != "aurora" {
		t.Fatalf("skin not applied: signal=%q cur=%q", a.skinKey.Peek(), curSkin.Key)
	}
	if a.accent.Peek() != skinPalette(skinByKey("aurora")) {
		t.Fatal("fixed-accent skin should set its own accent")
	}

	// the default skin follows each track's cover palette
	a.applySkin("flow")
	track := a.trackByID("demo:lost-star")
	if got := a.paletteForTrack(track); got != track.pal {
		t.Fatal("flow skin should follow track palette")
	}
	a.applySkin("cream")
	if curSkin.Dark {
		t.Fatal("cream skin should be light")
	}
	if got := a.paletteForTrack(track); got != skinPalette(skinByKey("cream")) {
		t.Fatal("non-flow skin should keep its fixed palette")
	}

	if got := skinByKey("nope").Key; got != "flow" {
		t.Fatalf("fallback skin = %q", got)
	}

	if len(vizDefs) < 6 {
		t.Fatalf("expected at least 6 visualizers, got %d", len(vizDefs))
	}
	a.applyViz("dots")
	if a.vizKey.Peek() != "dots" {
		t.Fatalf("viz = %q", a.vizKey.Peek())
	}
	a.applyViz("kline")
	if a.vizKey.Peek() != "kline" || vizByKey("kline").Name != "股票 K 线" {
		t.Fatalf("kline viz not selected: %q", a.vizKey.Peek())
	}
	if got := vizByKey("nope").Key; got != "ring" {
		t.Fatalf("fallback viz = %q", got)
	}
}

func TestPlaylistAndAppearanceUI(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.rootView, 1300, 840)

	// 新建歌曲库
	if err := tt.Click("新建歌曲库"); err != nil {
		t.Fatalf("open new playlist dialog: %v", err)
	}
	if !tt.HasText("新建歌曲库") || !tt.HasText("歌曲库名称") {
		t.Fatalf("new playlist dialog missing: %q", tt.Texts())
	}
	tt.Type("通勤路上")
	if err := tt.Click("创建"); err != nil {
		t.Fatalf("create playlist: %v", err)
	}
	if len(a.playlists) != 1 {
		t.Fatalf("playlists = %d, want 1", len(a.playlists))
	}
	pl := a.playlists[0]
	if pl.Name != "通勤路上" || a.view.Peek() != "pl:"+pl.ID {
		t.Fatalf("playlist=%q view=%q", pl.Name, a.view.Peek())
	}
	for _, want := range []string{"通勤路上", "这个歌曲库还是空的", "添加音乐"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in playlist view: %q", want, tt.Texts())
		}
	}

	// 添加音乐 → 勾选两首歌
	if err := tt.Click("添加音乐"); err != nil {
		t.Fatalf("open add songs: %v", err)
	}
	if err := tt.Click("选择 晚风电台"); err != nil {
		t.Fatalf("pick 晚风电台: %v", err)
	}
	if err := tt.Click("选择 迷途星"); err != nil {
		t.Fatalf("pick 迷途星: %v", err)
	}
	if !tt.HasText("已选 2 / 3 首") {
		t.Fatalf("picker counter missing: %q", tt.Texts())
	}
	if err := tt.Click("完成"); err != nil {
		t.Fatalf("close add songs: %v", err)
	}
	if a.playlistCount(pl.ID) != 2 {
		t.Fatalf("count = %d, want 2", a.playlistCount(pl.ID))
	}
	if !tt.HasText("晚风电台") || !tt.HasText("迷途星") || tt.HasText("雨停之前") {
		t.Fatalf("playlist rows wrong: %q", tt.Texts())
	}

	// 从歌曲库移除一首
	if err := tt.Click("从歌曲库移除 迷途星"); err != nil {
		t.Fatalf("remove from playlist: %v", err)
	}
	if a.playlistCount(pl.ID) != 1 {
		t.Fatalf("track should be removed from playlist, count=%d", a.playlistCount(pl.ID))
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "从歌曲库移除 迷途星"); ok {
		t.Fatalf("removed track row is still present: %q", tt.Texts())
	}

	// 外观：切换皮肤与音乐波纹
	if err := tt.Click("外观与皮肤"); err != nil {
		t.Fatalf("open appearance: %v", err)
	}
	if !tt.HasText("外观与皮肤") || !tt.HasText("音乐波纹") {
		t.Fatalf("appearance dialog missing: %q", tt.Texts())
	}
	if err := tt.Click("皮肤 极光森林"); err != nil {
		t.Fatalf("pick aurora: %v", err)
	}
	if a.skinKey.Peek() != "aurora" {
		t.Fatalf("skin = %q, want aurora", a.skinKey.Peek())
	}
	if err := tt.Click("音乐波纹 星环光点"); err != nil {
		t.Fatalf("pick dots viz: %v", err)
	}
	if a.vizKey.Peek() != "dots" {
		t.Fatalf("viz = %q, want dots", a.vizKey.Peek())
	}
	if err := tt.Click("音乐波纹 股票 K 线"); err != nil {
		t.Fatalf("pick kline viz: %v", err)
	}
	if a.vizKey.Peek() != "kline" {
		t.Fatalf("viz = %q, want kline", a.vizKey.Peek())
	}
	if err := tt.Click("完成"); err != nil {
		t.Fatalf("close appearance: %v", err)
	}
	if !tt.HasText("通勤路上") {
		t.Fatalf("playlist view should survive skin rebuild: %q", tt.Texts())
	}

	// 从全部歌曲添加 Free Loop 到歌曲库
	if err := tt.Click("全部歌曲"); err != nil {
		t.Fatalf("click all songs: %v", err)
	}
	if err := tt.Click("添加到歌曲库 雨停之前"); err != nil {
		t.Fatalf("open add-to-playlist dialog: %v", err)
	}
	if err := tt.Click("加入 通勤路上"); err != nil {
		t.Fatalf("join playlist: %v", err)
	}
	if a.playlistCount(pl.ID) != 2 {
		t.Fatalf("count after join = %d, want 2", a.playlistCount(pl.ID))
	}
	if err := tt.Click("完成"); err != nil {
		t.Fatalf("close add-to-playlist: %v", err)
	}

	// 重命名
	if err := tt.Click("歌曲库 通勤路上"); err != nil {
		t.Fatalf("open playlist: %v", err)
	}
	if err := tt.Click("重命名歌曲库"); err != nil {
		t.Fatalf("open rename dialog: %v", err)
	}
	// 输入框预填旧名称：全选后替换（Tester.Type 会替换当前选中的文字）
	tt.Click("歌曲库名称")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("夜跑歌单")
	if err := tt.Click("保存"); err != nil {
		t.Fatalf("save rename: %v", err)
	}
	if a.playlistByIDPeek(pl.ID).Name != "夜跑歌单" {
		t.Fatalf("renamed playlist = %q", a.playlistByIDPeek(pl.ID).Name)
	}
	if !tt.HasText("夜跑歌单") {
		t.Fatalf("renamed title missing: %q", tt.Texts())
	}

	// 删除歌曲库（确认）
	if err := tt.Click("删除歌曲库"); err != nil {
		t.Fatalf("open delete confirm: %v", err)
	}
	if !tt.HasText("删除歌曲库？") || !tt.HasText("不会被删除") {
		t.Fatalf("delete confirm missing: %q", tt.Texts())
	}
	if err := tt.Click("删除歌曲库"); err != nil {
		t.Fatalf("confirm delete: %v", err)
	}
	if len(a.playlists) != 0 {
		t.Fatalf("playlists = %d, want 0", len(a.playlists))
	}
	if a.view.Peek() != "all" || !tt.HasText("全部歌曲") {
		t.Fatalf("view after delete = %q", a.view.Peek())
	}
}

func TestPanelCollapseToggle(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.rootView, 1300, 840)

	// 默认折叠：歌词条在播放按钮上方，右侧无面板
	if !a.panelCollapsed.Peek() {
		t.Fatal("panel should start collapsed")
	}
	if !tt.HasText("展开歌词面板") || !tt.HasText("♪ 前奏") || tt.HasExactText("播放队列") {
		t.Fatalf("collapsed layout wrong: %q", tt.Texts())
	}

	// 点击歌词条展开
	if err := tt.Click("展开歌词与播放队列"); err != nil {
		t.Fatalf("click compact lyrics: %v", err)
	}
	if a.panelCollapsed.Peek() || !tt.HasText("播放队列") || !tt.HasText("折叠歌词面板") || tt.HasText("♪ 前奏") {
		t.Fatalf("expanded layout wrong: %q", tt.Texts())
	}

	// 面板头部按钮折叠
	if err := tt.Click("折叠歌词面板"); err != nil {
		t.Fatalf("collapse from panel: %v", err)
	}
	if !a.panelCollapsed.Peek() || !tt.HasText("♪ 前奏") || tt.HasExactText("播放队列") {
		t.Fatalf("re-collapse wrong: %q", tt.Texts())
	}

	// 顶栏按钮展开
	if err := tt.Click("展开歌词面板"); err != nil {
		t.Fatalf("expand from topbar: %v", err)
	}
	if a.panelCollapsed.Peek() || !tt.HasText("歌词") || !tt.HasText("播放队列") {
		t.Fatalf("topbar expand wrong: %q", tt.Texts())
	}
}
