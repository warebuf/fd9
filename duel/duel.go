// Package duel is the rules engine (no UI). A bare-bones Yu-Gi-Oh-style duel: you play both sides.
//
// Each side has three rows of 5 slots: units (fight), buildings (stay out with an ongoing effect),
// and spells (spells and set traps). A turn is: draw, Main 1, Battle, Main 2, then the turn passes.
// Once per turn you may normal summon or set one unit; level 5-6 needs 1 tribute, level 7+ needs 2.
// A duel ends when a player hits 0 LP or has to draw from an empty deck.
package duel

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

const (
	StartLP   = 8000
	StartHand = 5
	MaxHand   = 6
	Zones     = 5
)

type Phase int

const (
	Main1 Phase = iota
	Battle
	Main2
)

func (p Phase) String() string { return [...]string{"Main 1", "Battle", "Main 2"}[p] }

type Pos int

const (
	FaceUpAttack Pos = iota
	FaceUpDefense
	FaceDownDefense
)

type UnitSlot struct {
	Card     *CardDef
	Pos      Pos
	Turn     int  // turn it arrived on the field
	Attacked bool // this turn
	Moved    bool // changed position this turn
}

type SpellSlot struct {
	Card *CardDef // always face-down: activated spells resolve straight to the graveyard
	Turn int      // turn it was set
}

type Player struct {
	LP        int
	Deck      []*CardDef // top card is the last element
	Hand      []*CardDef
	Grave     []*CardDef
	Units     [Zones]*UnitSlot
	Buildings [Zones]*CardDef
	Spells    [Zones]*SpellSlot
	Summoned  bool // normal summoned or set a unit this turn
}

// Attack is a declared attack. Target is a zone of the defender's, or -1 for a direct attack.
type Attack struct{ Attacker, Target int }

type Duel struct {
	P       [2]*Player
	Turn    int // starts at 1
	Active  int // whose turn it is
	Phase   Phase
	Winner  int     // -1 while the duel is on
	Pending *Attack // an attack waiting for the defender to answer (trap or pass)
	Log     []string
}

func Name(p int) string { return fmt.Sprintf("Player %d", p+1) }

// New shuffles both decks and deals the opening hands. Player 1 goes first and skips the first draw.
func New(deck0, deck1 []*CardDef, rng *rand.Rand) *Duel {
	d := &Duel{Turn: 1, Winner: -1}
	for i, deck := range [][]*CardDef{deck0, deck1} {
		deck = append([]*CardDef(nil), deck...)
		rng.Shuffle(len(deck), func(a, b int) { deck[a], deck[b] = deck[b], deck[a] })
		d.P[i] = &Player{LP: StartLP, Deck: deck}
	}
	d.logf("Duel start! %s goes first.", Name(0))
	for i := 0; i < StartHand; i++ {
		d.draw(0)
		d.draw(1)
	}
	return d
}

func (d *Duel) logf(format string, a ...any) { d.Log = append(d.Log, fmt.Sprintf(format, a...)) }

func (d *Duel) draw(p int) {
	pl := d.P[p]
	if len(pl.Deck) == 0 {
		d.logf("%s can't draw: deck is empty.", Name(p))
		d.win(1 - p)
		return
	}
	pl.Hand = append(pl.Hand, pl.Deck[len(pl.Deck)-1])
	pl.Deck = pl.Deck[:len(pl.Deck)-1]
}

func (d *Duel) win(p int) {
	if d.Winner < 0 {
		d.Winner = p
		d.logf("%s wins the duel!", Name(p))
	}
}

func (d *Duel) damage(p, n int) {
	pl := d.P[p]
	pl.LP = max(0, pl.LP-n)
	d.logf("%s takes %d damage (LP %d).", Name(p), n, pl.LP)
	if pl.LP == 0 {
		d.win(1 - p)
	}
}

// ATK and DEF include building bonuses.
func (d *Duel) ATK(p, zone int) int { return d.P[p].Units[zone].Card.ATK + 200*d.count(p, UnitATK200) }
func (d *Duel) DEF(p, zone int) int { return d.P[p].Units[zone].Card.DEF + 300*d.count(p, UnitDEF300) }

