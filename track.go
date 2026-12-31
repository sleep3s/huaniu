package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// Track is one song in the library. Mutable fields the UI binds to are signals,
// so rows update in place without rebuilding.
type Track struct {
	ID       string
	Title    string
	Artist   string
	Album    string
	Year     string
	Src      string // filesystem path for local/desktop tracks; empty for demos (embedded audio)
	Demo     bool
	Desktop  bool
	Local    bool
	FileName string
	Size     int64

	dur       *ui.Signal[float64] // seconds
	liked     *ui.Signal[bool]
	cover     ui.ImageSource
	coverData []byte // PNG/JPEG bytes for Now Playing artwork
	pal       Palette
	lyrics    []LyricLine
}

// Duration follows the track's duration signal (for bindings and handlers alike).
func (t *Track) Duration() time.Duration {
	if t == nil {
		return 0
	}
	d := t.dur.Get()
	if d <= 0 {
		return 0
	}
	return time.Duration(d * float64(time.Second))
}

// DurationPeek reads the duration without subscribing.
func (t *Track) DurationPeek() float64 {
	if t == nil {
		return 0
	}
	return t.dur.Peek()
}

func (t *Track) Liked() bool {
	if t == nil {
		return false
	}
	return t.liked.Get()
}

func (t *Track) LikedPeek() bool {
	if t == nil {
		return false
	}
	return t.liked.Peek()
}

// savedState is what the app remembers between launches.
type savedState struct {
	Liked         map[string]bool `json:"liked"`
	Volume        float64         `json:"volume"`
	Shuffle       bool            `json:"shuffle"`
	Repeat        string          `json:"repeat"`
	Last          string          `json:"last"`
	Imported      []string        `json:"imported"`
	Skin          string          `json:"skin"`
	Viz           string          `json:"viz"`
	Playlists     []Playlist      `json:"playlists"`
	PanelExpanded bool            `json:"panelExpanded,omitempty"`
}

func (a *App) loadConfig() savedState {
	cfg := savedState{Volume: 0.8, Repeat: "off", Liked: map[string]bool{}, Skin: skins[0].Key, Viz: vizDefs[0].Key}
	dir, err := os.UserConfigDir()
	if err != nil {
		return cfg
	}
	a.cfgPath = filepath.Join(dir, appName, "state.json")
	b, err := os.ReadFile(a.cfgPath)
	if err != nil {
		return cfg
	}
	var loaded savedState
	if err := json.Unmarshal(b, &loaded); err != nil {
		return cfg
	}
	if loaded.Liked == nil {
		loaded.Liked = map[string]bool{}
	}
	if loaded.Volume < 0 || loaded.Volume > 1 {
		loaded.Volume = 0.8
	}
	if loaded.Volume == 0 && loaded.Repeat == "" {
		loaded.Volume = 0.8
	}
	switch loaded.Repeat {
	case "off", "all", "one":
	default:
		loaded.Repeat = "off"
	}
	loaded.Skin = skinByKey(loaded.Skin).Key
	loaded.Viz = vizByKey(loaded.Viz).Key
	return loaded
}

func (a *App) saveConfig() {
	if a.cfgPath == "" {
		return
	}
	liked := map[string]bool{}
	for _, t := range a.all {
		if t.liked.Peek() {
			liked[t.ID] = true
		}
	}
	skinKey := skins[0].Key
	if a.skinKey != nil {
		skinKey = a.skinKey.Peek()
	}
	vizKey := vizDefs[0].Key
	if a.vizKey != nil {
		vizKey = a.vizKey.Peek()
	}
	panelExpanded := false
	if a.panelCollapsed != nil {
		panelExpanded = !a.panelCollapsed.Peek()
	}
	cfg := savedState{
		Liked:         liked,
		Volume:        a.volume.Peek(),
		Shuffle:       a.shuffle.Peek(),
		Repeat:        a.repeat.Peek(),
		Last:          a.currentID.Peek(),
		Imported:      a.importedPaths,
		Skin:          skinKey,
		Viz:           vizKey,
		Playlists:     a.savedPlaylists(),
		PanelExpanded: panelExpanded,
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(a.cfgPath), 0o755); err != nil {
		return
	}
	_ = os.WriteFile(a.cfgPath, b, 0o644)
}

/* ---------------- 曲库查询辅助 ---------------- */

func (a *App) trackByID(id string) *Track {
	for _, t := range a.all {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// current returns the track shown, subscribing to the current ID (for bindings).
func (a *App) current() *Track {
	id := a.currentID.Get()
	for _, t := range a.all {
		if t.ID == id {
			return t
		}
	}
	return nil
}

func (a *App) currentPeek() *Track {
	id := a.currentID.Peek()
	for _, t := range a.all {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// refreshTracks publishes the library slice to the UI.
func (a *App) refreshTracks() {
	list := make([]*Track, len(a.all))
	copy(list, a.all)
	a.tracks.Set(list)
}

func (a *App) countAll() int {
	return len(a.tracks.Get())
}

func (a *App) countLiked() int {
	n := 0
	for _, t := range a.tracks.Get() {
		if t.liked.Get() {
			n++
		}
	}
	return n
}

// baseName lowercases a file name and strips its extension.
func baseName(name string) string {
	name = filepath.Base(name)
	name = strings.TrimSuffix(name, filepath.Ext(name))
	return strings.ToLower(strings.TrimSpace(name))
}

func isAudioFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mp3", ".flac", ".wav", ".m4a", ".ogg", ".aac", ".aiff", ".aif":
		return true
	}
	return false
}

func isLRCFile(name string) bool {
	return strings.EqualFold(filepath.Ext(name), ".lrc")
}
