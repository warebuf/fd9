// fd9: a bare-bones card duel where both players plan at the same time. You play both sides on
// one screen. The rules live in package duel; this file only draws the board and turns clicks into
// duel calls.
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
	modeAttack
	modeTarget // picking a unit for a Targeted spell
)

type button struct {
	label string
	r     rect
	act   func()
}

type Game struct {
	d       *duel.Duel
	sel     *spot
	mode    mode
	msg     string
	hover   *spot
	buttons []button
	play    func()                 // Space: the selected card's main action
	next    func()                 // Enter: end the plan, or pass
	castOn  func(target int) error // modeTarget: casts the selected spell on a unit zone
	enemy   bool                   // modeTarget: the target is an enemy unit
}

func newGame() *Game {
	d := duel.New(duel.StarterDeck(), duel.StarterDeck(), rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())))
	return &Game{d: d}
}

// actor is the player with priority in battle. While planning both players act, and it is -1.
func (g *Game) actor() int {
	if g.d.Phase == duel.Plan {
		return -1
	}
	return g.d.Priority
}

func (g *Game) reset() {
	g.sel, g.mode, g.castOn, g.enemy = nil, modeIdle, nil, false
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
		return p.Buildings[s.idx].Card
	}
	return p.Units[s.idx].Card
}

// arrived is the turn the field card at s came into play.
func (g *Game) arrived(s spot) int {
	p := g.d.P[s.player]
	switch s.row {
	case rowSpells:
		return p.Spells[s.idx].Turn
	case rowBuildings:
		return p.Buildings[s.idx].Turn
	}
	return p.Units[s.idx].Turn
}

func (g *Game) faceDown(s spot) bool {
	return s.row == rowSpells
}

func handStep(n int) float32 {
	if n <= 1 {
		return 0
	}
	return min(cardW+8, float32(sideX+250-boardX-cardW)/float32(n-1))
}

func (g *Game) handRect(p, i int) rect {
	return rect{boardX + float32(i)*handStep(len(g.d.P[p].Hand)), rowY(p, rowHand), cardW, cardH}
}

// cardRect is where the card at s is drawn. Defense-position units lie sideways.
func (g *Game) cardRect(s spot) rect {
	y := rowY(s.player, s.row)
	if s.row == rowHand {
		return g.handRect(s.player, s.idx)
	}
	x := boardX + float32(s.idx)*pitch
	if s.row == rowUnits && g.d.P[s.player].Units[s.idx].Pos != duel.FaceUpAttack {
		return rect{x + 3, y + (cardH-cardW)/2, cardH, cardW}
	}
	return rect{x + (pitch-4-cardW)/2, y, cardW, cardH}
}

