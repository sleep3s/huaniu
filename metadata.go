package main

import (
	"bytes"
	"encoding/binary"
	"hash/fnv"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

/* =========================================================
 * 元数据：ID3v2 / ID3v1 / FLAC / LRC
 * ========================================================= */

type TagInfo struct {
	Title, Artist, Album, Year string
	Cover                      []byte
	CoverMime                  string
	CoverType                  int
}

type LyricLine struct {
	At   time.Duration
	Text string
}

func syncsafe(b []byte) int {
	if len(b) < 4 {
		return 0
	}
	return int(b[0]&0x7f)<<21 | int(b[1]&0x7f)<<14 | int(b[2]&0x7f)<<7 | int(b[3]&0x7f)
}

func be32(b []byte) uint32 {
	if len(b) < 4 {
		return 0
	}
	return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
}

func validID3ID(id string) bool {
	if len(id) != 3 && len(id) != 4 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}

func cleanText(v string) string {
	v = strings.TrimRight(v, "\x00")
	v = strings.ReplaceAll(v, "\x00", " ")
	return strings.Join(strings.Fields(v), " ")
}

func decodeLatin1(b []byte) string {
	var sb strings.Builder
	for _, c := range b {
		if c == 0 {
			break
		}
		sb.WriteByte(c)
	}
	return sb.String()
}

func decodeUTF16(b []byte, bigEndian bool) string {
	u := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		var v uint16
		if bigEndian {
			v = uint16(b[i])<<8 | uint16(b[i+1])
		} else {
			v = uint16(b[i]) | uint16(b[i+1])<<8
		}
		u = append(u, v)
	}
	return string(utf16.Decode(u))
}

// decodeEncoded decodes the "encoding byte + payload" text of an ID3 frame.
func decodeEncoded(enc byte, b []byte) string {
	var raw string
	switch enc {
	case 0:
		raw = decodeLatin1(b)
	case 3:
		raw = string(b)
	case 1:
		if len(b) >= 2 && b[0] == 0xff && b[1] == 0xfe {
			raw = decodeUTF16(b[2:], false)
		} else if len(b) >= 2 && b[0] == 0xfe && b[1] == 0xff {
			raw = decodeUTF16(b[2:], true)
		} else {
			raw = decodeUTF16(b, false)
		}
	case 2:
		raw = decodeUTF16(b, true)
	default:
		raw = string(b)
	}
	parts := strings.Split(raw, "\x00")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			return cleanText(p)
		}
	}
	return ""
}

func decodeFrameText(payload []byte) string {
	if len(payload) < 1 {
		return ""
	}
	return decodeEncoded(payload[0], payload[1:])
}

func parsePictureFrame(id string, p []byte) (data []byte, mime string, typ int, ok bool) {
	if len(p) < 12 {
		return nil, "", 0, false
	}
	enc := p[0]
	i := 1
	if id == "PIC" {
		fmtName := strings.ToLower(string(p[1:4]))
		if fmtName == "jpg" {
			mime = "image/jpeg"
		} else {
			mime = "image/" + fmtName
		}
		i = 4
	} else {
		start := i
		for i < len(p) && p[i] != 0 {
			i++
		}
		mime = strings.ToLower(string(p[start:i]))
		i++
	}
	if mime == "" || len(mime) > 40 {
		mime = "image/jpeg"
	}
	if i >= len(p) {
		return nil, "", 0, false
	}
	typ = int(p[i])
	i++
	if enc == 0 || enc == 3 {
		for i < len(p) && p[i] != 0 {
			i++
		}
		i++
	} else {
		for i+1 < len(p) && !(p[i] == 0 && p[i+1] == 0) {
			i += 2
		}
		i += 2
	}
	if i >= len(p) {
		return nil, "", 0, false
	}
	out := make([]byte, len(p)-i)
	copy(out, p[i:])
	return out, mime, typ, len(out) > 0
}

