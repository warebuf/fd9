package table

import (
	"slices"
	"testing"
)

func newTable() *Table { return New() }

func TestNew(t *testing.T) {
	tb := newTable()
	for p := range 2 {
		if hq := tb.HQ(p); hq == nil || hq.HP != StartHQ || tb.At(Spot{p, Buildings, HQZone}) != hq {
			t.Fatalf("player %d HQ %v", p, hq)
		}
		if s := tb.P[p]; s.Actions != StartMaxAP || s.MaxActions != StartMaxAP {
			t.Fatalf("player %d actions %d/%d", p, s.Actions, s.MaxActions)
		}
	}
}

func TestPutMoveRemove(t *testing.T) {
	tb := newTable()
	k := Make(Knight)
	if err := tb.Put(Spot{0, Hand, 0}, k); err != nil {
		t.Fatal(err)
	}
	if err := tb.Move(Spot{0, Hand, 0}, Spot{0, Units, 1}); err != nil {
		t.Fatal(err)
	}
	if len(tb.P[0].Hand) != 0 || tb.At(Spot{0, Units, 1}) != k {
		t.Fatalf("hand %v unit %v", tb.P[0].Hand, tb.At(Spot{0, Units, 1}))
	}
	if err := tb.Put(Spot{0, Units, 1}, Make(Soldier)); err == nil {
		t.Fatal("put a card on a taken slot")
	}
	if err := tb.Move(Spot{0, Units, 1}, Spot{0, Buildings, HQZone}); err == nil {
		t.Fatal("moved onto the HQ")
	}
	if err := tb.Move(Spot{0, Units, 1}, Spot{1, Hand, 0}); err != nil || tb.P[1].Hand[0] != k {
		t.Fatalf("move to the other hand: %v", err)
	}
	if tb.Remove(Spot{1, Hand, 0}) != k || len(tb.P[1].Hand) != 0 {
		t.Fatal("remove from hand")
	}
}

func TestMakeCopies(t *testing.T) {
	a, b := Make(Soldier), Make(Soldier)
	a.HP = 99
	if b.HP != Soldier.HP || Soldier.HP == 99 {
		t.Fatal("templates share state")
	}
}

func TestClone(t *testing.T) {
	tb := newTable()
	tb.Put(Spot{0, Hand, 0}, Make(Soldier))
	c := tb.Clone()
	tb.HQ(0).HP = 1
	tb.P[0].Hand[0].ATK = 99
	tb.P[0].Actions = 0
	if c.HQ(0).HP != StartHQ || c.P[0].Hand[0].ATK != Soldier.ATK || c.P[0].Actions != StartMaxAP {
		t.Fatal("clone shares state")
	}
}

func lens(ls [][]*Card) []int {
	var n []int
	for _, l := range ls {
		n = append(n, len(l))
	}
	return n
}

func TestLines(t *testing.T) {
	tb := newTable()
	s := tb.P[0]
	if got := lens(s.Lines); !slices.Equal(got, []int{5, 5, 5, 5}) {
		t.Fatalf("starting lines %v", got)
	}
	line := slices.Clone(s.Lines[1])
	c := tb.Clone()
	if err := tb.DrawLine(0, 1); err != nil || !slices.Equal(s.Hand, line) || len(s.Lines) != 3 {
		t.Fatalf("draw line: %v, hand %d, lines %d", err, len(s.Hand), len(s.Lines))
	}
	if len(c.P[0].Lines) != 4 || len(c.P[0].Hand) != 0 {
		t.Fatal("clone shares lines")
	}
	if err := tb.DrawLine(0, 3); err == nil {
		t.Fatal("drew a line that isn't there")
	}
	if err := tb.ToLine(Spot{0, Hand, 0}, 0, 3); err != nil || !slices.Equal(lens(s.Lines), []int{5, 5, 5, 1}) || s.Lines[3][0] != line[0] {
		t.Fatalf("to a new line: %v, lines %v", err, lens(s.Lines))
	}
	if err := tb.ToLine(Spot{0, Hand, 0}, 0, 0); err != nil || !slices.Equal(lens(s.Lines), []int{6, 5, 5, 1}) || s.Lines[0][5] != line[1] {
		t.Fatalf("to line 1: %v, lines %v", err, lens(s.Lines))
	}
}

func TestMoveInLines(t *testing.T) {
	tb := newTable()
	s := tb.P[0]
	moved := s.Lines[0][2]
	if err := tb.MoveInLines(0, 0, 2, 1); err != nil || !slices.Equal(lens(s.Lines), []int{4, 6, 5, 5}) || s.Lines[1][5] != moved {
		t.Fatalf("move: %v, lines %v", err, lens(s.Lines))
	}
	if err := tb.MoveInLines(0, 2, 0, 4); err != nil || !slices.Equal(lens(s.Lines), []int{4, 6, 4, 5, 1}) {
		t.Fatalf("new line: %v, lines %v", err, lens(s.Lines))
	}
	last := s.Lines[4][0]
	if err := tb.MoveInLines(0, 4, 0, 0); err != nil || !slices.Equal(lens(s.Lines), []int{5, 6, 4, 5}) || s.Lines[0][4] != last {
		t.Fatalf("emptying a line removes it: %v, lines %v", err, lens(s.Lines))
	}
	if err := tb.MoveInLines(0, 0, 9, 1); err == nil {
		t.Fatal("moved a card that isn't there")
	}
}

func TestSummonChargesHQ(t *testing.T) {
	tb := newTable()
	tb.Put(Spot{0, Hand, 0}, Make(Soldier))
	if err := tb.Move(Spot{0, Hand, 0}, Spot{0, Units, 0}); err != nil {
		t.Fatal(err)
	}
	tb.Put(Spot{0, Units, 1}, Make(Knight)) // straight from the card list
	if got := tb.HQ(0).TypeCharges["Lightning"]; got != 2 {
		t.Fatalf("HQ Lightning charges %d, want 2", got)
	}
	tb.Move(Spot{0, Units, 0}, Spot{0, Units, 4}) // shuffling units around isn't a summon
	tb.Put(Spot{0, Spells, 0}, Make(Sharpen))     // not a unit
	if got := tb.HQ(0).TypeCharges["Lightning"]; got != 2 || tb.HQ(1).TypeCharges["Lightning"] != 0 {
		t.Fatalf("HQ charges %d / %d", got, tb.HQ(1).TypeCharges["Lightning"])
	}
	c := tb.Clone()
	tb.HQ(0).TypeCharges["Lightning"] = 9
	if c.HQ(0).TypeCharges["Lightning"] != 2 {
		t.Fatal("clone shares type charges")
	}
}

func TestSwitchFirstAttacker(t *testing.T) {
	tb := newTable()
	if tb.FirstAttacker != 0 {
		t.Fatalf("first attacker %d", tb.FirstAttacker)
	}
	tb.SwitchFirstAttacker()
	c := tb.Clone()
	if tb.FirstAttacker != 1 || c.FirstAttacker != 1 {
		t.Fatalf("after one switch: %d, clone %d", tb.FirstAttacker, c.FirstAttacker)
	}
	tb.SwitchFirstAttacker()
	if tb.FirstAttacker != 0 || c.FirstAttacker != 1 {
		t.Fatalf("after two switches: %d, clone %d", tb.FirstAttacker, c.FirstAttacker)
	}
}
