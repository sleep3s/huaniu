package main

import (
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

/* =========================================================
 * 歌曲库（用户自定义歌单）：创建、重命名、删除、增删歌曲
 * ========================================================= */

// Playlist is a user-created collection of tracks. Instances are replaced
// (never mutated) when edited so the UI can react to the new pointer.
type Playlist struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	TrackIDs []string `json:"trackIds"`
}

func (p *Playlist) hasTrack(id string) bool {
	if p == nil {
		return false
	}
	for _, x := range p.TrackIDs {
		if x == id {
			return true
		}
	}
	return false
}

func (p *Playlist) indexOf(id string) int {
	if p == nil {
		return -1
	}
	for i, x := range p.TrackIDs {
		if x == id {
			return i
		}
	}
	return -1
}

// loadPlaylists filters malformed entries out of the saved config.
func loadPlaylists(list []Playlist) []*Playlist {
	out := make([]*Playlist, 0, len(list))
	seen := map[string]bool{}
	for _, p := range list {
		p.ID = strings.TrimSpace(p.ID)
		p.Name = strings.TrimSpace(p.Name)
		if p.ID == "" || p.Name == "" || seen[p.ID] {
			continue
		}
		if p.TrackIDs == nil {
			p.TrackIDs = []string{}
		}
		seen[p.ID] = true
		cp := p
		out = append(out, &cp)
	}
	return out
}

func (a *App) savedPlaylists() []Playlist {
	out := make([]Playlist, 0, len(a.playlists))
	for _, pl := range a.playlists {
		out = append(out, Playlist{
			ID:       pl.ID,
			Name:     pl.Name,
			TrackIDs: append([]string{}, pl.TrackIDs...),
		})
	}
	return out
}

func (a *App) publishPlaylists() {
	if a.pls == nil {
		return
	}
	a.pls.Set(append([]*Playlist(nil), a.playlists...))
}

// playlistByID returns the playlist and subscribes to playlist changes.
func (a *App) playlistByID(id string) *Playlist {
	if a.pls == nil {
		return a.playlistByIDPeek(id)
	}
	for _, pl := range a.pls.Get() {
		if pl.ID == id {
			return pl
		}
	}
	return nil
}

func (a *App) playlistByIDPeek(id string) *Playlist {
	for _, pl := range a.playlists {
		if pl.ID == id {
			return pl
		}
	}
	return nil
}

func (a *App) playlistIndex(id string) int {
	for i, pl := range a.playlists {
		if pl.ID == id {
			return i
		}
	}
	return -1
}

// currentPlaylist resolves the playlist shown by the current view (binding-safe).
func (a *App) currentPlaylist() *Playlist {
	v := a.view.Get()
	if !strings.HasPrefix(v, "pl:") {
		return nil
	}
	return a.playlistByID(strings.TrimPrefix(v, "pl:"))
}

func (a *App) currentPlaylistPeek() *Playlist {
	v := a.view.Peek()
	if !strings.HasPrefix(v, "pl:") {
		return nil
	}
	return a.playlistByIDPeek(strings.TrimPrefix(v, "pl:"))
}

// isPlaylistView reports whether the current view is a user playlist.
func (a *App) isPlaylistView() bool {
	v := a.view.Get()
	return strings.HasPrefix(v, "pl:") && a.playlistByID(strings.TrimPrefix(v, "pl:")) != nil
}

// playlistCount is the number of playlist tracks present in the library.
func (a *App) playlistCount(id string) int {
	pl := a.playlistByID(id)
	if pl == nil {
		return 0
	}
	have := map[string]bool{}
	for _, t := range a.tracks.Get() {
		have[t.ID] = true
	}
	n := 0
	for _, tid := range pl.TrackIDs {
		if have[tid] {
			n++
		}
	}
	return n
}

func (a *App) validatePlaylistName(raw, excludeID string) (string, string) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", "请输入歌曲库名称"
	}
	if utf8.RuneCountInString(name) > 24 {
		return "", "名称请控制在 24 个字以内"
	}
	for _, pl := range a.playlists {
		if pl.ID != excludeID && strings.EqualFold(pl.Name, name) {
			return "", "已经有同名歌曲库「" + name + "」"
		}
	}
	return name, ""
}

func (a *App) newPlaylistID() string {
	for {
		id := "pl-" + strconv.FormatInt(time.Now().UnixNano(), 36)
		if a.playlistByIDPeek(id) == nil {
			return id
		}
	}
}