func applyID3Frame(id string, payload []byte, info *TagInfo) {
	switch id {
	case "TIT2", "TT2":
		if v := decodeFrameText(payload); v != "" && info.Title == "" {
			info.Title = v
		}
	case "TPE1", "TP1":
		if v := decodeFrameText(payload); v != "" && info.Artist == "" {
			info.Artist = v
		}
	case "TALB", "TAL":
		if v := decodeFrameText(payload); v != "" && info.Album == "" {
			info.Album = v
		}
	case "TDRC", "TYER", "TYE":
		if v := decodeFrameText(payload); v != "" && info.Year == "" {
			info.Year = v
		}
	case "APIC", "PIC":
		data, mime, typ, ok := parsePictureFrame(id, payload)
		if ok && (info.Cover == nil || typ == 3) {
			info.Cover = data
			info.CoverMime = mime
			info.CoverType = typ
		}
	}
}

func parseID3v2(b []byte, info *TagInfo) {
	ver := b[3]
	flags := b[5]
	size := syncsafe(b[6:10])
	end := 10 + size
	if end > len(b) {
		end = len(b)
	}
	pos := 10
	if flags&0x40 != 0 && pos+4 <= end { // extended header
		if ver == 4 {
			pos += syncsafe(b[pos : pos+4])
		} else {
			pos += 4 + int(be32(b[pos:pos+4]))
		}
	}
	if ver == 2 {
		for pos+6 <= end {
			id := string(b[pos : pos+3])
			fsize := int(b[pos+3])<<16 | int(b[pos+4])<<8 | int(b[pos+5])
			if !validID3ID(id) || fsize <= 0 || pos+6+fsize > end {
				break
			}
			applyID3Frame(id, b[pos+6:pos+6+fsize], info)
			pos += 6 + fsize
		}
		return
	}
	for pos+10 <= end {
		id := string(b[pos : pos+4])
		if !validID3ID(id) {
			break
		}
		var fsize int
		if ver == 4 {
			fsize = syncsafe(b[pos+4 : pos+8])
		} else {
			fsize = int(be32(b[pos+4 : pos+8]))
		}
		if fsize <= 0 || fsize > len(b) || pos+10+fsize > end {
			alt := int(be32(b[pos+4 : pos+8]))
			if ver == 4 && alt > 0 && pos+10+alt <= end {
				fsize = alt
			} else {
				break
			}
		}
		applyID3Frame(id, b[pos+10:pos+10+fsize], info)
		pos += 10 + fsize
	}
}

func parseID3v1(tail []byte, info *TagInfo) {
	if len(tail) < 128 {
		return
	}
	t := tail[len(tail)-128:]
	if string(t[0:3]) != "TAG" {
		return
	}
	if info.Title == "" {
		info.Title = cleanText(decodeLatin1(t[3:33]))
	}
	if info.Artist == "" {
		info.Artist = cleanText(decodeLatin1(t[33:63]))
	}
	if info.Album == "" {
		info.Album = cleanText(decodeLatin1(t[63:93]))
	}
}

func parseVorbisComment(block []byte, info *TagInfo) {
	if len(block) < 8 {
		return
	}
	off := 0
	vlen := int(binary.LittleEndian.Uint32(block[off : off+4]))
	off += 4 + vlen
	if off+4 > len(block) {
		return
	}
	count := int(binary.LittleEndian.Uint32(block[off : off+4]))
	off += 4
	for i := 0; i < count && off+4 <= len(block); i++ {
		clen := int(binary.LittleEndian.Uint32(block[off : off+4]))
		off += 4
		if clen < 0 || off+clen > len(block) {
			break
		}
		entry := string(block[off : off+clen])
		off += clen
		eq := strings.IndexByte(entry, '=')
		if eq <= 0 {
			continue
		}
		key := strings.ToUpper(entry[:eq])
		val := strings.TrimSpace(entry[eq+1:])
		if val == "" {
			continue
		}
		switch key {
		case "TITLE":
			if info.Title == "" {
				info.Title = val
			}
		case "ARTIST":
			if info.Artist == "" {
				info.Artist = val
			}
		case "ALBUM":
			if info.Album == "" {
				info.Album = val
			}
		case "DATE":
			if info.Year == "" && len(val) >= 4 {
				info.Year = val[:4]
			}
		}
	}
}

