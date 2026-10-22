// Package duel is the rules engine (no UI). A bare-bones card duel where both players move at the
// same time. You play both sides.
//
// Each side has three rows of 5 slots: units (fight), buildings (stay out with an ongoing effect),
// and spells (spells and set traps). Each player starts with a Headquarters in the middle building
// zone that takes all damage. A duel ends when a Headquarters falls.
//
// Hands work like Balatro: every turn your leftover hand is discarded and you draw a fresh
// HandSize cards. When your deck runs out, your graveyard is shuffled back in.
//
// A turn has two phases:
//   - Plan: both players play cards (each costs actions, MaxActions per player per turn) and plan
//     position changes. Nothing takes effect yet.
//   - Battle: both plans are carried out and spells resolve. Then First gets priority. Whoever
//     has priority may declare an attack with one unit, cast a spell (from hand with leftover
//     actions, or set on an earlier turn), activate a set trap against an attack, or pass. What
//     they do goes on a stack and the opponent gets priority to respond. Declaring an attack
//     first lets everything on the stack resolve. Passing lets the stack resolve, last in first,
//     and the passer keeps priority; with nothing on it, passing hands priority over, and the
//     battle ends when both players pass in a row. Who goes first alternates each turn.
package duel

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

const (
	StartHQ    = 40 // Headquarters hit points
	HandSize   = 5  // cards drawn every turn
	MaxActions = 2  // per turn; unused actions don't carry over
	Zones      = 5
	HQZone     = Zones / 2
	Tie        = 2 // Winner when both players lose at once
)

type Phase int

const (
	Plan Phase = iota
	Battle
)

func (p Phase) String() string { return [...]string{"Plan", "Battle"}[p] }

type Pos int

const (
	FaceUpAttack Pos = iota
	FaceUpDefense
)

type UnitSlot struct {
	Card     *CardDef
	Pos      Pos
	Turn     int  // turn it arrived on the field
	Change   bool // a position change is planned this turn
	Damage   int  // damage taken this turn; it is destroyed once this reaches its HP
	Attacked bool // it attacked this turn
	ATKUp    int  // permanent bonuses from spells
	HPUp     int
}

type BuildingSlot struct {
	Card    *CardDef
	Turn    int // turn it was built
	Charges int // stored by a StoreCharge building, or uses left on one with Uses
	HP      int // falls when this reaches 0; the Headquarters uses Player.HQ instead
}

type SpellSlot struct {
	Card   *CardDef // face-down: spells resolve straight to the graveyard
	Turn   int      // turn it was set
	Cast   bool     // planned to resolve this turn
	Target int      // the caster's unit zone a Targeted spell is cast on
}

type Player struct {
	HQ        int        // Headquarters hit points; it sits in Buildings[HQZone] while above 0
	Deck      []*CardDef // top card is the last element
	Hand      []*CardDef
	Grave     []*CardDef
	Units     [Zones]*UnitSlot
	Buildings [Zones]*BuildingSlot
	Spells    [Zones]*SpellSlot
	Extra     int  // extra cards to draw next turn
	Negated   bool // their units can't attack for the rest of the turn
}

// Attack is an attack from one of its player's unit zones. Target is a unit zone of the
// defender's, a building zone if Building, or -1 for their Headquarters.
type Attack struct {
	Attacker, Target int
	Building         bool
}

// Item is something on the Stack waiting to resolve: an Attack, or else a spell or trap. A
// trap's Target is the Stack index of the attack it answers.
type Item struct {
	Player  int
	Attack  *Attack
	Spell   *SpellSlot
	Negated bool // an attack negated by Smoke Screen
	Chained int  // a hop of chained damage: how much it deals to the Spell's Target
}

// Chain is damage left over from a ChainDamage spell, waiting for its Player to aim it at
// another enemy unit or let it fizzle.
type Chain struct {
	Player, Damage int
}

type Duel struct {
	P        [2]*Player
	Turn     int // starts at 1
	Phase    Phase
	Actions  [2]int // Plan: each player's actions left
	Priority int    // Battle: who acts now
	Stack    []Item // Battle: waiting to resolve, last in first
	Chain    *Chain // Battle: stops the Stack resolving until its Player aims it
	Winner   int    // -1 while the duel is on, or Tie
	Log      []string
	lost     [2]bool
	passes   int // Battle: passes in a row; two end the battle
	resolver int // Battle: who let the Stack resolve, and keeps priority after
	rng      *rand.Rand
}

func Name(p int) string { return fmt.Sprintf("Player %d", p+1) }