// spots lists every card on the board, both hands included, bottom-most first. Everything is
// shown to both players.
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
	g.buttons, g.play, g.next = nil, nil, nil
	add := func(label string, act func()) {
		y := float32(250 + len(g.buttons)*40)
		g.buttons = append(g.buttons, button{label, rect{panelX, y, screenW - panelX - 12, 34}, act})
	}
	// play adds a card action; the first one is bound to Space
	play := func(label string, act func()) {
		if g.play == nil {
			g.play = act
			label += "  [Space]"
		}
		add(label, act)
	}
	// end adds the button that ends this step, bound to Enter
	end := func(label string, act func()) {
		g.next = act
		add(label+"  [Enter]", act)
	}
	if d.Winner >= 0 {
		end("New duel", func() { *g = *newGame() })
		return
	}
	v := g.actor()
	if d.Phase == duel.Battle && d.Chain != nil {
		end("Let it fizzle", func() { g.act(d.Pass()) })
		return
	}
	if g.mode == modeTarget {
		add("Cancel  [Esc]", g.reset)
		return
	}
	// cast casts c now, or first asks for a target
	cast := func(c *duel.CardDef, castOn func(target int) error) {
		if !c.Targeted() {
			g.act(castOn(-1))
			return
		}
		g.mode, g.castOn, g.enemy = modeTarget, castOn, c.EnemyTarget()
		g.msg = "Click one of your units to cast " + c.Name + " on."
		if g.enemy {
			g.msg = "Click an enemy unit to cast " + c.Name + " on."
		}
	}
	if d.Phase == duel.Battle {
		if g.mode == modeAttack {
			add("Attack Headquarters", func() { g.act(d.DeclareAttack(g.sel.idx, -1)) })
			add("Cancel  [Esc]", g.reset)
			return
		}
		if s := g.sel; s != nil {
			c := g.card(*s)
			switch {
			case s.row == rowHand && c.Kind == duel.Spell:
				play("Cast", func() { cast(c, func(t int) error { return d.BattleCast(s.idx, t) }) })
			case s.row == rowSpells && c.Kind == duel.Spell && d.P[v].Spells[s.idx].Turn < d.Turn:
				play("Cast", func() { cast(c, func(t int) error { return d.BattleCastSet(s.idx, t) }) })
			case s.row == rowSpells && contains(d.TrapsReady(v), s.idx) && d.TrapTarget(v) >= 0:
				play("Activate", func() { g.act(d.ActivateTrap(s.idx)) })
			case s.row == rowUnits && !d.P[v].Units[s.idx].Attacked:
				play("Attack", func() { g.mode = modeAttack; g.msg = "Click a unit, or a building if they have none, to attack." })
			}
		}
		if len(d.Stack) > 0 {
			end("Let it resolve", func() { g.act(d.Pass()) })
		} else {
			end("Pass", func() { g.act(d.Pass()) })
		}
		return
	}
	if s := g.sel; s != nil {
		c, p := g.card(*s), s.player
		switch s.row {
		case rowHand:
			switch c.Kind {
			case duel.Unit:
				play("Summon", func() { g.act(d.Summon(p, s.idx)) })
			case duel.Building:
				play("Build", func() { g.act(d.Build(p, s.idx)) })
			case duel.Spell:
				if !c.BattleOnly() {
					play("Cast", func() { cast(c, func(t int) error { return d.CastSpell(p, s.idx, t) }) })
				}
				play("Set", func() { g.act(d.SetSpell(p, s.idx)) })
			case duel.Trap:
				play("Set", func() { g.act(d.SetSpell(p, s.idx)) })
			}
		case rowUnits:
			u := d.P[p].Units[s.idx]
			if u.Turn == d.Turn || u.Change {
				break
			}
			if u.Pos == duel.FaceUpAttack {
				play("Switch to defense", func() { g.act(d.ChangePosition(p, s.idx)) })
			} else {
				play("Switch to attack", func() { g.act(d.ChangePosition(p, s.idx)) })
			}
		case rowSpells:
			if sp := d.P[p].Spells[s.idx]; c.Kind == duel.Spell && !c.BattleOnly() && !sp.Cast && sp.Turn < d.Turn {
				play("Cast", func() { cast(c, func(t int) error { return d.CastSetSpell(p, s.idx, t) }) })
			}
		case rowBuildings:
			switch c.Effect {
			case duel.StoreCharge:
				play(fmt.Sprintf("Use charge (%d left)", d.P[p].Buildings[s.idx].Charges), func() { g.act(d.UseCharge(p, s.idx)) })
			case duel.DrawSpell:
				play(fmt.Sprintf("Draw a spell (%d left)", d.P[p].Buildings[s.idx].Charges), func() { g.act(d.UseDrawSpell(p, s.idx)) })
			}
		}
	}
	end("End plan", func() { g.act(d.EndPlan()) })
}

func contains(zs []int, z int) bool {
	for _, x := range zs {
		if x == z {
			return true
		}
	}
	return false
}

// targetable reports whether s is a unit the spell being cast, or the waiting chain, can go to.
func (g *Game) targetable(s spot) bool {
	d := g.d
	switch {
	case s.row != rowUnits:
		return false
	case d.Phase == duel.Battle && d.Chain != nil:
		return s.player != d.Chain.Player
	case g.mode == modeTarget:
		return (s.player != g.sel.player) == g.enemy
	}
	return false
}

