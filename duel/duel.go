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
//   - Plan: Player 1, then Player 2, secretly plays cards (each costs actions, MaxActions per turn),
//     plans position changes and declares attacks. Nothing takes effect yet.
//   - Battle: both plans are revealed and carried out, each player may answer the attacks against
//     them with set traps, then all remaining attacks resolve at the same time.
package duel

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

const (
	StartHQ    = 8000 // Headquarters hit points
	HandSize   = 5    // cards drawn every turn
	MaxActions = 2    // per turn; unused actions don't carry over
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
	FaceDownDefense
)

type UnitSlot struct {
	Card   *CardDef
	Pos    Pos
	Turn   int  // turn it arrived on the field
	Change bool // a position change or flip summon is planned this turn
}

type BuildingSlot struct {
	Card *CardDef
	Turn int // turn it was built
}

type SpellSlot struct {
	Card *CardDef // face-down: spells resolve straight to the graveyard
	Turn int      // turn it was set
	Cast bool     // planned to resolve this turn
}

type Player struct {
	HQ        int        // Headquarters hit points; it sits in Buildings[HQZone] while above 0
	Deck      []*CardDef // top card is the last element
	Hand      []*CardDef
	Grave     []*CardDef
	Units     [Zones]*UnitSlot
	Buildings [Zones]*BuildingSlot
	Spells    [Zones]*SpellSlot
	Attacks   []Attack // declared this turn
	Extra     int      // extra cards to draw next turn
}

// Attack is a declared attack from one of the player's unit zones. Target is a zone of the
// defender's, or -1 for their Headquarters.
type Attack struct{ Attacker, Target int }

// AttackFrom returns the attack declared by the unit in zone, or nil.
func (p *Player) AttackFrom(zone int) *Attack {
	for i := range p.Attacks {
		if p.Attacks[i].Attacker == zone {
			return &p.Attacks[i]
		}
	}
	return nil
}

type Duel struct {
	P         [2]*Player
	Turn      int // starts at 1
	Phase     Phase
	Planner   int // Plan: who is planning
	Responder int // Battle: who is choosing traps
	Actions   int // the planner's actions left
	Winner    int // -1 while the duel is on, or Tie
	Log       []string
	lost      [2]bool
	rng       *rand.Rand
}

func Name(p int) string { return fmt.Sprintf("Player %d", p+1) }

