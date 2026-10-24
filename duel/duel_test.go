package duel

import (
	"math/rand/v2"
	"strings"
	"testing"
)

// newTest returns a duel planning turn 3 (Player 1 attacks first) with the given hands and empty
// fields.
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

// place puts a unit on the field as if it arrived on turn 1.
func place(d *Duel, p, zone int, c *CardDef, pos Pos) {
	d.P[p].Units[zone] = &UnitSlot{Card: c, Pos: pos, Turn: 1}
}

// finishTurn ends the plan, then passes until the battle is over.
func finishTurn(t *testing.T, d *Duel) {
	t.Helper()
	must(t, d.EndPlan())
	for d.Phase == Battle && d.Winner < 0 {
		must(t, d.Pass())
	}
}

func logged(d *Duel, s string) bool {
	for _, l := range d.Log {
		if strings.Contains(l, s) {
			return true
		}
	}
	return false
}

func TestNew(t *testing.T) {
	d := New(StarterDeck(), StarterDeck(), rand.New(rand.NewPCG(1, 2)))
	for p := range 2 {
		pl := d.P[p]
		if len(pl.Hand) != HandSize || len(pl.Deck) != len(StarterDeck())-HandSize || pl.HQ != StartHQ || pl.Buildings[HQZone].Card != Headquarters {
			t.Fatalf("player %d: hand %d deck %d HQ %d", p, len(pl.Hand), len(pl.Deck), pl.HQ)
		}
	}
}

func TestTurnFlow(t *testing.T) {
	d := New(StarterDeck(), StarterDeck(), rand.New(rand.NewPCG(1, 2)))
	if d.Phase != Plan || d.First() != 0 {
		t.Fatalf("phase %v first %d", d.Phase, d.First())
	}
	finishTurn(t, d)
	if d.Turn != 2 || d.Phase != Plan || d.First() != 1 || len(d.P[0].Hand) != HandSize || len(d.P[1].Hand) != HandSize {
		t.Fatalf("turn %d phase %v first %d hands %d %d", d.Turn, d.Phase, d.First(), len(d.P[0].Hand), len(d.P[1].Hand))
	}
}

func TestPlansTakeEffectAtReveal(t *testing.T) {
	d := newTest(t, []*CardDef{Soldier}, []*CardDef{Barracks})
	must(t, d.Summon(0, 0))
	must(t, d.Build(1, 0))
	if logged(d, "Soldier") || logged(d, "Barracks") {
		t.Fatalf("plan logged before the reveal: %v", d.Log)
	}
	must(t, d.EndPlan())
	if !logged(d, "summons Soldier") || !logged(d, "builds Barracks") {
		t.Fatalf("log %v", d.Log)
	}
}

func TestActions(t *testing.T) {
	d := newTest(t, []*CardDef{Knight, Soldier, Soldier}, []*CardDef{Knight})
	must(t, d.Summon(0, 1)) // Soldier: 1
	if err := d.Summon(0, 0); err == nil {
		t.Fatal("summoned a 2-cost unit with 1 action left")
	}
	must(t, d.Summon(0, 1)) // Soldier: 1
	if d.Actions[0] != 0 || len(d.P[0].Hand) != 1 {
		t.Fatalf("actions %d hand %v", d.Actions[0], d.P[0].Hand)
	}
	must(t, d.Summon(1, 0)) // Player 2 has their own actions
	if d.P[1].Units[0].Card != Knight || d.Actions[1] != 0 {
		t.Fatalf("units %v actions %d", d.P[1].Units, d.Actions[1])
	}
}

func TestNewUnitsCanAttack(t *testing.T) {
	d := newTest(t, []*CardDef{Soldier, Knight}, nil)
	must(t, d.Summon(0, 0))   // the Soldier lands in zone 0
	d.Actions[0] = MaxActions // room for the Knight too
	must(t, d.Summon(0, 0))   // the Knight lands in zone 1
	must(t, d.EndPlan())
	if d.Phase != Battle || d.Priority != 0 {
		t.Fatalf("phase %v priority %d", d.Phase, d.Priority)
	}
	must(t, d.DeclareAttack(0, -1)) // Player 2 can't respond: it resolves, and Player 1 acts again
	must(t, d.DeclareAttack(1, -1))
	if d.P[1].HQ != StartHQ-15 || d.Turn != 4 {
		t.Fatalf("HQ %d", d.P[1].HQ)
	}
}

