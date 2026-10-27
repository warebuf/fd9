// fd9: a sandbox card table. No rules: you place, move, edit and remove cards by hand, for both
// players. The table lives in package table; this file draws it and turns clicks into edits.
package main

import (
	"bytes"
	"fmt"
	"image/color"
	"log"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/warebuf/fd9/table"
)

// Layout. Player 2 is on top, Player 1 on the bottom; each side has hand, spells, buildings, units
// (units face the middle).
const (
	screenW, screenH = 1280, 836
	cardW, cardH     = 66, 90
	rowH             = 100
	pitch            = 104 // slot spacing
	boardX           = 70
	sideX            = boardX + table.Zones*pitch + 6
	handW            = sideX + 250 - boardX
	panelX           = 880
	panelW           = screenW - panelX - 12
	bandY, bandH     = 402, 34
)

var rowNames = [...]string{"HAND", "SPELLS", "BUILD", "UNITS"}

func rowY(p int, r table.Row) float32 {
	if p == 1 {
		return 6 + float32(r)*rowH
	}
	return bandY + bandH + 4 + float32(3-r)*rowH
}

var (
	colBG       = color.RGBA{18, 38, 30, 255}
	colZone     = color.RGBA{60, 90, 75, 255}
	colPanel    = color.RGBA{24, 28, 34, 255}
	colText     = color.RGBA{230, 230, 220, 255}
	colDim      = color.RGBA{150, 160, 150, 255}
	colInk      = color.RGBA{20, 20, 20, 255}
	colSelect   = color.RGBA{255, 220, 60, 255}
	colError    = color.RGBA{255, 120, 100, 255}
	colButton   = color.RGBA{50, 70, 100, 255}
	colButtonHi = color.RGBA{70, 100, 140, 255}
	kindColors  = map[table.Kind]color.RGBA{
		table.Unit:     {205, 165, 95, 255},
		table.Building: {125, 135, 165, 255},
		table.Spell:    {50, 155, 125, 255},
		table.Trap:     {175, 70, 145, 255},
	}
)

var fontSrc *text.GoTextFaceSource

func face(size float64) *text.GoTextFace { return &text.GoTextFace{Source: fontSrc, Size: size} }

var faceTiny, faceSmall, faceMid, faceBig *text.GoTextFace

func drawText(dst *ebiten.Image, s string, f *text.GoTextFace, x, y float32, c color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, f, op)
}

func wrap(s string, f *text.GoTextFace, maxW float64) []string {
	var lines []string
	for _, para := range strings.Split(s, "\n") {
		line := ""
		for _, w := range strings.Fields(para) {
			if line != "" && text.Advance(line+" "+w, f) > maxW {
				lines = append(lines, line)
				line = w
			} else if line == "" {
				line = w
			} else {
				line += " " + w
			}
		}
		lines = append(lines, line)
	}
	return lines
}

type rect struct{ x, y, w, h float32 }

func (r rect) has(x, y int) bool {
	fx, fy := float32(x), float32(y)
	return fx >= r.x && fx < r.x+r.w && fy >= r.y && fy < r.y+r.h
}

type button struct {
	label string
	r     rect
	act   func()
}

type Game struct {
	t       *table.Table
	rng     *rand.Rand
	history []*table.Table // for undo
	sel     *table.Spot    // the selected card
	adding  *table.Spot    // an empty spot picked to add a card to
	hover   *table.Spot
	msg     string
	buttons []button
}

// edit runs f, saving the table first so it can be undone.
func (g *Game) edit(f func() error) {
	snap := g.t.Clone()
	if err := f(); err != nil {
		g.msg = err.Error()
		return
	}
	g.history = append(g.history, snap)
	if len(g.history) > 500 {
		g.history = g.history[1:]
	}
	g.msg = ""
}

func (g *Game) undo() {
	if n := len(g.history); n > 0 {
		g.t, g.history = g.history[n-1], g.history[:n-1]
		g.sel, g.adding, g.msg = nil, nil, ""
	}
}

func handStep(n int) float32 {
	if n <= 1 {
		return 0
	}
	return min(cardW+8, float32(handW-cardW)/float32(n-1))
}

