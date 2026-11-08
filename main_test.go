package main

import (
	"math/rand/v2"
	"testing"

	"github.com/warebuf/fd9/table"
)

// The line editor with a line in hand and no card selected used to crash.
func TestLineEditorWithLineInHand(t *testing.T) {
	if err := loadFonts(); err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(1, 2))
	g := &Game{t: table.New(rng), rng: rng}
	if err := g.t.PickLine(0, 0); err != nil {
		t.Fatal(err)
	}
	g.editLines = true
	g.makeButtons()
}

func press(t *testing.T, g *Game, label string, nth int) {
	t.Helper()
	g.makeButtons()
	n := 0
	for _, b := range g.buttons {
		if b.label == label {
			if n == nth {
				b.act()
				g.makeButtons()
				return
			}
			n++
		}
	}
	t.Fatalf("no %q button #%d (msg %q)", label, nth, g.msg)
}

// clickTile clicks card name's tile among all cards, times times; right takes one out.
func clickTile(t *testing.T, g *Game, name string, times int, right bool) {
	t.Helper()
	for i, c := range deckPool() {
		if c.Name == name {
			r := tileRect(poolTop, i)
			for range times {
				g.tileClick(int(r.x)+5, int(r.y)+5, right)
			}
			return
		}
	}
	t.Fatalf("no %s in the deck pool", name)
}

func TestDeckBuilder(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // keep saves out of the real config directory
	t.Setenv("XDG_CONFIG_HOME", "")
	if err := loadFonts(); err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(1, 2))
	g := &Game{t: table.New(rng), rng: rng, saves: map[string][][]string{}, decks: map[string][]string{}}
	press(t, g, "Decks", 0)
	clickTile(t, g, "Knight", 3, false)
	clickTile(t, g, "Sharpen", 3, false)
	clickTile(t, g, "Sharpen", 1, true) // right-click takes one out
	if g.draftSize() != 5 || g.draft["Knight"] != 3 || g.draft["Sharpen"] != 2 {
		t.Fatalf("draft %v", g.draft)
	}
	if cs := g.deckCards(); len(cs) != 2 || cs[0].Name != "Knight" || cs[1].Name != "Sharpen" {
		t.Fatalf("deck tiles %v", cs)
	}
	r := tileRect(deckTop()+24, 1) // the Sharpen tile in the deck: click takes one out
	g.tileClick(int(r.x)+5, int(r.y)+5, false)
	g.tileClick(int(r.x)+5, int(r.y)+5, false)
	clickTile(t, g, "Sharpen", 2, false)
	if g.draft["Sharpen"] != 2 {
		t.Fatalf("Sharpen %d", g.draft["Sharpen"])
	}
	clickTile(t, g, "Outpost", 3, false) // 1 per deck
	if g.draft["Outpost"] != 1 {
		t.Fatalf("Outpost %d", g.draft["Outpost"])
	}
	clickTile(t, g, "Outpost", 1, true)
	g.deckName = "Rush"
	press(t, g, "Save", 0)
	if got := g.decks["Rush"]; len(got) != 5 || got[0] != "Knight" {
		t.Fatalf("saved %v (msg %q)", got, g.msg)
	}
	decks, err := readDecks()
	if err != nil || len(decks["Rush"]) != 5 {
		t.Fatalf("read back %v: %v", decks, err)
	}

	press(t, g, "Player 2", 0) // the deck builder's player button
	press(t, g, "Load", 1)     // Starter is first, then Rush
	s := g.t.P[1]
	n := 0
	for i := range s.Lines {
		for _, c := range s.Line(i) {
			if c.Name != "Knight" && c.Name != "Sharpen" {
				t.Fatalf("Player 2 got %s", c.Name)
			}
			n++
		}
	}
	if n != 5 || len(g.t.P[0].Lines) != 4 {
		t.Fatalf("Player 2 has %d cards, Player 1 %d lines", n, len(g.t.P[0].Lines))
	}
	g.undo()
	if len(g.t.P[1].Lines) != 4 {
		t.Fatal("undo didn't bring the old deck back")
	}

	press(t, g, "Edit", 0) // Starter into the draft
	if g.draftSize() != len(table.StarterDeck()) || g.deckName != "" {
		t.Fatalf("editing the starter: %d cards, name %q", g.draftSize(), g.deckName)
	}
	press(t, g, "Del", 0)
	press(t, g, "Sure?", 0)
	if _, ok := g.decks["Rush"]; ok {
		t.Fatal("Rush wasn't deleted")
	}
}

func TestDeckFilter(t *testing.T) {
	g := &Game{}
	all, sum := len(g.shown()), 0
	for _, f := range filters()[1:] {
		g.deckShow = f
		for _, c := range g.shown() {
			if c.ArchetypeName() != f {
				t.Fatalf("%s isn't %s", c.Name, f)
			}
		}
		sum += len(g.shown())
	}
	if sum != all {
		t.Fatalf("the filters show %d cards between them, all shows %d", sum, all)
	}
}
