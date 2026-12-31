package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/ui"
)

/* =========================================================
 * 曲库：示例曲目、扫描系统音乐目录、导入文件、歌词关联
 * ========================================================= */

const (
	scanLimit    = 300
	scanDepth    = 3
	tagHeadBytes = 3 << 20
	kindDesktop  = "desk"
	kindLocal    = "local"
)

// addDemoTracks builds the three embedded sample tracks and appends them to a.all.
// Called from newApp before signals are wired.
func (a *App) addDemoTracks() {
	for _, d := range demoDefs {
		bmp, _, _, ok := coverFromBytes(demoCoverPNG[d.ID])
		pal := paletteFromHex(d.Palette[0], d.Palette[1])
		if !ok || bmp == nil {
			bmp, _ = proceduralCover(d.ID, d.Title, pal)
		}
		t := &Track{
			ID: d.ID, Title: d.Title, Artist: d.Artist, Album: d.Album, Year: d.Year,
			Demo: true, FileName: d.Title, Size: int64(len(demoAudio[d.ID])),
			dur: ui.NewSignal(d.Seconds), liked: ui.NewSignal(a.cfg.Liked[d.ID]),
			cover: bmp, coverData: demoCoverPNG[d.ID], pal: pal,
			lyrics: parseLRC(d.Lyrics),
		}
		a.all = append(a.all, t)
	}
}

func rememberLrcMap(m map[string][]LyricLine, name string, lines []LyricLine) {
	if len(lines) == 0 {
		return
	}
	base := baseName(name)
	if base == "" {
		return
	}
	m[base] = lines
	if i := strings.Index(base, " - "); i > 0 {
		title := strings.TrimSpace(base[i+3:])
		if title != "" {
			m[title] = lines
		}
	}
}

func (a *App) rememberLrc(name string, lines []LyricLine) {
	a.lrcMu.Lock()
	if a.lrcByBase == nil {
		a.lrcByBase = map[string][]LyricLine{}
	}
	rememberLrcMap(a.lrcByBase, name, lines)
	a.lrcMu.Unlock()
}

func (a *App) lookupLrc(keys ...string) []LyricLine {
	a.lrcMu.RLock()
	defer a.lrcMu.RUnlock()
	for _, k := range keys {
		if k == "" {
			continue
		}
		if lines, ok := a.lrcByBase[strings.ToLower(strings.TrimSpace(k))]; ok {
			return lines
		}
	}
	return nil
}

// readSidecarLRC looks for a .lrc file next to an audio file.
func readSidecarLRC(audioPath string) []LyricLine {
	ext := filepath.Ext(audioPath)
	lrcPath := strings.TrimSuffix(audioPath, ext) + ".lrc"
	b, err := os.ReadFile(lrcPath)
	if err != nil {
		return nil
	}
	return parseLRC(string(b))
}

// buildFileTrack reads tags, cover art and lyrics for an audio file on disk.
// Safe to call off the UI thread: it only reads files and builds values.
func buildFileTrack(path, kind string, liked bool) *Track {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	f, err := os.Open(abs)
	if err != nil {
		return nil
	}
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		f.Close()
		return nil
	}
	size := st.Size()

	headLen := int64(tagHeadBytes)
	if size < headLen {
		headLen = size
	}
	head := make([]byte, headLen)
	n, _ := io.ReadFull(f, head)
	head = head[:n]

	var tail []byte
	if !bytes.HasPrefix(head, []byte("ID3")) && size > 128 && strings.EqualFold(filepath.Ext(abs), ".mp3") {
		tail = make([]byte, 128)
		if _, err := f.ReadAt(tail, size-128); err != nil {
			tail = nil
		}
	}
	f.Close()

	info := parseTags(head, tail, filepath.Base(abs))
	id := kind + ":" + hashBase36(abs)

	var bmp ui.ImageSource
	var coverData []byte
	var pal Palette
	if len(info.Cover) > 0 {
		if b, cd, p, ok := coverFromBytes(info.Cover); ok {
			bmp, coverData, pal = b, cd, p
		}
	}
	if bmp == nil {
		pal = paletteFromString(info.Title + info.Artist)
		bmp, coverData = proceduralCover(id, info.Title, pal)
	}

	lyrics := readSidecarLRC(abs)

	return &Track{
		ID: id, Title: info.Title, Artist: info.Artist, Album: info.Album, Year: info.Year,
		Src: abs, Desktop: kind == kindDesktop, Local: kind == kindLocal,
		FileName: filepath.Base(abs), Size: size,
		dur: ui.NewSignal(0.0), liked: ui.NewSignal(liked),
		cover: bmp, coverData: coverData, pal: pal, lyrics: lyrics,
	}
}