// slotRect is the outline of a spot: a field slot, or a whole hand row.
func slotRect(s table.Spot) rect {
	y := rowY(s.Player, s.Row)
	if s.Row == table.Hand {
		return rect{boardX, y, handW, cardH}
	}
	return rect{boardX + float32(s.Idx)*pitch, y, pitch - 4, cardH}
}

func (g *Game) cardRect(s table.Spot) rect {
	y := rowY(s.Player, s.Row)
	if s.Row == table.Hand {
		return rect{boardX + float32(s.Idx)*handStep(len(g.t.P[s.Player].Hand)), y, cardW, cardH}
	}
	return rect{boardX + float32(s.Idx)*pitch + (pitch-4-cardW)/2, y, cardW, cardH}
}

// cards lists every card's spot, bottom-most first.
func (g *Game) cards() []table.Spot {
	var ss []table.Spot
	for p := range 2 {
		for i := range g.t.P[p].Hand {
			ss = append(ss, table.Spot{Player: p, Row: table.Hand, Idx: i})
		}
		for r := table.Spells; r <= table.Units; r++ {
			for i := range table.Zones {
				if s := (table.Spot{Player: p, Row: r, Idx: i}); g.t.At(s) != nil {
					ss = append(ss, s)
				}
			}
		}
	}
	return ss
}

// hit returns the card under the mouse, or else the empty slot or hand row under it.
func (g *Game) hit(x, y int) (card *table.Spot, empty *table.Spot) {
	ss := g.cards()
	for i := len(ss) - 1; i >= 0; i-- {
		if g.cardRect(ss[i]).has(x, y) {
			return &ss[i], nil
		}
	}
	for p := range 2 {
		if s := (table.Spot{Player: p, Row: table.Hand, Idx: len(g.t.P[p].Hand)}); slotRect(s).has(x, y) {
			return nil, &s
		}
		for r := table.Spells; r <= table.Units; r++ {
			for i := range table.Zones {
				if s := (table.Spot{Player: p, Row: r, Idx: i}); slotRect(s).has(x, y) {
					return nil, &s
				}
			}
		}
	}
	return nil, nil
}

func step() int {
	if ebiten.IsKeyPressed(ebiten.KeyShift) {
		return 5
	}
	return 1
}

// stat is an editable number on a card.
type stat struct {
	name string
	get  func() int
	set  func(int)
}

// stats lists c's editable numbers: ATK, HP, charges, cost, and for the Headquarters a charge
// count for every unit type.
func stats(c *table.Card) []stat {
	field := func(name string, v *int) stat {
		return stat{name, func() int { return *v }, func(n int) { *v = n }}
	}
	sts := []stat{field("ATK", &c.ATK), field("HP", &c.HP), field("Charges", &c.Charges), field("Cost", &c.Cost)}
	if c.Name != table.Headquarters.Name {
		return sts
	}
	types := map[string]int{}
	for _, t := range table.Pool {
		if t.Type != "" {
			types[t.Type] = 0
		}
	}
	for t := range c.TypeCharges {
		types[t] = 0
	}
	for _, typ := range sortedKeys(types) {
		sts = append(sts, stat{typ + " charges", func() int { return c.TypeCharges[typ] }, func(n int) {
			if c.TypeCharges == nil {
				c.TypeCharges = map[string]int{}
			}
			c.TypeCharges[typ] = n
		}})
	}
	return sts
}

func sortedKeys(m map[string]int) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	return ks
}

