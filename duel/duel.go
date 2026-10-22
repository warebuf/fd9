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
//   - Battle: both plans are carried out and spells resolve. Then each player gets an attack turn:
//     First declares attacks, the defender may answer with set traps, and the attacks resolve;
//     then the other player does the same. Who goes first alternates each turn.
package duel

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

const (
	StartHQ    = 100 // Headquarters hit points
	HandSize   = 5   // cards drawn every turn
	MaxActions = 2   // per turn; unused actions don't carry over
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
	Damage int  // damage taken this turn; it is destroyed once this reaches its DEF
	ATKUp  int  // permanent bonuses from spells
	DEFUp  int
}

type BuildingSlot struct {
	Card    *CardDef
	Turn    int // turn it was built
	Charges int // stored by a StoreCharge building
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
	Attacks   []Attack // declared this turn
	Extra     int      // extra cards to draw next turn
}

// Attack is a declared attack from one of the player's unit zones. Target is a unit zone of the
// defender's, a building zone if Building, or -1 for their Headquarters.
type Attack struct {
	Attacker, Target int
	Building         bool
}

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
	Actions   [2]int // Plan: each player's actions left
	Attacker  int    // Battle: whose attack turn it is
	Responder int    // Battle: the defender while they choose traps, else -1
	Winner    int    // -1 while the duel is on, or Tie
	Log       []string
	lost      [2]bool
	rng       *rand.Rand
}

func Name(p int) string { return fmt.Sprintf("Player %d", p+1) }

