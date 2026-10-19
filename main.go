// fd9: a bare-bones Yu-Gi-Oh-style duel. You play both sides. The rules live in package duel;
// this file only draws the board and turns clicks into duel calls.
package main

import (
	"bytes"
	"fmt"
	"image/color"
	"log"
	"math/rand/v2"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/warebuf/fd9/duel"
)

// Layout. Player 2 is on top, Player 1 on the bottom; each side has hand, spells, buildings, units
// (units face the middle).
const (
	screenW, screenH = 1280, 836
	cardW, cardH     = 66, 90
	rowH             = 100
	pitch            = 104 // zone spacing
	boardX           = 70
	sideX            = boardX + duel.Zones*pitch + 6
	panelX           = 880
	bandY, bandH     = 402, 34
)

type row int

const (
	rowHand row = iota
	rowSpells
	rowBuildings
	rowUnits
)

var rowNames = [...]string{"HAND", "SPELLS", "BUILD", "UNITS"}

func rowY(p int, r row) float32 {
	if p == 1 {
		return 6 + float32(r)*rowH
	}
	return bandY + bandH + 4 + float32(3-r)*rowH
}

var (
	colBG       = color.RGBA{18, 38, 30, 255}
	colZone     = color.RGBA{60, 90, 75, 255}
	colActive   = color.RGBA{28, 54, 42, 255}
	colPanel    = color.RGBA{24, 28, 34, 255}
	colText     = color.RGBA{230, 230, 220, 255}
	colDim      = color.RGBA{150, 160, 150, 255}
	colInk      = color.RGBA{20, 20, 20, 255}
	colSelect   = color.RGBA{255, 220, 60, 255}
	colTarget   = color.RGBA{240, 80, 60, 255}
	colError    = color.RGBA{255, 120, 100, 255}
	colButton   = color.RGBA{50, 70, 100, 255}
	colButtonHi = color.RGBA{70, 100, 140, 255}
	colBack     = color.RGBA{90, 55, 35, 255}
	kindColors  = map[duel.Kind]color.RGBA{
		duel.Unit:     {205, 165, 95, 255},
		duel.Building: {125, 135, 165, 255},
		duel.Spell:    {50, 155, 125, 255},
		duel.Trap:     {175, 70, 145, 255},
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

// spot is a card on the board or in a hand.
type spot struct {
	player int
	row    row
	idx    int
}

type mode int

const (
	modeIdle mode = iota
	modeTribute
	modeAttack
)

type button struct {
	label string
	r     rect
	act   func()
}

type Game struct {
	d        *duel.Duel
	sel      *spot
	mode     mode
	tributes []int
	tribSet  bool // the pending tribute summon is a set
	msg      string
	hover    *spot
	buttons  []button
}

func newGame() *Game {
	return &Game{d: duel.New(duel.StarterDeck(), duel.StarterDeck(), rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())))}
}

func (g *Game) reset() {
	g.sel, g.mode, g.tributes = nil, modeIdle, nil
}

// act reports an engine error, or clears the selection after a successful action.
func (g *Game) act(err error) {
	if err != nil {
		g.msg = err.Error()
		return
	}
	g.msg = ""
	g.reset()
}

func (g *Game) card(s spot) *duel.CardDef {
	p := g.d.P[s.player]
	switch s.row {
	case rowHand:
		return p.Hand[s.idx]
	case rowSpells:
		return p.Spells[s.idx].Card
	case rowBuildings:
		return p.Buildings[s.idx]
	}
	return p.Units[s.idx].Card
}

func handStep(n int) float32 {
	if n <= 1 {
		return 0
	}
	return min(cardW+8, float32(sideX+250-boardX-cardW)/float32(n-1))
}

// cardRect is where the card at s is drawn. Defense-position units lie sideways.
func (g *Game) cardRect(s spot) rect {
	y := rowY(s.player, s.row)
	if s.row == rowHand {
		return rect{boardX + float32(s.idx)*handStep(len(g.d.P[s.player].Hand)), y, cardW, cardH}
	}
	x := boardX + float32(s.idx)*pitch
	if s.row == rowUnits && g.d.P[s.player].Units[s.idx].Pos != duel.FaceUpAttack {
		return rect{x + 3, y + (cardH-cardW)/2, cardH, cardW}
	}
	return rect{x + (pitch-4-cardW)/2, y, cardW, cardH}
}