// commitTracks appends freshly built tracks that aren't already in the library.
// Must run on the UI thread (handler or Window.Update).
func (a *App) commitTracks(incoming []*Track, notify bool) int {
	added := 0
	for _, t := range incoming {
		if t == nil || a.trackByID(t.ID) != nil {
			continue
		}
		a.all = append(a.all, t)
		added++
	}
	if added == 0 {
		return 0
	}
	a.refreshTracks()
	a.saveConfig()
	if notify {
		a.toast("已导入 " + itoa(added) + " 首歌曲")
	}
	go a.probeDurations(incoming)
	a.startPeaksForCurrentIfNeeded()
	return added
}

// probeDurations fills in unknown durations off the UI thread.
func (a *App) probeDurations(tracks []*Track) {
	sem := make(chan struct{}, 2)
	for _, t := range tracks {
		if t == nil || t.Demo || t.DurationPeek() > 0 || t.Src == "" {
			continue
		}
		t := t
		sem <- struct{}{}
		go func() {
			defer func() { <-sem }()
			d := probeTrackDuration(t.Src)
			if d <= 0 {
				return
			}
			if a.win != nil {
				a.win.Update(func() {
					if t.dur.Peek() <= 0 {
						t.dur.Set(d.Seconds())
					}
				})
			}
		}()
	}
}

func probeTrackDuration(path string) time.Duration {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	p, err := audio.OpenStream(f)
	if err != nil {
		f.Close()
		return 0
	}
	d := p.Duration()
	p.Close()
	return d
}

/* ---------------- 扫描系统「音乐」文件夹 ---------------- */

func scanDesktopAudio(root string) []string {
	var out []string
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		if depth < 0 || len(out) >= scanLimit {
			return
		}
		ents, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		sort.Slice(ents, func(i, j int) bool { return ents[i].Name() < ents[j].Name() })
		for _, e := range ents {
			if len(out) >= scanLimit {
				return
			}
			name := e.Name()
			if strings.HasPrefix(name, ".") {
				continue
			}
			full := filepath.Join(dir, name)
			if e.IsDir() {
				walk(full, depth-1)
			} else if isAudioFile(name) {
				out = append(out, full)
			}
		}
	}
	walk(root, scanDepth)
	return out
}

// scanDesktop adds songs from ~/Music in the background, in small batches.
func (a *App) scanDesktop() {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	root := filepath.Join(home, "Music")
	files := scanDesktopAudio(root)
	if len(files) == 0 {
		return
	}
	a.win.Update(func() { a.scanning.Set(true) })
	defer a.win.Update(func() { a.scanning.Set(false) })

	var batch []*Track
	flush := func() {
		if len(batch) == 0 {
			return
		}
		b := batch
		batch = nil
		a.win.Update(func() {
			added := a.commitTracks(b, false)
			_ = added
			a.scanNote.Set("已从「音乐」收录 " + itoa(a.desktopCount()) + " 首")
		})
	}
	for _, path := range files {
		t := buildFileTrack(path, kindDesktop, false)
		if t == nil {
			continue
		}
		if t.lyrics == nil {
			if lines := a.lookupLrc(baseName(t.FileName), strings.ToLower(t.Title)); lines != nil {
				t.lyrics = append([]LyricLine(nil), lines...)
			}
		}
		batch = append(batch, t)
		if len(batch) >= 6 {
			flush()
		}
	}
	flush()
}

func (a *App) desktopCount() int {
	n := 0
	for _, t := range a.all {
		if t.Desktop {
			n++
		}
	}
	return n
}

/* ---------------- 导入：对话框、拖放、恢复 ---------------- */

func (a *App) importDialog() {
	go func() {
		files, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:  a.win,
			Title:   "导入音乐",
			Message: "选择音频文件或 .lrc 歌词文件（可多选）",
			Filters: []mygo.FileFilter{
				{Name: "音乐与歌词", Extensions: []string{"mp3", "flac", "wav", "m4a", "ogg", "aac", "aiff", "lrc"}},
				{Name: "所有文件", Extensions: []string{"*"}},
			},
			Multiple: true,
		})
		if err != nil || len(files) == 0 {
			return
		}
		a.win.Update(func() { a.importPaths(files) })
	}()
}