// New shuffles both decks and deals the opening hands.
func New(deck0, deck1 []*CardDef, rng *rand.Rand) *Duel {
	d := &Duel{Turn: 1, Winner: -1, Actions: [2]int{MaxActions, MaxActions}, rng: rng}
	for i, deck := range [][]*CardDef{deck0, deck1} {
		deck = append([]*CardDef(nil), deck...)
		rng.Shuffle(len(deck), func(a, b int) { deck[a], deck[b] = deck[b], deck[a] })
		d.P[i] = &Player{HQ: StartHQ, Deck: deck}
		d.P[i].Buildings[HQZone] = &BuildingSlot{Card: Headquarters}
	}
	d.logf("Duel start! — Turn 1 —")
	for i := 0; i < HandSize; i++ {
		d.draw(0)
		d.draw(1)
	}
	return d
}

func (d *Duel) logf(format string, a ...any) { d.Log = append(d.Log, fmt.Sprintf(format, a...)) }

// draw draws a card, first shuffling the graveyard back in if the deck is empty.
func (d *Duel) draw(p int) {
	pl := d.P[p]
	if len(pl.Deck) == 0 {
		if len(pl.Grave) == 0 {
			return
		}
		pl.Deck, pl.Grave = pl.Grave, nil
		d.rng.Shuffle(len(pl.Deck), func(a, b int) { pl.Deck[a], pl.Deck[b] = pl.Deck[b], pl.Deck[a] })
		d.logf("%s shuffles their graveyard into a new deck.", Name(p))
	}
	pl.Hand = append(pl.Hand, pl.Deck[len(pl.Deck)-1])
	pl.Deck = pl.Deck[:len(pl.Deck)-1]
}

// settle ends the duel if anyone has lost, and reports whether it is over.
func (d *Duel) settle() bool {
	if d.Winner < 0 {
		switch d.lost {
		case [2]bool{true, true}:
			d.Winner = Tie
			d.logf("Both players fall. It's a draw!")
		case [2]bool{true, false}:
			d.Winner = 1
		case [2]bool{false, true}:
			d.Winner = 0
		}
		if d.Winner == 0 || d.Winner == 1 {
			d.logf("%s wins the duel!", Name(d.Winner))
		}
	}
	return d.Winner >= 0
}

func (d *Duel) damage(p, n int) {
	pl := d.P[p]
	if pl.HQ == 0 {
		return
	}
	pl.HQ = max(0, pl.HQ-n)
	d.logf("%s's Headquarters takes %d damage (%d left).", Name(p), n, pl.HQ)
	if pl.HQ == 0 {
		pl.Buildings[HQZone] = nil
		d.logf("%s's Headquarters falls!", Name(p))
		d.lost[p] = true
	}
}

func (d *Duel) repair(p, n int) {
	pl := d.P[p]
	pl.HQ = min(StartHQ, pl.HQ+n)
	d.logf("%s repairs their Headquarters (%d).", Name(p), pl.HQ)
}

// ATK and HP include building bonuses.
func (d *Duel) ATK(p, zone int) int {
	u := d.P[p].Units[zone]
	return u.Card.ATK + u.ATKUp + 2*d.count(p, UnitATK2)
}

func (d *Duel) HP(p, zone int) int {
	u := d.P[p].Units[zone]
	return u.Card.HP + u.HPUp + 3*d.count(p, UnitHP3)
}

func (d *Duel) count(p int, e Effect) int {
	n := 0
	for _, b := range d.P[p].Buildings {
		if b != nil && b.Card.Effect == e {
			n++
		}
	}
	return n
}

func free[T any](zones *[Zones]*T) int {
	for i, z := range zones {
		if z == nil {
			return i
		}
	}
	return -1
}

func (d *Duel) HasUnits(p int) bool { return d.P[p].Units != [Zones]*UnitSlot{} }

// --- Plan phase. Both players plan at once; each call names the player p it acts for. Nothing
// takes effect until the reveal.

func (d *Duel) planning(p int) error {
	if d.Winner >= 0 {
		return errors.New("the duel is over")
	}
	if d.Phase != Plan {
		return errors.New("only while planning")
	}
	if p != 0 && p != 1 {
		return errors.New("no such player")
	}
	return nil
}

func (d *Duel) fromHand(p, hand int, kinds ...Kind) (*CardDef, error) {
	if err := d.planning(p); err != nil {
		return nil, err
	}
	return d.handCard(p, hand, kinds...)
}

// handCard returns the card in p's hand at hand if it is one of kinds.
func (d *Duel) handCard(p, hand int, kinds ...Kind) (*CardDef, error) {
	pl := d.P[p]
	if hand < 0 || hand >= len(pl.Hand) {
		return nil, errors.New("no such card in hand")
	}
	c := pl.Hand[hand]
	for _, k := range kinds {
		if c.Kind == k {
			return c, nil
		}
	}
	return nil, fmt.Errorf("%s is a %s", c.Name, c.Kind)
}

