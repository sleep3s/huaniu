package main

import (
	"bytes"
	"io"
	"math/rand/v2"
	"os"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/aac"
	_ "github.com/egoist/mygo/audio/aiff"
	_ "github.com/egoist/mygo/audio/flac"
	_ "github.com/egoist/mygo/audio/mp3"
	_ "github.com/egoist/mygo/audio/mp4"
	_ "github.com/egoist/mygo/audio/vorbis"
)

/* =========================================================
 * 播放引擎：Go 原生音频输出（不经过浏览器/WebView）
 * ========================================================= */

const peaksPerSec = 50

type peaksEntry struct {
	mu      sync.Mutex
	loading bool
	done    bool
	peaks   []audio.Peak
}

func (e *peaksEntry) snapshot() []audio.Peak {
	if e == nil {
		return nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.done {
		return nil
	}
	return e.peaks
}

// peaksFor returns the cached peak envelope of a track, computing it once in the background.
func (a *App) peaksFor(t *Track) *peaksEntry {
	if t == nil {
		return nil
	}
	a.peaksMu.Lock()
	e := a.peaks[t.ID]
	if e == nil {
		e = &peaksEntry{}
		a.peaks[t.ID] = e
	}
	a.peaksMu.Unlock()
	e.mu.Lock()
	if !e.done && !e.loading {
		e.loading = true
		go a.computePeaks(t, e)
	}
	e.mu.Unlock()
	return e
}

func (a *App) computePeaks(t *Track, e *peaksEntry) {
	defer func() {
		e.mu.Lock()
		e.loading = false
		e.mu.Unlock()
	}()
	var r io.ReadSeeker
	if t.Demo {
		r = bytes.NewReader(demoAudio[t.ID])
	} else {
		f, err := os.Open(t.Src)
		if err != nil {
			return
		}
		defer f.Close()
		r = f
	}
	d, _, err := audio.NewDecoder(r)
	if err != nil {
		return
	}
	fpp := d.SampleRate() / peaksPerSec
	if fpp < 1 {
		fpp = 1
	}
	peaks, _, err := audio.ReadPeaks(d, fpp)
	if err != nil || len(peaks) == 0 {
		return
	}
	e.mu.Lock()
	e.peaks = peaks
	e.done = true
	e.mu.Unlock()
}

func (a *App) startPeaksForCurrentIfNeeded() {
	if t := a.currentPeek(); t != nil {
		a.peaksFor(t)
	}
}

/* ---------------- 引擎状态（由 UI 线程管理，跨线程只读） ---------------- */

func (a *App) engine() *audio.Player {
	a.engMu.Lock()
	defer a.engMu.Unlock()
	return a.eng
}

func (a *App) engineTrackID() string {
	a.engMu.Lock()
	defer a.engMu.Unlock()
	return a.engTrack
}

func (a *App) engineDuration() time.Duration {
	if p := a.engine(); p != nil {
		if d := p.Duration(); d > 0 {
			return d
		}
	}
	return 0
}

// playPos is safe to call from painting and the ticker goroutine.
func (a *App) playPos() time.Duration {
	p := a.engine()
	if p == nil {
		return 0
	}
	return p.Position()
}

func (a *App) playPosSec() float64 { return a.playPos().Seconds() }

func (a *App) effectiveVolume() float64 {
	if a.muted.Peek() {
		return 0
	}
	return a.volume.Peek()
}

func (a *App) setPlaying(v bool) {
	a.playing.Set(v)
	mygo.NowPlaying.Sync()
}

// stopEngine detaches and closes the current stream.
func (a *App) stopEngine() {
	a.engMu.Lock()
	p := a.eng
	rel := a.engRelease
	a.eng = nil
	a.engTrack = ""
	a.engRelease = nil
	a.engMu.Unlock()
	if rel != nil {
		rel()
	}
	if p != nil {
		p.Pause()
		p.Close()
	}
	mygo.NowPlaying.Clear()
}

// selectTrack loads a track into the engine. With autoplay false it prepares the
// track paused (used for the initial view and when removing the playing song).
func (a *App) selectTrack(id string, autoplay bool) {
	t := a.trackByID(id)
	if t == nil {
		return
	}
	if a.engineTrackID() == id && a.engine() != nil {
		if autoplay {
			a.resume()
		}
		return
	}
	var r io.ReadSeeker
	if t.Demo {
		r = bytes.NewReader(demoAudio[t.ID])
	} else {
		f, err := os.Open(t.Src)
		if err != nil {
			a.toast("无法打开文件：" + err.Error())
			return
		}
		r = f
	}
	p, err := audio.OpenStream(r)
	if err != nil {
		if f, ok := r.(*os.File); ok {
			f.Close()
		}
		a.toast("这首歌无法播放：" + err.Error())
		return
	}
	p.SetPrimary(true)
	p.SetVolume(a.effectiveVolume())

	a.engMu.Lock()
	old := a.eng
	oldRelease := a.engRelease
	a.eng = p
	a.engTrack = id
	a.engRelease = nil
	a.engMu.Unlock()
	if oldRelease != nil {
		oldRelease()
	}
	if old != nil {
		old.Pause()
		old.Close()
	}

	a.currentID.Set(id)
	a.posSec.Set(0)
	a.seek.Set(0)
	a.lyricIdx.Set(-1)
	a.lyrics.Set(t.lyrics)
	a.applyAccent(a.paletteForTrack(t))

	if d := p.Duration(); d > 0 {
		t.dur.Set(d.Seconds())
	}
	a.engMu.Lock()
	a.engRelease = mygo.NowPlaying.Control(p)
	a.engMu.Unlock()
	a.updateNowPlaying(t, p)
	a.peaksFor(t)
	a.saveConfig()

	p.OnEnd(func() {
		if a.win != nil {
			a.win.Update(func() { a.handleEnded(id, p) })
		}
	})

	if autoplay {
		p.Play()
		a.setPlaying(true)
	} else {
		a.setPlaying(false)
	}
}

func (a *App) updateNowPlaying(t *Track, p *audio.Player) {
	info := mygo.NowPlayingInfo{
		Title:    t.Title,
		Artist:   t.Artist,
		Album:    t.Album,
		Artwork:  t.coverData,
		Duration: p.Duration(),
		Commands: mygo.MediaPlay | mygo.MediaPause | mygo.MediaNext | mygo.MediaPrevious | mygo.MediaStop | mygo.MediaSeek,
	}
	mygo.NowPlaying.Set(info)
}

func (a *App) togglePlay() {
	p := a.engine()
	if p == nil {
		id := a.currentID.Peek()
		if id == "" && len(a.all) > 0 {
			id = a.all[0].ID
		}
		if id != "" {
			a.selectTrack(id, true)
		}
		return
	}
	if p.Playing() {
		a.pause()
	} else {
		a.resume()
	}
}

func (a *App) resume() {
	p := a.engine()
	if p == nil {
		return
	}
	p.Play()
	a.setPlaying(true)
}

func (a *App) pause() {
	p := a.engine()
	if p == nil {
		return
	}
	p.Pause()
	a.setPlaying(false)
}

func (a *App) seekTo(d time.Duration) {
	p := a.engine()
	if p == nil {
		return
	}
	if d < 0 {
		d = 0
	}
	if dur := p.Duration(); dur > 0 && d > dur-50*time.Millisecond {
		d = dur - 50*time.Millisecond
	}
	p.Seek(d)
	a.posSec.Set(d.Seconds())
	a.syncLyric(d.Seconds())
}

func (a *App) seekBy(delta time.Duration) {
	a.seekTo(a.playPos() + delta)
}

// seekToFraction jumps to a relative position (0..1) of the current track.
func (a *App) seekToFraction(frac float64) {
	dur := a.engineDuration()
	if dur <= 0 {
		return
	}
	a.seekTo(time.Duration(clamp01(frac) * float64(dur)))
}

// seekToFractionIfFar seeks only when the target is meaningfully away from the
// heard position, so ticker updates of the slider never cause a seek.
func (a *App) seekToFractionIfFar(frac float64) {
	dur := a.engineDuration()
	if dur <= 0 {
		return
	}
	target := time.Duration(clamp01(frac) * float64(dur))
	if diff := target - a.playPos(); diff > 400*time.Millisecond || diff < -400*time.Millisecond {
		a.seekTo(target)
	}
}

// step chooses the next or previous track ID according to shuffle and repeat.
func (a *App) step(dir int, manual bool) string {
	if len(a.all) == 0 {
		return ""
	}
	cur := a.currentID.Peek()
	idx := -1
	for i, t := range a.all {
		if t.ID == cur {
			idx = i
			break
		}
	}
	if dir > 0 {
		if a.shuffle.Peek() && len(a.all) > 1 {
			j := rand.IntN(len(a.all))
			if a.all[j].ID == cur {
				j = (j + 1) % len(a.all)
			}
			return a.all[j].ID
		}
		if idx == -1 {
			return a.all[0].ID
		}
		if idx+1 < len(a.all) {
			return a.all[idx+1].ID
		}
		if manual || a.repeat.Peek() == "all" {
			return a.all[0].ID
		}
		return ""
	}
	if a.shuffle.Peek() {
		for len(a.history) > 0 {
			h := a.history[len(a.history)-1]
			a.history = a.history[:len(a.history)-1]
			if h != cur && a.trackByID(h) != nil {
				return h
			}
		}
	}
	if idx == -1 {
		return a.all[len(a.all)-1].ID
	}
	return a.all[(idx-1+len(a.all))%len(a.all)].ID
}

func (a *App) next(manual bool) {
	cur := a.currentID.Peek()
	id := a.step(1, manual)
	if id == "" {
		return
	}
	if a.shuffle.Peek() && cur != "" {
		a.history = append(a.history, cur)
	}
	if id == cur {
		a.seekTo(0)
		if p := a.engine(); p != nil && !p.Playing() {
			a.resume()
		}
		return
	}
	a.selectTrack(id, true)
}

func (a *App) prev() {
	cur := a.currentID.Peek()
	if cur == "" {
		return
	}
	if a.playPos() > 3*time.Second {
		a.seekTo(0)
		return
	}
	id := a.step(-1, true)
	if id != "" && id != cur {
		a.selectTrack(id, true)
	} else {
		a.seekTo(0)
	}
}

func (a *App) handleEnded(id string, p *audio.Player) {
	if a.engine() != p {
		return
	}
	if a.repeat.Peek() == "one" {
		p.Seek(0)
		p.Play()
		a.posSec.Set(0)
		a.setPlaying(true)
		return
	}
	nextID := a.step(1, false)
	if nextID == "" {
		a.setPlaying(false)
		if t := a.trackByID(id); t != nil {
			dur := t.dur.Peek()
			a.posSec.Set(dur)
			a.seek.Set(1)
			a.syncLyric(dur)
		}
		return
	}
	if nextID == id { // single track with repeat-all or shuffle
		p.Seek(0)
		p.Play()
		a.posSec.Set(0)
		a.setPlaying(true)
		return
	}
	a.selectTrack(nextID, true)
}

func (a *App) toggleShuffle() {
	v := !a.shuffle.Peek()
	a.shuffle.Set(v)
	if !v {
		a.history = nil
	}
	a.saveConfig()
	if v {
		a.toast("随机播放已开启")
	} else {
		a.toast("随机播放已关闭")
	}
}

func repeatLabel(mode string) string {
	switch mode {
	case "all":
		return "列表循环"
	case "one":
		return "单曲循环"
	}
	return "关闭"
}

func (a *App) cycleRepeat() {
	next := "off"
	switch a.repeat.Peek() {
	case "off":
		next = "all"
	case "all":
		next = "one"
	}
	a.repeat.Set(next)
	a.saveConfig()
	a.toast("循环模式：" + repeatLabel(next))
}

func (a *App) applyVolumeNow() {
	v := a.volume.Peek()
	if a.muted.Peek() {
		v = 0
	}
	if p := a.engine(); p != nil {
		p.SetVolume(v)
	}
}

func (a *App) toggleMute() {
	a.muted.Set(!a.muted.Peek())
	a.applyVolumeNow()
	a.saveConfig()
	if a.muted.Peek() {
		a.toast("已静音")
	} else {
		a.toast("已取消静音")
	}
}

func (a *App) nudgeVolume(delta float64) {
	v := clamp01(a.volume.Peek() + delta)
	a.volume.Set(v)
	a.muted.Set(false)
	a.applyVolumeNow()
	a.saveConfig()
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (a *App) toggleLike(id string) {
	t := a.trackByID(id)
	if t == nil {
		return
	}
	v := !t.liked.Peek()
	t.liked.Set(v)
	a.saveConfig()
	if v {
		a.toast("已收藏《" + t.Title + "》")
	} else {
		a.toast("已取消收藏《" + t.Title + "》")
	}
}

// syncLyric derives the highlighted lyric line from the playback position.
// Must run on the UI thread.
func (a *App) syncLyric(posSec float64) {
	lines := a.lyrics.Peek()
	idx := -1
	for i, l := range lines {
		if posSec+0.03 >= l.At.Seconds() {
			idx = i
		} else {
			break
		}
	}
	if idx != a.lyricIdx.Peek() {
		a.lyricIdx.Set(idx)
	}
}

// toggleLineSeek seeks to a lyric line and starts playing when paused.
func (a *App) seekToLine(i int) {
	lines := a.lyrics.Peek()
	if i < 0 || i >= len(lines) {
		return
	}
	a.seekTo(lines[i].At + 10*time.Millisecond)
	if p := a.engine(); p != nil && !p.Playing() {
		a.resume()
	}
}

// startTicker keeps the progress, time labels and lyrics in sync with the audio clock.
func (a *App) startTicker() {
	go func() {
		tk := time.NewTicker(200 * time.Millisecond)
		defer tk.Stop()
		for range tk.C {
			if a.win == nil {
				continue
			}
			p := a.engine()
			if p == nil {
				continue
			}
			pos := p.Position().Seconds()
			dur := p.Duration().Seconds()
			if dur <= 0 {
				continue
			}
			frac := pos / dur
			if frac < 0 {
				frac = 0
			}
			if frac > 1 {
				frac = 1
			}
			a.win.Update(func() {
				if a.engine() != p {
					return
				}
				a.posSec.Set(pos)
				if !a.seekDrag.Load() {
					a.seek.Set(frac)
				}
				a.syncLyric(pos)
			})
		}
	}()
}

// initNowPlaying wires lock-screen / media-key commands (next, previous, stop, seek).
func (a *App) initNowPlaying() {
	mygo.NowPlaying.OnCommand(func(cmd mygo.MediaCommand, position time.Duration) {
		if a.win == nil {
			return
		}
		a.win.Update(func() {
			switch cmd {
			case mygo.MediaNext:
				a.next(true)
			case mygo.MediaPrevious:
				a.prev()
			case mygo.MediaStop:
				a.pause()
				a.seekTo(0)
			case mygo.MediaSeek:
				a.seekTo(position)
			}
		})
	})
}
