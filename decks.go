package main

import (
	"fmt"
	"image/color"
	"maps"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/warebuf/fd9/table"
)

// The deck builder, in the panel: count cards into a draft, save it under a name, and load a saved
// deck onto a player. Saved decks are lists of card names, kept in decks.json next to the saved
// lines. The starter deck is always listed, as starterName.

const starterName = "Starter"

func readDecks() (map[string][]string, error) {
	decks := map[string][]string{}
	return decks, readJSON("decks.json", &decks)
}

func writeDecks(decks map[string][]string) error { return writeJSON("decks.json", decks) }

// deckPool is every card that can go in a deck: the pool, minus the Headquarters.
func deckPool() []*table.Card {
	var cs []*table.Card
	for _, c := range table.Pool {
		if c.Name != table.Headquarters.Name {
			cs = append(cs, c)
		}
	}
	return cs
}

func starterNames() []string {
	var names []string
	for _, c := range table.StarterDeck() {
		names = append(names, c.Name)
	}
	return names
}

// deckNames lists the saved decks, the starter deck first.
func (g *Game) deckNames() []string {
	return append([]string{starterName}, slices.Sorted(maps.Keys(g.decks))...)
}

func (g *Game) deck(name string) []string {
	if name == starterName {
		return starterNames()
	}
	return g.decks[name]
}

// draftList is the draft as card names, in pool order.
func (g *Game) draftList() []string {
	var names []string
	for _, c := range deckPool() {
		for range g.draft[c.Name] {
			names = append(names, c.Name)
		}
	}
	return names
}

func (g *Game) draftSize() int {
	n := 0
	for _, v := range g.draft {
		n += v
	}
	return n
}

// editDeck makes the draft a copy of a deck, named after it.
func (g *Game) editDeck(name string) {
	g.draft = map[string]int{}
	for _, n := range g.deck(name) {
		g.draft[n]++
	}
	g.deckName, g.delDeck = name, ""
	if name == starterName {
		g.deckName = ""
	}
}

// saveDeck saves the draft under the name typed in the field, replacing a deck of the same name.
func (g *Game) saveDeck() {
	name := strings.TrimSpace(g.deckName)
	switch {
	case name == "":
		g.msg = "type a name to save under"
		return
	case name == starterName:
		g.msg = "the starter deck can't be replaced; pick another name"
		return
	case g.draftSize() == 0:
		g.msg = "the deck is empty"
		return
	}
	g.decks[name] = g.draftList()
	if err := writeDecks(g.decks); err != nil {
		g.msg = "couldn't save: " + err.Error()
		return
	}
	g.typing, g.msg = false, ""
}

// loadDeck gives the chosen player a saved deck, shuffled and dealt into lines.
func (g *Game) loadDeck(name string) {
	names := g.deck(name)
	g.edit(func() error { return g.t.SetDeck(g.deckP, names, g.rng) })
	g.sel, g.lineSel = nil, nil
}

// deleteDeck deletes a saved deck on the second click.
func (g *Game) deleteDeck(name string) {
	if g.delDeck != name {
		g.delDeck = name
		return
	}
	delete(g.decks, name)
	g.delDeck = ""
	if err := writeDecks(g.decks); err != nil {
		g.msg = "couldn't save: " + err.Error()
	}
}

// Deck editor layout. While it is open it takes over the board area: every card as a tile at the
// top, the deck below. The panel has the hovered card, the name field and the saved decks.
const (
	tileW, tileH = 80, 108
	tileGap      = 8
	tilesX       = 20
	poolTop      = 40
	tilesPerRow  = (panelX - 10 - tilesX) / (tileW + tileGap)
)

func tileRect(top float32, i int) rect {
	return rect{tilesX + float32(i%tilesPerRow)*(tileW+tileGap), top + float32(i/tilesPerRow)*(tileH+tileGap), tileW, tileH}
}

// deckTop is the y of the deck's heading; its tiles start 24 below.
func deckTop() float32 {
	rows := (len(deckPool()) + tilesPerRow - 1) / tilesPerRow
	return poolTop + float32(rows)*(tileH+tileGap) + 8
}