// play spends the actions c costs and takes it from p's hand. Call it after every other check.
func (d *Duel) play(p, hand int, c *CardDef) error {
	if c.Cost > d.Actions[p] {
		return fmt.Errorf("%s costs %d action(s), %s has %d left", c.Name, c.Cost, Name(p), d.Actions[p])
	}
	d.Actions[p] -= c.Cost
	pl := d.P[p]
	pl.Hand = append(pl.Hand[:hand], pl.Hand[hand+1:]...)
	return nil
}

// Summon plays a unit from p's hand in attack position.
func (d *Duel) Summon(p, hand int) error {
	c, err := d.fromHand(p, hand, Unit)
	if err != nil {
		return err
	}
	pl := d.P[p]
	z := free(&pl.Units)
	if z < 0 {
		return errors.New("no free unit zone")
	}
	if err := d.play(p, hand, c); err != nil {
		return err
	}
	pl.Units[z] = &UnitSlot{Card: c, Pos: FaceUpAttack, Turn: d.Turn}
	return nil
}

// Build puts a building from p's hand into a building zone.
func (d *Duel) Build(p, hand int) error {
	c, err := d.fromHand(p, hand, Building)
	if err != nil {
		return err
	}
	pl := d.P[p]
	z := free(&pl.Buildings)
	if z < 0 {
		return errors.New("no free building zone")
	}
	if err := d.play(p, hand, c); err != nil {
		return err
	}
	pl.Buildings[z] = &BuildingSlot{Card: c, Turn: d.Turn, HP: c.HP, Charges: c.Uses}
	return nil
}

// SetSpell sets a spell or trap from p's hand face-down in a spell zone.
func (d *Duel) SetSpell(p, hand int) error { return d.toSpellZone(p, hand, false, -1, Spell, Trap) }

// CastSpell plays a spell from p's hand to resolve at the reveal. It needs a free spell zone.
// target is one of p's unit zones for a Targeted spell, and ignored otherwise.
func (d *Duel) CastSpell(p, hand, target int) error {
	return d.toSpellZone(p, hand, true, target, Spell)
}

func (d *Duel) toSpellZone(p, hand int, cast bool, target int, kinds ...Kind) error {
	c, err := d.fromHand(p, hand, kinds...)
	if err != nil {
		return err
	}
	if cast {
		if err := d.checkTarget(p, c, target); err != nil {
			return err
		}
	}
	pl := d.P[p]
	z := free(&pl.Spells)
	if z < 0 {
		return errors.New("no free spell zone")
	}
	if err := d.play(p, hand, c); err != nil {
		return err
	}
	pl.Spells[z] = &SpellSlot{Card: c, Turn: d.Turn, Cast: cast, Target: target}
	return nil
}

// checkTarget checks that a Targeted spell c is cast on one of p's units, or the opponent's if
// it has an EnemyTarget. Units summoned this turn count. BattleOnly spells are refused while
// planning.
func (d *Duel) checkTarget(p int, c *CardDef, target int) error {
	if c.BattleOnly() && d.Phase == Plan {
		return fmt.Errorf("%s can only be cast in battle", c.Name)
	}
	if !c.Targeted() {
		return nil
	}
	owner, want := p, "one of your units"
	if c.EnemyTarget() {
		owner, want = 1-p, "an enemy unit"
	}
	if target < 0 || target >= Zones || d.P[owner].Units[target] == nil {
		return fmt.Errorf("%s needs %s as a target", c.Name, want)
	}
	return nil
}

// canTarget reports whether p's spell c has something to be cast on.
func (d *Duel) canTarget(p int, c *CardDef) bool {
	switch {
	case !c.Targeted():
		return true
	case c.EnemyTarget():
		return d.HasUnits(1 - p)
	}
	return d.HasUnits(p)
}

// CastSetSpell plans to cast a spell p set on an earlier turn. It was paid for when it was set.
// target works as in CastSpell.
func (d *Duel) CastSetSpell(p, zone, target int) error {
	if err := d.planning(p); err != nil {
		return err
	}
	pl := d.P[p]
	if zone < 0 || zone >= Zones || pl.Spells[zone] == nil {
		return errors.New("no card there")
	}
	s := pl.Spells[zone]
	switch {
	case s.Card.Kind != Spell:
		return errors.New("traps are activated when your opponent attacks")
	case s.Turn == d.Turn:
		return errors.New("it was set this turn")
	case s.Cast:
		return errors.New("already casting it")
	}
	if err := d.checkTarget(p, s.Card, target); err != nil {
		return err
	}
	s.Cast, s.Target = true, target
	return nil
}

func (d *Duel) ownUnit(p, zone int) (*UnitSlot, error) {
	if err := d.planning(p); err != nil {
		return nil, err
	}
	if zone < 0 || zone >= Zones || d.P[p].Units[zone] == nil {
		return nil, errors.New("no unit there")
	}
	u := d.P[p].Units[zone]
	switch {
	case u.Turn == d.Turn:
		return nil, errors.New("it arrived this turn")
	case u.Change:
		return nil, errors.New("it already changes position this turn")
	}
	return u, nil
}

