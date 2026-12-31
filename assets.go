package main

import (
	"embed"
	"time"
)

//go:embed assets/audio/*.wav assets/covers/*.png
var assetsFS embed.FS

// demoDef describes one of the three original sample tracks bundled into the app.
type demoDef struct {
	ID      string
	Title   string
	Artist  string
	Album   string
	Year    string
	Seconds float64
	Audio   string
	Cover   string
	Palette [2]string
	Lyrics  string
}

var demoDefs = []demoDef{
	{
		ID: "demo:evening-radio", Title: "晚风电台", Artist: "夜航电台", Album: "霓虹波段", Year: "2026",
		Seconds: 33.10, Audio: "assets/audio/evening-radio.wav", Cover: "assets/covers/evening-radio.png",
		Palette: [2]string{"#ff8a5b", "#ff5fa2"},
		Lyrics: `[00:04.80] 调频到 晚风的波段
[00:07.20] 城市把霓虹调暗
[00:09.60] 你说今晚不必急着回答
[00:12.30] 让心事随节奏慢慢摇晃
[00:15.10] 我把车票折成纸飞机
[00:17.60] 飞过凌晨两点的街
[00:20.10] 电台里那首没说完的歌
[00:22.60] 替我们轻轻和
[00:25.30] 晚风啊 再吹一会儿
[00:28.00] 把疲倦都吹成星屑
[00:30.70] 天亮之前 别急着告别`,
	},
	{
		ID: "demo:before-the-rain", Title: "雨停之前", Artist: "夏日回音", Album: "梅雨季", Year: "2026",
		Seconds: 37.14, Audio: "assets/audio/before-the-rain.wav", Cover: "assets/covers/before-the-rain.png",
		Palette: [2]string{"#5fe0d6", "#5b9bff"},
		Lyrics: `[00:06.40] 屋檐滴答数着时间
[00:09.60] 咖啡凉了第三遍
[00:12.70] 窗外的街 湿成一片
[00:15.80] 像没说出口的想念
[00:19.00] 雨停之前 再坐一会儿
[00:22.10] 等云层漏下一点蓝
[00:25.30] 你留下的伞还靠在门边
[00:28.40] 像一句没兑现的晚安
[00:31.50] 等雨停 等风干
[00:34.20] 等我把你还给人海`,
	},
	{
		ID: "demo:lost-star", Title: "迷途星", Artist: "迷途星乐队", Album: "迷子", Year: "2026",
		Seconds: 35.50, Audio: "assets/audio/lost-star.wav", Cover: "assets/covers/lost-star.png",
		Palette: [2]string{"#8d7bff", "#ff5fa8"},
		Lyrics: `[00:06.40] 在人潮里 弄丢了地图
[00:09.60] 霓虹把影子拉得好长
[00:12.80] 他们说迷路的人 不该抬头看
[00:15.90] 可我偏要数着星星找方向
[00:19.20] 就算我是颗迷途的星
[00:22.40] 也要用尽全力去发光
[00:25.60] 跌倒了就爬起来再唱
[00:28.80] 把眼泪都写成诗行
[00:32.00] 迷途的星 终会找到自己的光`,
	},
}

// demoAudio holds the decoded-at-runtime WAV bytes of each demo track, keyed by ID.
var demoAudio = map[string][]byte{}

// demoCoverPNG holds each demo cover's PNG bytes, keyed by ID.
var demoCoverPNG = map[string][]byte{}

func init() {
	for _, d := range demoDefs {
		demoAudio[d.ID] = mustAsset(d.Audio)
		demoCoverPNG[d.ID] = mustAsset(d.Cover)
	}
}

func mustAsset(name string) []byte {
	b, err := assetsFS.ReadFile(name)
	if err != nil {
		panic("missing embedded asset: " + name)
	}
	return b
}

// formatClock formats a duration as m:ss (or h:mm:ss).
func formatClock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	total := int(d / time.Second)
	if total >= 3600 {
		return itoa(total/3600) + ":" + pad2((total%3600)/60) + ":" + pad2(total%60)
	}
	return itoa(total/60) + ":" + pad2(total%60)
}

func formatClockSec(sec float64) string {
	if sec < 0 || sec != sec {
		sec = 0
	}
	return formatClock(time.Duration(sec * float64(time.Second)))
}

func pad2(n int) string {
	if n < 10 {
		return "0" + itoa(n)
	}
	return itoa(n)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func formatLong(sec float64) string {
	s := int(sec + 0.5)
	if s >= 3600 {
		return itoa(s/3600) + " 小时 " + itoa((s%3600)/60) + " 分钟"
	}
	if s >= 60 {
		return itoa(s/60) + " 分 " + itoa(s%60) + " 秒"
	}
	return itoa(s) + " 秒"
}