// shown is the cards the deck editor lists on top: deckPool, filtered by archetype.
func (g *Game) shown() []*table.Card {
	var cs []*table.Card
	for _, c := range deckPool() {
		if g.deckShow == "" || c.ArchetypeName() == g.deckShow {
			cs = append(cs, c)
		}
	}
	return cs
}

// filters is the deck editor's archetype filters: All, every archetype, and Neutral.
func filters() []string { return append(append([]string{""}, table.Archetypes...), table.Neutral) }

func filterRect(i int) rect {
	n := len(filters())
	return rect{panelX - 10 - float32(n-i)*(84+6), 8, 84, 24}
}

// deckCards is the deck, one entry per card, in pool order.
func (g *Game) deckCards() []*table.Card {
	var cs []*table.Card
	for _, c := range deckPool() {
		if g.draft[c.Name] > 0 {
			cs = append(cs, c)
		}
	}
	return cs
}

// tileAt is the card tile at x, y: from all cards, or from the deck.
func (g *Game) tileAt(x, y int) (c *table.Card, inDeck, ok bool) {
	for i, c := range g.shown() {
		if tileRect(poolTop, i).has(x, y) {
			return c, false, true
		}
	}
	for i, c := range g.deckCards() {
		if tileRect(deckTop()+24, i).has(x, y) {
			return c, true, true
		}
	}
	return nil, false, false
}

// tileClick adds a card on a left click on all cards, and takes one out on a right click, or any
// click on the deck.
func (g *Game) tileClick(x, y int, right bool) {
	c, inDeck, ok := g.tileAt(x, y)
	switch {
	case !ok:
	case inDeck || right:
		if g.draft[c.Name] > 0 {
			g.draft[c.Name]--
		}
	case c.Limit == 0 || g.draft[c.Name] < c.Limit:
		g.draft[c.Name]++
	}
}

// Panel layout in the deck editor, below the hovered card's details.
const (
	deckPlayerY = 170
	deckFieldY  = 210
	deckClearY  = 244
	deckListY   = 300
)

func deckField() rect { return rect{panelX, deckFieldY, panelW - 86, 26} }

func (g *Game) deckButtons(btn, hiBtn func(string, rect, func())) {
	for i, f := range filters() {
		b, label := btn, f
		if f == g.deckShow {
			b = hiBtn
		}
		if f == "" {
			label = "All"
		}
		b(label, filterRect(i), func() { g.deckShow = f })
	}
	half := float32(panelW-6) / 2
	for p := range 2 {
		b := btn
		if p == g.deckP {
			b = hiBtn
		}
		b(fmt.Sprintf("Player %d", p+1), rect{panelX + float32(p)*(half+6), deckPlayerY, half, 26}, func() { g.deckP = p })
	}
	btn("", deckField(), func() { g.typing = true })
	btn("Save", rect{panelX + panelW - 80, deckFieldY, 80, 26}, g.saveDeck)
	btn("Clear deck", rect{panelX, deckClearY, panelW, 26}, func() { g.draft, g.deckName = map[string]int{}, "" })
	y := float32(deckListY)
	for _, name := range g.deckNames() {
		if y+24 > savesBottom {
			break
		}
		btn("Load", rect{panelX + panelW - 172, y, 56, 24}, func() { g.loadDeck(name) })
		btn("Edit", rect{panelX + panelW - 112, y, 52, 24}, func() { g.editDeck(name) })
		if name != starterName {
			label := "Del"
			if g.delDeck == name {
				label = "Sure?"
			}
			btn(label, rect{panelX + panelW - 56, y, 56, 24}, func() { g.deleteDeck(name) })
		}
		y += 28
	}
}

// drawDeckEditor draws the board area while the deck editor is open.
func (g *Game) drawDeckEditor(screen *ebiten.Image) {
	mx, my := ebiten.CursorPosition()
	drawText(screen, "Cards · left-click adds one, right-click takes one out", faceMid, tilesX, 14, colText)
	shown := g.shown()
	if len(shown) == 0 {
		drawText(screen, fmt.Sprintf("No archetype %s cards yet.", g.deckShow), faceMid, tilesX, poolTop+10, colDim)
	}
	for i, c := range shown {
		g.drawTile(screen, c, tileRect(poolTop, i), g.draft[c.Name], mx, my)
	}
	top := deckTop()
	drawText(screen, fmt.Sprintf("Deck · %d cards · click a card to take one out", g.draftSize()), faceMid, tilesX, top, colText)
	cs := g.deckCards()
	if len(cs) == 0 {
		drawText(screen, "Empty. Click cards above to add them.", faceMid, tilesX, top+30, colDim)
	}
	for i, c := range cs {
		g.drawTile(screen, c, tileRect(top+24, i), g.draft[c.Name], mx, my)
	}
}