func TestMovesAlternate(t *testing.T) {
	d := newTest(t, nil, nil)
	for z := range 2 {
		place(d, 0, z, Soldier, FaceUpAttack)
		place(d, 1, z, Soldier, FaceUpAttack)
	}
	must(t, d.EndPlan())
	must(t, d.DeclareAttack(0, 0)) // just declared: Player 2 may respond
	if d.P[1].Units[0] == nil || len(d.Stack) != 1 || d.Priority != 1 {
		t.Fatalf("units %v stack %v priority %d", d.P[1].Units, d.Stack, d.Priority)
	}
	must(t, d.DeclareAttack(1, 1)) // responding with an attack: Player 1's goes through first
	if d.P[1].Units[0] != nil || d.P[0].Units[1] == nil || len(d.Stack) != 1 || d.Priority != 0 {
		t.Fatalf("units %v / %v stack %v priority %d", d.P[0].Units, d.P[1].Units, d.Stack, d.Priority)
	}
	must(t, d.Pass()) // Player 1 lets it resolve; then nobody can do anything
	if d.P[0].Units[0] == nil || d.P[0].Units[1] != nil || d.P[1].Units[1] == nil || d.Turn != 4 || d.Phase != Plan {
		t.Fatalf("turn %d phase %v units %v / %v", d.Turn, d.Phase, d.P[0].Units, d.P[1].Units)
	}
}

func TestOneAttackPerUnit(t *testing.T) {
	d := newTest(t, nil, nil)
	place(d, 0, 0, Knight, FaceUpAttack)
	place(d, 0, 1, Soldier, FaceUpAttack)
	must(t, d.EndPlan())
	must(t, d.DeclareAttack(0, -1))
	if err := d.DeclareAttack(0, -1); err == nil {
		t.Fatal("a unit attacked twice")
	}
	must(t, d.DeclareAttack(1, -1))
	if d.P[1].HQ != StartHQ-15 || d.Turn != 4 || d.P[0].Units[0].Attacked {
		t.Fatalf("HQ %d turn %d", d.P[1].HQ, d.Turn)
	}
}

func TestPassThenMove(t *testing.T) {
	d := newTest(t, nil, nil)
	place(d, 0, 0, Knight, FaceUpAttack)
	place(d, 1, 0, Soldier, FaceUpAttack)
	place(d, 1, 1, Soldier, FaceUpAttack)
	must(t, d.EndPlan())
	must(t, d.Pass())
	must(t, d.DeclareAttack(0, 0)) // Player 2 acts, so Player 1 gets priority again
	if d.Phase != Battle || d.Priority != 0 {
		t.Fatalf("phase %v priority %d", d.Phase, d.Priority)
	}
	must(t, d.DeclareAttack(0, 1))
	if d.P[0].Units[0].Damage != 5 {
		t.Fatalf("knight damage %d", d.P[0].Units[0].Damage)
	}
	must(t, d.Pass())
	if d.P[0].Units[0] == nil || d.P[1].Units[0] == nil || d.P[1].Units[1] != nil || d.Turn != 4 {
		t.Fatalf("units %v / %v turn %d", d.P[0].Units, d.P[1].Units, d.Turn)
	}
}

func TestFirstAttackerAlternates(t *testing.T) {
	d := newTest(t, nil, nil)
	place(d, 0, 0, Soldier, FaceUpAttack)
	place(d, 1, 0, Soldier, FaceUpAttack)
	must(t, d.EndPlan())
	if d.Priority != 0 {
		t.Fatalf("turn 3 priority %d", d.Priority)
	}
	must(t, d.Pass())
	if d.Priority != 1 {
		t.Fatalf("second priority %d", d.Priority)
	}
	must(t, d.Pass()) // both passed in a row: the battle ends
	must(t, d.EndPlan())
	if d.Turn != 4 || d.Priority != 1 {
		t.Fatalf("turn %d priority %d", d.Turn, d.Priority)
	}
}