func (g *Game) makeButtons() {
	g.buttons = nil
	if g.sel != nil && g.t.At(*g.sel) == nil {
		g.sel = nil
	}
	if g.hover != nil && g.t.At(*g.hover) == nil {
		g.hover = nil
	}
	btn := func(label string, r rect, act func()) { g.buttons = append(g.buttons, button{label, r, act}) }

	// action counters, beside each side's building row
	for p := range 2 {
		s := g.t.P[p]
		y := rowY(p, table.Buildings)
		counter := func(dy float32, v *int, low int) {
			btn("−", rect{sideX + 70, y + dy, 26, 22}, func() {
				g.edit(func() error { *v = max(low, *v-step()); return nil })
			})
			btn("+", rect{sideX + 100, y + dy, 26, 22}, func() {
				g.edit(func() error { *v += step(); return nil })
			})
		}
		counter(24, &s.Actions, 0)
		counter(50, &s.MaxActions, 0)
		btn("Refill", rect{sideX + 136, y + 24, 60, 48}, func() {
			g.edit(func() error { s.Actions = s.MaxActions; return nil })
		})

		// deck, beside the spell row
		y = rowY(p, table.Spells)
		btn("Draw", rect{sideX, y + 30, 70, 30}, func() { g.edit(func() error { return g.t.Draw(p) }) })
		btn("Draw spell", rect{sideX + 162, y + 30, 90, 30}, func() { g.edit(func() error { return g.t.DrawSpell(p, g.rng) }) })
		btn("Shuffle", rect{sideX + 76, y + 30, 80, 30}, func() {
			g.edit(func() error { g.t.Shuffle(p, g.rng); return nil })
		})
	}

	// panel
	switch {
	case g.adding != nil:
		to := *g.adding
		colW := float32(panelW-6) / 2
		for i, tmpl := range table.Pool {
			r := rect{panelX + float32(i%2)*(colW+6), 40 + float32(i/2)*30, colW, 26}
			btn(tmpl.Name, r, func() {
				g.edit(func() error { return g.t.Put(to, table.Make(tmpl)) })
				g.adding = nil
			})
		}
		btn("Cancel  [Esc]", rect{panelX, 40 + float32((len(table.Pool)+1)/2)*30 + 8, panelW, 30}, func() { g.adding = nil })
	case g.sel != nil:
		s := *g.sel
		c := g.t.At(s)
		sts := stats(c)
		for i, st := range sts {
			y := 150 + float32(i)*32
			btn("−", rect{panelX + 150, y, 40, 26}, func() { g.edit(func() error { st.set(st.get() - step()); return nil }) })
			btn("+", rect{panelX + 196, y, 40, 26}, func() { g.edit(func() error { st.set(st.get() + step()); return nil }) })
		}
		full := func(i int, label string, act func()) {
			btn(label, rect{panelX, 150 + float32(len(sts))*32 + 24 + float32(i)*40, panelW, 34}, act)
		}
		full(0, "Remove  [Del]", func() {
			g.edit(func() error { g.t.Remove(s); return nil })
			g.sel = nil
		})
		full(1, "Copy to hand", func() {
			g.edit(func() error { return g.t.Put(table.Spot{Player: s.Player, Row: table.Hand}, table.Copy(c)) })
		})
		full(2, fmt.Sprintf("To top of Player %d's deck  [T]", s.Player+1), func() {
			g.edit(func() error { return g.t.ToDeck(s, s.Player) })
			g.sel = nil
		})
		full(3, "Deselect  [Esc]", func() { g.sel = nil })
	}
	btn("Switch first attacker  [B]", rect{panelX, screenH - 124, panelW, 30}, g.switchFirstAttacker)
	btn("Undo  [Ctrl+Z]", rect{panelX, screenH - 80, panelW, 30}, g.undo)
	btn("Reset table", rect{panelX, screenH - 44, panelW, 30}, func() {
		g.edit(func() error { g.t = table.New(g.rng); return nil })
		g.sel, g.adding = nil, nil
	})
}

const firstAttackerLabel = "attacks first"

// firstAttackerRect is where "attacks first" sits on player p's side; clicking it switches the first attacker.
func firstAttackerRect(p int) rect {
	return rect{sideX + 80, rowY(p, table.Units) + 6, float32(text.Advance(firstAttackerLabel, faceMid)), 20}
}

func (g *Game) switchFirstAttacker() { g.edit(func() error { g.t.SwitchFirstAttacker(); return nil }) }

func (g *Game) click(card, empty *table.Spot) {
	switch {
	case card != nil:
		g.sel, g.adding, g.msg = card, nil, ""
	case empty != nil && g.sel != nil:
		from, to := *g.sel, *empty
		g.edit(func() error { return g.t.Move(from, to) })
		g.sel = nil
	case empty != nil:
		g.adding, g.msg = empty, ""
	default:
		g.sel, g.adding = nil, nil
	}
}

