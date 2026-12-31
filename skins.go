package main

import (
	s "github.com/egoist/mygo/style"
)

/* =========================================================
 * 皮肤（配色方案）：整窗背景、侧栏、面板、文字与强调色
 * ========================================================= */

// Skin describes one visual skin of the app. HexA/HexB are the accent gradient;
// when FollowCover is true the accent comes from the current track's cover art.
type Skin struct {
	Key         string
	Name        string
	Desc        string
	Dark        bool
	FollowCover bool
	HexA, HexB  string

	Bg             string
	Side           string
	Surface        string
	SurfaceHover   string
	SurfacePressed string
	SurfaceAlt     string
	Border         string
	Text           string
	Dim            string
	Faint          string
	OnAccent       string

	DropBackdrop s.Color
	DropCard     s.Color
}

var skins = []Skin{
	{
		Key: "flow", Name: "曜夜流光", Desc: "封面取色 · 蓝黑",
		Dark: true, FollowCover: true, HexA: "#ff8a5b", HexB: "#ff5fa2",
		Bg: "#07080f", Side: "#0b0c17", Surface: "#141522", SurfaceHover: "#1c1e30",
		SurfacePressed: "#262842", SurfaceAlt: "#1a1c2e", Border: "#2a2d48",
		Text: "#f4f5ff", Dim: "#a6acc8", Faint: "#737a9a", OnAccent: "#0b0c14",
		DropBackdrop: s.Hex("#04050bcc"), DropCard: s.Hex("#0f101cf7"),
	},
	{
		Key: "aurora", Name: "极光森林", Desc: "幽绿 × 青蓝",
		Dark: true, HexA: "#3ee6a8", HexB: "#2bb8ff",
		Bg: "#05110e", Side: "#071915", Surface: "#0f241f", SurfaceHover: "#153029",
		SurfacePressed: "#1d4037", SurfaceAlt: "#132a25", Border: "#1f3f36",
		Text: "#f0fff9", Dim: "#9cc2b7", Faint: "#62877d", OnAccent: "#04140f",
		DropBackdrop: s.Hex("#03100ccc"), DropCard: s.Hex("#0c1f1af7"),
	},
	{
		Key: "cyber", Name: "霓虹夜行", Desc: "赛博紫 × 霓虹粉",
		Dark: true, HexA: "#ff4fd8", HexB: "#7b5cff",
		Bg: "#0a0615", Side: "#0f0a1e", Surface: "#19122e", SurfaceHover: "#221839",
		SurfacePressed: "#2e214d", SurfaceAlt: "#1f1838", Border: "#33265a",
		Text: "#f6f2ff", Dim: "#b3a8d6", Faint: "#7c709f", OnAccent: "#12061c",
		DropBackdrop: s.Hex("#070412cc"), DropCard: s.Hex("#150f28f7"),
	},
	{
		Key: "sepia", Name: "复古磁带", Desc: "暖棕 × 琥珀橙",
		Dark: true, HexA: "#ffbe6b", HexB: "#ff7a59",
		Bg: "#17110b", Side: "#1d150e", Surface: "#2a1f15", SurfaceHover: "#35281b",
		SurfacePressed: "#443322", SurfaceAlt: "#33261b", Border: "#4a3a29",
		Text: "#fdf3e3", Dim: "#c9b59b", Faint: "#947f68", OnAccent: "#1d130a",
		DropBackdrop: s.Hex("#120d08cc"), DropCard: s.Hex("#251b12f7"),
	},
	{
		Key: "rose", Name: "玫瑰微醺", Desc: "酒红 × 玫瑰粉",
		Dark: true, HexA: "#ff6f91", HexB: "#ff9a8b",
		Bg: "#160811", Side: "#1d0b16", Surface: "#2b1321", SurfaceHover: "#381a2b",
		SurfacePressed: "#482237", SurfaceAlt: "#34182a", Border: "#4a2439",
		Text: "#fff1f6", Dim: "#d3aab9", Faint: "#9c7383", OnAccent: "#1c0a12",
		DropBackdrop: s.Hex("#12060dcc"), DropCard: s.Hex("#26101df7"),
	},
	{
		Key: "mono", Name: "黑胶经典", Desc: "纯黑 × 暖金",
		Dark: true, HexA: "#f0c987", HexB: "#d4953f",
		Bg: "#050505", Side: "#0a0a0b", Surface: "#161617", SurfaceHover: "#1f1f21",
		SurfacePressed: "#2b2b2e", SurfaceAlt: "#1c1c1e", Border: "#2e2e31",
		Text: "#f7f5f0", Dim: "#b3ada3", Faint: "#7a746b", OnAccent: "#151006",
		DropBackdrop: s.Hex("#040404cc"), DropCard: s.Hex("#111112f7"),
	},
	{
		Key: "cream", Name: "奶油日光", Desc: "奶油白 × 珊瑚橙",
		Dark: false, HexA: "#ff6a4d", HexB: "#ff9f6b",
		Bg: "#f8f2e9", Side: "#f1e7d9", Surface: "#fffaf3", SurfaceHover: "#f4eadc",
		SurfacePressed: "#eadcc9", SurfaceAlt: "#f0e6d8", Border: "#e0d2c0",
		Text: "#2c2620", Dim: "#6f6357", Faint: "#9a8c7d", OnAccent: "#2b1408",
		DropBackdrop: s.Hex("#f8f2e9e8"), DropCard: s.Hex("#fffaf3fa"),
	},
	{
		Key: "soda", Name: "海盐苏打", Desc: "雾蓝白 × 海盐蓝",
		Dark: false, HexA: "#2f8fff", HexB: "#35c6e8",
		Bg: "#edf4fb", Side: "#e3eef8", Surface: "#ffffff", SurfaceHover: "#eaf2fa",
		SurfacePressed: "#dbe9f5", SurfaceAlt: "#e6eff8", Border: "#cddfee",
		Text: "#15283c", Dim: "#4f677c", Faint: "#8098ab", OnAccent: "#ffffff",
		DropBackdrop: s.Hex("#edf4fbeb"), DropCard: s.Hex("#fffffffc"),
	},
}