func (d *Duel) count(p int, e Effect) int {
	n := 0
	for _, b := range d.P[p].Buildings {
		if b != nil && b.Effect == e {
			n++
		}
	}
	return n
}

// Tributes is how many units must be tributed to normal summon or set c.
func Tributes(c *CardDef) int {
	switch {
	case c.Level >= 7:
		return 2
	case c.Level >= 5:
		return 1
	}
	return 0
}

func free[T any](zones *[Zones]*T) int {
	for i, z := range zones {
		if z == nil {
			return i
		}
	}
	return -1
}

func (d *Duel) ready() error {
	if d.Winner >= 0 {
		return errors.New("the duel is over")
	}
	if d.Pending != nil {
		return errors.New("waiting for a response to the attack")
	}
	return nil
}

func (d *Duel) inMain() error {
	if err := d.ready(); err != nil {
		return err
	}
	if d.Phase == Battle {
		return errors.New("only in a main phase")
	}
	return nil
}

func (d *Duel) fromHand(hand int, kinds ...Kind) (*CardDef, error) {
	p := d.P[d.Active]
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

func (d *Duel) takeFromHand(hand int) {
	p := d.P[d.Active]
	p.Hand = append(p.Hand[:hand], p.Hand[hand+1:]...)
}

// Summon normal summons (face-up attack) or sets (face-down defense) a unit from the hand,
// tributing the units in the given zones.
func (d *Duel) Summon(hand int, tributes []int, set bool) error {
	if err := d.inMain(); err != nil {
		return err
	}
	c, err := d.fromHand(hand, Unit)
	if err != nil {
		return err
	}
	p := d.P[d.Active]
	if p.Summoned {
		return errors.New("you already summoned or set a unit this turn")
	}
	if len(tributes) != Tributes(c) {
		return fmt.Errorf("%s needs %d tribute(s)", c.Name, Tributes(c))
	}
	seen := map[int]bool{}
	for _, z := range tributes {
		if z < 0 || z >= Zones || p.Units[z] == nil || seen[z] {
			return errors.New("invalid tribute")
		}
		seen[z] = true
	}
	if len(tributes) == 0 && free(&p.Units) < 0 {
		return errors.New("no free unit zone")
	}
	for _, z := range tributes {
		d.logf("%s tributes %s.", Name(d.Active), p.Units[z].Card.Name)
		p.Grave = append(p.Grave, p.Units[z].Card)
		p.Units[z] = nil
	}
	d.takeFromHand(hand)
	pos := FaceUpAttack
	if set {
		pos = FaceDownDefense
		d.logf("%s sets a unit.", Name(d.Active))
	} else {
		d.logf("%s summons %s.", Name(d.Active), c.Name)
	}
	p.Units[free(&p.Units)] = &UnitSlot{Card: c, Pos: pos, Turn: d.Turn}
	p.Summoned = true
	return nil
}

// Build puts a building from the hand into a building zone.
func (d *Duel) Build(hand int) error {
	if err := d.inMain(); err != nil {
		return err
	}
	c, err := d.fromHand(hand, Building)
	if err != nil {
		return err
	}
	p := d.P[d.Active]
	z := free(&p.Buildings)
	if z < 0 {
		return errors.New("no free building zone")
	}
	d.takeFromHand(hand)
	p.Buildings[z] = c
	d.logf("%s builds %s.", Name(d.Active), c.Name)
	return nil
}

// SetSpell sets a spell or trap from the hand face-down in a spell zone.
func (d *Duel) SetSpell(hand int) error {
	if err := d.inMain(); err != nil {
		return err
	}
	c, err := d.fromHand(hand, Spell, Trap)
	if err != nil {
		return err
	}
	p := d.P[d.Active]
	z := free(&p.Spells)
	if z < 0 {
		return errors.New("no free spell zone")
	}
	d.takeFromHand(hand)
	p.Spells[z] = &SpellSlot{Card: c, Turn: d.Turn}
	d.logf("%s sets a card.", Name(d.Active))
	return nil
}

// CastSpell activates a spell from the hand. It needs a free spell zone, like the real thing.
func (d *Duel) CastSpell(hand int) error {
	if err := d.inMain(); err != nil {
		return err
	}
	c, err := d.fromHand(hand, Spell)
	if err != nil {
		return err
	}
	if free(&d.P[d.Active].Spells) < 0 {
		return errors.New("no free spell zone")
	}
	d.takeFromHand(hand)
	d.resolveSpell(c)
	return nil
}

// CastSetSpell activates a spell set in the given spell zone.
func (d *Duel) CastSetSpell(zone int) error {
	if err := d.inMain(); err != nil {
		return err
	}
	p := d.P[d.Active]
	if zone < 0 || zone >= Zones || p.Spells[zone] == nil {
		return errors.New("no card there")
	}
	c := p.Spells[zone].Card
	if c.Kind != Spell {
		return errors.New("traps are activated when your opponent attacks")
	}
	p.Spells[zone] = nil
	d.resolveSpell(c)
	return nil
}

func (d *Duel) resolveSpell(c *CardDef) {
	me, opp := d.Active, 1-d.Active
	d.logf("%s casts %s.", Name(me), c.Name)
	switch c.Effect {
	case Draw2:
		d.draw(me)
		d.draw(me)
	case Heal1000:
		d.P[me].LP += 1000
		d.logf("%s gains 1000 LP (LP %d).", Name(me), d.P[me].LP)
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
			if b != nil {
				d.logf("%s's %s is destroyed.", Name(opp), b.Name)
				p.Grave = append(p.Grave, b)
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

func (d *Duel) ownUnit(zone int) (*UnitSlot, error) {
	if zone < 0 || zone >= Zones || d.P[d.Active].Units[zone] == nil {
		return nil, errors.New("no unit there")
	}
	return d.P[d.Active].Units[zone], nil
}

// ChangePosition switches a face-up unit between attack and defense. Not on the turn it was
// summoned, after it attacked, or twice in a turn.
func (d *Duel) ChangePosition(zone int) error {
	if err := d.inMain(); err != nil {
		return err
	}
	u, err := d.ownUnit(zone)
	if err != nil {
		return err
	}
	switch {
	case u.Pos == FaceDownDefense:
		return errors.New("flip summon a face-down unit instead")
	case u.Turn == d.Turn:
		return errors.New("it arrived this turn")
	case u.Moved || u.Attacked:
		return errors.New("it already moved or attacked this turn")
	}
	if u.Pos == FaceUpAttack {
		u.Pos = FaceUpDefense
	} else {
		u.Pos = FaceUpAttack
	}
	u.Moved = true
	d.logf("%s switches %s to %s.", Name(d.Active), u.Card.Name, map[Pos]string{FaceUpAttack: "attack", FaceUpDefense: "defense"}[u.Pos])
	return nil
}

// FlipSummon turns a face-down unit face-up in attack position. Not on the turn it was set.
func (d *Duel) FlipSummon(zone int) error {
	if err := d.inMain(); err != nil {
		return err
	}
	u, err := d.ownUnit(zone)
	if err != nil {
		return err
	}
	switch {
	case u.Pos != FaceDownDefense:
		return errors.New("it is already face-up")
	case u.Turn == d.Turn:
		return errors.New("it was set this turn")
	}
	u.Pos, u.Moved = FaceUpAttack, true
	d.logf("%s flip summons %s.", Name(d.Active), u.Card.Name)
	return nil
}

func (d *Duel) HasUnits(p int) bool { return d.P[p].Units != [Zones]*UnitSlot{} }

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

// Attack declares an attack. target is a defender's unit zone, or -1 to attack directly (only
// when the defender has no units). If the defender has a trap ready, the attack waits in
// Pending until Respond is called.
func (d *Duel) Attack(zone, target int) error {
	if err := d.ready(); err != nil {
		return err
	}
	if d.Phase != Battle {
		return errors.New("only in the battle phase")
	}
	u, err := d.ownUnit(zone)
	if err != nil {
		return err
	}
	if u.Pos != FaceUpAttack {
		return errors.New("only attack-position units can attack")
	}
	if u.Attacked {
		return errors.New("it already attacked this turn")
	}
	opp := d.P[1-d.Active]
	if target == -1 {
		if d.HasUnits(1 - d.Active) {
			return errors.New("can't attack directly while the opponent has units")
		}
		d.logf("%s attacks %s directly.", u.Card.Name, Name(1-d.Active))
	} else {
		if target < 0 || target >= Zones || opp.Units[target] == nil {
			return errors.New("no unit to attack there")
		}
		name := "a face-down unit"
		if opp.Units[target].Pos != FaceDownDefense {
			name = opp.Units[target].Card.Name
		}
		d.logf("%s attacks %s.", u.Card.Name, name)
	}
	u.Attacked = true
	a := &Attack{zone, target}
	if len(d.TrapsReady(1-d.Active)) > 0 {
		d.Pending = a
		return nil
	}
	d.resolveAttack(a)
	return nil
}

// Respond answers the pending attack: activate the trap in the given spell zone, or -1 to pass.
func (d *Duel) Respond(zone int) error {
	a := d.Pending
	if a == nil {
		return errors.New("no attack to respond to")
	}
	if zone == -1 {
		d.Pending = nil
		d.resolveAttack(a)
		return nil
	}
	def := 1 - d.Active
	ok := false
	for _, z := range d.TrapsReady(def) {
		ok = ok || z == zone
	}
	if !ok {
		return errors.New("that trap can't be activated")
	}
	d.Pending = nil
	pl := d.P[def]
	c := pl.Spells[zone].Card
	pl.Spells[zone] = nil
	pl.Grave = append(pl.Grave, c)
	d.logf("%s activates %s!", Name(def), c.Name)
	switch c.Effect {
	case DestroyAttacker:
		d.destroyUnit(d.Active, a.Attacker)
	case NegateAttack:
		d.logf("The attack is negated and the battle phase ends.")
		d.Phase = Main2
	}
	return nil
}

func (d *Duel) resolveAttack(a *Attack) {
	me, opp := d.Active, 1-d.Active
	atk := d.ATK(me, a.Attacker)
	if a.Target == -1 {
		d.damage(opp, atk)
		return
	}
	t := d.P[opp].Units[a.Target]
	if t.Pos == FaceDownDefense {
		t.Pos = FaceUpDefense
		d.logf("The face-down unit is %s.", t.Card.Name)
	}
	if t.Pos == FaceUpAttack {
		tatk := d.ATK(opp, a.Target)
		switch {
		case atk > tatk:
			d.destroyUnit(opp, a.Target)
			d.damage(opp, atk-tatk)
		case atk < tatk:
			d.destroyUnit(me, a.Attacker)
			d.damage(me, tatk-atk)
		case atk > 0:
			d.destroyUnit(me, a.Attacker)
			d.destroyUnit(opp, a.Target)
		}
		return
	}
	tdef := d.DEF(opp, a.Target)
	switch {
	case atk > tdef:
		d.destroyUnit(opp, a.Target)
	case atk < tdef:
		d.damage(me, tdef-atk)
	}
}

// NextPhase moves Main 1 -> Battle -> Main 2 -> next player's turn. The first turn has no battle.
func (d *Duel) NextPhase() error {
	if err := d.ready(); err != nil {
		return err
	}
	switch {
	case d.Phase == Main1 && d.Turn == 1:
		d.Phase = Main2
	case d.Phase == Main2:
		d.endTurn()
	default:
		d.Phase++
	}
	return nil
}

func (d *Duel) endTurn() {
	p := d.P[d.Active]
	for len(p.Hand) > MaxHand {
		c := p.Hand[0]
		p.Hand = p.Hand[1:]
		p.Grave = append(p.Grave, c)
		d.logf("%s discards %s (hand limit %d).", Name(d.Active), c.Name, MaxHand)
	}
	for _, pl := range d.P {
		pl.Summoned = false
		for _, u := range pl.Units {
			if u != nil {
				u.Attacked, u.Moved = false, false
			}
		}
	}
	d.Active = 1 - d.Active
	d.Turn++
	d.Phase = Main1
	d.logf("— Turn %d: %s —", d.Turn, Name(d.Active))
	if n := d.count(d.Active, Regen300); n > 0 {
		d.P[d.Active].LP += 300 * n
		d.logf("%s's Shrine restores %d LP (LP %d).", Name(d.Active), 300*n, d.P[d.Active].LP)
	}
	d.draw(d.Active)
}