func TestAttackIntoDefense(t *testing.T) {
	d := newTest(t, nil, nil)
	place(d, 0, 0, Soldier, FaceUpAttack)
	place(d, 1, 0, Knight, FaceUpDefense)
	must(t, d.EndPlan())
	must(t, d.DeclareAttack(0, 0)) // 5 into a 10 HP Knight: it survives
	k := d.P[1].Units[0]
	if k.Pos != FaceUpDefense || !logged(d, "Knight has 5 damage") || d.P[0].Units[0] == nil || d.P[0].HQ != StartHQ {
		t.Fatalf("knight %v soldier %v HQ %d", k, d.P[0].Units[0], d.P[0].HQ)
	}
}

func TestDamageAddsUpAndWearsOff(t *testing.T) {
	d := newTest(t, nil, nil)
	place(d, 0, 0, Soldier, FaceUpAttack)
	place(d, 0, 1, Soldier, FaceUpAttack)
	place(d, 1, 0, Knight, FaceUpDefense)
	place(d, 1, 1, Knight, FaceUpDefense)
	must(t, d.EndPlan())
	must(t, d.DeclareAttack(0, 0))
	must(t, d.DeclareAttack(1, 0)) // 5 + 5 brings down a 10 HP Knight
	if d.P[0].Units[0] == nil || d.P[0].Units[1] == nil || d.P[1].Units[0] != nil {
		t.Fatalf("units %v / %v", d.P[0].Units, d.P[1].Units)
	}

	d = newTest(t, nil, nil)
	place(d, 0, 0, Soldier, FaceUpAttack)
	place(d, 1, 0, Knight, FaceUpDefense)
	must(t, d.EndPlan())
	must(t, d.DeclareAttack(0, 0))
	if d.P[1].Units[0].Damage != 0 || d.Turn != 4 {
		t.Fatalf("damage %d turn %d", d.P[1].Units[0].Damage, d.Turn)
	}
}

func TestHQAttack(t *testing.T) {
	d := newTest(t, nil, []*CardDef{Soldier})
	place(d, 0, 0, Knight, FaceUpAttack)
	must(t, d.Summon(1, 0)) // a new unit blocks it
	must(t, d.EndPlan())
	if err := d.DeclareAttack(0, -1); err == nil {
		t.Fatal("attacked the Headquarters past a unit")
	}

	d = newTest(t, nil, nil)
	place(d, 0, 0, Knight, FaceUpAttack)
	d.P[1].HQ = 10
	must(t, d.EndPlan())
	must(t, d.DeclareAttack(0, -1))
	if d.P[1].HQ != 0 || d.Winner != 0 || d.P[1].Buildings[HQZone] != nil {
		t.Fatalf("HQ %d winner %d", d.P[1].HQ, d.Winner)
	}
}

func TestBuildingAttack(t *testing.T) {
	d := newTest(t, nil, []*CardDef{Soldier, Battery})
	place(d, 0, 0, Knight, FaceUpAttack)
	place(d, 0, 1, Knight, FaceUpAttack)
	must(t, d.Summon(1, 0)) // a new unit blocks it
	must(t, d.EndPlan())
	if err := d.DeclareBuildingAttack(0, 0); err == nil {
		t.Fatal("attacked a building past a unit")
	}

	d = newTest(t, nil, []*CardDef{Battery})
	place(d, 0, 0, Soldier, FaceUpAttack)
	place(d, 0, 1, Soldier, FaceUpAttack)
	must(t, d.Build(1, 0))
	must(t, d.EndPlan())
	must(t, d.DeclareBuildingAttack(0, 0)) // 5 into a 10 HP Battery
	if b := d.P[1].Buildings[0]; b == nil || b.HP != 5 || d.P[0].Units[0] == nil {
		t.Fatalf("battery %v attacker %v", b, d.P[0].Units[0])
	}
	must(t, d.Pass())
	d.P[1].Hand = nil    // no spells to cast, so Player 2 passes every move
	must(t, d.EndPlan()) // the damage stays: one more hit brings it down
	must(t, d.DeclareBuildingAttack(1, 0))
	must(t, d.DeclareBuildingAttack(0, HQZone)) // the HQ zone means the Headquarters
	if d.P[1].Buildings[0] != nil || !logged(d, "Battery is destroyed") || d.P[1].HQ != StartHQ-5 {
		t.Fatalf("battery %v HQ %d", d.P[1].Buildings[0], d.P[1].HQ)
	}
}