func (g *Game) clickBoard(s *spot) {
	d := g.d
	v := g.actor()
	if d.Phase == duel.Battle && d.Chain != nil {
		if s != nil && g.targetable(*s) {
			g.act(d.ChainTo(s.idx))
		}
		return
	}
	if g.mode == modeAttack {
		switch {
		case s == nil || s.player == v:
		case s.row == rowUnits:
			g.act(d.DeclareAttack(g.sel.idx, s.idx))
		case s.row == rowBuildings:
			g.act(d.DeclareBuildingAttack(g.sel.idx, s.idx))
		}
		return
	}
	if g.mode == modeTarget {
		if s != nil && g.targetable(*s) {
			g.act(g.castOn(s.idx))
		}
		return
	}
	g.msg = ""
	// planning: any card of either player's that can do something; in battle: the priority
	// player's units, spells and traps
	ok := s != nil
	switch {
	case !ok:
	case d.Phase == duel.Plan:
		ok = s.row != rowBuildings || g.card(*s).Effect == duel.StoreCharge || g.card(*s).Effect == duel.DrawSpell
	default:
		ok = s.player == v && (s.row == rowUnits || s.row == rowHand && g.card(*s).Kind == duel.Spell || s.row == rowSpells)
	}
	if !ok {
		g.sel = nil
		return
	}
	g.sel = s
}