// ChangePosition plans to switch p's unit between attack and defense. A unit that
// changes position can't attack this turn.
func (d *Duel) ChangePosition(p, zone int) error {
	u, err := d.ownUnit(p, zone)
	if err != nil {
		return err
	}
	u.Change = true
	return nil
}

// UseCharge spends a charge from p's building in zone for an extra action this turn.
func (d *Duel) UseCharge(p, zone int) error {
	if err := d.planning(p); err != nil {
		return err
	}
	if zone < 0 || zone >= Zones || d.P[p].Buildings[zone] == nil || d.P[p].Buildings[zone].Card.Effect != StoreCharge {
		return errors.New("no charge building there")
	}
	b := d.P[p].Buildings[zone]
	if b.Charges == 0 {
		return errors.New("it has no charges")
	}
	b.Charges--
	d.Actions[p]++
	return nil
}

// UseDrawSpell spends a use of p's DrawSpell building in zone to draw the top spell of their
// deck. Out of uses, the building goes to the graveyard.
func (d *Duel) UseDrawSpell(p, zone int) error {
	if err := d.planning(p); err != nil {
		return err
	}
	pl := d.P[p]
	if zone < 0 || zone >= Zones || pl.Buildings[zone] == nil || pl.Buildings[zone].Card.Effect != DrawSpell {
		return errors.New("no building there that draws spells")
	}
	b := pl.Buildings[zone]
	i := len(pl.Deck) - 1
	for i >= 0 && pl.Deck[i].Kind != Spell {
		i--
	}
	if i < 0 {
		return errors.New("no spells left in your deck")
	}
	c := pl.Deck[i]
	pl.Deck = append(pl.Deck[:i], pl.Deck[i+1:]...)
	pl.Hand = append(pl.Hand, c)
	d.logf("%s's %s draws %s.", Name(p), b.Card.Name, c.Name)
	if b.Charges--; b.Charges == 0 {
		d.destroyBuilding(p, zone)
	}
	return nil
}

// EndPlan locks in both plans, reveals them and starts the battle.
func (d *Duel) EndPlan() error {
	if err := d.planning(0); err != nil {
		return err
	}
	d.reveal()
	return nil
}

// First is the player who resolves spells and attacks first this turn. It alternates each turn.
func (d *Duel) First() int { return (d.Turn - 1) % 2 }

// --- Reveal and battle.

func (d *Duel) reveal() {
	d.Phase = Battle
	d.logf("— Reveal —")
	for p, pl := range d.P {
		for _, u := range pl.Units {
			if u != nil && u.Turn == d.Turn {
				d.logf("%s summons %s.", Name(p), u.Card.Name)
			}
		}
		for _, b := range pl.Buildings {
			if b != nil && b.Turn == d.Turn {
				d.logf("%s builds %s.", Name(p), b.Card.Name)
			}
		}
		for _, s := range pl.Spells {
			if s != nil && s.Turn == d.Turn && !s.Cast {
				d.logf("%s sets a card.", Name(p))
			}
		}
		for _, u := range pl.Units {
			if u == nil || !u.Change {
				continue
			}
			if u.Pos == FaceUpAttack {
				u.Pos = FaceUpDefense
				d.logf("%s switches %s to defense.", Name(p), u.Card.Name)
			} else {
				u.Pos = FaceUpAttack
				d.logf("%s switches %s to attack.", Name(p), u.Card.Name)
			}
		}
	}
	// spells resolve player by player, First's first
	for _, p := range []int{d.First(), 1 - d.First()} {
		for z, s := range d.P[p].Spells {
			if s != nil && s.Cast {
				d.P[p].Spells[z] = nil
				d.resolveSpell(p, s)
			}
		}
	}
	if d.settle() {
		return
	}
	for p, pl := range d.P {
		for _, b := range pl.Buildings {
			if b != nil && b.Card.Effect == StoreCharge {
				b.Charges++
				d.logf("%s's %s charges up (%d).", Name(p), b.Card.Name, b.Charges)
			}
		}
	}
	d.passes = 0
	d.give(d.First())
}