// spots lists every card, bottom-most first.
func (g *Game) spots() []spot {
	var ss []spot
	for p := range 2 {
		pl := g.d.P[p]
		for i := range pl.Hand {
			ss = append(ss, spot{p, rowHand, i})
		}
		for i := range duel.Zones {
			if pl.Spells[i] != nil {
				ss = append(ss, spot{p, rowSpells, i})
			}
			if pl.Buildings[i] != nil {
				ss = append(ss, spot{p, rowBuildings, i})
			}
			if pl.Units[i] != nil {
				ss = append(ss, spot{p, rowUnits, i})
			}
		}
	}
	return ss
}

func (g *Game) hit(x, y int) *spot {
	ss := g.spots()
	for i := len(ss) - 1; i >= 0; i-- {
		if g.cardRect(ss[i]).has(x, y) {
			return &ss[i]
		}
	}
	return nil
}

func (g *Game) makeButtons() {
	d := g.d
	g.buttons = nil
	add := func(label string, act func()) {
		y := float32(250 + len(g.buttons)*40)
		g.buttons = append(g.buttons, button{label, rect{panelX, y, screenW - panelX - 12, 34}, act})
	}
	if d.Winner >= 0 {
		add("New duel", func() { *g = *newGame() })
		return
	}
	if d.Pending != nil {
		def := 1 - d.Active
		for _, z := range d.TrapsReady(def) {
			add("Activate "+d.P[def].Spells[z].Card.Name, func() { g.act(d.Respond(z)) })
		}
		add("Don't respond", func() { g.act(d.Respond(-1)) })
		return
	}
	switch g.mode {
	case modeTribute:
		need := duel.Tributes(g.card(*g.sel))
		add(fmt.Sprintf("Confirm tributes (%d/%d)", len(g.tributes), need), func() {
			g.act(d.Summon(g.sel.idx, g.tributes, g.tribSet))
		})
		add("Cancel  [Esc]", g.reset)
		return
	case modeAttack:
		if !d.HasUnits(1 - d.Active) {
			add("Attack directly", func() { g.act(d.Attack(g.sel.idx, -1)) })
		}
		add("Cancel  [Esc]", g.reset)
		return
	}
	main := d.Phase != duel.Battle
	if s := g.sel; s != nil {
		c := g.card(*s)
		switch {
		case s.row == rowHand && main:
			switch c.Kind {
			case duel.Unit:
				add("Summon", func() { g.summon(false) })
				add("Set", func() { g.summon(true) })
			case duel.Building:
				add("Build", func() { g.act(d.Build(s.idx)) })
			case duel.Spell:
				add("Cast", func() { g.act(d.CastSpell(s.idx)) })
				add("Set", func() { g.act(d.SetSpell(s.idx)) })
			case duel.Trap:
				add("Set", func() { g.act(d.SetSpell(s.idx)) })
			}
		case s.row == rowUnits:
			u := d.P[s.player].Units[s.idx]
			switch {
			case !main && u.Pos == duel.FaceUpAttack:
				add("Attack", func() { g.mode = modeAttack; g.msg = "Click a unit to attack." })
			case main && u.Pos == duel.FaceDownDefense:
				add("Flip summon", func() { g.act(d.FlipSummon(s.idx)) })
			case main && u.Pos == duel.FaceUpAttack:
				add("Switch to defense", func() { g.act(d.ChangePosition(s.idx)) })
			case main:
				add("Switch to attack", func() { g.act(d.ChangePosition(s.idx)) })
			}
		case s.row == rowSpells && main && c.Kind == duel.Spell:
			add("Cast", func() { g.act(d.CastSetSpell(s.idx)) })
		}
	}
	label := "Next phase  [Space]"
	if d.Phase == duel.Main2 {
		label = "End turn  [Space]"
	}
	add(label, func() { g.reset(); g.act(d.NextPhase()) })
}

func (g *Game) summon(set bool) {
	c := g.card(*g.sel)
	if duel.Tributes(c) == 0 {
		g.act(g.d.Summon(g.sel.idx, nil, set))
		return
	}
	g.mode, g.tributes, g.tribSet = modeTribute, nil, set
	g.msg = fmt.Sprintf("Click %d of your units to tribute.", duel.Tributes(c))
}