func (g *Game) Update() error {
	mx, my := ebiten.CursorPosition()
	card, empty := g.hit(mx, my)
	g.hover = card
	g.makeButtons()
	ctrl := ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)
	switch {
	case ctrl && inpututil.IsKeyJustPressed(ebiten.KeyZ):
		g.undo()
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		g.sel, g.adding = nil, nil
	case (inpututil.IsKeyJustPressed(ebiten.KeyDelete) || inpututil.IsKeyJustPressed(ebiten.KeyBackspace)) && g.sel != nil:
		s := *g.sel
		g.edit(func() error { g.t.Remove(s); return nil })
		g.sel = nil
	case inpututil.IsKeyJustPressed(ebiten.KeyB):
		g.switchFirstAttacker()
	case inpututil.IsKeyJustPressed(ebiten.KeyT) && g.sel != nil:
		s := *g.sel
		g.edit(func() error { return g.t.ToDeck(s, s.Player) })
		g.sel = nil
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft):
		for _, b := range g.buttons {
			if b.r.has(mx, my) {
				b.act()
				g.makeButtons()
				return nil
			}
		}
		if firstAttackerRect(g.t.FirstAttacker).has(mx, my) {
			g.switchFirstAttacker()
			return nil
		}
		g.click(card, empty)
	}
	g.makeButtons()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(colBG)
	for p := range 2 {
		for r := table.Hand; r <= table.Units; r++ {
			y := rowY(p, r)
			drawText(screen, rowNames[r], faceTiny, 8, y+cardH/2-6, colDim)
			if r == table.Hand {
				vector.StrokeRect(screen, boardX, y, handW, cardH, 1, colZone, false)
				continue
			}
			for i := range table.Zones {
				sr := slotRect(table.Spot{Player: p, Row: r, Idx: i})
				vector.StrokeRect(screen, sr.x, sr.y, sr.w, sr.h, 1, colZone, false)
			}
		}
		g.drawSide(screen, p)
	}
	if a := g.adding; a != nil {
		r := slotRect(*a)
		vector.StrokeRect(screen, r.x-1, r.y-1, r.w+2, r.h+2, 3, colSelect, false)
	}
	for _, s := range g.cards() {
		g.drawCard(screen, s)
	}
	drawText(screen, "Sandbox: no rules. Click an empty slot or hand to add a card; click a card to edit it, then an empty slot or hand to move it.", faceSmall, boardX, bandY+10, colDim)
	g.drawPanel(screen)
}

func (g *Game) drawSide(screen *ebiten.Image, p int) {
	s := g.t.P[p]
	y := rowY(p, table.Units)
	drawText(screen, fmt.Sprintf("Player %d", p+1), faceMid, sideX, y+8, colText)
	if g.t.FirstAttacker == p {
		r := firstAttackerRect(p)
		drawText(screen, firstAttackerLabel, faceMid, r.x, y+8, colSelect)
		if r.has(ebiten.CursorPosition()) {
			vector.StrokeLine(screen, r.x, r.y+r.h-1, r.x+r.w, r.y+r.h-1, 1, colSelect, false)
		}
	}
	if hq := g.t.HQ(p); hq != nil {
		drawText(screen, fmt.Sprintf("HQ %d", hq.HP), faceBig, sideX, y+32, colText)
	}
	y = rowY(p, table.Buildings)
	drawText(screen, "Actions", faceSmall, sideX, y+4, colDim)
	drawText(screen, fmt.Sprintf("now %d", s.Actions), faceMid, sideX, y+26, colText)
	drawText(screen, fmt.Sprintf("max %d", s.MaxActions), faceMid, sideX, y+52, colText)
	y = rowY(p, table.Spells)
	drawText(screen, fmt.Sprintf("Deck %d", len(s.Deck)), faceMid, sideX, y+6, colText)
}