// Active skin colours read while views are built and painted. setSkinGlobals
// refreshes them; the chrome is rebuilt whenever the skin changes.
var (
	curSkin  Skin
	colText  s.Color
	colDim   s.Color
	colFaint s.Color
	colBg    s.Color
	colSide  s.Color
	colLine  s.Color
)

func init() {
	setSkinGlobals(&skins[0])
}

func setSkinGlobals(sk *Skin) {
	curSkin = *sk
	colText = s.Hex(sk.Text)
	colDim = s.Hex(sk.Dim)
	colFaint = s.Hex(sk.Faint)
	colBg = s.Hex(sk.Bg)
	colSide = s.Hex(sk.Side)
	if sk.Dark {
		colLine = s.RGBA(255, 255, 255, 0.085)
	} else {
		colLine = s.RGBA(22, 30, 44, 0.11)
	}
}

func skinByKey(key string) *Skin {
	for i := range skins {
		if skins[i].Key == key {
			return &skins[i]
		}
	}
	return &skins[0]
}

func skinPalette(sk *Skin) Palette {
	return paletteFromHex(sk.HexA, sk.HexB)
}

// ov returns a subtle overlay tint for the active skin: a white wash on dark
// skins and a dark wash on light ones.
func ov(alpha float32) s.Color {
	if curSkin.Dark {
		return s.RGBA(255, 255, 255, alpha)
	}
	return s.RGBA(22, 30, 44, alpha)
}

// onAccent is the ink colour used on top of the accent gradient.
func onAccent() s.Color {
	return s.Hex(curSkin.OnAccent)
}

// paletteForTrack picks the accent for a track under the active skin.
func (a *App) paletteForTrack(t *Track) Palette {
	sk := skinByKey(a.skinKey.Peek())
	if sk.FollowCover && t != nil {
		return t.pal
	}
	return skinPalette(sk)
}

// applySkin switches to a skin, updates the theme and accent, and persists it.
func (a *App) applySkin(key string) {
	sk := skinByKey(key)
	setSkinGlobals(sk)
	a.skinKey.Set(sk.Key)
	a.applyAccent(a.paletteForTrack(a.currentPeek()))
	a.saveConfig()
}

// applyViz switches the visualizer and persists it.
func (a *App) applyViz(key string) {
	v := vizByKey(key)
	a.vizKey.Set(v.Key)
	a.saveConfig()
}

/* ---------------- 音乐波纹（可视化样式） ---------------- */

type vizDef struct {
	Key  string
	Name string
	Desc string
}

var vizDefs = []vizDef{
	{Key: "ring", Name: "环形律动", Desc: "围绕黑胶跳动的律动条"},
	{Key: "ripple", Name: "声波涟漪", Desc: "一圈圈向外扩散的声波"},
	{Key: "wave", Name: "声波曲线", Desc: "绕唱片流动的波形曲线"},
	{Key: "dots", Name: "星环光点", Desc: "随节奏明灭的星点轨道"},
	{Key: "bars", Name: "频谱柱阵", Desc: "上下对称的频谱柱"},
	{Key: "kline", Name: "股票 K 线", Desc: "红涨绿跌的 K 线蜡烛图"},
}

func vizByKey(key string) vizDef {
	for _, v := range vizDefs {
		if v.Key == key {
			return v
		}
	}
	return vizDefs[0]
}
