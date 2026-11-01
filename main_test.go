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
