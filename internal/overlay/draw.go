package overlay

import (
	"image"
	"image/color"
	"slices"
)

const (
	panelWidth   = 264
	panelPad     = 16
	rowIndent    = 12
	rowHeight    = 20
	titleHeight  = 19
	barGap       = 7
	barHeight    = 3
	barAfter     = 5
	sectionGap   = 14
	hugeCap      = 25
	sparkHeight  = 24
	frameCeiling = 33.4
)

var (
	glass   = color.NRGBA{0, 0, 0, 165}
	solid   = color.NRGBA{0, 0, 0, 205}
	border  = color.NRGBA{255, 255, 255, 30}
	divider = color.NRGBA{255, 255, 255, 30}
	guide   = color.NRGBA{255, 255, 255, 46}
	track   = color.NRGBA{255, 255, 255, 40}
	strong  = color.NRGBA{255, 255, 255, 255}
	normal  = color.NRGBA{255, 255, 255, 228}
	soft    = color.NRGBA{255, 255, 255, 190}
)

func (b Block) height() float64 {
	return titleHeight + barGap + barHeight + barAfter + float64(len(b.Rows)*rowHeight) - 3
}

func (g *Game) height() float64 {
	return hugeCap + 12 + sparkHeight + 12 + 34
}

func (p Panel) height() float64 {
	h := 2.0 * panelPad
	n := len(p.Blocks)
	if p.Game != nil {
		h += p.Game.height()
		n++
	}
	for _, b := range p.Blocks {
		h += b.height()
	}
	if n > 1 {
		h += float64(n-1) * (2*sectionGap + 1)
	}
	return h
}

func Draw(a *atlas, p Panel, frosted bool) *image.RGBA {
	w, h := a.px(panelWidth), a.px(p.height())
	c := newCanvas(a, w, h)
	backdrop := solid
	if frosted {
		backdrop = glass
	}
	c.rect(0, 0, w, h, backdrop)
	c.outline(w, h, border)
	y := float64(panelPad)
	first := true
	section := func(height float64, draw func(y float64)) {
		if !first {
			y += sectionGap
			c.rect(a.px(panelPad), a.px(y), w-2*a.px(panelPad), max(1, a.px(1)), divider)
			y += sectionGap + 1
		}
		first = false
		draw(y)
		y += height
	}
	if p.Game != nil {
		section(p.Game.height(), func(y float64) { c.game(y, p.Game) })
	}
	for _, b := range p.Blocks {
		section(b.height(), func(y float64) { c.block(y, b) })
	}
	return c.RGBA
}

func (c canvas) block(y float64, b Block) {
	a := c.atlas
	left, right := a.px(panelPad), a.px(panelWidth-panelPad)
	baseline := a.px(y + 15)
	lead := a.width(styleLead, b.Lead)
	c.text(left, baseline, styleTitle, a.fit(styleTitle, b.Name, right-left-lead-a.px(10)), strong)
	c.textRight(right, baseline, styleLead, b.Lead, strong)

	barY := a.px(y + titleHeight + barGap)
	thick := a.px(barHeight)
	c.rect(left, barY, right-left, thick, track)
	if fill := int(float64(right-left) * min(max(b.Fill, 0), 1)); fill > 0 {
		c.rect(left, barY, fill, thick, strong)
	}

	top := y + titleHeight + barGap + barHeight + barAfter
	if len(b.Rows) > 0 {
		from, to := a.px(top+4), a.px(top+float64(len(b.Rows)*rowHeight)-3)
		c.rect(left, from, max(1, a.px(1)), to-from, guide)
	}
	for i, r := range b.Rows {
		base := a.px(top + float64(i*rowHeight) + 15)
		c.text(left+a.px(rowIndent), base, styleLabel, r.Label, soft)
		c.textRight(right, base, styleValue, r.Value, normal)
	}
}

func (c canvas) game(y float64, g *Game) {
	a := c.atlas
	left, right := a.px(panelPad), a.px(panelWidth-panelPad)
	baseline := a.px(y + hugeCap)
	c.text(left, baseline, styleHuge, g.FPS, strong)
	c.text(left+a.width(styleHuge, g.FPS)+a.px(6), baseline, styleTitle, "FPS", soft)
	c.textRight(right, baseline, styleValue, g.MS, normal)

	sparkY := y + hugeCap + 12
	if len(g.Recent) > 1 {
		ceiling := max(frameCeiling, slices.Max(g.Recent)*1.1)
		c.line(left, a.px(sparkY), right-left, a.px(sparkHeight), g.Recent, ceiling, 1.4*a.scale, normal)
	}

	markY := sparkY + sparkHeight + 12
	step := float64(right-left) / float64(len(g.Marks))
	for i, m := range g.Marks {
		x := left + int(step*float64(i))
		c.text(x, a.px(markY+10), styleLabel, m.Label, soft)
		c.text(x, a.px(markY+31), styleLead, m.Value, strong)
	}
}