func parseFlacPicture(block []byte, info *TagInfo) {
	if len(block) < 32 {
		return
	}
	off := 0
	typ := int(be32(block[off : off+4]))
	off += 4
	mlen := int(be32(block[off : off+4]))
	off += 4
	if mlen < 0 || off+mlen+4 > len(block) {
		return
	}
	mime := strings.ToLower(string(block[off : off+mlen]))
	off += mlen
	if mime == "" {
		mime = "image/jpeg"
	}
	dlen := int(be32(block[off : off+4]))
	off += 4
	if dlen < 0 || off+dlen > len(block) {
		return
	}
	off += dlen
	off += 16 // width, height, depth, colors
	if off+4 > len(block) {
		return
	}
	plen := int(be32(block[off : off+4]))
	off += 4
	if plen <= 0 || off+plen > len(block) {
		return
	}
	data := make([]byte, plen)
	copy(data, block[off:off+plen])
	if info.Cover == nil || typ == 3 {
		info.Cover = data
		info.CoverMime = mime
		info.CoverType = typ
	}
}

func parseFlac(b []byte, info *TagInfo) {
	pos := 4
	for pos+4 <= len(b) {
		h := b[pos]
		last := h&0x80 != 0
		typ := h & 0x7f
		n := int(b[pos+1])<<16 | int(b[pos+2])<<8 | int(b[pos+3])
		pos += 4
		if pos+n > len(b) {
			if typ != 4 && typ != 6 {
				break
			}
			n = len(b) - pos
		}
		block := b[pos : pos+n]
		switch typ {
		case 4:
			parseVorbisComment(block, info)
		case 6:
			parseFlacPicture(block, info)
		}
		pos += n
		if last {
			break
		}
	}
}

// parseTags reads whatever tags are available from a file's head (first few MB),
// optionally its last 128 bytes (ID3v1), and falls back to the file name.
func parseTags(head, tail []byte, fileName string) TagInfo {
	var info TagInfo
	if len(head) > 10 && string(head[0:3]) == "ID3" {
		parseID3v2(head, &info)
	} else if len(head) > 4 && string(head[0:4]) == "fLaC" {
		parseFlac(head, &info)
	}
	if info.Title == "" {
		parseID3v1(tail, &info)
	}
	base := fileName
	if i := strings.LastIndexByte(base, '.'); i > 0 {
		base = base[:i]
	}
	base = strings.TrimSpace(strings.ReplaceAll(base, "_", " "))
	if info.Title == "" {
		if i := strings.Index(base, " - "); i > 0 {
			if info.Artist == "" {
				info.Artist = strings.TrimSpace(base[:i])
			}
			info.Title = strings.TrimSpace(base[i+3:])
		} else {
			info.Title = base
		}
	}
	if info.Artist == "" {
		info.Artist = "未知艺人"
	}
	if info.Album == "" {
		info.Album = "未知专辑"
	}
	return info
}

/* ---------------- LRC ---------------- */

var lrcTagRe = regexp.MustCompile(`\[(\d{1,3}):(\d{1,2})(?:[.:](\d{1,3}))?\]`)

func parseLRC(text string) []LyricLine {
	var out []LyricLine
	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		matches := lrcTagRe.FindAllStringSubmatch(raw, -1)
		if len(matches) == 0 {
			continue
		}
		content := strings.TrimSpace(lrcTagRe.ReplaceAllString(raw, ""))
		if content == "" {
			continue
		}
		for _, m := range matches {
			min, _ := strconv.Atoi(m[1])
			sec, _ := strconv.Atoi(m[2])
			frac := 0.0
			if m[3] != "" {
				f, _ := strconv.Atoi(m[3])
				frac = float64(f) / math.Pow(10, float64(len(m[3])))
			}
			at := time.Duration(min)*time.Minute + time.Duration(sec)*time.Second + time.Duration(frac*float64(time.Second))
			out = append(out, LyricLine{At: at, Text: content})
		}
	}
	// sort & dedupe
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].At < out[j-1].At; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	dedup := out[:0]
	for _, l := range out {
		if n := len(dedup); n > 0 && absDur(dedup[n-1].At-l.At) < 20*time.Millisecond && dedup[n-1].Text == l.Text {
			continue
		}
		dedup = append(dedup, l)
	}
	return dedup
}