func TestTie(t *testing.T) {
	d := newTest(t, []*CardDef{Fireball}, []*CardDef{Fireball})
	d.P[0].HQ, d.P[1].HQ = 8, 8
	must(t, d.CastSpell(0, 0, -1))
	must(t, d.CastSpell(1, 0, -1))
	must(t, d.EndPlan())
	if d.Winner != Tie {
		t.Fatalf("winner %d", d.Winner)
	}
}

func TestBuildings(t *testing.T) {
	d := newTest(t, []*CardDef{Barracks, Shrine}, nil)
	d.P[0].HQ = StartHQ - 10
	place(d, 0, 0, Soldier, FaceUpAttack)
	must(t, d.Build(0, 0))
	must(t, d.Build(0, 0))
	if got := d.ATK(0, 0); got != 7 {
		t.Fatalf("ATK with Barracks = %d, want 7", got)
	}
	finishTurn(t, d) // next turn: Shrine repairs
	if d.P[0].HQ != StartHQ-7 {
		t.Fatalf("HQ %d, want %d", d.P[0].HQ, StartHQ-7)
	}
}

func TestBattery(t *testing.T) {
	d := newTest(t, []*CardDef{Battery}, nil)
	must(t, d.Build(0, 0))
	if err := d.UseCharge(0, 0); err == nil {
		t.Fatal("used a charge from an empty Battery")
	}
	finishTurn(t, d) // charges up in the battle phase
	b := d.P[0].Buildings[0]
	if b.Charges != 1 {
		t.Fatalf("charges %d", b.Charges)
	}
	must(t, d.UseCharge(0, 0))
	if b.Charges != 0 || d.Actions[0] != MaxActions+1 || d.Actions[1] != MaxActions {
		t.Fatalf("charges %d actions %v", b.Charges, d.Actions)
	}
	finishTurn(t, d) // the extra action doesn't carry over
	finishTurn(t, d)
	if b.Charges != 2 || d.Actions[0] != MaxActions {
		t.Fatalf("charges %d actions %v", b.Charges, d.Actions)
	}
}

func TestLightningRod(t *testing.T) {
	d := newTest(t, []*CardDef{LightningRod}, nil)
	must(t, d.Build(0, 0))
	if d.Actions[0] != MaxActions {
		t.Fatalf("actions %d", d.Actions[0])
	}
	finishTurn(t, d)
	finishTurn(t, d)
	b := d.P[0].Buildings[0]
	if b.Charges != 2 {
		t.Fatalf("charges %d", b.Charges)
	}
	if err := d.UseCharge(0, 0); err == nil {
		t.Fatal("spent a Lightning Rod charge")
	}
}

func TestSpellsResolveAtReveal(t *testing.T) {
	d := newTest(t, []*CardDef{Earthquake}, []*CardDef{Barracks, SecondWind})
	d.P[1].Buildings[0] = &BuildingSlot{Card: Watchtower, Turn: 1}
	must(t, d.CastSpell(0, 0, -1))
	must(t, d.Build(1, 0))         // built this turn, but still in time to be hit
	must(t, d.CastSpell(1, 0, -1)) // Second Wind at full HQ: no overheal
	must(t, d.EndPlan())
	b := d.P[1].Buildings
	if b[0] != nil || b[1] != nil || b[HQZone].Card != Headquarters || d.P[1].HQ != StartHQ {
		t.Fatalf("buildings %v HQ %d", b, d.P[1].HQ)
	}
	if len(d.P[0].Grave) != 1 || d.P[0].Spells != [Zones]*SpellSlot{} {
		t.Fatalf("grave %v spells %v", d.P[0].Grave, d.P[0].Spells)
	}
}

func TestSpikePit(t *testing.T) {
	d := newTest(t, nil, nil)
	place(d, 0, 0, Knight, FaceUpAttack)
	d.P[1].Spells[2] = &SpellSlot{Card: SpikePit, Turn: 2}
	must(t, d.EndPlan())
	must(t, d.DeclareAttack(0, -1))
	if d.Phase != Battle || d.Priority != 1 || len(d.Stack) != 1 {
		t.Fatalf("phase %v priority %d", d.Phase, d.Priority)
	}
	must(t, d.ActivateTrap(2)) // Player 1 can't respond: it resolves, and the attack fizzles
	if d.P[0].Units[0] != nil || d.P[1].HQ != StartHQ || d.Turn != 4 {
		t.Fatalf("attacker %v HQ %d turn %d", d.P[0].Units[0], d.P[1].HQ, d.Turn)
	}
}

