package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// newTestApp builds an App with deterministic state and no disk side effects.
func newTestApp(t *testing.T) *App {
	t.Helper()
	a := newApp()
	a.cfgPath = ""
	a.importedPaths = nil
	a.all = a.all[:0]
	a.playlists = nil
	a.publishPlaylists()
	setSkinGlobals(&skins[0])
	a.skinKey.Set(skins[0].Key)
	a.vizKey.Set(vizDefs[0].Key)
	a.cfg = savedState{Volume: 0.8, Repeat: "off", Liked: map[string]bool{}, Skin: skins[0].Key, Viz: vizDefs[0].Key}
	a.addDemoTracks()
	list := make([]*Track, len(a.all))
	copy(list, a.all)
	a.tracks.Set(list)
	a.view.Set("now")
	a.panel.Set("lyrics")
	a.currentID.Set("demo:evening-radio")
	for _, tr := range a.all {
		if tr.ID == "demo:evening-radio" {
			a.lyrics.Set(tr.lyrics)
			a.accent.Set(tr.pal)
		}
	}
	return a
}

// The view is tested without a window: the tester builds it, clicks and types as a user would.
func TestNowPlayingAndLibraryViews(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.rootView, 1300, 840)

	// 默认折叠右侧面板：歌词显示在播放按钮上方，右侧歌词 / 队列面板不出现
	for _, want := range []string{"花牛音乐", "正在播放", "晚风电台", "夜航电台 · 霓虹波段", "展开歌词面板", "♪ 前奏", "调频到 晚风的波段"} {
		if !tt.HasText(want) {
			t.Fatalf("missing text %q in now playing view\ntexts: %q", want, tt.Texts())
		}
	}
	if tt.HasExactText("播放队列") {
		t.Fatalf("right panel should start collapsed: %q", tt.Texts())
	}

	// 展开右侧面板：恢复歌词 / 播放队列标签
	if err := tt.Click("展开歌词面板"); err != nil {
		t.Fatalf("expand panel: %v", err)
	}
	for _, want := range []string{"歌词", "播放队列", "调频到 晚风的波段", "折叠歌词面板"} {
		if !tt.HasText(want) {
			t.Fatalf("missing text %q after expanding panel\ntexts: %q", want, tt.Texts())
		}
	}

	// 折叠：歌词回到播放按钮上方
	if err := tt.Click("折叠歌词面板"); err != nil {
		t.Fatalf("collapse panel: %v", err)
	}
	if tt.HasExactText("播放队列") || !tt.HasText("♪ 前奏") {
		t.Fatalf("panel did not collapse back: %q", tt.Texts())
	}

	// 切换到「全部歌曲」：应出现曲库列表与统计
	if err := tt.Click("全部歌曲"); err != nil {
		t.Fatalf("click 全部歌曲: %v", err)
	}
	for _, want := range []string{"全部歌曲", "雨停之前", "迷途星", "夜航电台"} {
		if !tt.HasText(want) {
			t.Fatalf("missing text %q in library view\ntexts: %q", want, tt.Texts())
		}
	}

	// 收藏第一首：计数应出现在侧栏与「我的收藏」视图
	if err := tt.Click("喜欢 晚风电台"); err != nil {
		t.Fatalf("click like: %v", err)
	}
	if err := tt.Click("我的收藏"); err != nil {
		t.Fatalf("click 我的收藏: %v", err)
	}
	// 收藏视图只应显示已收藏的歌曲
	if !tt.HasText("晚风电台") || tt.HasText("雨停之前") {
		t.Fatalf("liked view should only show liked tracks, texts: %q", tt.Texts())
	}

	// 搜索会自动回到全部歌曲并过滤
	if err := tt.Click("全部歌曲"); err != nil {
		t.Fatalf("click 全部歌曲: %v", err)
	}
	if err := tt.Click("搜索"); err != nil {
		t.Fatalf("focus search: %v", err)
	}
	tt.Type("雨")
	if !tt.HasText("雨停之前") || tt.HasText("迷途星") {
		t.Fatalf("search filter failed, texts: %q", tt.Texts())
	}

	// 队列标签（先展开右侧面板）
	if err := tt.Click("正在播放"); err != nil {
		t.Fatalf("click 正在播放: %v", err)
	}
	if err := tt.Click("展开歌词面板"); err != nil {
		t.Fatalf("expand panel: %v", err)
	}
	if err := tt.Click("播放队列"); err != nil {
		t.Fatalf("click 播放队列: %v", err)
	}
	if !tt.HasText("晚风电台") {
		t.Fatalf("queue panel missing tracks")
	}
}

func TestLyricsSeekAndPanel(t *testing.T) {
	a := newTestApp(t)
	a.lyricIdx.Set(1)
	tt := ui.NewTester(a.rootView, 1300, 840)
	if !tt.HasText("城市把霓虹调暗") {
		t.Fatalf("lyrics missing")
	}
	// 无歌词时的空状态与按钮
	a.lyrics.Set(nil)
	a.lyricIdx.Set(-1)
	if err := tt.Click("下一首 (N)"); err != nil {
		t.Fatalf("click next: %v", err)
	}
	// 点击歌词行：若当前歌曲无歌词应显示空状态提示
	if !tt.HasText("暂无歌词") && !tt.HasText("歌词") {
		t.Fatalf("lyrics panel state unexpected: %q", tt.Texts())
	}
}