func (g *Game) clickBoard(s *spot) {
	d := g.d
	switch g.mode {
	case modeTribute:
		if s != nil && s.player == d.Active && s.row == rowUnits {
			for i, z := range g.tributes {
				if z == s.idx {
					g.tributes = append(g.tributes[:i], g.tributes[i+1:]...)
					return
				}
			}
			g.tributes = append(g.tributes, s.idx)
		}
		return
	case modeAttack:
		if s != nil && s.player != d.Active && s.row == rowUnits {
			g.act(d.Attack(g.sel.idx, s.idx))
		}
		return
	}
	g.msg = ""
	if s == nil || s.player != d.Active || d.Pending != nil {
		g.sel = nil
		return
	}
	g.sel = s
}

func (g *Game) Update() error {
	mx, my := ebiten.CursorPosition()
	g.hover = g.hit(mx, my)
	g.makeButtons()
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeySpace) && g.d.Winner < 0:
		g.reset()
		g.act(g.d.NextPhase())
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		g.reset()
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft):
		clicked := false
		for _, b := range g.buttons {
			if b.r.has(mx, my) {
				b.act()
				clicked = true
				break
			}
		}
		if !clicked {
			g.clickBoard(g.hover)
		}
	}
	g.makeButtons()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	d := g.d
	screen.Fill(colBG)

	// board
	for p := range 2 {
		if p == d.Active {
			vector.FillRect(screen, 0, rowY(p, rowHand)-4, sideX+254, rowH, colActive, false)
		}
		for r := rowSpells; r <= rowUnits; r++ {
			y := rowY(p, r)
			drawText(screen, rowNames[r], faceTiny, 8, y+cardH/2-6, colDim)
			for i := range duel.Zones {
				vector.StrokeRect(screen, boardX+float32(i)*pitch, y, pitch-4, cardH, 1, colZone, false)
			}
		}
		drawText(screen, rowNames[rowHand], faceTiny, 8, rowY(p, rowHand)+cardH/2-6, colDim)
		g.drawSide(screen, p)
	}
	for _, s := range g.spots() {
		g.drawCard(screen, s)
	}

	// phase band
	drawText(screen, fmt.Sprintf("Turn %d · %s", d.Turn, duel.Name(d.Active)), faceMid, boardX, bandY+8, colText)
	for i, ph := range []duel.Phase{duel.Main1, duel.Battle, duel.Main2} {
		r := rect{boardX + 250 + float32(i)*96, bandY + 4, 90, bandH - 8}
		c := colZone
		if ph == d.Phase {
			c = colSelect
		}
		vector.FillRect(screen, r.x, r.y, r.w, r.h, c, false)
		drawText(screen, ph.String(), faceSmall, r.x+10, r.y+6, colInk)
	}

	g.drawPanel(screen)
}

func (g *Game) drawSide(screen *ebiten.Image, p int) {
	pl := g.d.P[p]
	y := rowY(p, rowUnits)
	drawText(screen, duel.Name(p), faceMid, sideX, y+8, colText)
	drawText(screen, fmt.Sprintf("LP %d", pl.LP), faceBig, sideX, y+32, colText)
	y = rowY(p, rowBuildings)
	drawText(screen, fmt.Sprintf("Deck %d", len(pl.Deck)), faceSmall, sideX, y+8, colDim)
	drawText(screen, fmt.Sprintf("Graveyard %d", len(pl.Grave)), faceSmall, sideX, y+28, colDim)
	if n := len(pl.Grave); n > 0 {
		drawText(screen, "top: "+pl.Grave[n-1].Name, faceSmall, sideX, y+48, colDim)
	}
}