func TestDeclineTrap(t *testing.T) {
	d := newTest(t, nil, nil)
	place(d, 0, 0, Knight, FaceUpAttack)
	d.P[1].Spells[0] = &SpellSlot{Card: SmokeScreen, Turn: 2}
	must(t, d.EndPlan())
	must(t, d.DeclareAttack(0, -1))
	must(t, d.Pass())
	if d.P[1].HQ != StartHQ-10 || d.P[1].Spells[0] == nil {
		t.Fatalf("HQ %d trap %v", d.P[1].HQ, d.P[1].Spells[0])
	}
}

func TestSmokeScreen(t *testing.T) {
	d := newTest(t, nil, nil)
	place(d, 0, 0, Knight, FaceUpAttack)
	place(d, 0, 1, Knight, FaceUpAttack)
	d.P[1].Spells[0] = &SpellSlot{Card: SmokeScreen, Turn: 2}
	must(t, d.EndPlan())
	must(t, d.DeclareAttack(0, -1))
	must(t, d.ActivateTrap(0))
	must(t, d.Pass()) // the other Knight can't attack either, so the turn ends
	if d.P[1].HQ != StartHQ || d.Turn != 4 || d.P[0].Negated {
		t.Fatalf("HQ %d turn %d negated %v", d.P[1].HQ, d.Turn, d.P[0].Negated)
	}
}

func TestTrapSetThisTurnCantRespond(t *testing.T) {
	d := newTest(t, nil, nil)
	d.P[1].Spells[0] = &SpellSlot{Card: SmokeScreen, Turn: 3}
	if len(d.TrapsReady(1)) != 0 {
		t.Fatal("trap set this turn is ready")
	}
}

func TestFreshHandEveryTurn(t *testing.T) {
	d := newTest(t, []*CardDef{Soldier, Insight}, []*CardDef{Knight})
	must(t, d.CastSpell(0, 1, -1))
	finishTurn(t, d)
	if len(d.P[0].Hand) != HandSize+2 || len(d.P[1].Hand) != HandSize {
		t.Fatalf("hands %d %d", len(d.P[0].Hand), len(d.P[1].Hand))
	}
	// leftovers went to the graveyard
	if g := d.P[1].Grave; len(g) != 1 || g[0] != Knight {
		t.Fatalf("grave %v", g)
	}
	finishTurn(t, d)
	if len(d.P[0].Hand) != HandSize {
		t.Fatalf("Insight's bonus lasted: hand %d", len(d.P[0].Hand))
	}
}

func TestReshuffle(t *testing.T) {
	d := newTest(t, nil, nil)
	d.P[0].Deck = []*CardDef{Soldier, Soldier}
	d.P[0].Grave = []*CardDef{Soldier, Soldier, Soldier, Soldier}
	finishTurn(t, d)
	if len(d.P[0].Hand) != HandSize || len(d.P[0].Deck) != 1 || len(d.P[0].Grave) != 0 || d.Winner != -1 {
		t.Fatalf("hand %d deck %d grave %d winner %d", len(d.P[0].Hand), len(d.P[0].Deck), len(d.P[0].Grave), d.Winner)
	}
}

func TestBuffSpells(t *testing.T) {
	d := newTest(t, []*CardDef{Sharpen, Fortify}, nil)
	place(d, 0, 0, Soldier, FaceUpDefense) // nothing attacks: straight to the next turn
	if err := d.CastSpell(0, 0, 1); err == nil {
		t.Fatal("cast Sharpen on an empty zone")
	}
	must(t, d.CastSpell(0, 0, 0))
	must(t, d.CastSpell(0, 0, 0)) // Fortify, now first in hand
	must(t, d.EndPlan())
	if d.ATK(0, 0) != 10 || d.HP(0, 0) != 10 {
		t.Fatalf("ATK %d HP %d", d.ATK(0, 0), d.HP(0, 0))
	}
	finishTurn(t, d) // for good
	if d.ATK(0, 0) != 10 || d.HP(0, 0) != 10 {
		t.Fatalf("next turn ATK %d HP %d", d.ATK(0, 0), d.HP(0, 0))
	}
}