func (d *Duel) resolveSpell(me int, s *SpellSlot) {
	c, opp := s.Card, 1-me
	d.logf("%s's %s resolves.", Name(me), c.Name)
	switch c.Effect {
	case ChainDamage:
		d.chainHit(me, s.Target, ChainHit)
	case UnitATK5, UnitHP5:
		u := d.P[me].Units[s.Target]
		if u == nil { // destroyed by a spell that resolved first
			d.logf("Its target is gone.")
			break
		}
		if c.Effect == UnitATK5 {
			u.ATKUp += 5
			d.logf("%s gains 5 ATK.", u.Card.Name)
		} else {
			u.HPUp += 5
			d.logf("%s gains 5 HP.", u.Card.Name)
		}
	case DrawNext2:
		d.P[me].Extra += 2
	case Heal10:
		d.repair(me, 10)
	case Burn8:
		d.damage(opp, 8)
	case DestroyOpponentUnits:
		d.destroyAllUnits(opp)
	case DestroyAllUnits:
		d.destroyAllUnits(me)
		d.destroyAllUnits(opp)
	case DestroyOpponentBuildings:
		p := d.P[opp]
		for z, b := range p.Buildings {
			if b != nil && b.Card != Headquarters {
				d.destroyBuilding(opp, z)
			}
		}
	}
	d.P[me].Grave = append(d.P[me].Grave, c)
}

func (d *Duel) destroyAllUnits(p int) {
	for z := range d.P[p].Units {
		if d.P[p].Units[z] != nil {
			d.destroyUnit(p, z)
		}
	}
}

func (d *Duel) destroyBuilding(p, zone int) {
	pl := d.P[p]
	d.logf("%s's %s is destroyed.", Name(p), pl.Buildings[zone].Card.Name)
	pl.Grave = append(pl.Grave, pl.Buildings[zone].Card)
	pl.Buildings[zone] = nil
}

func (d *Duel) destroyUnit(p, zone int) {
	pl := d.P[p]
	d.logf("%s's %s is destroyed.", Name(p), pl.Units[zone].Card.Name)
	pl.Grave = append(pl.Grave, pl.Units[zone].Card)
	pl.Units[zone] = nil
}

// TrapsReady lists the spell zones of player p holding a trap that can answer an attack
// (set before this turn).
func (d *Duel) TrapsReady(p int) []int {
	var zs []int
	for z, s := range d.P[p].Spells {
		if s != nil && s.Card.Kind == Trap && s.Turn < d.Turn {
			zs = append(zs, z)
		}
	}
	return zs
}

// --- Battle. Whoever has Priority acts: declare an attack, cast a spell or activate a trap, or
// pass. Each one goes on the Stack and hands Priority to the opponent, who may respond.

// give hands Priority to p. A player with nothing to do passes at once.
func (d *Duel) give(p int) {
	d.Priority = p
	if !d.canAct(p) {
		d.pass()
	}
}

// canAct reports whether p has a unit that can attack, a spell they can cast, or a trap that can
// answer an attack on the Stack.
func (d *Duel) canAct(p int) bool {
	for z := range Zones {
		if d.ready(p, z) == nil {
			return true
		}
	}
	return d.castable(p) || len(d.TrapsReady(p)) > 0 && d.TrapTarget(p) >= 0
}

// pushed puts it on the Stack, and the opponent may respond.
func (d *Duel) pushed(it Item) {
	d.Stack = append(d.Stack, it)
	d.passes = 0
	d.give(1 - d.Priority)
}

// resolveFor lets the Stack resolve for p, who keeps Priority after. It reports whether it all
// resolved: not if someone lost, or chained damage is waiting to be aimed, which hands Priority
// to its caster.
func (d *Duel) resolveFor(p int) bool {
	d.resolver = p
	d.resolveStack()
	if d.settle() {
		return false
	}
	if d.Chain != nil {
		d.Priority = d.Chain.Player
		return false
	}
	return true
}

// pass lets the Stack resolve, after which the passer keeps Priority; with nothing on the Stack it
// hands Priority over, and the battle ends once both players pass in a row.
func (d *Duel) pass() {
	if len(d.Stack) > 0 {
		if p := d.Priority; d.resolveFor(p) {
			d.passes = 0
			d.give(p)
		}
		return
	}
	d.passes++
	if d.passes >= 2 {
		d.endTurn()
		return
	}
	d.give(1 - d.Priority)
}

// Pass has the Priority player do nothing. Anything on the Stack resolves, and they keep Priority;
// with nothing on it, the opponent gets Priority. With a Chain to aim, it fizzles instead, and the
// rest of the Stack resolves for whoever let it resolve.
func (d *Duel) Pass() error {
	if d.Winner < 0 && d.Chain != nil {
		d.logf("%s lets the chain fizzle.", Name(d.Chain.Player))
		d.Chain = nil
		if p := d.resolver; d.resolveFor(p) {
			d.passes = 0
			d.give(p)
		}
		return nil
	}
	if err := d.acting(); err != nil {
		return err
	}
	if len(d.Stack) > 0 {
		d.logf("%s lets it resolve.", Name(d.Priority))
	} else {
		d.logf("%s passes.", Name(d.Priority))
	}
	d.pass()
	return nil
}