func (g *Game) drawCard(screen *ebiten.Image, s spot) {
	d := g.d
	r := g.cardRect(s)
	c := g.card(s)
	faceDown := s.row == rowSpells || (s.row == rowUnits && d.P[s.player].Units[s.idx].Pos == duel.FaceDownDefense)
	if faceDown {
		vector.FillRect(screen, r.x, r.y, r.w, r.h, colBack, false)
		vector.StrokeRect(screen, r.x+5, r.y+5, r.w-10, r.h-10, 2, color.RGBA{140, 95, 60, 255}, false)
		// you play both sides, so set cards show a small hint of what they are
		drawText(screen, c.Name, faceTiny, r.x+8, r.y+r.h-20, color.RGBA{200, 170, 140, 255})
	} else {
		vector.FillRect(screen, r.x, r.y, r.w, r.h, kindColors[c.Kind], false)
		for i, line := range wrap(c.Name, faceSmall, float64(r.w-8)) {
			if i < 3 {
				drawText(screen, line, faceSmall, r.x+4, r.y+3+float32(i)*13, colInk)
			}
		}
		switch c.Kind {
		case duel.Unit:
			atk, def := c.ATK, c.DEF
			if s.row == rowUnits {
				atk, def = d.ATK(s.player, s.idx), d.DEF(s.player, s.idx)
			}
			drawText(screen, fmt.Sprintf("Lv%d", c.Level), faceTiny, r.x+4, r.y+r.h-30, colInk)
			drawText(screen, fmt.Sprintf("%d/%d", atk, def), faceTiny, r.x+4, r.y+r.h-16, colInk)
		default:
			drawText(screen, strings.ToUpper(c.Kind.String()), faceTiny, r.x+4, r.y+r.h-16, colInk)
		}
	}

	hl := color.Color(nil)
	switch {
	case g.mode == modeTribute && s.player == d.Active && s.row == rowUnits && contains(g.tributes, s.idx):
		hl = colTarget
	case g.mode == modeAttack && s.player != d.Active && s.row == rowUnits:
		hl = colTarget
	case d.Pending != nil && s.player == d.Active && s.row == rowUnits && s.idx == d.Pending.Attacker:
		hl = colTarget
	case g.sel != nil && *g.sel == s:
		hl = colSelect
	case g.hover != nil && *g.hover == s:
		hl = colText
	}
	if hl != nil {
		vector.StrokeRect(screen, r.x-1, r.y-1, r.w+2, r.h+2, 3, hl, false)
	}
}

func contains(zs []int, z int) bool {
	for _, x := range zs {
		if x == z {
			return true
		}
	}
	return false
}

func (g *Game) drawPanel(screen *ebiten.Image) {
	d := g.d
	vector.FillRect(screen, panelX-10, 0, screenW-panelX+10, screenH, colPanel, false)
	w := float64(screenW - panelX - 12)

	// card info: hovered card, else the selected one
	s := g.hover
	if s == nil {
		s = g.sel
	}
	if s != nil {
		c := g.card(*s)
		y := float32(12)
		drawText(screen, c.Name, faceBig, panelX, y, kindColors[c.Kind])
		y += 30
		info := c.Kind.String()
		if c.Kind == duel.Unit {
			info = fmt.Sprintf("Unit · Level %d · ATK %d / DEF %d", c.Level, c.ATK, c.DEF)
			if s.row == rowUnits {
				u := d.P[s.player].Units[s.idx]
				pos := map[duel.Pos]string{duel.FaceUpAttack: "attack", duel.FaceUpDefense: "defense", duel.FaceDownDefense: "face-down defense"}[u.Pos]
				info += fmt.Sprintf("\nOn the field in %s (ATK %d / DEF %d)", pos, d.ATK(s.player, s.idx), d.DEF(s.player, s.idx))
			}
		}
		if s.row == rowSpells {
			info += " · set face-down"
		}
		for _, line := range wrap(info, faceSmall, w) {
			drawText(screen, line, faceSmall, panelX, y, colDim)
			y += 17
		}
		y += 6
		for _, line := range wrap(c.Text, faceMid, w) {
			drawText(screen, line, faceMid, panelX, y, colText)
			y += 20
		}
	} else {
		drawText(screen, "Hover a card to read it.", faceMid, panelX, 12, colDim)
	}

	// prompt / error
	msg, col := g.msg, colError
	switch {
	case d.Winner >= 0:
		msg, col = duel.Name(d.Winner)+" wins!", colSelect
	case d.Pending != nil:
		msg, col = duel.Name(1-d.Active)+": respond to the attack?", colSelect
	case g.mode != modeIdle:
		col = colSelect
	}
	drawText(screen, msg, faceMid, panelX, 222, col)

	mx, my := ebiten.CursorPosition()
	for _, b := range g.buttons {
		c := colButton
		if b.r.has(mx, my) {
			c = colButtonHi
		}
		vector.FillRect(screen, b.r.x, b.r.y, b.r.w, b.r.h, c, false)
		drawText(screen, b.label, faceMid, b.r.x+10, b.r.y+8, colText)
	}

	// log, newest at the bottom
	top := float32(250 + 6*40 + 10)
	vector.StrokeLine(screen, panelX, top-6, screenW-12, top-6, 1, colZone, false)
	var lines []string
	for _, l := range d.Log {
		lines = append(lines, wrap(l, faceSmall, w)...)
	}
	n := int((screenH - top - 8) / 16)
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	for i, l := range lines {
		drawText(screen, l, faceSmall, panelX, top+float32(i)*16, colDim)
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
	if err := ebiten.RunGame(newGame()); err != nil {
		log.Fatal(err)
	}
}