func (g *Game) drawCard(screen *ebiten.Image, s table.Spot) {
	r := g.cardRect(s)
	c := g.t.At(s)
	vector.FillRect(screen, r.x, r.y, r.w, r.h, kindColors[c.Kind], false)
	for i, line := range wrap(c.Name, faceSmall, float64(r.w-8)) {
		if i < 3 {
			drawText(screen, line, faceSmall, r.x+4, r.y+3+float32(i)*13, colInk)
		}
	}
	if c.Charges != 0 {
		drawText(screen, fmt.Sprintf("Chg %d", c.Charges), faceTiny, r.x+4, r.y+r.h-44, colInk)
	}
	if c.Name != table.Headquarters.Name {
		drawText(screen, fmt.Sprintf("Cost %d", c.Cost), faceTiny, r.x+4, r.y+r.h-30, colInk)
	} else {
		y := r.y + r.h - 30
		for _, typ := range sortedKeys(c.TypeCharges) {
			if n := c.TypeCharges[typ]; n != 0 {
				drawText(screen, fmt.Sprintf("%s %d", typ, n), faceTiny, r.x+4, y, colInk)
				y -= 13
			}
		}
	}
	switch c.Kind {
	case table.Unit:
		drawText(screen, fmt.Sprintf("%d/%d", c.ATK, c.HP), faceTiny, r.x+4, r.y+r.h-16, colInk)
	case table.Building:
		drawText(screen, fmt.Sprintf("HP %d", c.HP), faceTiny, r.x+4, r.y+r.h-16, colInk)
	default:
		drawText(screen, strings.ToUpper(c.Kind.String()), faceTiny, r.x+4, r.y+r.h-16, colInk)
	}
	switch {
	case g.sel != nil && *g.sel == s:
		vector.StrokeRect(screen, r.x-1, r.y-1, r.w+2, r.h+2, 3, colSelect, false)
	case g.hover != nil && *g.hover == s:
		vector.StrokeRect(screen, r.x-1, r.y-1, r.w+2, r.h+2, 2, colText, false)
	}
}

func (g *Game) drawPanel(screen *ebiten.Image) {
	vector.FillRect(screen, panelX-10, 0, screenW-panelX+10, screenH, colPanel, false)
	switch {
	case g.adding != nil:
		a := g.adding
		drawText(screen, fmt.Sprintf("Add to Player %d's %s", a.Player+1, a.Row), faceMid, panelX, 12, colText)
	case g.sel != nil || g.hover != nil:
		s := g.sel
		if s == nil {
			s = g.hover
		}
		c := g.t.At(*s)
		drawText(screen, c.Name, faceBig, panelX, 12, kindColors[c.Kind])
		info := c.Kind.String()
		if c.Name != table.Headquarters.Name {
			info += fmt.Sprintf(" · Cost %d", c.Cost)
		}
		if c.Type != "" {
			info += " · " + c.Type
		}
		drawText(screen, info, faceSmall, panelX, 42, colDim)
		y := float32(62)
		for _, line := range wrap(c.Text, faceSmall, panelW) {
			drawText(screen, line, faceSmall, panelX, y, colText)
			y += 16
		}
		if g.sel != nil {
			sts := stats(c)
			for i, st := range sts {
				drawText(screen, fmt.Sprintf("%s  %d", st.name, st.get()), faceMid, panelX, 154+float32(i)*32, colText)
			}
			drawText(screen, "Shift = ±5. Click an empty slot or hand to move it.", faceSmall, panelX, 150+float32(len(sts))*32+4, colDim)
		}
	default:
		for i, line := range wrap("Click an empty slot or a hand to add a card. Click a card to edit its ATK, HP, charges and cost, remove it, or move it. Each player's actions are beside their building row. Hold Shift for steps of 5.", faceMid, panelW) {
			drawText(screen, line, faceMid, panelX, 12+float32(i)*20, colDim)
		}
	}
	if g.msg != "" {
		drawText(screen, g.msg, faceMid, panelX, screenH-150, colError)
	}
	mx, my := ebiten.CursorPosition()
	for _, b := range g.buttons {
		c := colButton
		if b.r.has(mx, my) {
			c = colButtonHi
		}
		vector.FillRect(screen, b.r.x, b.r.y, b.r.w, b.r.h, c, false)
		tw := float32(text.Advance(b.label, faceMid))
		drawText(screen, b.label, faceMid, b.r.x+max(6, (b.r.w-tw)/2), b.r.y+(b.r.h-16)/2, colText)
	}
}

func (g *Game) Layout(int, int) (int, int) { return screenW, screenH }

func main() {
	var err error
	fontSrc, err = text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		log.Fatal(err)
	}
	faceTiny, faceSmall, faceMid, faceBig = face(10), face(11), face(14), face(20)

	ebiten.SetWindowTitle("fd9")
	ebiten.SetWindowSize(screenW, screenH)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	if err := ebiten.RunGame(&Game{t: table.New(rng), rng: rng}); err != nil {
		log.Fatal(err)
	}
}
