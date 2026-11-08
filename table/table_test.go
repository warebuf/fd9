package table

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func newTable() *Table { return New(rand.New(rand.NewPCG(1, 2))) }

func TestNew(t *testing.T) {
	tb := newTable()
	for p := range 2 {
		if hq := tb.HQ(p); hq == nil || hq.HP != StartHQ || tb.At(Spot{p, Buildings, HQZone}) != hq {
			t.Fatalf("player %d HQ %v", p, hq)
		}
		if s := tb.P[p]; s.Tokens != StartTokens || s.MaxTokens != StartTokens {
			t.Fatalf("player %d tokens %d/%d", p, s.Tokens, s.MaxTokens)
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
	tb.P[0].Tokens = 2
	if c.HQ(0).HP != StartHQ || c.P[0].Hand[0].ATK != Soldier.ATK || c.P[0].Tokens != StartTokens {
		t.Fatal("clone shares state")
	}
}

func TestTokens(t *testing.T) {
	s := newTable().P[0]
	s.Consume(1)
	if s.Tokens != 9 {
		t.Fatalf("after consuming 1: %d tokens", s.Tokens)
	}
	s.Consume(20)
	if s.Tokens != 0 {
		t.Fatalf("consumed more than there were: %d tokens", s.Tokens)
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
	if got := lens(s.Lines); !slices.Equal(got, []int{5, 5, 5, 4}) || s.Active != -1 {
		t.Fatalf("starting lines %v, active %d", got, s.Active)
	}
	line1, line2 := slices.Clone(s.Lines[1]), slices.Clone(s.Lines[2])
	c := tb.Clone()
	if err := tb.PickLine(0, 1); err != nil || !slices.Equal(s.Hand, line1) || s.Active != 1 || len(s.Lines) != 4 {
		t.Fatalf("pick line: %v, hand %d, active %d", err, len(s.Hand), s.Active)
	}
	if c.P[0].Active != -1 || len(c.P[0].Hand) != 0 {
		t.Fatal("clone shares lines")
	}
	tb.Move(Spot{0, Hand, 0}, Spot{0, Units, 0}) // play one
	if err := tb.PickLine(0, 2); err != nil || !slices.Equal(s.Hand, line2) || s.Active != 2 || !slices.Equal(s.Lines[1], line1[1:]) {
		t.Fatalf("switch: %v, hand %d, active %d, line 2 %d", err, len(s.Hand), s.Active, len(s.Lines[1]))
	}
	if err := tb.PickLine(0, 4); err == nil {
		t.Fatal("picked a line that isn't there")
	}
	if err := tb.ToLine(Spot{0, Hand, 0}, 0, 4); err != nil || !slices.Equal(lens(s.Lines), []int{5, 4, 0, 4, 1}) || s.Lines[4][0] != line2[0] {
		t.Fatalf("to a new line: %v, lines %v", err, lens(s.Lines))
	}
	if err := tb.ToLine(Spot{0, Units, 0}, 0, 2); err != nil || len(s.Hand) != 5 || s.Hand[4] != line1[0] {
		t.Fatalf("to the line in hand: %v, hand %d", err, len(s.Hand))
	}
}

func TestPickLineDropsPlayedOut(t *testing.T) {
	tb := newTable()
	s := tb.P[0]
	tb.PickLine(0, 0)
	for range 5 {
		tb.Remove(Spot{0, Hand, 0})
	}
	keep := s.Lines[3]
	if err := tb.PickLine(0, 3); err != nil || !slices.Equal(lens(s.Lines), []int{5, 5, 0}) || s.Active != 2 || !slices.Equal(s.Hand, keep) {
		t.Fatalf("played-out line: %v, lines %v, active %d", err, lens(s.Lines), s.Active)
	}
	tb.Put(Spot{0, Hand, 0}, Make(Knight)) // a hand that isn't from a line
	s.Active = -1
	if err := tb.PickLine(0, 0); err != nil || len(s.Lines) != 4 || s.Lines[3][len(s.Lines[3])-1].Name != "Knight" {
		t.Fatalf("loose hand: %v, lines %v", err, lens(s.Lines))
	}
}

func TestNewShuffles(t *testing.T) {
	a, b := newTable(), New(rand.New(rand.NewPCG(5, 6)))
	if slices.EqualFunc(a.LineNames(0), b.LineNames(0), slices.Equal) && slices.EqualFunc(a.LineNames(0), a.LineNames(1), slices.Equal) {
		t.Fatal("lines aren't shuffled")
	}
	n := 0
	for _, l := range a.LineNames(0) {
		n += len(l)
	}
	if n != 19 {
		t.Fatalf("%d cards in lines", n)
	}
}

func TestSaveLines(t *testing.T) {
	tb := newTable()
	tb.PickLine(0, 2)
	names := tb.LineNames(0)
	if len(names) != 4 || len(names[2]) != 5 || names[2][0] != tb.P[0].Hand[0].Name {
		t.Fatalf("names %v", names)
	}
	if err := tb.SetLines(1, append(names, nil)); err != nil || !slices.EqualFunc(tb.LineNames(1), names, slices.Equal) {
		t.Fatalf("set: %v, %v", err, tb.LineNames(1))
	}
	if s := tb.P[1]; s.Active != -1 || len(s.Hand) != 0 || s.Lines[0][0] == tb.P[0].Lines[0][0] {
		t.Fatal("set lines keeps the hand or shares cards")
	}
	if err := tb.SetLines(1, [][]string{{"Nope"}}); err == nil || len(tb.P[1].Lines) != 4 {
		t.Fatalf("unknown card: %v", err)
	}
}

func TestMoveInLines(t *testing.T) {
	tb := newTable()
	s := tb.P[0]
	moved := s.Lines[0][2]
	if err := tb.MoveInLines(0, 0, 2, 1); err != nil || !slices.Equal(lens(s.Lines), []int{4, 6, 5, 4}) || s.Lines[1][5] != moved {
		t.Fatalf("move: %v, lines %v", err, lens(s.Lines))
	}
	if err := tb.MoveInLines(0, 2, 0, 4); err != nil || !slices.Equal(lens(s.Lines), []int{4, 6, 4, 4, 1}) {
		t.Fatalf("new line: %v, lines %v", err, lens(s.Lines))
	}
	last := s.Lines[4][0]
	if err := tb.MoveInLines(0, 4, 0, 0); err != nil || !slices.Equal(lens(s.Lines), []int{5, 6, 4, 4}) || s.Lines[0][4] != last {
		t.Fatalf("emptying a line removes it: %v, lines %v", err, lens(s.Lines))
	}
	tb.PickLine(0, 3)
	if err := tb.MoveInLines(0, 3, 0, 0); err != nil || len(s.Hand) != 3 || len(s.Lines[0]) != 6 {
		t.Fatalf("from the hand: %v, hand %d", err, len(s.Hand))
	}
	if err := tb.MoveInLines(0, 0, 0, 3); err != nil || len(s.Hand) != 4 || s.Active != 3 {
		t.Fatalf("to the hand: %v, hand %d", err, len(s.Hand))
	}
	if err := tb.MoveInLines(0, 0, 9, 1); err == nil {
		t.Fatal("moved a card that isn't there")
	}
}

func TestSummonRaisesMaxTokens(t *testing.T) {
	tb := newTable()
	s := tb.P[0]
	tb.Put(Spot{0, Hand, 0}, Make(Soldier))
	if err := tb.Move(Spot{0, Hand, 0}, Spot{0, Units, 0}); err != nil {
		t.Fatal(err)
	}
	if s.Tokens != StartTokens || s.MaxTokens != StartTokens+1 {
		t.Fatalf("after a Soldier: %d/%d (tokens are spent by hand)", s.Tokens, s.MaxTokens)
	}
	k := Make(Knight)
	k.MaxTokens = 3
	tb.Put(Spot{0, Units, 1}, k) // straight from the card list, with an edited number
	if s.MaxTokens != StartTokens+4 {
		t.Fatalf("after the Knight: max %d", s.MaxTokens)
	}
	tb.Move(Spot{0, Units, 0}, Spot{0, Units, 4}) // shuffling units around isn't a summon
	tb.Put(Spot{0, Spells, 0}, Make(Sharpen))     // not a unit
	if s.MaxTokens != StartTokens+4 || tb.P[1].MaxTokens != StartTokens {
		t.Fatalf("max %d, Player 2 %d", s.MaxTokens, tb.P[1].MaxTokens)
	}
	s.Consume(20)
	s.Refill()
	if s.Tokens != StartTokens+4 {
		t.Fatalf("after refill: %d", s.Tokens)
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

func TestRedeal(t *testing.T) {
	tb := newTable()
	s := tb.P[0]
	tb.PickLine(0, 1)
	tb.Remove(Spot{0, Hand, 0})
	tb.MoveInLines(0, 0, 0, 4)
	tb.Redeal(0, rand.New(rand.NewPCG(3, 4)))
	if got := lens(s.Lines); !slices.Equal(got, []int{5, 5, 5, 3}) || s.Active != -1 || len(s.Hand) != 0 {
		t.Fatalf("redeal: lines %v, active %d, hand %d", got, s.Active, len(s.Hand))
	}
}

func TestSetDeck(t *testing.T) {
	tb := newTable()
	tb.PickLine(0, 0)
	rng := rand.New(rand.NewPCG(7, 8))
	names := []string{"Knight", "Knight", "Sharpen", "Wilfork", "Soldier", "Soldier", "Soldier"}
	if err := tb.SetDeck(0, names, rng); err != nil {
		t.Fatal(err)
	}
	s := tb.P[0]
	if got := lens(s.Lines); !slices.Equal(got, []int{5, 2}) || s.Active != -1 || len(s.Hand) != 0 {
		t.Fatalf("lines %v, active %d, hand %d", got, s.Active, len(s.Hand))
	}
	if err := tb.SetDeck(0, []string{"Nope"}, rng); err == nil || len(s.Lines) != 2 {
		t.Fatalf("unknown card: %v", err)
	}
	if len(tb.P[1].Lines) != 4 {
		t.Fatal("touched the other player")
	}
}

func TestOutpostCharges(t *testing.T) {
	tb := newTable()
	o, theirs := Make(Outpost), Make(Outpost)
	tb.Put(Spot{0, Buildings, 0}, o)
	tb.Put(Spot{1, Buildings, 0}, theirs)
	tb.Put(Spot{0, Units, 0}, Make(Squire))
	tb.Put(Spot{0, Units, 1}, Make(Soldier)) // archetype I
	tb.Put(Spot{0, Hand, 0}, Make(Squire))   // not a summon
	tb.Move(Spot{0, Units, 0}, Spot{0, Units, 4})
	if o.Charges != 1 || theirs.Charges != 0 {
		t.Fatalf("charges %d, opponent's %d", o.Charges, theirs.Charges)
	}
	tb.Move(Spot{0, Hand, len(tb.P[0].Hand) - 1}, Spot{0, Units, 2})
	if o.Charges != 2 {
		t.Fatalf("charges %d after a second Squire", o.Charges)
	}
}

func TestSquireDrawsOutpost(t *testing.T) {
	tb := newTable()
	s := tb.P[0]
	tb.Put(Spot{0, Units, 0}, Make(Squire))
	if len(s.Hand) != 1 || s.Hand[0].Name != "Outpost" || s.Active != -1 {
		t.Fatalf("hand %v", s.Hand)
	}
	for _, l := range s.Lines {
		for _, c := range l {
			if c.Name == "Outpost" {
				t.Fatal("the Outpost is still in a line")
			}
		}
	}
	tb.Put(Spot{0, Units, 1}, Make(Squire)) // no Outpost left in the lines
	if len(s.Hand) != 1 {
		t.Fatalf("hand %d", len(s.Hand))
	}

	tb = newTable()
	s = tb.P[0]
	tb.Put(Spot{0, Buildings, 0}, Make(Outpost))
	tb.Put(Spot{0, Units, 0}, Make(Squire)) // already has one
	if len(s.Hand) != 0 {
		t.Fatalf("drew with an Outpost out: hand %d", len(s.Hand))
	}

	tb = newTable()
	s = tb.P[0]
	tb.SetLines(0, [][]string{{"Soldier"}, {"Outpost"}, {"Knight"}})
	tb.PickLine(0, 0)
	tb.Put(Spot{0, Units, 0}, Make(Squire))
	if len(s.Hand) != 2 || s.Hand[1].Name != "Outpost" || !slices.Equal(lens(s.Lines), []int{0, 1}) || s.Active != 0 {
		t.Fatalf("hand %d, lines %v, active %d", len(s.Hand), lens(s.Lines), s.Active)
	}
}