func (g *Game) Update() error {
	mx, my := ebiten.CursorPosition()
	g.hover = g.hit(mx, my)
	g.makeButtons()
	click := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeySpace) && g.play != nil:
		g.play()
	case (inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter)) && g.next != nil:
		g.reset()
		g.next()
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		g.reset()
	case click:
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
	g.hover = g.hit(mx, my) // the action may have moved or removed the hovered card
	g.makeButtons()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	d := g.d
	v := g.actor()
	screen.Fill(colBG)

	// board
	for p := range 2 {
		if (v == -1 || p == v) && d.Winner < 0 {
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
	g.drawAttacks(screen)

	// phase band
	status := fmt.Sprintf("Turn %d · %s first", d.Turn, duel.Name(d.First()))
	if d.Phase == duel.Battle {
		status = fmt.Sprintf("Turn %d · %s has priority", d.Turn, duel.Name(d.Priority))
	}
	drawText(screen, status, faceMid, boardX, bandY+8, colText)
	for i, ph := range []duel.Phase{duel.Plan, duel.Battle} {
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

func drawBack(screen *ebiten.Image, r rect) {
	vector.FillRect(screen, r.x, r.y, r.w, r.h, colBack, false)
	vector.StrokeRect(screen, r.x+5, r.y+5, r.w-10, r.h-10, 2, color.RGBA{140, 95, 60, 255}, false)
}

// drawAttacks draws a line for each attack on the stack whose attacker and target are still there.
func (g *Game) drawAttacks(screen *ebiten.Image) {
	d := g.d
	for _, it := range d.Stack {
		a, p := it.Attack, it.Player
		if a == nil || d.P[p].Units[a.Attacker] == nil {
			continue
		}
		to := spot{1 - p, rowUnits, a.Target}
		switch {
		case a.Target == -1:
			to = spot{1 - p, rowBuildings, duel.HQZone}
		case a.Building:
			to = spot{1 - p, rowBuildings, a.Target}
		}
		if to.row == rowUnits && d.P[1-p].Units[to.idx] == nil || to.row == rowBuildings && d.P[1-p].Buildings[to.idx] == nil {
			continue
		}
		col := colTarget
		if it.Negated {
			col = colDim
		}
		from, tr := g.cardRect(spot{p, rowUnits, a.Attacker}), g.cardRect(to)
		vector.StrokeLine(screen, from.x+from.w/2, from.y+from.h/2, tr.x+tr.w/2, tr.y+tr.h/2, 3, col, false)
	}
}

func (g *Game) drawSide(screen *ebiten.Image, p int) {
	pl := g.d.P[p]
	y := rowY(p, rowUnits)
	drawText(screen, duel.Name(p), faceMid, sideX, y+8, colText)
	// who has priority: in battle the player acting now, while planning who acts first in battle
	badge := ""
	switch {
	case g.d.Winner >= 0:
	case g.d.Phase == duel.Battle && g.actor() == p:
		badge = "PRIORITY"
	case g.d.Phase == duel.Plan && g.d.First() == p:
		badge = "FIRST"
	}
	if badge != "" {
		x := sideX + float32(text.Advance(duel.Name(p), faceMid)) + 10
		vector.FillRect(screen, x, y+8, float32(text.Advance(badge, faceSmall))+10, 20, colSelect, false)
		drawText(screen, badge, faceSmall, x+5, y+10, colInk)
	}
	if g.d.Phase == duel.Plan {
		drawText(screen, fmt.Sprintf("Actions %d/%d", g.d.Actions[p], duel.MaxActions), faceMid, sideX, y+30, colSelect)
	}
	y = rowY(p, rowBuildings)
	drawText(screen, fmt.Sprintf("Deck %d · Hand %d", len(pl.Deck), len(pl.Hand)), faceSmall, sideX, y+8, colDim)
	drawText(screen, fmt.Sprintf("Graveyard %d", len(pl.Grave)), faceSmall, sideX, y+28, colDim)
	if n := len(pl.Grave); n > 0 {
		drawText(screen, "top: "+pl.Grave[n-1].Name, faceSmall, sideX, y+48, colDim)
	}
}

func (g *Game) drawCard(screen *ebiten.Image, s spot) {
	d := g.d
	r := g.cardRect(s)
	c := g.card(s)
	if g.faceDown(s) {
		drawBack(screen, r)
		drawText(screen, c.Name, faceTiny, r.x+8, r.y+r.h-20, color.RGBA{200, 170, 140, 255})
	} else {
		vector.FillRect(screen, r.x, r.y, r.w, r.h, kindColors[c.Kind], false)
		for i, line := range wrap(c.Name, faceSmall, float64(r.w-8)) {
			if i < 3 {
				drawText(screen, line, faceSmall, r.x+4, r.y+3+float32(i)*13, colInk)
			}
		}
		if c != duel.Headquarters {
			drawText(screen, fmt.Sprintf("Cost %d", c.Cost), faceTiny, r.x+4, r.y+r.h-30, colInk)
		}
		switch {
		case c.Kind == duel.Unit:
			atk, hp := c.ATK, c.HP
			if s.row == rowUnits {
				atk, hp = d.ATK(s.player, s.idx), d.HP(s.player, s.idx)-d.P[s.player].Units[s.idx].Damage
			}
			drawText(screen, fmt.Sprintf("%d/%d", atk, hp), faceTiny, r.x+4, r.y+r.h-16, colInk)
		case c == duel.Headquarters:
			drawText(screen, fmt.Sprintf("HP %d", d.P[s.player].HQ), faceTiny, r.x+4, r.y+r.h-16, colInk)
		case s.row == rowBuildings && c.Effect == duel.StoreCharge:
			b := d.P[s.player].Buildings[s.idx]
			drawText(screen, fmt.Sprintf("HP %d · Chg %d", b.HP, b.Charges), faceTiny, r.x+4, r.y+r.h-16, colInk)
		case s.row == rowBuildings && c.Effect == duel.DrawSpell:
			b := d.P[s.player].Buildings[s.idx]
			drawText(screen, fmt.Sprintf("HP %d · Uses %d", b.HP, b.Charges), faceTiny, r.x+4, r.y+r.h-16, colInk)
		case s.row == rowBuildings:
			drawText(screen, fmt.Sprintf("HP %d", d.P[s.player].Buildings[s.idx].HP), faceTiny, r.x+4, r.y+r.h-16, colInk)
		default:
			drawText(screen, strings.ToUpper(c.Kind.String()), faceTiny, r.x+4, r.y+r.h-16, colInk)
		}
	}

	// this turn's plans, and units that already attacked
	if d.Winner < 0 {
		tag := ""
		switch {
		case d.Phase == duel.Battle:
			if s.row == rowUnits && d.P[s.player].Units[s.idx].Attacked {
				tag = "ATTACKED"
			}
		case s.row == rowUnits && d.P[s.player].Units[s.idx].Change:
			tag = map[duel.Pos]string{duel.FaceUpAttack: "→ DEF", duel.FaceUpDefense: "→ ATK"}[d.P[s.player].Units[s.idx].Pos]
		case s.row == rowSpells && d.P[s.player].Spells[s.idx].Cast:
			tag = "CAST"
		case s.row != rowHand && g.arrived(s) == d.Turn:
			tag = "NEW"
		}
		if tag != "" {
			vector.FillRect(screen, r.x, r.y-12, float32(text.Advance(tag, faceTiny))+6, 13, colSelect, false)
			drawText(screen, tag, faceTiny, r.x+3, r.y-12, colInk)
		}
	}

	hl := color.Color(nil)
	v := g.actor()
	switch {
	case g.mode == modeAttack && s.player != v && (s.row == rowUnits || s.row == rowBuildings && !d.HasUnits(s.player)):
		hl = colTarget
	case g.targetable(s):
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

func (g *Game) drawPanel(screen *ebiten.Image) {
	d := g.d
	vector.FillRect(screen, panelX-10, 0, screenW-panelX+10, screenH, colPanel, false)
	w := float64(screenW - panelX - 12)

	// card info: hovered card, else the selected one
	s := g.hover
	if s == nil {
		s = g.sel
	}
	switch {
	case s != nil:
		c := g.card(*s)
		y := float32(12)
		drawText(screen, c.Name, faceBig, panelX, y, kindColors[c.Kind])
		y += 30
		info := c.Kind.String()
		if c != duel.Headquarters {
			info = fmt.Sprintf("%s · Cost %d", c.Kind, c.Cost)
		}
		if c.Kind == duel.Unit {
			info += fmt.Sprintf(" · ATK %d / HP %d", c.ATK, c.HP)
			if s.row == rowUnits {
				u := d.P[s.player].Units[s.idx]
				pos := map[duel.Pos]string{duel.FaceUpAttack: "attack", duel.FaceUpDefense: "defense"}[u.Pos]
				info += fmt.Sprintf("\nOn the field in %s (ATK %d / HP %d)", pos, d.ATK(s.player, s.idx), d.HP(s.player, s.idx))
				if u.Damage > 0 {
					info += fmt.Sprintf(" · %d damage this turn", u.Damage)
				}
			}
		}
		if s.row == rowSpells {
			info += " · set face-down"
		}
		if c == duel.Headquarters {
			info += fmt.Sprintf(" · %d / %d HP", d.P[s.player].HQ, duel.StartHQ)
		} else if c.Kind == duel.Building {
			hp := c.HP
			if s.row == rowBuildings {
				hp = d.P[s.player].Buildings[s.idx].HP
			}
			info += fmt.Sprintf(" · %d / %d HP", hp, c.HP)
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
	default:
		drawText(screen, "Hover a card to read it.", faceMid, panelX, 12, colDim)
	}

	// prompt / error
	msg, col := g.msg, colError
	switch {
	case d.Winner == duel.Tie:
		msg, col = "It's a draw!", colSelect
	case d.Winner >= 0:
		msg, col = duel.Name(d.Winner)+" wins!", colSelect
	case d.Phase == duel.Battle && d.Chain != nil && msg == "":
		msg, col = fmt.Sprintf("Click an enemy unit to chain %d damage to, or let it fizzle.", d.Chain.Damage), colSelect
	case d.Phase == duel.Battle && len(d.Stack) > 0 && msg == "":
		msg, col = "Respond with a spell, trap or attack, or let it resolve.", colSelect
	case d.Phase == duel.Battle && msg == "":
		msg, col = "Attack with one unit, cast a spell, or pass.", colSelect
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

	// the stack, top first: battle has at most two buttons above it
	if len(d.Stack) > 0 {
		y := float32(250 + 3*40)
		drawText(screen, "STACK (top resolves first)", faceSmall, panelX, y, colSelect)
		for i := len(d.Stack) - 1; i >= 0 && y < 470; i-- {
			y += 18
			drawText(screen, d.Describe(d.Stack[i]), faceSmall, panelX, y, colText)
		}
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