// New shuffles both decks and deals the opening hands.
func New(deck0, deck1 []*CardDef, rng *rand.Rand) *Duel {
	d := &Duel{Turn: 1, Winner: -1, Actions: MaxActions, rng: rng}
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

// ATK and DEF include building bonuses.
func (d *Duel) ATK(p, zone int) int { return d.P[p].Units[zone].Card.ATK + 200*d.count(p, UnitATK200) }
func (d *Duel) DEF(p, zone int) int { return d.P[p].Units[zone].Card.DEF + 300*d.count(p, UnitDEF300) }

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

// --- Plan phase. These all act for d.Planner and take effect at the reveal.

func (d *Duel) planning() error {
	if d.Winner >= 0 {
		return errors.New("the duel is over")
	}
	if d.Phase != Plan {
		return errors.New("only while planning")
	}
	return nil
}

func (d *Duel) fromHand(hand int, kinds ...Kind) (*CardDef, error) {
	if err := d.planning(); err != nil {
		return nil, err
	}
	p := d.P[d.Planner]
	if hand < 0 || hand >= len(p.Hand) {
		return nil, errors.New("no such card in hand")
	}
	c := p.Hand[hand]
	for _, k := range kinds {
		if c.Kind == k {
			return c, nil
		}
	}
	return nil, fmt.Errorf("%s is a %s", c.Name, c.Kind)
}

// play spends the actions c costs and takes it from the hand. Call it after every other check.
func (d *Duel) play(hand int, c *CardDef) error {
	if c.Cost > d.Actions {
		return fmt.Errorf("%s costs %d action(s), you have %d left", c.Name, c.Cost, d.Actions)
	}
	d.Actions -= c.Cost
	p := d.P[d.Planner]
	p.Hand = append(p.Hand[:hand], p.Hand[hand+1:]...)
	return nil
}

// Summon plays a unit from the hand face-up in attack position, or set face-down in defense.
func (d *Duel) Summon(hand int, set bool) error {
	c, err := d.fromHand(hand, Unit)
	if err != nil {
		return err
	}
	p := d.P[d.Planner]
	z := free(&p.Units)
	if z < 0 {
		return errors.New("no free unit zone")
	}
	if err := d.play(hand, c); err != nil {
		return err
	}
	pos := FaceUpAttack
	if set {
		pos = FaceDownDefense
	}
	p.Units[z] = &UnitSlot{Card: c, Pos: pos, Turn: d.Turn}
	return nil
}

// Build puts a building from the hand into a building zone.
func (d *Duel) Build(hand int) error {
	c, err := d.fromHand(hand, Building)
	if err != nil {
		return err
	}
	p := d.P[d.Planner]
	z := free(&p.Buildings)
	if z < 0 {
		return errors.New("no free building zone")
	}
	if err := d.play(hand, c); err != nil {
		return err
	}
	p.Buildings[z] = &BuildingSlot{Card: c, Turn: d.Turn}
	return nil
}

// SetSpell sets a spell or trap from the hand face-down in a spell zone.
func (d *Duel) SetSpell(hand int) error { return d.toSpellZone(hand, false, Spell, Trap) }

// CastSpell plays a spell from the hand to resolve at the reveal. It needs a free spell zone.
func (d *Duel) CastSpell(hand int) error { return d.toSpellZone(hand, true, Spell) }

func (d *Duel) toSpellZone(hand int, cast bool, kinds ...Kind) error {
	c, err := d.fromHand(hand, kinds...)
	if err != nil {
		return err
	}
	p := d.P[d.Planner]
	z := free(&p.Spells)
	if z < 0 {
		return errors.New("no free spell zone")
	}
	if err := d.play(hand, c); err != nil {
		return err
	}
	p.Spells[z] = &SpellSlot{Card: c, Turn: d.Turn, Cast: cast}
	return nil
}

// CastSetSpell plans to cast a spell set on an earlier turn. It was paid for when it was set.
func (d *Duel) CastSetSpell(zone int) error {
	if err := d.planning(); err != nil {
		return err
	}
	p := d.P[d.Planner]
	if zone < 0 || zone >= Zones || p.Spells[zone] == nil {
		return errors.New("no card there")
	}
	s := p.Spells[zone]
	switch {
	case s.Card.Kind != Spell:
		return errors.New("traps are activated when your opponent attacks")
	case s.Turn == d.Turn:
		return errors.New("it was set this turn")
	case s.Cast:
		return errors.New("already casting it")
	}
	s.Cast = true
	return nil
}

func (d *Duel) ownUnit(zone int) (*UnitSlot, error) {
	if err := d.planning(); err != nil {
		return nil, err
	}
	if zone < 0 || zone >= Zones || d.P[d.Planner].Units[zone] == nil {
		return nil, errors.New("no unit there")
	}
	u := d.P[d.Planner].Units[zone]
	switch {
	case u.Turn == d.Turn:
		return nil, errors.New("it arrived this turn")
	case u.Change:
		return nil, errors.New("it already changes position this turn")
	case d.P[d.Planner].AttackFrom(zone) != nil:
		return nil, errors.New("it is attacking this turn")
	}
	return u, nil
}

// ChangePosition plans to switch a face-up unit between attack and defense.
func (d *Duel) ChangePosition(zone int) error {
	u, err := d.ownUnit(zone)
	if err != nil {
		return err
	}
	if u.Pos == FaceDownDefense {
		return errors.New("flip summon a face-down unit instead")
	}
	u.Change = true
	return nil
}

// FlipSummon plans to turn a face-down unit face-up in attack position.
func (d *Duel) FlipSummon(zone int) error {
	u, err := d.ownUnit(zone)
	if err != nil {
		return err
	}
	if u.Pos != FaceDownDefense {
		return errors.New("it is already face-up")
	}
	u.Change = true
	return nil
}

// DeclareAttack plans an attack by a face-up attack-position unit that was on the field before
// this turn. target is a unit zone of the opponent's (one that was there before this turn), or -1
// for their Headquarters, which is only allowed while they have no units.
func (d *Duel) DeclareAttack(zone, target int) error {
	u, err := d.ownUnit(zone)
	if err != nil {
		return err
	}
	if u.Pos != FaceUpAttack {
		return errors.New("only attack-position units can attack")
	}
	opp := d.P[1-d.Planner]
	if target == -1 {
		// only units the planner can see count: the opponent's new ones are still hidden
		for _, t := range opp.Units {
			if t != nil && t.Turn < d.Turn {
				return errors.New("can't attack the Headquarters while the opponent has units")
			}
		}
	} else if target < 0 || target >= Zones || opp.Units[target] == nil || opp.Units[target].Turn == d.Turn {
		return errors.New("no unit to attack there")
	}
	p := d.P[d.Planner]
	p.Attacks = append(p.Attacks, Attack{zone, target})
	return nil
}

// CancelAttack takes back the attack declared by the unit in zone.
func (d *Duel) CancelAttack(zone int) error {
	if err := d.planning(); err != nil {
		return err
	}
	p := d.P[d.Planner]
	for i, a := range p.Attacks {
		if a.Attacker == zone {
			p.Attacks = append(p.Attacks[:i], p.Attacks[i+1:]...)
			return nil
		}
	}
	return errors.New("it isn't attacking")
}

// EndPlan locks in the planner's plan. After Player 2's plan, both are revealed and the battle
// starts.
func (d *Duel) EndPlan() error {
	if err := d.planning(); err != nil {
		return err
	}
	if d.Planner == 0 {
		d.Planner, d.Actions = 1, MaxActions
		return nil
	}
	d.reveal()
	return nil
}

// --- Reveal and battle.

func (d *Duel) reveal() {
	d.Phase = Battle
	d.logf("— Reveal —")
	for p, pl := range d.P {
		for _, u := range pl.Units {
			switch {
			case u == nil:
			case u.Turn == d.Turn && u.Pos == FaceDownDefense:
				d.logf("%s sets a unit.", Name(p))
			case u.Turn == d.Turn:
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
			switch u.Pos {
			case FaceDownDefense:
				u.Pos = FaceUpAttack
				d.logf("%s flip summons %s.", Name(p), u.Card.Name)
			case FaceUpAttack:
				u.Pos = FaceUpDefense
				d.logf("%s switches %s to defense.", Name(p), u.Card.Name)
			default:
				u.Pos = FaceUpAttack
				d.logf("%s switches %s to attack.", Name(p), u.Card.Name)
			}
		}
	}
	// spells resolve player by player; who goes first alternates each turn
	first := (d.Turn - 1) % 2
	for _, p := range []int{first, 1 - first} {
		for z, s := range d.P[p].Spells {
			if s != nil && s.Cast {
				d.P[p].Spells[z] = nil
				d.resolveSpell(p, s.Card)
			}
		}
	}
	if d.settle() {
		return
	}
	d.Responder = -1
	d.nextResponder()
}

func (d *Duel) resolveSpell(me int, c *CardDef) {
	opp := 1 - me
	d.logf("%s casts %s.", Name(me), c.Name)
	switch c.Effect {
	case DrawNext2:
		d.P[me].Extra += 2
	case Heal1000:
		d.repair(me, 1000)
	case Burn800:
		d.damage(opp, 800)
	case DestroyOpponentUnits:
		d.destroyAllUnits(opp)
	case DestroyAllUnits:
		d.destroyAllUnits(me)
		d.destroyAllUnits(opp)
	case DestroyOpponentBuildings:
		p := d.P[opp]
		for z, b := range p.Buildings {
			if b != nil && b.Card != Headquarters {
				d.logf("%s's %s is destroyed.", Name(opp), b.Card.Name)
				p.Grave = append(p.Grave, b.Card)
				p.Buildings[z] = nil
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

// Incoming lists the attacks against player p that can still happen, as indexes into the
// opponent's Attacks.
func (d *Duel) Incoming(p int) []int {
	var is []int
	for i, a := range d.P[1-p].Attacks {
		if d.canAttack(1-p, a) {
			is = append(is, i)
		}
	}
	return is
}

func (d *Duel) canAttack(p int, a Attack) bool {
	u := d.P[p].Units[a.Attacker]
	return u != nil && u.Pos == FaceUpAttack
}

// nextResponder gives the next player with a trap and an attack to answer the chance to respond,
// or resolves the battle once nobody is left.
func (d *Duel) nextResponder() {
	for p := d.Responder + 1; p < 2; p++ {
		if len(d.TrapsReady(p)) > 0 && len(d.Incoming(p)) > 0 {
			d.Responder = p
			return
		}
	}
	d.fight()
	d.endTurn()
}

func (d *Duel) responding() error {
	if d.Winner >= 0 {
		return errors.New("the duel is over")
	}
	if d.Phase != Battle {
		return errors.New("only in the battle phase")
	}
	return nil
}

// Respond activates the Responder's trap in the given spell zone. attack picks which incoming
// attack (an index into the opponent's Attacks) for traps that target one.
func (d *Duel) Respond(zone, attack int) error {
	if err := d.responding(); err != nil {
		return err
	}
	me, opp := d.Responder, 1-d.Responder
	ok := false
	for _, z := range d.TrapsReady(me) {
		ok = ok || z == zone
	}
	if !ok {
		return errors.New("that trap can't be activated")
	}
	c := d.P[me].Spells[zone].Card
	if c.Effect == DestroyAttacker {
		ok = false
		for _, i := range d.Incoming(me) {
			ok = ok || i == attack
		}
		if !ok {
			return errors.New("pick an attacking unit")
		}
	}
	d.P[me].Spells[zone] = nil
	d.P[me].Grave = append(d.P[me].Grave, c)
	d.logf("%s activates %s!", Name(me), c.Name)
	switch c.Effect {
	case DestroyAttacker:
		d.destroyUnit(opp, d.P[opp].Attacks[attack].Attacker)
	case NegateAttack:
		d.logf("%s's attacks are negated.", Name(opp))
		d.P[opp].Attacks = nil
	}
	if len(d.TrapsReady(me)) == 0 || len(d.Incoming(me)) == 0 {
		d.nextResponder()
	}
	return nil
}

// EndResponse is the Responder done activating traps.
func (d *Duel) EndResponse() error {
	if err := d.responding(); err != nil {
		return err
	}
	d.nextResponder()
	return nil
}

// fight resolves every remaining attack at the same time: all outcomes are worked out from the
// board as it stands, then applied together.
func (d *Duel) fight() {
	var dead [2][Zones]bool
	var dmg [2]int
	for me := range 2 {
		opp := 1 - me
		for _, a := range d.P[me].Attacks {
			if !d.canAttack(me, a) {
				continue
			}
			name := d.P[me].Units[a.Attacker].Card.Name
			atk := d.ATK(me, a.Attacker)
			if a.Target == -1 {
				if d.HasUnits(opp) {
					d.logf("%s's attack on the Headquarters is blocked.", name)
				} else {
					d.logf("%s attacks %s's Headquarters.", name, Name(opp))
					dmg[opp] += atk
				}
				continue
			}
			t := d.P[opp].Units[a.Target]
			if t == nil {
				d.logf("%s's target is gone.", name)
				continue
			}
			if t.Pos == FaceDownDefense {
				t.Pos = FaceUpDefense
				d.logf("%s attacks a face-down unit: it's %s.", name, t.Card.Name)
			} else {
				d.logf("%s attacks %s.", name, t.Card.Name)
			}
			if t.Pos == FaceUpAttack {
				tatk := d.ATK(opp, a.Target)
				switch {
				case atk > tatk:
					dead[opp][a.Target] = true
					dmg[opp] += atk - tatk
				case atk < tatk:
					dead[me][a.Attacker] = true
					dmg[me] += tatk - atk
				case atk > 0:
					dead[me][a.Attacker] = true
					dead[opp][a.Target] = true
				}
				continue
			}
			tdef := d.DEF(opp, a.Target)
			switch {
			case atk > tdef:
				dead[opp][a.Target] = true
			case atk < tdef:
				dmg[me] += tdef - atk
			}
		}
	}
	for p := range 2 {
		for z, x := range dead[p] {
			if x {
				d.destroyUnit(p, z)
			}
		}
	}
	for p := range 2 {
		if dmg[p] > 0 {
			d.damage(p, dmg[p])
		}
	}
}

func (d *Duel) endTurn() {
	if d.settle() {
		return
	}
	for _, pl := range d.P {
		pl.Grave = append(pl.Grave, pl.Hand...)
		pl.Hand = nil
		pl.Attacks = nil
		for _, u := range pl.Units {
			if u != nil {
				u.Change = false
			}
		}
	}
	d.Turn++
	d.Phase, d.Planner, d.Actions = Plan, 0, MaxActions
	d.logf("— Turn %d —", d.Turn)
	for p := range 2 {
		if n := d.count(p, Regen300); n > 0 {
			d.repair(p, 300*n)
		}
		for range HandSize + d.P[p].Extra {
			d.draw(p)
		}
		d.P[p].Extra = 0
	}
}