func (d *Duel) acting() error {
	if d.Winner >= 0 {
		return errors.New("the duel is over")
	}
	if d.Phase != Battle {
		return errors.New("only in battle")
	}
	if d.Chain != nil {
		return errors.New("aim the chain at an enemy unit, or let it fizzle")
	}
	return nil
}

// ChainTo aims the waiting Chain at the opponent's unit in zone. The hop goes on the Stack, and
// the opponent may respond.
func (d *Duel) ChainTo(zone int) error {
	if d.Winner >= 0 || d.Chain == nil {
		return errors.New("there's no chain to aim")
	}
	c := d.Chain
	if zone < 0 || zone >= Zones || d.P[1-c.Player].Units[zone] == nil {
		return errors.New("aim it at an enemy unit")
	}
	d.Chain = nil
	d.logf("%s chains %d damage to %s's %s.", Name(c.Player), c.Damage, Name(1-c.Player), d.P[1-c.Player].Units[zone].Card.Name)
	d.pushed(Item{Player: c.Player, Spell: &SpellSlot{Card: ChainLightning, Turn: d.Turn, Cast: true, Target: zone}, Chained: c.Damage})
	return nil
}

// chainHit deals dmg to the opponent's unit in zone for p. What it can't take waits to be aimed
// at another enemy unit, if there is one.
func (d *Duel) chainHit(p, zone, dmg int) {
	opp := 1 - p
	t := d.P[opp].Units[zone]
	if t == nil {
		d.logf("Its target is gone.")
		return
	}
	left := d.HP(opp, zone) - t.Damage
	d.logf("%d damage to %s's %s.", dmg, Name(opp), t.Card.Name)
	t.Damage += dmg
	d.checkDamage(opp, zone)
	if extra := dmg - left; extra > 0 && d.HasUnits(opp) {
		d.logf("%d damage is left to chain.", extra)
		d.Chain = &Chain{Player: p, Damage: extra}
	}
}

// ready reports why p's unit in zone can't attack, or nil if it can: it must be an
// attack-position unit (one summoned this turn counts) that didn't change position or attack
// this turn.
func (d *Duel) ready(p, zone int) error {
	pl := d.P[p]
	if zone < 0 || zone >= Zones || pl.Units[zone] == nil {
		return errors.New("no unit there")
	}
	u := pl.Units[zone]
	switch {
	case u.Change:
		return errors.New("it changed position this turn")
	case u.Pos != FaceUpAttack:
		return errors.New("only attack-position units can attack")
	case u.Attacked:
		return errors.New("it already attacked this turn")
	case pl.Negated:
		return errors.New("your attacks are negated this turn")
	}
	return nil
}

// checkAttack reports why the Priority player's attack a can't be declared, or nil.
func (d *Duel) checkAttack(a Attack) error {
	if err := d.ready(d.Priority, a.Attacker); err != nil {
		return err
	}
	opp := d.P[1-d.Priority]
	switch {
	case a.Target == -1 && d.HasUnits(1-d.Priority):
		return errors.New("can't attack the Headquarters while the opponent has units")
	case a.Target == -1:
	case a.Building && d.HasUnits(1-d.Priority):
		return errors.New("can't attack buildings while the opponent has units")
	case a.Building && (a.Target < 0 || a.Target >= Zones || opp.Buildings[a.Target] == nil):
		return errors.New("no building to attack there")
	case !a.Building && (a.Target < 0 || a.Target >= Zones || opp.Units[a.Target] == nil):
		return errors.New("no unit to attack there")
	}
	return nil
}

// DeclareAttack has the Priority player's unit in zone declare an attack on target, a unit zone
// of the opponent's, or -1 for their Headquarters, which is only allowed while they have no units.
// Anything already on the Stack resolves first. The attack goes on the Stack, and the opponent
// may respond.
func (d *Duel) DeclareAttack(zone, target int) error {
	return d.declare(Attack{Attacker: zone, Target: target})
}

// DeclareBuildingAttack is DeclareAttack on the opponent's building in target, which is only
// allowed while they have no units. The Headquarters zone means the Headquarters.
func (d *Duel) DeclareBuildingAttack(zone, target int) error {
	if target == HQZone {
		return d.DeclareAttack(zone, -1)
	}
	return d.declare(Attack{Attacker: zone, Target: target, Building: true})
}

func (d *Duel) declare(a Attack) error {
	if err := d.acting(); err != nil {
		return err
	}
	if err := d.checkAttack(a); err != nil {
		return err
	}
	if len(d.Stack) > 0 {
		if !d.resolveFor(d.Priority) {
			if d.Chain != nil {
				d.logf("The attack isn't declared: %s must aim the chain first.", Name(d.Chain.Player))
			}
			return nil
		}
		// what resolved may have taken the attacker or its target
		if err := d.checkAttack(a); err != nil {
			d.logf("%s can't make that attack after all: %v.", Name(d.Priority), err)
			d.passes = 0
			d.give(d.Priority)
			return nil
		}
	}
	p := d.Priority
	u := d.P[p].Units[a.Attacker]
	u.Attacked = true
	d.logf("%s's %s declares an attack on %s.", Name(p), u.Card.Name, d.targetName(p, a))
	d.pushed(Item{Player: p, Attack: &a})
	return nil
}

