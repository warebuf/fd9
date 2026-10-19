package duel

import (
	"math/rand/v2"
	"testing"
)

// newTest returns a duel on turn 3 (Player 1, Main 1) with the given hands and empty fields.
func newTest(t *testing.T, hand0, hand1 []*CardDef) *Duel {
	t.Helper()
	d := New(StarterDeck(), StarterDeck(), rand.New(rand.NewPCG(1, 2)))
	d.P[0].Hand = hand0
	d.P[1].Hand = hand1
	d.Turn = 3
	return d
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func place(d *Duel, p, zone int, c *CardDef, pos Pos) {
	d.P[p].Units[zone] = &UnitSlot{Card: c, Pos: pos, Turn: 1}
}

func TestNew(t *testing.T) {
	d := New(StarterDeck(), StarterDeck(), rand.New(rand.NewPCG(1, 2)))
	for p := range 2 {
		if len(d.P[p].Hand) != StartHand || len(d.P[p].Deck) != 32-StartHand || d.P[p].LP != StartLP {
			t.Fatalf("player %d: hand %d deck %d LP %d", p, len(d.P[p].Hand), len(d.P[p].Deck), d.P[p].LP)
		}
	}
}

func TestFirstTurnHasNoBattle(t *testing.T) {
	d := New(StarterDeck(), StarterDeck(), rand.New(rand.NewPCG(1, 2)))
	must(t, d.NextPhase())
	if d.Phase != Main2 {
		t.Fatalf("phase = %v, want Main 2", d.Phase)
	}
	must(t, d.NextPhase())
	if d.Active != 1 || d.Turn != 2 || len(d.P[1].Hand) != StartHand+1 {
		t.Fatalf("active %d turn %d hand %d", d.Active, d.Turn, len(d.P[1].Hand))
	}
}

func TestSummonTributes(t *testing.T) {
	d := newTest(t, []*CardDef{VoidDragon, GearRat}, nil)
	if err := d.Summon(0, nil, false); err == nil {
		t.Fatal("summoned a level 8 without tributes")
	}
	must(t, d.Summon(1, nil, false))
	if err := d.Summon(0, []int{0}, false); err == nil {
		t.Fatal("summoned twice in one turn")
	}
	d.P[0].Summoned = false
	place(d, 0, 1, IronSquire, FaceUpAttack)
	must(t, d.Summon(0, []int{0, 1}, false))
	if d.P[0].Units[0].Card != VoidDragon || d.P[0].Units[1] != nil || len(d.P[0].Grave) != 2 {
		t.Fatalf("units %v grave %v", d.P[0].Units, d.P[0].Grave)
	}
}

func TestBattle(t *testing.T) {
	d := newTest(t, nil, nil)
	d.Phase = Battle
	place(d, 0, 0, StormLancer, FaceUpAttack) // 1800
	place(d, 0, 1, GearRat, FaceUpAttack)     // 800
	place(d, 1, 0, EmberHound, FaceUpAttack)  // 1600
	place(d, 1, 1, MossGolem, FaceDownDefense)

	must(t, d.Attack(0, 0)) // 1800 vs 1600 ATK: defender loses 200
	if d.P[1].Units[0] != nil || d.P[1].LP != StartLP-200 {
		t.Fatalf("hound %v LP %d", d.P[1].Units[0], d.P[1].LP)
	}
	must(t, d.Attack(1, 1)) // 800 into 2000 DEF: attacker's controller takes 1200
	if d.P[1].Units[1].Pos != FaceUpDefense || d.P[0].LP != StartLP-1200 {
		t.Fatalf("golem %v LP %d", d.P[1].Units[1].Pos, d.P[0].LP)
	}
	if err := d.Attack(0, 1); err == nil {
		t.Fatal("attacked twice")
	}
}

func TestDirectAttackAndWin(t *testing.T) {
	d := newTest(t, nil, nil)
	d.Phase = Battle
	d.P[1].LP = 1000
	place(d, 0, 0, StormLancer, FaceUpAttack)
	must(t, d.Attack(0, -1))
	if d.P[1].LP != 0 || d.Winner != 0 {
		t.Fatalf("LP %d winner %d", d.P[1].LP, d.Winner)
	}
}

func TestBuildings(t *testing.T) {
	d := newTest(t, []*CardDef{Barracks, Shrine}, nil)
	place(d, 0, 0, GearRat, FaceUpAttack)
	must(t, d.Build(0))
	if got := d.ATK(0, 0); got != 1000 {
		t.Fatalf("ATK with Barracks = %d, want 1000", got)
	}
	must(t, d.Build(0))
	d.Phase = Main2
	must(t, d.NextPhase()) // Player 2's turn
	d.Phase = Main2
	must(t, d.NextPhase()) // back to Player 1: Shrine heals
	if d.P[0].LP != StartLP+300 {
		t.Fatalf("LP %d, want %d", d.P[0].LP, StartLP+300)
	}
}

func TestTrapAnswersAttack(t *testing.T) {
	d := newTest(t, nil, nil)
	d.Phase = Battle
	place(d, 0, 0, StormLancer, FaceUpAttack)
	d.P[1].Spells[2] = &SpellSlot{Card: SpikePit, Turn: 2}
	must(t, d.Attack(0, -1))
	if d.Pending == nil {
		t.Fatal("attack did not wait for the trap")
	}
	if err := d.NextPhase(); err == nil {
		t.Fatal("moved on while an attack was pending")
	}
	must(t, d.Respond(2))
	if d.P[0].Units[0] != nil || d.P[1].LP != StartLP {
		t.Fatalf("attacker %v LP %d", d.P[0].Units[0], d.P[1].LP)
	}
}

func TestTrapSetThisTurnCantRespond(t *testing.T) {
	d := newTest(t, nil, nil)
	d.P[1].Spells[0] = &SpellSlot{Card: SmokeScreen, Turn: 3}
	if len(d.TrapsReady(1)) != 0 {
		t.Fatal("trap set this turn is ready")
	}
}

func TestDeckOut(t *testing.T) {
	d := newTest(t, nil, nil)
	d.P[1].Deck = nil
	d.Phase = Main2
	must(t, d.NextPhase())
	if d.Winner != 0 {
		t.Fatalf("winner %d", d.Winner)
	}
}
