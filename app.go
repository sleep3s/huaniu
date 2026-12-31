package main

import (
	"log"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/plugins/automation"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

/* =========================================================
 * 花牛音乐 — 纯 Go 原生桌面音乐播放器（MyGo 框架，无 Electron、无 WebView）
 * ========================================================= */

// appName is the user-facing application name.
const appName = "花牛音乐"

type App struct {
	win *mygo.Window
	ctx *ui.Context

	cfg           savedState
	cfgPath       string
	all           []*Track
	playlists     []*Playlist
	importedPaths []string
	history       []string

	lrcMu     sync.RWMutex
	lrcByBase map[string][]LyricLine

	engMu      sync.Mutex
	eng        *audio.Player
	engTrack   string
	engRelease func()

	searchEl ui.Element

	seekDrag atomic.Bool
	seekGen  atomic.Int64

	peaksMu sync.Mutex
	peaks   map[string]*peaksEntry

	// 信号（UI 状态）
	view           *ui.Signal[string]
	panel          *ui.Signal[string]
	panelCollapsed *ui.Signal[bool]
	query          *ui.Signal[string]
	tracks         *ui.Signal[[]*Track]
	currentID      *ui.Signal[string]
	playing        *ui.Signal[bool]
	posSec         *ui.Signal[float64]
	seek           *ui.Signal[float64]
	volume         *ui.Signal[float64]
	muted          *ui.Signal[bool]
	shuffle        *ui.Signal[bool]
	repeat         *ui.Signal[string]
	accent         *ui.Signal[Palette]
	lyrics         *ui.Signal[[]LyricLine]
	lyricIdx       *ui.Signal[int]
	dragOver       *ui.Signal[bool]
	scanning       *ui.Signal[bool]
	scanNote       *ui.Signal[string]

	// 歌曲库、皮肤与外观设置
	pls      *ui.Signal[[]*Playlist]
	skinKey  *ui.Signal[string]
	vizKey   *ui.Signal[string]
	dialog   *ui.Signal[string] // 当前打开的对话框（"" 为关闭）
	plName   *ui.Signal[string] // 新建 / 重命名歌曲库的输入
	quickNew *ui.Signal[string] // 「添加到歌曲库」里快速新建

	// 频谱可视化平滑值（仅绘制线程访问）
	vizSmooth [vizBars]float64
}

func newApp() *App {
	a := &App{}
	a.cfg = a.loadConfig()
	setSkinGlobals(skinByKey(a.cfg.Skin))
	a.lrcByBase = map[string][]LyricLine{}
	a.peaks = map[string]*peaksEntry{}
	a.importedPaths = append([]string(nil), a.cfg.Imported...)
	a.playlists = loadPlaylists(a.cfg.Playlists)

	a.addDemoTracks()

	a.view = ui.NewSignal("now")
	a.panel = ui.NewSignal("lyrics")
	a.panelCollapsed = ui.NewSignal(!a.cfg.PanelExpanded)
	a.query = ui.NewSignal("")
	initial := make([]*Track, len(a.all))
	copy(initial, a.all)
	a.tracks = ui.NewSignalFunc(initial, nil)
	a.currentID = ui.NewSignal("")
	a.playing = ui.NewSignal(false)
	a.posSec = ui.NewSignal(0.0)
	a.seek = ui.NewSignal(0.0)
	a.volume = ui.NewSignal(a.cfg.Volume)
	a.muted = ui.NewSignal(false)
	a.shuffle = ui.NewSignal(a.cfg.Shuffle)
	a.repeat = ui.NewSignal(a.cfg.Repeat)
	a.accent = ui.NewSignal(skinPalette(skinByKey(a.cfg.Skin)))
	a.lyrics = ui.NewSignalFunc([]LyricLine(nil), lyricSliceEqual)
	a.lyricIdx = ui.NewSignal(-1)
	a.dragOver = ui.NewSignal(false)
	a.scanning = ui.NewSignal(false)
	a.scanNote = ui.NewSignal("")
	a.pls = ui.NewSignalFunc(append([]*Playlist(nil), a.playlists...), func(x, y []*Playlist) bool { return slicesEqualPtrs(x, y) })
	a.skinKey = ui.NewSignal(a.cfg.Skin)
	a.vizKey = ui.NewSignal(a.cfg.Viz)
	a.dialog = ui.NewSignal("")
	a.plName = ui.NewSignal("")
	a.quickNew = ui.NewSignal("")
	return a
}

func slicesEqualPtrs[T comparable](x, y []T) bool {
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

/* ---------------- 主题与提示 ---------------- */

func (a *App) makeTheme(pal Palette) ui.Theme {
	sk := curSkin
	var t ui.Theme
	if sk.Dark {
		t = *ui.DarkTheme()
	} else {
		t = *ui.LightTheme()
	}
	t.Dark = sk.Dark
	t.Background = s.Hex(sk.Bg)
	t.Surface = s.Hex(sk.Surface)
	t.SurfaceHover = s.Hex(sk.SurfaceHover)
	t.SurfacePressed = s.Hex(sk.SurfacePressed)
	t.Border = s.Hex(sk.Border)
	t.Text = s.Hex(sk.Text)
	t.TextMuted = s.Hex(sk.Dim)
	t.Accent = pal.A
	if sk.Dark {
		t.AccentHover = pal.A.MixOklab(s.Hex("#ffffff"), 0.16)
		t.AccentPressed = pal.A.MixOklab(s.Hex("#000000"), 0.16)
	} else {
		t.AccentHover = pal.A.MixOklab(s.Hex("#000000"), 0.07)
		t.AccentPressed = pal.A.MixOklab(s.Hex("#000000"), 0.15)
	}
	t.AccentText = s.Hex(sk.OnAccent)
	t.Focus = pal.A
	t.InactiveAccent = pal.A
	t.Selection = pal.A.Alpha(0.34)
	t.Radius = 10
	// 进度条 / 音量条在浅色皮肤里用略深的底槽，保证可见
	if sk.Dark {
		t.Scrollbar = s.RGBA(255, 255, 255, 0.20)
	} else {
		t.Scrollbar = s.RGBA(22, 30, 44, 0.26)
	}
	return t
}

// refreshTheme pushes the current skin + accent into the window theme.
func (a *App) refreshTheme() {
	if a.ctx == nil {
		return
	}
	th := a.makeTheme(a.accent.Peek())
	a.ctx.SetTheme(&th)
}

func (a *App) applyAccent(pal Palette) {
	a.accent.Set(pal)
	a.refreshTheme()
}

func (a *App) toast(msg string) {
	if a.ctx != nil {
		a.ctx.Toast(msg)
	}
}

/* ---------------- 视图派生数据 ---------------- */

func (a *App) setView(v string) {
	if strings.HasPrefix(v, "pl:") {
		if a.playlistByIDPeek(strings.TrimPrefix(v, "pl:")) == nil {
			return
		}
		a.view.Set(v)
		return
	}
	switch v {
	case "now", "all", "liked":
		a.view.Set(v)
	}
}

func (a *App) viewTitleText() string {
	switch a.view.Get() {
	case "all":
		return "全部歌曲"
	case "liked":
		return "我的收藏"
	}
	if pl := a.currentPlaylist(); pl != nil {
		return pl.Name
	}
	return "正在播放"
}

// visibleTracks filters the library by the current view and query (for bindings).
func (a *App) visibleTracks() []*Track {
	all := a.tracks.Get()
	v := a.view.Get()
	q := strings.ToLower(strings.TrimSpace(a.query.Get()))
	var inPl map[string]bool
	if strings.HasPrefix(v, "pl:") {
		pl := a.playlistByID(strings.TrimPrefix(v, "pl:"))
		if pl == nil {
			return nil
		}
		inPl = make(map[string]bool, len(pl.TrackIDs))
		for _, id := range pl.TrackIDs {
			inPl[id] = true
		}
	}
	out := make([]*Track, 0, len(all))
	for _, t := range all {
		if inPl != nil && !inPl[t.ID] {
			continue
		}
		if v == "liked" && !t.liked.Get() {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(t.Title+" "+t.Artist+" "+t.Album), q) {
			continue
		}
		out = append(out, t)
	}
	return out
}

func (a *App) visibleTotalDuration() float64 {
	total := 0.0
	for _, t := range a.visibleTracks() {
		total += t.dur.Get()
	}
	return total
}

func (a *App) viewSubText() string {
	v := a.view.Get()
	q := strings.TrimSpace(a.query.Get())
	if v == "now" {
		if t := a.current(); t != nil {
			return t.Artist + " · " + t.Album
		}
		return "从曲库中选择一首歌开始"
	}
	list := a.visibleTracks()
	if q != "" {
		return "搜索 “" + q + "” · 找到 " + itoa(len(list)) + " 首"
	}
	if v == "liked" {
		return itoa(len(list)) + " 首喜欢的歌曲 · 总时长 " + formatLong(a.visibleTotalDuration())
	}
	if strings.HasPrefix(v, "pl:") {
		return itoa(len(list)) + " 首歌曲 · 总时长 " + formatLong(a.visibleTotalDuration())
	}
	return itoa(len(list)) + " 首歌曲 · 总时长 " + formatLong(a.visibleTotalDuration())
}

/* ---------------- 当前曲目派生文本 ---------------- */

func (a *App) currentTitleText() string {
	if t := a.current(); t != nil {
		return t.Title
	}
	return "还没有歌曲"
}

func (a *App) currentSubText() string {
	if t := a.current(); t != nil {
		return t.Artist + " · " + t.Album
	}
	return "导入本地音乐，或把歌曲拖进窗口"
}

func (a *App) currentCover() ui.ImageSource {
	if t := a.current(); t != nil {
		return t.cover
	}
	return nil
}

func (a *App) currentLiked() bool {
	if t := a.current(); t != nil {
		return t.liked.Get()
	}
	return false
}

func (a *App) curTimeText() string {
	return formatClockSec(a.posSec.Get())
}

func (a *App) durTimeText() string {
	if t := a.current(); t != nil {
		return formatClock(t.Duration())
	}
	return "0:00"
}

/* ---------------- 会话恢复 ---------------- */

func (a *App) restoreSession() {
	if a.cfg.Last == "" && a.cfg.Liked == nil {
		a.cfg.Last = ""
	}
	id := a.cfg.Last
	if id == "" || a.trackByID(id) == nil {
		if len(a.all) > 0 {
			id = a.all[0].ID
		}
	}
	if id != "" {
		a.selectTrack(id, false)
	}
	a.restoreImported()
	go a.scanDesktop()
}

/* ---------------- 入口 ---------------- */

func main() {
	a := newApp()
	mygo.App.WhenReady(func() {
		w := mygo.NewWindow(mygo.WindowOptions{
			Title:     appName,
			Width:     1300,
			Height:    840,
			MinWidth:  1060,
			MinHeight: 700,
			StateKey:  "main",
			Content:   ui.View(a.rootView),
		})
		a.win = w
		a.initNowPlaying()
		a.startTicker()
		w.Update(func() { a.restoreSession() })
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