// targetName names what attack a by p's unit is aimed at.
func (d *Duel) targetName(p int, a Attack) string {
	opp := d.P[1-p]
	switch {
	case a.Target == -1:
		return Name(1-p) + "'s Headquarters"
	case a.Building && opp.Buildings[a.Target] != nil:
		return Name(1-p) + "'s " + opp.Buildings[a.Target].Card.Name
	case !a.Building && opp.Units[a.Target] != nil:
		return Name(1-p) + "'s " + opp.Units[a.Target].Card.Name
	}
	return "nothing"
}

// Describe says what it is, for display.
func (d *Duel) Describe(it Item) string {
	if it.Attack != nil {
		u := d.P[it.Player].Units[it.Attack.Attacker]
		if u == nil {
			return Name(it.Player) + ": an attack whose attacker is gone"
		}
		s := fmt.Sprintf("%s: %s attacks %s", Name(it.Player), u.Card.Name, d.targetName(it.Player, *it.Attack))
		if it.Negated {
			s += " (negated)"
		}
		return s
	}
	s := Name(it.Player) + ": " + it.Spell.Card.Name
	if c := it.Spell.Card; c.EnemyTarget() {
		if u := d.P[1-it.Player].Units[it.Spell.Target]; u != nil {
			s += " at " + u.Card.Name
		}
		if it.Chained > 0 {
			s += fmt.Sprintf(" (%d chained)", it.Chained)
		}
	}
	return s
}

// castable reports whether p can cast a spell in battle: one in hand they can pay for, or one
// set on an earlier turn.
func (d *Duel) castable(p int) bool {
	for _, c := range d.P[p].Hand {
		if c.Kind == Spell && c.Cost <= d.Actions[p] && d.canTarget(p, c) {
			return true
		}
	}
	for _, s := range d.P[p].Spells {
		if s != nil && s.Card.Kind == Spell && s.Turn < d.Turn && d.canTarget(p, s.Card) {
			return true
		}
	}
	return false
}

// BattleCast has the Priority player cast a spell from their hand, paying for it with the
// actions they have left. It goes on the Stack, and the opponent may respond. target works as in
// CastSpell.
func (d *Duel) BattleCast(hand, target int) error {
	if err := d.acting(); err != nil {
		return err
	}
	p := d.Priority
	c, err := d.handCard(p, hand, Spell)
	if err != nil {
		return err
	}
	if err := d.checkTarget(p, c, target); err != nil {
		return err
	}
	if err := d.play(p, hand, c); err != nil {
		return err
	}
	d.logf("%s casts %s.", Name(p), c.Name)
	d.pushed(Item{Player: p, Spell: &SpellSlot{Card: c, Turn: d.Turn, Cast: true, Target: target}})
	return nil
}

// BattleCastSet has the Priority player cast a spell they set on an earlier turn. It goes on the
// Stack, and the opponent may respond. target works as in CastSpell.
func (d *Duel) BattleCastSet(zone, target int) error {
	if err := d.acting(); err != nil {
		return err
	}
	p := d.Priority
	pl := d.P[p]
	if zone < 0 || zone >= Zones || pl.Spells[zone] == nil {
		return errors.New("no card there")
	}
	s := pl.Spells[zone]
	switch {
	case s.Card.Kind != Spell:
		return errors.New("activate a trap instead")
	case s.Turn == d.Turn:
		return errors.New("it was set this turn")
	}
	if err := d.checkTarget(p, s.Card, target); err != nil {
		return err
	}
	pl.Spells[zone] = nil
	s.Target = target
	d.logf("%s casts %s.", Name(p), s.Card.Name)
	d.pushed(Item{Player: p, Spell: s})
	return nil
}

// TrapTarget is the Stack index of the attack p's trap would answer: the opponent's latest one
// that isn't negated, or -1.
func (d *Duel) TrapTarget(p int) int {
	for i := len(d.Stack) - 1; i >= 0; i-- {
		if it := d.Stack[i]; it.Player != p && it.Attack != nil && !it.Negated {
			return i
		}
	}
	return -1
}