func TestBuffOnNewUnit(t *testing.T) {
	d := newTest(t, []*CardDef{Soldier, Sharpen}, []*CardDef{Knight})
	must(t, d.Summon(0, 0))
	must(t, d.CastSpell(0, 0, 0)) // on the Soldier summoned this turn: ATK 10
	must(t, d.Summon(1, 0))
	must(t, d.EndPlan())
	must(t, d.DeclareAttack(0, 0)) // enough to bring down a 10 HP Knight
	must(t, d.Pass())
	if d.P[0].Units[0] == nil || d.P[1].Units[0] != nil {
		t.Fatalf("units %v / %v", d.P[0].Units, d.P[1].Units)
	}
}

func TestBuffTargetGone(t *testing.T) {
	d := newTest(t, []*CardDef{Sharpen}, []*CardDef{Thunderclap})
	d.Turn = 4 // Player 2 first: Thunderclap clears the board before Sharpen resolves
	place(d, 0, 0, Soldier, FaceUpAttack)
	must(t, d.CastSpell(0, 0, 0))
	must(t, d.CastSpell(1, 0, -1))
	must(t, d.EndPlan())
	if !logged(d, "Its target is gone.") || len(d.P[0].Grave) != 2 {
		t.Fatalf("log %v grave %v", d.Log, d.P[0].Grave)
	}
}

func TestBattleCast(t *testing.T) {
	costly := &CardDef{Name: "Costly", Kind: Spell, Cost: MaxActions + 1, Effect: Burn8}
	d := newTest(t, []*CardDef{Thunderclap, costly}, nil)
	place(d, 0, 0, Soldier, FaceUpAttack)
	place(d, 1, 0, Knight, FaceUpAttack)
	must(t, d.EndPlan())
	if err := d.DeclareAttack(0, -1); err == nil {
		t.Fatal("attacked the Headquarters past a unit")
	}
	must(t, d.BattleCast(0, -1)) // Thunderclap
	must(t, d.Pass())            // Player 2 lets it resolve: the way is clear
	if d.P[1].Units[0] != nil || d.Actions[0] != MaxActions {
		t.Fatalf("knight %v actions %d", d.P[1].Units[0], d.Actions[0])
	}
	if err := d.BattleCast(0, -1); err == nil {
		t.Fatal("cast a spell without the actions for it")
	}
	must(t, d.DeclareAttack(0, -1))
	if d.P[1].HQ != StartHQ-5 {
		t.Fatalf("HQ %d", d.P[1].HQ)
	}
}

func TestBattleCastSet(t *testing.T) {
	d := newTest(t, nil, nil)
	place(d, 0, 0, Soldier, FaceUpAttack)
	d.P[0].Spells[0] = &SpellSlot{Card: Sharpen, Turn: 1}
	must(t, d.EndPlan())
	if err := d.CastSetSpell(0, 0, 0); err == nil {
		t.Fatal("planned a cast in battle")
	}
	must(t, d.BattleCastSet(0, 0))
	if d.P[0].Spells[0] != nil || d.ATK(0, 0) != 10 {
		t.Fatalf("spell %v ATK %d", d.P[0].Spells[0], d.ATK(0, 0))
	}
}

func TestSpellRespondsToAttack(t *testing.T) {
	d := newTest(t, nil, []*CardDef{Fortify})
	place(d, 0, 0, Soldier, FaceUpAttack)
	place(d, 1, 0, Soldier, FaceUpDefense)
	must(t, d.EndPlan())
	must(t, d.DeclareAttack(0, 0))
	must(t, d.BattleCast(0, 0)) // Fortify on top resolves first: 10 HP takes the hit
	if d.P[1].Units[0] == nil || !logged(d, "Soldier has 5 damage") || d.Turn != 4 {
		t.Fatalf("soldier %v turn %d log %v", d.P[1].Units[0], d.Turn, d.Log)
	}
}

func TestAttackInResponseLosesItsAttacker(t *testing.T) {
	d := newTest(t, nil, nil)
	place(d, 0, 0, Knight, FaceUpAttack)
	place(d, 1, 0, Soldier, FaceUpAttack)
	must(t, d.EndPlan())
	must(t, d.DeclareAttack(0, 0))
	must(t, d.DeclareAttack(0, 0)) // the Knight's attack resolves first and takes the Soldier
	if d.P[1].Units[0] != nil || !logged(d, "can't make that attack after all") || d.P[0].Units[0].Damage != 0 || d.Turn != 4 {
		t.Fatalf("soldier %v turn %d log %v", d.P[1].Units[0], d.Turn, d.Log)
	}
}