// createPlaylist adds a playlist and returns it; errMsg is non-empty on failure.
func (a *App) createPlaylist(rawName string, addTrackIDs ...string) (*Playlist, string) {
	name, errMsg := a.validatePlaylistName(rawName, "")
	if errMsg != "" {
		return nil, errMsg
	}
	pl := &Playlist{ID: a.newPlaylistID(), Name: name, TrackIDs: []string{}}
	for _, id := range addTrackIDs {
		if a.trackByID(id) != nil && !pl.hasTrack(id) {
			pl.TrackIDs = append(pl.TrackIDs, id)
		}
	}
	a.playlists = append(a.playlists, pl)
	a.publishPlaylists()
	a.saveConfig()
	return pl, ""
}

func (a *App) renamePlaylist(id, rawName string) string {
	idx := a.playlistIndex(id)
	if idx < 0 {
		return "歌曲库不存在"
	}
	name, errMsg := a.validatePlaylistName(rawName, id)
	if errMsg != "" {
		return errMsg
	}
	if name == a.playlists[idx].Name {
		return ""
	}
	cp := *a.playlists[idx]
	cp.Name = name
	a.playlists[idx] = &cp
	a.publishPlaylists()
	a.saveConfig()
	return ""
}

func (a *App) deletePlaylist(id string) {
	idx := a.playlistIndex(id)
	if idx < 0 {
		return
	}
	name := a.playlists[idx].Name
	a.playlists = append(a.playlists[:idx], a.playlists[idx+1:]...)
	if a.view.Peek() == "pl:"+id {
		a.view.Set("all")
	}
	a.publishPlaylists()
	a.saveConfig()
	a.toast("已删除歌曲库《" + name + "》")
}

// togglePlaylistTrack adds or removes a track; it returns whether it was added.
func (a *App) togglePlaylistTrack(plID, trackID string) (added bool, changed bool) {
	idx := a.playlistIndex(plID)
	if idx < 0 || a.trackByID(trackID) == nil {
		return false, false
	}
	old := a.playlists[idx]
	cp := Playlist{ID: old.ID, Name: old.Name, TrackIDs: append([]string{}, old.TrackIDs...)}
	if cp.hasTrack(trackID) {
		cp.TrackIDs = slices.DeleteFunc(cp.TrackIDs, func(x string) bool { return x == trackID })
	} else {
		cp.TrackIDs = append(cp.TrackIDs, trackID)
		added = true
	}
	a.playlists[idx] = &cp
	a.publishPlaylists()
	a.saveConfig()
	return added, true
}

// removeTrackFromPlaylist drops one track from a playlist and saves.
func (a *App) removeTrackFromPlaylist(plID, trackID string) {
	added, changed := a.togglePlaylistTrack(plID, trackID)
	if changed && !added {
		if pl := a.playlistByIDPeek(plID); pl != nil {
			if t := a.trackByID(trackID); t != nil {
				a.toast("已从《" + pl.Name + "》移除《" + t.Title + "》")
			}
		}
	}
}

// pruneTrackFromPlaylists cleans a removed library track out of all playlists.
func (a *App) pruneTrackFromPlaylists(trackID string) {
	changed := false
	for i, pl := range a.playlists {
		if pl.hasTrack(trackID) {
			cp := *pl
			cp.TrackIDs = slices.DeleteFunc(append([]string{}, pl.TrackIDs...), func(x string) bool { return x == trackID })
			a.playlists[i] = &cp
			changed = true
		}
	}
	if changed {
		a.publishPlaylists()
	}
}

// playlistMenuPick is one row of the "add to playlist" picker.
type playlistMenuPick struct {
	ID    string
	Name  string
	Count int
	Has   bool
}

// playlistPicksForTrack lists every playlist with membership of one track.
func (a *App) playlistPicksForTrack(trackID string) []playlistMenuPick {
	pls := a.pls.Get()
	out := make([]playlistMenuPick, 0, len(pls))
	for _, pl := range pls {
		out = append(out, playlistMenuPick{ID: pl.ID, Name: pl.Name, Count: a.playlistCount(pl.ID), Has: pl.hasTrack(trackID)})
	}
	return out
}

// playlistPick is one row of the "add songs" picker (a library track).
type playlistPick struct {
	ID     string
	Title  string
	Artist string
	In     bool
}

// picksForPlaylist lists all library tracks with their membership in a playlist.
func (a *App) picksForPlaylist(plID string) []playlistPick {
	pl := a.playlistByID(plID)
	tracks := a.tracks.Get()
	out := make([]playlistPick, 0, len(tracks))
	for _, t := range tracks {
		out = append(out, playlistPick{ID: t.ID, Title: t.Title, Artist: t.Artist, In: pl != nil && pl.hasTrack(t.ID)})
	}
	return out
}