// ActivateTrap has the Priority player activate their trap in the given spell zone against the
// opponent's latest attack on the Stack. It goes on the Stack, and the opponent may respond.
func (d *Duel) ActivateTrap(zone int) error {
	if err := d.acting(); err != nil {
		return err
	}
	p := d.Priority
	ok := false
	for _, z := range d.TrapsReady(p) {
		ok = ok || z == zone
	}
	if !ok {
		return errors.New("that trap can't be activated")
	}
	i := d.TrapTarget(p)
	if i < 0 {
		return errors.New("traps answer an attack: there's none to answer")
	}
	s := d.P[p].Spells[zone]
	d.P[p].Spells[zone] = nil
	s.Target = i
	d.logf("%s activates %s!", Name(p), s.Card.Name)
	d.pushed(Item{Player: p, Spell: s})
	return nil
}

// resolveStack resolves everything on the Stack, last in first, until it's empty, someone has
// lost, or chained damage waits to be aimed.
func (d *Duel) resolveStack() {
	for len(d.Stack) > 0 && !d.lost[0] && !d.lost[1] && d.Chain == nil {
		it := d.Stack[len(d.Stack)-1]
		d.Stack = d.Stack[:len(d.Stack)-1]
		switch {
		case it.Negated:
			d.logf("%s's attack is negated.", Name(it.Player))
		case it.Attack != nil:
			d.strike(it.Player, *it.Attack)
		case it.Chained > 0:
			d.chainHit(it.Player, it.Spell.Target, it.Chained)
		case it.Spell.Card.Kind == Trap:
			d.resolveTrap(it.Player, it.Spell)
		default:
			d.resolveSpell(it.Player, it.Spell)
		}
	}
}

// resolveTrap resolves p's trap s against the attack at Stack index s.Target.
func (d *Duel) resolveTrap(p int, s *SpellSlot) {
	opp := 1 - p
	d.P[p].Grave = append(d.P[p].Grave, s.Card)
	a := d.Stack[s.Target]
	switch s.Card.Effect {
	case DestroyAttacker:
		if d.P[opp].Units[a.Attack.Attacker] == nil {
			d.logf("%s: the attacker is already gone.", s.Card.Name)
			return
		}
		d.destroyUnit(opp, a.Attack.Attacker)
	case NegateAttack:
		d.logf("%s: %s's attacks are negated this turn.", s.Card.Name, Name(opp))
		d.Stack[s.Target].Negated = true
		d.P[opp].Negated = true
	}
}

// checkDamage destroys p's unit in zone if the damage on it has reached its HP.
func (d *Duel) checkDamage(p, zone int) {
	if u := d.P[p].Units[zone]; u.Damage >= d.HP(p, zone) {
		d.destroyUnit(p, zone)
	} else if u.Damage > 0 {
		d.logf("%s's %s has %d damage.", Name(p), u.Card.Name, u.Damage)
	}
}

// strike resolves p's attack a.
func (d *Duel) strike(me int, a Attack) {
	opp := 1 - me
	if d.P[me].Units[a.Attacker] == nil {
		d.logf("%s's attack fizzles: the attacker is gone.", Name(me))
		return
	}
	name := d.P[me].Units[a.Attacker].Card.Name
	atk := d.ATK(me, a.Attacker)
	if a.Target == -1 {
		d.logf("%s attacks %s's Headquarters.", name, Name(opp))
		d.damage(opp, atk)
		return
	}
	if a.Building {
		// buildings don't strike back, and their damage stays
		b := d.P[opp].Buildings[a.Target]
		if b == nil {
			d.logf("%s's target is gone.", name)
			return
		}
		b.HP = max(0, b.HP-atk)
		d.logf("%s attacks %s's %s: %d damage (%d left).", name, Name(opp), b.Card.Name, atk, b.HP)
		if b.HP == 0 {
			d.destroyBuilding(opp, a.Target)
		}
		return
	}
	t := d.P[opp].Units[a.Target]
	if t == nil {
		d.logf("%s's target is gone.", name)
		return
	}
	d.logf("%s attacks %s.", name, t.Card.Name)
	// the target doesn't strike back, and nothing carries over to the Headquarters
	t.Damage += atk
	d.checkDamage(opp, a.Target)
}

func (d *Duel) endTurn() {
	if d.settle() {
		return
	}
	for _, pl := range d.P {
		pl.Grave = append(pl.Grave, pl.Hand...)
		pl.Hand = nil
		pl.Negated = false
		for _, u := range pl.Units {
			if u != nil {
				u.Change, u.Damage, u.Attacked = false, 0, false
			}
		}
	}
	d.Turn++
	d.Phase, d.Actions, d.Stack, d.Chain = Plan, [2]int{MaxActions, MaxActions}, nil, nil
	d.logf("— Turn %d —", d.Turn)
	for p := range 2 {
		if n := d.count(p, Regen3); n > 0 {
			d.repair(p, 3*n)
		}
		for range HandSize + d.P[p].Extra {
			d.draw(p)
		}
		d.P[p].Extra = 0
	}
}