func (a *App) lrcDialog() {
	go func() {
		files, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:  a.win,
			Title:   "为当前歌曲选择 LRC 歌词",
			Filters: []mygo.FileFilter{{Name: "LRC 歌词", Extensions: []string{"lrc"}}, {Name: "所有文件", Extensions: []string{"*"}}},
		})
		if err != nil || len(files) == 0 {
			return
		}
		a.win.Update(func() { a.attachLRCFiles(files) })
	}()
}

// importPaths handles audio + lrc files chosen in a dialog or dropped on the window.
// Runs on the UI thread; heavy reading happens in a goroutine.
func (a *App) importPaths(paths []string) {
	var lrcPaths, audioPaths []string
	paths = expandDroppedPaths(paths)
	for _, p := range paths {
		switch {
		case isLRCFile(p):
			lrcPaths = append(lrcPaths, p)
		case isAudioFile(p):
			audioPaths = append(audioPaths, p)
		}
	}
	if len(lrcPaths) == 0 && len(audioPaths) == 0 {
		a.toast("没有发现可导入的音频或 .lrc 文件")
		return
	}

	a.toast("正在导入 " + itoa(len(audioPaths)) + " 首歌曲…")
	go func() {
		// 1) lyrics first
		lrcLines := map[string][]LyricLine{}
		for _, lp := range lrcPaths {
			b, err := os.ReadFile(lp)
			if err != nil {
				continue
			}
			lines := parseLRC(string(b))
			if len(lines) == 0 {
				continue
			}
			rememberLrcMap(lrcLines, filepath.Base(lp), lines)
		}
		// 2) audio
		var built []*Track
		for _, ap := range audioPaths {
			liked := false
			abs, _ := filepath.Abs(ap)
			id := kindLocal + ":" + hashBase36(abs)
			a.lrcMu.RLock()
			liked = a.cfg.Liked[id]
			a.lrcMu.RUnlock()
			t := buildFileTrack(ap, kindLocal, liked)
			if t != nil {
				built = append(built, t)
			}
		}
		a.win.Update(func() {
			for k, v := range lrcLines {
				a.rememberLrc(k, v)
			}
			added := 0
			var addedTracks []*Track
			for _, t := range built {
				if a.trackByID(t.ID) != nil {
					continue
				}
				// attach matching lyrics if not already set from a sidecar
				if len(t.lyrics) == 0 {
					if lines := a.lookupLrc(baseName(t.FileName), strings.ToLower(t.Title)); lines != nil {
						t.lyrics = append([]LyricLine(nil), lines...)
					}
				}
				a.all = append(a.all, t)
				addedTracks = append(addedTracks, t)
				added++
			}
			if added > 0 {
				for _, t := range addedTracks {
					if t.Local {
						a.addImportedPath(t.Src)
					}
				}
				a.refreshTracks()
				a.saveConfig()
				go a.probeDurations(addedTracks)
				a.startPeaksForCurrentIfNeeded()
				a.toast("已导入 " + itoa(added) + " 首歌曲")
				if a.currentID.Peek() == "" && len(a.all) > 0 {
					a.selectTrack(a.all[0].ID, false)
				}
			} else if len(lrcPaths) > 0 && len(audioPaths) == 0 {
				// only lyrics were dropped: attach to the current track
				a.attachLRCFromMap(lrcLines, lrcPaths[0])
			} else {
				a.toast("这些歌曲已经在曲库里了")
			}
			if len(lrcLines) > 0 && a.currentID.Peek() != "" {
				// refresh current lyrics if it matched by name
				a.syncLyricsSignalForCurrent()
			}
		})
	}()
}

func (a *App) addImportedPath(p string) {
	for _, q := range a.importedPaths {
		if q == p {
			return
		}
	}
	a.importedPaths = append(a.importedPaths, p)
}

// attachLRCFiles attaches chosen .lrc files to matching tracks, or to the current one.
func (a *App) attachLRCFiles(paths []string) {
	var last []LyricLine
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		lines := parseLRC(string(b))
		if len(lines) == 0 {
			continue
		}
		a.rememberLrc(filepath.Base(p), lines)
		last = lines
		base := baseName(p)
		var target *Track
		for _, t := range a.all {
			if !t.Demo && (baseName(t.FileName) == base || strings.ToLower(t.Title) == base) {
				target = t
				break
			}
		}
		if target == nil {
			target = a.currentPeek()
		}
		if target != nil {
			target.lyrics = lines
			if target.ID == a.currentID.Peek() {
				a.lyrics.Set(lines)
				a.lyricIdx.Set(-1)
				a.panel.Set("lyrics")
			}
		}
	}
	if last == nil {
		a.toast("没有在文件中找到歌词时间轴（需 [mm:ss] 格式）")
		return
	}
	a.toast("歌词已载入")
}