func TestLibrary(t *testing.T) {
	d := newTest(t, []*CardDef{Library}, nil)
	d.P[0].Deck = []*CardDef{Sharpen, Soldier, Fortify, Knight} // top is last
	must(t, d.Build(0, 0))
	must(t, d.UseDrawSpell(0, 0)) // skips the Knight
	if h := d.P[0].Hand; len(h) != 1 || h[0] != Fortify || len(d.P[0].Deck) != 3 || d.P[0].Buildings[0].Charges != 1 {
		t.Fatalf("hand %v deck %v", h, d.P[0].Deck)
	}
	must(t, d.UseDrawSpell(0, 0)) // its last use
	if h := d.P[0].Hand; len(h) != 2 || h[1] != Sharpen || d.P[0].Buildings[0] != nil || !logged(d, "Library is destroyed") {
		t.Fatalf("hand %v building %v", h, d.P[0].Buildings[0])
	}

	d = newTest(t, nil, nil)
	d.P[0].Buildings[0] = &BuildingSlot{Card: Library, Turn: 1, HP: 10, Charges: 2}
	d.P[0].Deck = []*CardDef{Soldier}
	if err := d.UseDrawSpell(0, 0); err == nil || d.P[0].Buildings[0].Charges != 2 {
		t.Fatal("drew a spell from a deck without any")
	}
}

func TestChainLightning(t *testing.T) {
	d := newTest(t, []*CardDef{ChainLightning}, []*CardDef{Fortify})
	place(d, 1, 0, Soldier, FaceUpDefense)
	place(d, 1, 1, Knight, FaceUpDefense)
	if err := d.CastSpell(0, 0, 0); err == nil {
		t.Fatal("cast Chain Lightning while planning")
	}
	must(t, d.EndPlan())
	if err := d.BattleCast(0, -1); err == nil {
		t.Fatal("cast Chain Lightning without a target")
	}
	must(t, d.BattleCast(0, 0))
	must(t, d.Pass()) // 10 into a 5 HP Soldier: 5 left to chain
	if d.P[1].Units[0] != nil || d.Chain == nil || d.Chain.Damage != 5 || d.Priority != 0 {
		t.Fatalf("soldier %v chain %v priority %d", d.P[1].Units[0], d.Chain, d.Priority)
	}
	if err := d.DeclareAttack(0, 1); err == nil {
		t.Fatal("acted while a chain waits to be aimed")
	}
	must(t, d.ChainTo(1)) // the hop waits on the Stack: Player 2 may respond
	if len(d.Stack) != 1 || d.Priority != 1 {
		t.Fatalf("stack %v priority %d", d.Stack, d.Priority)
	}
	must(t, d.BattleCast(0, 1)) // Fortify resolves first: the Knight takes 5 of 15
	if d.P[1].Units[1] == nil || !logged(d, "Knight has 5 damage") || d.Turn != 4 {
		t.Fatalf("knight %v turn %d log %v", d.P[1].Units[1], d.Turn, d.Log)
	}
}

func TestChainFizzles(t *testing.T) {
	d := newTest(t, []*CardDef{ChainLightning}, nil)
	place(d, 1, 0, Soldier, FaceUpDefense)
	place(d, 1, 1, Soldier, FaceUpDefense)
	must(t, d.EndPlan())
	must(t, d.BattleCast(0, 0)) // Player 2 can't respond: it resolves, and 5 waits to chain
	if d.Chain == nil || d.Priority != 0 {
		t.Fatalf("chain %v priority %d", d.Chain, d.Priority)
	}
	must(t, d.Pass())
	if d.Chain != nil || d.P[1].Units[1] == nil || !logged(d, "lets the chain fizzle") || d.Turn != 4 {
		t.Fatalf("chain %v soldier %v turn %d", d.Chain, d.P[1].Units[1], d.Turn)
	}

	d = newTest(t, []*CardDef{ChainLightning}, nil)
	place(d, 1, 0, Soldier, FaceUpDefense) // nothing else to chain to
	must(t, d.EndPlan())
	must(t, d.BattleCast(0, 0))
	if d.Chain != nil || d.P[1].Units[0] != nil || d.Turn != 4 {
		t.Fatalf("chain %v turn %d", d.Chain, d.Turn)
	}
}
