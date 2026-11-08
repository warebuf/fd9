// fd9: a sandbox card table. No rules: you place, move, edit and remove cards by hand, for both
// players. The table lives in package table; this file draws it and turns clicks into edits.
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
	hi    bool // outlined, e.g. the picked card in the line editor
}

type Game struct {
	t       *table.Table
	rng     *rand.Rand
	history []*table.Table // for undo
	sel     *table.Spot    // the selected card
	adding  *table.Spot    // an empty spot picked to add a card to
	hover   *table.Spot
	// the line editor, in the panel: open or not, whose lines it shows, and the picked card
	editLines bool
	linesP    int
	lineSel   *lineCard
	// saved lineups by name, and the save-name field: its text and whether it has the keyboard
	saves    map[string][][]string
	saveName string
	typing   bool
	// the deck builder, in the panel: open or not, who Load gives a deck to, the draft (count by
	// card name), its name field, saved decks by name, and the deck a Del click is waiting on
	editDecks bool
	deckP     int
	draft     map[string]int
	deckName  string
	decks     map[string][]string
	delDeck   string
	deckShow  string // the deck editor's archetype filter; "" shows every card
	msg       string
	buttons   []button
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
		g.sel, g.adding, g.lineSel, g.msg = nil, nil, nil, ""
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

// stats lists c's editable numbers: ATK, HP, charges, cost, and for units the max tokens they add
// and the tokens they cost when summoned.
func stats(c *table.Card) []stat {
	field := func(name string, v *int) stat {
		return stat{name, func() int { return *v }, func(n int) { *v = n }}
	}
	sts := []stat{field("ATK", &c.ATK), field("HP", &c.HP), field("Charges", &c.Charges), field("Cost", &c.Cost)}
	if c.Kind == table.Unit {
		sts = append(sts, field("Max tokens", &c.MaxTokens))
	}
	return sts
}

func (g *Game) makeButtons() {
	g.buttons = nil
	if g.sel != nil && g.t.At(*g.sel) == nil {
		g.sel = nil
	}
	if g.hover != nil && g.t.At(*g.hover) == nil {
		g.hover = nil
	}
	btn := func(label string, r rect, act func()) {
		g.buttons = append(g.buttons, button{label: label, r: r, act: act})
	}
	hiBtn := func(label string, r rect, act func()) {
		g.buttons = append(g.buttons, button{label: label, r: r, act: act, hi: true})
	}
	if ls := g.lineSel; ls != nil {
		side := g.t.P[g.linesP]
		if ls.line >= len(side.Lines) || ls.idx >= len(side.Line(ls.line)) {
			g.lineSel = nil
		}
	}

	// tokens, beside each side's building row (the deck editor covers the board)
	for p := range 2 {
		if g.editDecks {
			break
		}
		s := g.t.P[p]
		y := rowY(p, table.Buildings)
		btn("−", rect{sideX + 90, y + 24, 26, 22}, func() {
			g.edit(func() error { s.Consume(step()); return nil })
		})
		btn("+", rect{sideX + 120, y + 24, 26, 22}, func() {
			g.edit(func() error { s.Tokens += step(); return nil })
		})
		btn("−", rect{sideX + 90, y + 50, 26, 22}, func() {
			g.edit(func() error { s.MaxTokens = max(0, s.MaxTokens-step()); return nil })
		})
		btn("+", rect{sideX + 120, y + 50, 26, 22}, func() {
			g.edit(func() error { s.MaxTokens += step(); return nil })
		})
		btn("Refill", rect{sideX + 154, y + 24, 60, 48}, func() {
			g.edit(func() error { s.Refill(); return nil })
		})

		// lines, beside the spell row: click one to make it the hand
		for i := range min(len(s.Lines), boardLines) {
			b := btn
			if i == s.Active {
				b = hiBtn
			}
			b(fmt.Sprintf("L%d (%d)", i+1, len(s.Line(i))), lineRect(p, i), func() { g.pickLine(p, i) })
		}
		btn("Redeal", rect{sideX + 200, rowY(p, table.Spells) + 2, 80, 22}, func() {
			g.edit(func() error { g.t.Redeal(p, g.rng); return nil })
			g.sel, g.lineSel = nil, nil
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
		n := len(g.t.P[s.Player].Lines)
		for i := range n + 1 {
			label := fmt.Sprintf("Line %d", i+1)
			if i == n {
				label = "New"
			}
			btn(label, toLineRect(len(sts), i), func() {
				g.edit(func() error { return g.t.ToLine(s, s.Player, i) })
				g.sel = nil
			})
		}
		btn("Deselect  [Esc]", rect{panelX, toLineRect(len(sts), n).y + 40, panelW, 34}, func() { g.sel = nil })
	case g.editLines:
		half := float32(panelW-6) / 2
		for p := range 2 {
			b := btn
			if p == g.linesP {
				b = hiBtn
			}
			b(fmt.Sprintf("Player %d", p+1), rect{panelX + float32(p)*(half+6), 44, half, 26}, func() {
				g.linesP, g.lineSel = p, nil
			})
		}
		p := g.linesP
		rows, end := g.layoutLines()
		for i, row := range rows {
			for j, r := range row.chips {
				b := btn
				if ls := g.lineSel; ls != nil && *ls == (lineCard{i, j}) {
					b = hiBtn
				}
				b(g.t.P[p].Line(i)[j].Name, r, func() {
					if ls := g.lineSel; ls != nil && *ls == (lineCard{i, j}) {
						g.lineSel = nil
					} else {
						g.lineSel = &lineCard{i, j}
					}
				})
			}
			act := rect{panelX + panelW - 80, row.y, 80, 22}
			switch ls := g.lineSel; {
			case ls == nil && i != g.t.P[p].Active:
				btn("Pick", act, func() { g.pickLine(p, i) })
			case ls != nil && ls.line != i:
				btn("Move here", act, func() { g.moveInLines(i) })
			}
		}
		if g.lineSel != nil {
			btn("New line", rect{panelX, end, panelW, 24}, func() { g.moveInLines(len(g.t.P[p].Lines)) })
		}
		field, y := g.savesLayout()
		btn("", field, func() { g.typing = true })
		btn("Save", rect{panelX + panelW - 80, field.y, 80, 26}, g.saveLines)
		for _, name := range g.saveNames() {
			if y+24 > savesBottom {
				break
			}
			btn("Load", rect{panelX + panelW - 80, y, 80, 24}, func() { g.loadLines(name) })
			y += 28
		}
	case g.editDecks:
		g.deckButtons(btn, hiBtn)
	}
	half := float32(panelW-6) / 2
	linesLabel := "Edit lines"
	if g.editLines {
		linesLabel = "Close lines"
	}
	btn(linesLabel, rect{panelX, screenH - 168, half, 30}, func() {
		g.editLines, g.editDecks, g.lineSel = !g.editLines, false, nil
		g.sel, g.adding, g.typing = nil, nil, false
	})
	decksLabel := "Decks"
	if g.editDecks {
		decksLabel = "Close decks"
	}
	btn(decksLabel, rect{panelX + half + 6, screenH - 168, half, 30}, func() {
		g.editDecks, g.editLines, g.lineSel, g.delDeck = !g.editDecks, false, nil, ""
		g.sel, g.adding, g.typing = nil, nil, false
		if g.draft == nil {
			g.draft = map[string]int{}
		}
	})
	btn("Switch first attacker  [B]", rect{panelX, screenH - 124, panelW, 30}, g.switchFirstAttacker)
	btn("Undo  [Ctrl+Z]", rect{panelX, screenH - 80, panelW, 30}, g.undo)
	btn("Reset table", rect{panelX, screenH - 44, panelW, 30}, func() {
		g.edit(func() error { g.t = table.New(g.rng); return nil })
		g.sel, g.adding, g.lineSel = nil, nil, nil
	})
}

// savesBottom is as far down as the line editor lists saved lineups, above the error message.
const savesBottom = screenH - 200

// boardLines is how many of a player's lines get a button beside their spell row; the line
// editor shows them all.
const boardLines = 10

// lineRect is the button for player p's line i beside their spell row: two rows of five.
func lineRect(p, i int) rect {
	return rect{sideX + float32(i%5)*56, rowY(p, table.Spells) + 28 + float32(i/5)*30, 52, 26}
}

// toLineRect is the "to line i" button for a selected card with n stats; i of len(Lines) is "New".
func toLineRect(n, i int) rect {
	return rect{panelX + float32(i%6)*65, toLineY(n) + 22 + float32(i/6)*30, 61, 26}
}

func toLineY(n int) float32 { return 150 + float32(n)*32 + 24 + 80 }

// lineCard is a card in the line editor: card idx of line.
type lineCard struct{ line, idx int }

type lineRow struct {
	y     float32 // top of the row
	chips []rect  // one per card
}

// layoutLines places the line editor's rows, one per line of the shown player, with each line's
// cards flowing between its label and its Pick button. It returns the rows and the y below them.
func (g *Game) layoutLines() ([]lineRow, float32) {
	y := float32(118)
	var rows []lineRow
	side := g.t.P[g.linesP]
	for i := range side.Lines {
		l := side.Line(i)
		row := lineRow{y: y}
		x, left, right := float32(panelX+34), float32(panelX+34), float32(panelX+panelW-86)
		for _, c := range l {
			w := float32(text.Advance(c.Name, faceMid)) + 12
			if x+w > right && x > left {
				x, y = left, y+26
			}
			row.chips = append(row.chips, rect{x, y, w, 22})
			x += w + 4
		}
		rows = append(rows, row)
		y += 34
	}
	return rows, y
}

func (g *Game) pickLine(p, i int) {
	g.edit(func() error { return g.t.PickLine(p, i) })
	g.lineSel = nil
}

// moveInLines moves the picked card in the line editor to line to.
func (g *Game) moveInLines(to int) {
	ls := *g.lineSel
	g.edit(func() error { return g.t.MoveInLines(g.linesP, ls.line, ls.idx, to) })
	g.lineSel = nil
}

// lineAt is the player and line of the board line button at x, y.
func (g *Game) lineAt(x, y int) (p, i int, ok bool) {
	for p := range 2 {
		for i := range min(len(g.t.P[p].Lines), boardLines) {
			if lineRect(p, i).has(x, y) {
				return p, i, true
			}
		}
	}
	return 0, 0, false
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
	if g.editDecks {
		card, empty = nil, nil // the deck editor covers the board
	}
	g.hover = card
	g.makeButtons()
	ctrl := ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)
	click := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if g.typing && !g.editLines && !g.editDecks {
		g.typing = false
	}
	switch {
	case g.typing && inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		g.typing = false
	case g.typing && (inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter)):
		if g.editDecks {
			g.saveDeck()
		} else {
			g.saveLines()
		}
	case g.typing && !click:
		g.typeName(inpututil.IsKeyJustPressed(ebiten.KeyBackspace))
	case ctrl && inpututil.IsKeyJustPressed(ebiten.KeyZ):
		g.undo()
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		switch {
		case g.sel != nil || g.adding != nil:
			g.sel, g.adding = nil, nil
		case g.lineSel != nil:
			g.lineSel = nil
		default:
			g.editLines, g.editDecks = false, false
		}
	case (inpututil.IsKeyJustPressed(ebiten.KeyDelete) || inpututil.IsKeyJustPressed(ebiten.KeyBackspace)) && g.sel != nil:
		s := *g.sel
		g.edit(func() error { g.t.Remove(s); return nil })
		g.sel = nil
	case inpututil.IsKeyJustPressed(ebiten.KeyB) && !g.editDecks:
		g.switchFirstAttacker()
	case g.editDecks && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight):
		g.tileClick(mx, my, true)
	case click:
		g.typing = false
		for _, b := range g.buttons {
			if b.r.has(mx, my) {
				b.act()
				g.makeButtons()
				return nil
			}
		}
		if g.editDecks {
			g.tileClick(mx, my, false)
			return nil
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
	if g.editDecks {
		g.drawDeckEditor(screen)
		g.drawPanel(screen)
		return
	}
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
	drawText(screen, "Tokens", faceSmall, sideX, y+4, colDim)
	drawText(screen, fmt.Sprintf("tokens %d", s.Tokens), faceMid, sideX, y+26, colText)
	drawText(screen, fmt.Sprintf("max %d", s.MaxTokens), faceMid, sideX, y+52, colText)
	y = rowY(p, table.Spells)
	drawText(screen, "Lines", faceMid, sideX, y+6, colText)
	if more := len(s.Lines) - boardLines; more > 0 {
		drawText(screen, fmt.Sprintf("+%d more in Edit lines", more), faceSmall, sideX+50, y+9, colDim)
	} else if len(s.Lines) == 0 {
		drawText(screen, "none left", faceSmall, sideX+50, y+9, colDim)
	} else if s.Active >= 0 {
		drawText(screen, fmt.Sprintf("L%d is the hand", s.Active+1), faceSmall, sideX+50, y+9, colDim)
	}
}

func (g *Game) drawCard(screen *ebiten.Image, s table.Spot) {
	r := g.cardRect(s)
	drawFace(screen, g.t.At(s), r)
	switch {
	case g.sel != nil && *g.sel == s:
		vector.StrokeRect(screen, r.x-1, r.y-1, r.w+2, r.h+2, 3, colSelect, false)
	case g.hover != nil && *g.hover == s:
		vector.StrokeRect(screen, r.x-1, r.y-1, r.w+2, r.h+2, 2, colText, false)
	}
}

// archLabel names c's archetype for display: "Archetype I", or Neutral.
func archLabel(c *table.Card) string {
	if c.Archetype == "" {
		return table.Neutral
	}
	return "Archetype " + c.Archetype
}

// drawFace draws card c filling r: name, charges and max tokens, cost, and ATK/HP or kind.
func drawFace(screen *ebiten.Image, c *table.Card, r rect) {
	vector.FillRect(screen, r.x, r.y, r.w, r.h, kindColors[c.Kind], false)
	for i, line := range wrap(c.Name, faceSmall, float64(r.w-8)) {
		if i < 3 {
			drawText(screen, line, faceSmall, r.x+4, r.y+3+float32(i)*13, colInk)
		}
	}
	var extra []string
	if c.Charges != 0 {
		extra = append(extra, fmt.Sprintf("Chg %d", c.Charges))
	}
	if c.MaxTokens != 0 {
		extra = append(extra, fmt.Sprintf("Max %+d", c.MaxTokens))
	}
	drawText(screen, strings.Join(extra, " "), faceTiny, r.x+4, r.y+r.h-44, colInk)
	if c.Name != table.Headquarters.Name {
		drawText(screen, fmt.Sprintf("Cost %d", c.Cost), faceTiny, r.x+4, r.y+r.h-30, colInk)
	}
	if r.h >= 100 { // big enough for the archetype too: the deck editor's tiles
		drawText(screen, archLabel(c), faceTiny, r.x+4, r.y+r.h-58, colInk)
	}
	switch c.Kind {
	case table.Unit:
		drawText(screen, fmt.Sprintf("%d/%d", c.ATK, c.HP), faceTiny, r.x+4, r.y+r.h-16, colInk)
	case table.Building:
		drawText(screen, fmt.Sprintf("HP %d", c.HP), faceTiny, r.x+4, r.y+r.h-16, colInk)
	default:
		drawText(screen, strings.ToUpper(c.Kind.String()), faceTiny, r.x+4, r.y+r.h-16, colInk)
	}
}

func (g *Game) drawPanel(screen *ebiten.Image) {
	mx, my := ebiten.CursorPosition()
	hp, hi, hoverLine := g.lineAt(mx, my)
	vector.FillRect(screen, panelX-10, 0, screenW-panelX+10, screenH, colPanel, false)
	switch {
	case g.adding != nil:
		a := g.adding
		drawText(screen, fmt.Sprintf("Add to Player %d's %s", a.Player+1, a.Row), faceMid, panelX, 12, colText)
	case g.sel != nil || (g.hover != nil && !g.editLines && !g.editDecks):
		s := g.sel
		if s == nil {
			s = g.hover
		}
		c := g.t.At(*s)
		drawText(screen, c.Name, faceBig, panelX, 12, kindColors[c.Kind])
		info := c.Kind.String()
		if c.Name != table.Headquarters.Name {
			info += fmt.Sprintf(" · Cost %d (%d tokens)", c.Cost, c.Cost*table.TokensPerCost)
		}
		info += " · " + archLabel(c)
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
			drawText(screen, fmt.Sprintf("Put it in Player %d's line:", g.sel.Player+1), faceMid, panelX, toLineY(len(sts)), colText)
		}
	case g.editLines:
		drawText(screen, "Lines", faceBig, panelX, 12, colText)
		for i, line := range wrap("Click a card, then Move here on another line, or New line. Pick makes a line the hand; the hand goes back to its own line.", faceSmall, panelW) {
			drawText(screen, line, faceSmall, panelX, 78+float32(i)*15, colDim)
		}
		rows, _ := g.layoutLines()
		for i, row := range rows {
			drawText(screen, fmt.Sprintf("L%d", i+1), faceMid, panelX, row.y+3, colText)
			if i == g.t.P[g.linesP].Active && g.lineSel == nil {
				drawText(screen, "in hand", faceSmall, panelX+panelW-72, row.y+5, colSelect)
			}
		}
		if len(rows) == 0 {
			drawText(screen, "No lines left.", faceMid, panelX, 118, colDim)
		}
		field, y := g.savesLayout()
		drawText(screen, fmt.Sprintf("Saved lines · Load replaces Player %d's lines and hand", g.linesP+1), faceSmall, panelX, field.y-18, colDim)
		names := g.saveNames()
		if len(names) == 0 {
			drawText(screen, "None saved yet.", faceMid, panelX, y+3, colDim)
		}
		for _, name := range names {
			if y+24 > savesBottom {
				drawText(screen, "…more saves than fit", faceSmall, panelX, y+5, colDim)
				break
			}
			drawText(screen, name, faceMid, panelX, y+3, colText)
			y += 28
		}
	case g.editDecks:
		g.drawDecks(screen)
	case hoverLine:
		p, i := hp, hi
		drawText(screen, fmt.Sprintf("Player %d · Line %d", p+1, i+1), faceBig, panelX, 12, colText)
		hint := "Click to make it the hand; the hand goes back to its own line."
		if i == g.t.P[p].Active {
			hint = "This line is the hand."
		}
		drawText(screen, hint, faceSmall, panelX, 42, colDim)
		for j, c := range g.t.P[p].Line(i) {
			drawText(screen, c.Name, faceMid, panelX, 66+float32(j)*22, kindColors[c.Kind])
			drawText(screen, fmt.Sprintf("%s · Cost %d", c.Kind, c.Cost), faceSmall, panelX+130, 68+float32(j)*22, colDim)
		}
	default:
		for i, line := range wrap("Click an empty slot or a hand to add a card. Click a card to edit its numbers, remove it, or move it. Each player's tokens are beside their building row. Hold Shift for steps of 5.", faceMid, panelW) {
			drawText(screen, line, faceMid, panelX, 12+float32(i)*20, colDim)
		}
	}
	if g.msg != "" {
		drawText(screen, g.msg, faceMid, panelX, screenH-194, colError)
	}
	for _, b := range g.buttons {
		c := colButton
		if b.r.has(mx, my) {
			c = colButtonHi
		}
		vector.FillRect(screen, b.r.x, b.r.y, b.r.w, b.r.h, c, false)
		if b.hi {
			vector.StrokeRect(screen, b.r.x-1, b.r.y-1, b.r.w+2, b.r.h+2, 2, colSelect, false)
		}
		tw := float32(text.Advance(b.label, faceMid))
		drawText(screen, b.label, faceMid, b.r.x+max(6, (b.r.w-tw)/2), b.r.y+(b.r.h-16)/2, colText)
	}
	if g.editDecks && g.sel == nil && g.adding == nil {
		g.drawDeckField(screen)
	}
	if g.editLines && g.sel == nil && g.adding == nil {
		f, _ := g.savesLayout()
		switch {
		case g.typing:
			vector.StrokeRect(screen, f.x-1, f.y-1, f.w+2, f.h+2, 2, colSelect, false)
			drawText(screen, g.saveName+"|", faceMid, f.x+6, f.y+5, colText)
		case g.saveName == "":
			drawText(screen, "Click to name a save", faceMid, f.x+6, f.y+5, colDim)
		default:
			drawText(screen, g.saveName, faceMid, f.x+6, f.y+5, colText)
		}
	}
}

func (g *Game) Layout(int, int) (int, int) { return screenW, screenH }

func loadFonts() error {
	var err error
	fontSrc, err = text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return err
	}
	faceTiny, faceSmall, faceMid, faceBig = face(10), face(11), face(14), face(20)
	return nil
}

func main() {
	if err := loadFonts(); err != nil {
		log.Fatal(err)
	}

	ebiten.SetWindowTitle("fd9")
	ebiten.SetWindowSize(screenW, screenH)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	saves, err := readSaves()
	if err != nil {
		log.Printf("saved lines: %v", err)
	}
	decks, err := readDecks()
	if err != nil {
		log.Printf("saved decks: %v", err)
	}
	if err := ebiten.RunGame(&Game{t: table.New(rng), rng: rng, saves: saves, decks: decks}); err != nil {
		log.Fatal(err)
	}
}