func (a *App) attachLRCFromMap(m map[string][]LyricLine, firstPath string) {
	var lines []LyricLine
	if len(m) > 0 {
		// prefer the file's own base name, else any
		for _, v := range m {
			lines = v
			break
		}
	}
	if lines == nil {
		a.toast("没有在文件中找到歌词时间轴（需 [mm:ss] 格式）")
		return
	}
	a.attachLinesToCurrent(lines)
}

func (a *App) attachLinesToCurrent(lines []LyricLine) {
	t := a.currentPeek()
	if t == nil {
		a.toast("请先选择一首歌曲")
		return
	}
	t.lyrics = lines
	if t.ID == a.currentID.Peek() {
		a.lyrics.Set(lines)
		a.lyricIdx.Set(-1)
		a.panel.Set("lyrics")
		a.syncLyric(a.posSec.Peek())
	}
	a.toast("已为《" + t.Title + "》载入 " + itoa(len(lines)) + " 行歌词")
}

// syncLyricsSignalForCurrent publishes the current track's lyrics to the lyrics signal.
func (a *App) syncLyricsSignalForCurrent() {
	t := a.currentPeek()
	if t == nil {
		return
	}
	a.lyrics.Set(t.lyrics)
	a.lyricIdx.Set(-1)
}

// handleDroppedFiles is the window-wide file drop handler.
func (a *App) handleDroppedFiles(files []string) {
	a.dragOver.Set(false)
	if len(files) == 0 {
		return
	}
	a.importPaths(files)
}

// expandDroppedPaths turns directories into the audio/lrc files inside them (depth 4).
func expandDroppedPaths(paths []string) []string {
	var out []string
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		if depth < 0 || len(out) >= 500 {
			return
		}
		ents, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range ents {
			if len(out) >= 500 {
				return
			}
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
			full := filepath.Join(dir, e.Name())
			if e.IsDir() {
				walk(full, depth-1)
			} else if isAudioFile(e.Name()) || isLRCFile(e.Name()) {
				out = append(out, full)
			}
		}
	}
	for _, p := range paths {
		st, err := os.Stat(p)
		if err != nil {
			continue
		}
		if st.IsDir() {
			walk(p, 4)
		} else {
			out = append(out, p)
		}
	}
	return out
}

// removeTrack removes a non-demo track from the library.
func (a *App) removeTrack(id string) {
	t := a.trackByID(id)
	if t == nil || t.Demo {
		return
	}
	idx := -1
	for i, x := range a.all {
		if x.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	wasCurrent := a.currentID.Peek() == id
	if wasCurrent {
		a.stopEngine()
	}
	a.all = append(a.all[:idx], a.all[idx+1:]...)
	// drop from imported list
	if t.Local {
		kept := a.importedPaths[:0]
		for _, p := range a.importedPaths {
			if p != t.Src {
				kept = append(kept, p)
			}
		}
		a.importedPaths = kept
	}
	a.history = removeFromHistory(a.history, id)
	a.pruneTrackFromPlaylists(id)
	a.refreshTracks()
	if wasCurrent {
		a.setPlaying(false)
		if len(a.all) > 0 {
			next := a.all[min(idx, len(a.all)-1)]
			a.selectTrack(next.ID, false)
		} else {
			a.currentID.Set("")
		}
	}
	a.saveConfig()
	a.toast("已移除《" + t.Title + "》")
}

func removeFromHistory(h []string, id string) []string {
	out := h[:0]
	for _, x := range h {
		if x != id {
			out = append(out, x)
		}
	}
	return out
}

// restoreImported re-adds audio files imported in previous sessions.
func (a *App) restoreImported() {
	paths := append([]string(nil), a.importedPaths...)
	if len(paths) == 0 {
		return
	}
	go func() {
		var built []*Track
		for _, p := range paths {
			if st, err := os.Stat(p); err != nil || st.IsDir() {
				continue
			}
			if t := buildFileTrack(p, kindLocal, false); t != nil {
				built = append(built, t)
			}
		}
		if len(built) == 0 {
			return
		}
		a.win.Update(func() {
			a.commitTracks(built, false)
			a.pruneImported()
		})
	}()
}

// pruneImported drops imported paths whose files no longer exist.
func (a *App) pruneImported() {
	kept := a.importedPaths[:0]
	for _, p := range a.importedPaths {
		if _, err := os.Stat(p); err == nil {
			kept = append(kept, p)
		}
	}
	a.importedPaths = kept
}