// drawTile draws c with a count badge when n > 0; tiles not in the deck are dimmed.
func (g *Game) drawTile(screen *ebiten.Image, c *table.Card, r rect, n, mx, my int) {
	drawFace(screen, c, r)
	if n == 0 {
		vector.FillRect(screen, r.x, r.y, r.w, r.h, color.RGBA{0, 0, 0, 110}, false)
	} else {
		badge := fmt.Sprintf("×%d", n)
		w := float32(text.Advance(badge, faceMid)) + 8
		vector.FillRect(screen, r.x+r.w-w, r.y+r.h-22, w, 22, colSelect, false)
		drawText(screen, badge, faceMid, r.x+r.w-w+4, r.y+r.h-19, colInk)
	}
	if r.has(mx, my) {
		vector.StrokeRect(screen, r.x-1, r.y-1, r.w+2, r.h+2, 2, colText, false)
	}
}

// drawDecks draws the panel while the deck editor is open: the hovered card, then the saved decks.
func (g *Game) drawDecks(screen *ebiten.Image) {
	mx, my := ebiten.CursorPosition()
	if c, _, ok := g.tileAt(mx, my); ok {
		drawText(screen, c.Name, faceBig, panelX, 12, kindColors[c.Kind])
		info := fmt.Sprintf("%s · Cost %d (%d tokens)", c.Kind, c.Cost, c.Cost*table.TokensPerCost)
		info += " · " + archLabel(c)
		if c.Kind == table.Unit {
			info += fmt.Sprintf(" · %d/%d", c.ATK, c.HP)
		}
		drawText(screen, info, faceSmall, panelX, 42, colDim)
		for i, line := range wrap(c.Text, faceSmall, panelW) {
			if i < 5 {
				drawText(screen, line, faceSmall, panelX, 62+float32(i)*16, colText)
			}
		}
		in := fmt.Sprintf("In the deck: %d", g.draft[c.Name])
		if c.Limit > 0 {
			in += fmt.Sprintf(" (max %d)", c.Limit)
		}
		drawText(screen, in, faceMid, panelX, 146, colText)
	} else {
		drawText(screen, "Deck editor", faceBig, panelX, 12, colText)
		for i, line := range wrap("Hover a card to read it. Name the deck and Save; Load gives a saved deck to the player picked below.", faceSmall, panelW) {
			drawText(screen, line, faceSmall, panelX, 46+float32(i)*16, colDim)
		}
	}
	drawText(screen, "Load gives a deck to", faceSmall, panelX, deckPlayerY-16, colDim)
	drawText(screen, fmt.Sprintf("Saved decks · Load replaces Player %d's lines and hand", g.deckP+1), faceSmall, panelX, deckListY-18, colDim)
	y := float32(deckListY)
	for _, name := range g.deckNames() {
		if y+24 > savesBottom {
			drawText(screen, "…more decks than fit", faceSmall, panelX, y+5, colDim)
			break
		}
		label := name
		if name == starterName {
			label += " (built in)"
		}
		drawText(screen, fmt.Sprintf("%s · %d", label, len(g.deck(name))), faceMid, panelX, y+3, colText)
		y += 28
	}
}

// drawDeckField draws the name field over its button.
func (g *Game) drawDeckField(screen *ebiten.Image) {
	f := deckField()
	switch {
	case g.typing:
		vector.StrokeRect(screen, f.x-1, f.y-1, f.w+2, f.h+2, 2, colSelect, false)
		drawText(screen, g.deckName+"|", faceMid, f.x+6, f.y+5, colText)
	case g.deckName == "":
		drawText(screen, "Click to name the deck", faceMid, f.x+6, f.y+5, colDim)
	default:
		drawText(screen, g.deckName, faceMid, f.x+6, f.y+5, colText)
	}
}