func absDur(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

/* =========================================================
 * 颜色与调色板
 * ========================================================= */

type Palette struct {
	A, B       s.Color
	HexA, HexB string
	Hue        float64
}

func hslToRGB(h, sat, l float64) (uint8, uint8, uint8) {
	h = math.Mod(math.Mod(h, 360)+360, 360)
	c := (1 - math.Abs(2*l-1)) * sat
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch int(h / 60) {
	case 0:
		r, g, b = c, x, 0
	case 1:
		r, g, b = x, c, 0
	case 2:
		r, g, b = 0, c, x
	case 3:
		r, g, b = 0, x, c
	case 4:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	clamp8 := func(v float64) uint8 {
		v = (v + m) * 255
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return uint8(math.Round(v))
	}
	return clamp8(r), clamp8(g), clamp8(b)
}

func rgbToHue(r, g, b uint8) (h, sat, lum float64) {
	rf, gf, bf := float64(r)/255, float64(g)/255, float64(b)/255
	mx := math.Max(rf, math.Max(gf, bf))
	mn := math.Min(rf, math.Min(gf, bf))
	lum = (mx + mn) / 2
	if mx == mn {
		return 0, 0, lum
	}
	d := mx - mn
	if lum > 0.5 {
		sat = d / (2 - mx - mn)
	} else {
		sat = d / (mx + mn)
	}
	switch mx {
	case rf:
		h = math.Mod((gf-bf)/d+6, 6)
	case gf:
		h = (bf-rf)/d + 2
	default:
		h = (rf-gf)/d + 4
	}
	return h * 60, sat, lum
}

func rgbHex(r, g, b uint8) string {
	const hexdigits = "0123456789abcdef"
	out := []byte{'#', 0, 0, 0, 0, 0, 0}
	out[1] = hexdigits[r>>4]
	out[2] = hexdigits[r&0xf]
	out[3] = hexdigits[g>>4]
	out[4] = hexdigits[g&0xf]
	out[5] = hexdigits[b>>4]
	out[6] = hexdigits[b&0xf]
	return string(out)
}

func makePalette(h1, h2 float64) Palette {
	r1, g1, b1 := hslToRGB(h1, 0.82, 0.65)
	r2, g2, b2 := hslToRGB(h2, 0.80, 0.63)
	h := math.Mod(math.Mod(h1, 360)+360, 360)
	return Palette{
		A: s.RGB(r1, g1, b1), B: s.RGB(r2, g2, b2),
		HexA: rgbHex(r1, g1, b1), HexB: rgbHex(r2, g2, b2),
		Hue: h,
	}
}

func hashString(str string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(str))
	return h.Sum64()
}

func hashBase36(str string) string {
	return strconv.FormatUint(hashString(str), 36)
}

func paletteFromHex(a, b string) Palette {
	ca, err1 := s.ParseHex(a)
	cb, err2 := s.ParseHex(b)
	if err1 != nil {
		ca = s.RGB(255, 138, 91)
	}
	if err2 != nil {
		cb = s.RGB(255, 95, 162)
	}
	// derive the hue from the primary hex's RGB (used for procedural covers)
	r, g, bl := hexRGB(a)
	hue, _, _ := rgbToHue(r, g, bl)
	return Palette{A: ca, B: cb, HexA: a, HexB: b, Hue: hue}
}

func hexRGB(hex string) (uint8, uint8, uint8) {
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	if len(hex) != 6 {
		return 255, 138, 91
	}
	v, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return 255, 138, 91
	}
	return uint8(v >> 16), uint8(v >> 8), uint8(v)
}

func paletteFromString(str string) Palette {
	h := float64(hashString(str) % 360)
	return makePalette(h, h+44)
}

func paletteFromImage(img image.Image) (Palette, bool) {
	b := img.Bounds()
	w, hh := b.Dx(), b.Dy()
	if w == 0 || hh == 0 {
		return Palette{}, false
	}
	stepX := max(1, w/48)
	stepY := max(1, hh/48)
	var sx, sy, n float64
	var rSum, gSum, bSum float64
	for y := b.Min.Y; y < b.Max.Y; y += stepY {
		for x := b.Min.X; x < b.Max.X; x += stepX {
			r, g, bb, _ := img.At(x, y).RGBA()
			R, G, B := uint8(r>>8), uint8(g>>8), uint8(bb>>8)
			hue, sat, lum := rgbToHue(R, G, B)
			if sat > 0.22 && lum > 0.14 && lum < 0.9 {
				rad := hue * math.Pi / 180
				sx += math.Cos(rad) * sat
				sy += math.Sin(rad) * sat
				rSum += float64(R)
				gSum += float64(G)
				bSum += float64(B)
				n++
			}
		}
	}
	if n == 0 {
		return Palette{}, false
	}
	_ = rSum
	_ = gSum
	_ = bSum
	h := math.Atan2(sy, sx) * 180 / math.Pi
	return makePalette(h, h+44), true
}

