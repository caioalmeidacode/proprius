package overlay

import (
	"embed"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"math"
	"strconv"
)

//go:embed glyphs
var glyphFiles embed.FS

type style string

const (
	styleTitle style = "title"
	styleLabel style = "label"
	styleValue style = "value"
	styleLead  style = "lead"
	styleHuge  style = "huge"
)

type face struct {
	Cap    int               `json:"cap"`
	Glyphs map[string][7]int `json:"glyphs"`
}

type atlas struct {
	scale float64
	mask  *image.Gray
	faces map[style]face
}

var atlasScales = []struct {
	name  string
	scale float64
}{{"100", 1}, {"125", 1.25}, {"150", 1.5}, {"200", 2}}

func loadAtlas(screenHeight int) (*atlas, error) {
	want := float64(screenHeight) / 1080
	pick := atlasScales[0]
	for _, s := range atlasScales {
		if math.Abs(s.scale-want) < math.Abs(pick.scale-want) {
			pick = s
		}
	}
	a := &atlas{scale: pick.scale}
	f, err := glyphFiles.Open("glyphs/" + pick.name + ".png")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	a.mask = img.(*image.Gray)
	b, err := glyphFiles.ReadFile("glyphs/" + pick.name + ".json")
	if err != nil {
		return nil, err
	}
	return a, json.Unmarshal(b, &a.faces)
}

func (a *atlas) px(v float64) int { return int(math.Round(v * a.scale)) }

func (a *atlas) glyph(s style, r rune) [7]int {
	f := a.faces[s]
	if g, ok := f.Glyphs[strconv.Itoa(int(r))]; ok {
		return g
	}
	return f.Glyphs[strconv.Itoa('?')]
}

func (a *atlas) width(s style, text string) int {
	w := 0
	for _, r := range text {
		w += a.glyph(s, r)[6]
	}
	return w
}

func (a *atlas) fit(s style, text string, limit int) string {
	if a.width(s, text) <= limit {
		return text
	}
	r := []rune(text)
	for len(r) > 0 && a.width(s, string(r)+"…") > limit {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

type canvas struct {
	*image.RGBA
	atlas *atlas
}

func newCanvas(a *atlas, w, h int) canvas {
	return canvas{image.NewRGBA(image.Rect(0, 0, w, h)), a}
}

func (c canvas) blend(x, y int, col color.NRGBA, coverage float64) {
	if !(image.Point{X: x, Y: y}).In(c.Rect) || coverage <= 0 {
		return
	}
	alpha := float64(col.A) / 255 * math.Min(coverage, 1)
	i := c.PixOffset(x, y)
	for k, v := range [3]uint8{col.R, col.G, col.B} {
		c.Pix[i+k] = uint8(math.Round(float64(v)*alpha + float64(c.Pix[i+k])*(1-alpha)))
	}
	c.Pix[i+3] = uint8(math.Round(255*alpha + float64(c.Pix[i+3])*(1-alpha)))
}

func (c canvas) rect(x, y, w, h int, col color.NRGBA) {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			c.blend(i, j, col, 1)
		}
	}
}

func (c canvas) outline(w, h int, col color.NRGBA) {
	c.rect(0, 0, w, 1, col)
	c.rect(0, h-1, w, 1, col)
	c.rect(0, 1, 1, h-2, col)
	c.rect(w-1, 1, 1, h-2, col)
}

func (c canvas) text(x, baseline int, s style, text string, col color.NRGBA) {
	for _, r := range text {
		g := c.atlas.glyph(s, r)
		for j := 0; j < g[3]; j++ {
			for i := 0; i < g[2]; i++ {
				c.blend(x+g[4]+i, baseline+g[5]+j, col, float64(c.atlas.mask.GrayAt(g[0]+i, g[1]+j).Y)/255)
			}
		}
		x += g[6]
	}
}

func (c canvas) textRight(right, baseline int, s style, text string, col color.NRGBA) {
	c.text(right-c.atlas.width(s, text), baseline, s, text, col)
}

func (c canvas) line(x, y, w, h int, values []float64, top, thickness float64, col color.NRGBA) {
	if len(values) < 2 || top <= 0 {
		return
	}
	at := func(px float64) float64 {
		p := math.Max(0, math.Min(px/float64(w-1), 1)) * float64(len(values)-1)
		i := min(int(p), len(values)-2)
		v := values[i] + (values[i+1]-values[i])*(p-float64(i))
		return float64(h) - math.Min(v/top, 1)*(float64(h)-thickness) - thickness/2
	}
	for i := 0; i < w; i++ {
		a, b := at(float64(i)-0.5), at(float64(i)+0.5)
		lo, hi := math.Min(a, b)-thickness/2, math.Max(a, b)+thickness/2
		for j := int(math.Floor(lo)); j <= int(math.Ceil(hi)); j++ {
			c.blend(x+i, y+j, col, math.Min(float64(j)+1, hi)-math.Max(float64(j), lo))
		}
	}
}