// New shuffles both decks and deals the opening hands.
func New(deck0, deck1 []*CardDef, rng *rand.Rand) *Duel {
	d := &Duel{Turn: 1, Winner: -1, Actions: [2]int{MaxActions, MaxActions}, Responder: -1, rng: rng}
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
func (d *Duel) ATK(p, zone int) int {
	u := d.P[p].Units[zone]
	return u.Card.ATK + u.ATKUp + 2*d.count(p, UnitATK2)
}

func (d *Duel) DEF(p, zone int) int {
	u := d.P[p].Units[zone]
	return u.Card.DEF + u.DEFUp + 3*d.count(p, UnitDEF3)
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

// Summon plays a unit from p's hand face-up in attack position, or set face-down in defense.
func (d *Duel) Summon(p, hand int, set bool) error {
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
	pos := FaceUpAttack
	if set {
		pos = FaceDownDefense
	}
	pl.Units[z] = &UnitSlot{Card: c, Pos: pos, Turn: d.Turn}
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
	pl.Buildings[z] = &BuildingSlot{Card: c, Turn: d.Turn, HP: c.HP}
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

// checkTarget checks that a Targeted spell c is cast on one of p's units. Units summoned or set
// this turn count.
func (d *Duel) checkTarget(p int, c *CardDef, target int) error {
	if c.Targeted() && (target < 0 || target >= Zones || d.P[p].Units[target] == nil) {
		return fmt.Errorf("%s needs one of your units as a target", c.Name)
	}
	return nil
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

// ChangePosition plans to switch p's face-up unit between attack and defense. A unit that
// changes position can't attack this turn.
func (d *Duel) ChangePosition(p, zone int) error {
	u, err := d.ownUnit(p, zone)
	if err != nil {
		return err
	}
	if u.Pos == FaceDownDefense {
		return errors.New("flip summon a face-down unit instead")
	}
	u.Change = true
	return nil
}

// FlipSummon plans to turn p's face-down unit face-up in attack position.
func (d *Duel) FlipSummon(p, zone int) error {
	u, err := d.ownUnit(p, zone)
	if err != nil {
		return err
	}
	if u.Pos != FaceDownDefense {
		return errors.New("it is already face-up")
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
	d.startAttacks(d.First())
}

func (d *Duel) resolveSpell(me int, s *SpellSlot) {
	c, opp := s.Card, 1-me
	d.logf("%s casts %s.", Name(me), c.Name)
	switch c.Effect {
	case UnitATK5, UnitDEF5:
		u := d.P[me].Units[s.Target]
		if u == nil { // destroyed by a spell that resolved first
			d.logf("Its target is gone.")
			break
		}
		if c.Effect == UnitATK5 {
			u.ATKUp += 5
			d.logf("%s gains 5 ATK.", u.Card.Name)
		} else {
			u.DEFUp += 5
			d.logf("%s gains 5 DEF.", u.Card.Name)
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

// startAttacks gives p their attack turn, or skips it if none of their units can attack.
func (d *Duel) startAttacks(p int) {
	d.Attacker, d.Responder = p, -1
	for z := range Zones {
		if d.ready(z) == nil {
			return
		}
	}
	d.logf("%s has nothing to attack with.", Name(p))
	d.doneAttacking()
}

// doneAttacking passes the attack turn to the second player, or ends the turn once both are done.
func (d *Duel) doneAttacking() {
	if d.Attacker == d.First() {
		d.startAttacks(1 - d.Attacker)
		return
	}
	d.endTurn()
}

func (d *Duel) attacking() error {
	if d.Winner >= 0 {
		return errors.New("the duel is over")
	}
	if d.Phase != Battle || d.Responder >= 0 {
		return errors.New("only on an attack turn")
	}
	return nil
}

// ready reports why the Attacker's unit in zone can't attack, or nil if it can: it must be a
// face-up attack-position unit (one summoned this turn counts) that didn't change position this
// turn, and isn't attacking already.
func (d *Duel) ready(zone int) error {
	pl := d.P[d.Attacker]
	if zone < 0 || zone >= Zones || pl.Units[zone] == nil {
		return errors.New("no unit there")
	}
	u := pl.Units[zone]
	switch {
	case u.Change:
		return errors.New("it changed position this turn")
	case u.Pos != FaceUpAttack:
		return errors.New("only attack-position units can attack")
	case pl.AttackFrom(zone) != nil:
		return errors.New("it is already attacking")
	}
	return nil
}

// DeclareAttack has the Attacker's unit in zone attack target, a unit zone of the opponent's, or
// -1 for their Headquarters, which is only allowed while they have no units. Attacks resolve
// when the Attacker calls EndAttacks.
func (d *Duel) DeclareAttack(zone, target int) error {
	if err := d.attacking(); err != nil {
		return err
	}
	if err := d.ready(zone); err != nil {
		return err
	}
	opp := 1 - d.Attacker
	if target == -1 {
		if d.HasUnits(opp) {
			return errors.New("can't attack the Headquarters while the opponent has units")
		}
	} else if target < 0 || target >= Zones || d.P[opp].Units[target] == nil {
		return errors.New("no unit to attack there")
	}
	p := d.P[d.Attacker]
	p.Attacks = append(p.Attacks, Attack{Attacker: zone, Target: target})
	return nil
}

// DeclareBuildingAttack has the Attacker's unit in zone attack the opponent's building in
// target, which is only allowed while they have no units. The Headquarters zone means the
// Headquarters, as DeclareAttack(zone, -1).
func (d *Duel) DeclareBuildingAttack(zone, target int) error {
	if target == HQZone {
		return d.DeclareAttack(zone, -1)
	}
	if err := d.attacking(); err != nil {
		return err
	}
	if err := d.ready(zone); err != nil {
		return err
	}
	opp := 1 - d.Attacker
	if d.HasUnits(opp) {
		return errors.New("can't attack buildings while the opponent has units")
	}
	if target < 0 || target >= Zones || d.P[opp].Buildings[target] == nil {
		return errors.New("no building to attack there")
	}
	p := d.P[d.Attacker]
	p.Attacks = append(p.Attacks, Attack{Attacker: zone, Target: target, Building: true})
	return nil
}

// CancelAttack takes back the attack declared by the Attacker's unit in zone.
func (d *Duel) CancelAttack(zone int) error {
	if err := d.attacking(); err != nil {
		return err
	}
	p := d.P[d.Attacker]
	for i, a := range p.Attacks {
		if a.Attacker == zone {
			p.Attacks = append(p.Attacks[:i], p.Attacks[i+1:]...)
			return nil
		}
	}
	return errors.New("it isn't attacking")
}

// EndAttacks locks in the Attacker's attacks. If the defender has a trap ready, they become the
// Responder and may answer first; then the attacks resolve.
func (d *Duel) EndAttacks() error {
	if err := d.attacking(); err != nil {
		return err
	}
	def := 1 - d.Attacker
	if len(d.TrapsReady(def)) > 0 && len(d.Incoming(def)) > 0 {
		d.Responder = def
		return nil
	}
	d.strike()
	return nil
}

func (d *Duel) responding() error {
	if d.Winner >= 0 {
		return errors.New("the duel is over")
	}
	if d.Phase != Battle || d.Responder < 0 {
		return errors.New("only while answering attacks")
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
		d.strike()
	}
	return nil
}

// EndResponse is the Responder done activating traps. The attacks resolve.
func (d *Duel) EndResponse() error {
	if err := d.responding(); err != nil {
		return err
	}
	d.strike()
	return nil
}

// checkDamage destroys p's unit in zone if the damage on it has reached its DEF.
func (d *Duel) checkDamage(p, zone int) {
	if u := d.P[p].Units[zone]; u.Damage >= d.DEF(p, zone) {
		d.destroyUnit(p, zone)
	} else if u.Damage > 0 {
		d.logf("%s's %s has %d damage.", Name(p), u.Card.Name, u.Damage)
	}
}

// strike resolves the Attacker's attacks one at a time, then passes the attack turn on.
func (d *Duel) strike() {
	me, opp := d.Attacker, 1-d.Attacker
	for _, a := range d.P[me].Attacks {
		if !d.canAttack(me, a) {
			continue
		}
		name := d.P[me].Units[a.Attacker].Card.Name
		atk := d.ATK(me, a.Attacker)
		if a.Target == -1 {
			d.logf("%s attacks %s's Headquarters.", name, Name(opp))
			d.damage(opp, atk)
			continue
		}
		if a.Building {
			b := d.P[opp].Buildings[a.Target]
			if b == nil {
				d.logf("%s's target is gone.", name)
				continue
			}
			// buildings don't strike back, and their damage stays
			b.HP = max(0, b.HP-atk)
			d.logf("%s attacks %s's %s: %d damage (%d left).", name, Name(opp), b.Card.Name, atk, b.HP)
			if b.HP == 0 {
				d.destroyBuilding(opp, a.Target)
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
		// MTG-style: both deal their ATK to each other at once, whatever the target's position,
		// and nothing carries over to the Headquarters
		d.P[me].Units[a.Attacker].Damage += d.ATK(opp, a.Target)
		t.Damage += atk
		d.checkDamage(me, a.Attacker)
		d.checkDamage(opp, a.Target)
	}
	d.P[me].Attacks = nil
	if d.settle() {
		return
	}
	d.doneAttacking()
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
				u.Change, u.Damage = false, 0
			}
		}
	}
	d.Turn++
	d.Phase, d.Actions, d.Responder = Plan, [2]int{MaxActions, MaxActions}, -1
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