/* =========================================================
 * 封面：解码、调色板、程序生成
 * ========================================================= */

// coverFromBytes decodes embedded cover art into a bitmap (max 512px), PNG/JPEG bytes
// for Now Playing and a palette pulled from its colors.
func coverFromBytes(data []byte) (ui.ImageSource, []byte, Palette, bool) {
	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, nil, Palette{}, false
	}
	bmp, err := ui.DecodeBitmapScaled(data, 512)
	if err != nil {
		return nil, nil, Palette{}, false
	}
	pal, ok := paletteFromImage(img)
	if !ok {
		pal = paletteFromString("cover")
	}
	out := data
	if format != "jpeg" && format != "png" {
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err == nil {
			out = buf.Bytes()
		}
	}
	return bmp, out, pal, true
}

// proceduralCover paints an abstract gradient cover whose hues follow the track's palette.
func proceduralCover(seed, title string, pal Palette) (ui.ImageSource, []byte) {
	const S = 360
	img := image.NewRGBA(image.Rect(0, 0, S, S))
	h := pal.Hue
	tr, tg, tb := hslToRGB(h, 0.52, 0.20)
	mr, mg, mb := hslToRGB(h+24, 0.58, 0.34)
	br, bg, bb := hslToRGB(h+62, 0.72, 0.52)

	type blob struct{ x, y, r, hue, a float64 }
	hs := hashString(seed + "x")
	next := func() uint64 {
		hs = hs*6364136223846793005 + 1442695040888963407
		return hs >> 16
	}
	blobs := make([]blob, 3)
	for i := range blobs {
		blobs[i] = blob{
			x:   float64(next() % S),
			y:   float64(next() % S),
			r:   80 + float64(next()%120),
			hue: h + 70 + float64(i*46),
			a:   0.5,
		}
	}
	ringCX, ringCY := 0.84*S, 0.2*S
	for y := 0; y < S; y++ {
		for x := 0; x < S; x++ {
			t := float64(x+y) / float64(2*S)
			var r, g, b float64
			if t < 0.55 {
				k := t / 0.55
				r, g, b = lerp(float64(tr), float64(mr), k), lerp(float64(tg), float64(mg), k), lerp(float64(tb), float64(mb), k)
			} else {
				k := (t - 0.55) / 0.45
				r, g, b = lerp(float64(mr), float64(br), k), lerp(float64(mg), float64(bg), k), lerp(float64(mb), float64(bb), k)
			}
			for _, bl := range blobs {
				dx, dy := float64(x)-bl.x, float64(y)-bl.y
				d2 := dx*dx + dy*dy
				if d2 < bl.r*bl.r {
					d := math.Sqrt(d2)
					w := math.Pow(1-d/bl.r, 2) * bl.a
					pr, pg, pb := hslToRGB(bl.hue, 0.9, 0.7)
					r = r*(1-w) + float64(pr)*w
					g = g*(1-w) + float64(pg)*w
					b = b*(1-w) + float64(pb)*w
				}
			}
			// concentric ring decoration
			dx, dy := float64(x)-ringCX, float64(y)-ringCY
			dist := math.Hypot(dx, dy)
			for i := 0; i < 4; i++ {
				if math.Abs(dist-(42+float64(i)*26)) < 1.1 {
					r = r*0.82 + 255*0.18
					g = g*0.82 + 255*0.18
					b = b*0.82 + 255*0.18
				}
			}
			// vignette
			vx := (float64(x) - S/2) / (S / 2)
			vy := (float64(y) - S/2) / (S / 2)
			if v := vx*vx + vy*vy; v > 0.95 {
				f := 1 - (v-0.95)*0.32
				r, g, b = r*f, g*f, b*f
			}
			img.SetRGBA(x, y, color.RGBA{R: clampByte(r), G: clampByte(g), B: clampByte(b), A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, nil
	}
	return ui.NewBitmap(img), buf.Bytes()
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func clampByte(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
