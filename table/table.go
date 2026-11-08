// Package table is a sandbox card table: no rules, just cards you place, move, edit and remove
// by hand. You play both sides.
//
// Each side has a hand and three rows of 5 slots: units, buildings, and spells (spells and traps).
// Each player starts with a Headquarters in the middle building slot, tokens, and
// their deck split into lines. The hand is one line: picking another line puts the hand back in
// its line and brings the new one out. Redealing shuffles the lines and hand into new lines.
package table

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
)

const (
	Zones    = 5
	HQZone   = Zones / 2
	StartHQ  = 40
	LineSize = 5 // decks are dealt into lines of this many cards

	StartTokens   = 10 // tokens (and max tokens) each player starts with
	TokensPerCost = 5  // tokens spent per point of Cost: a 2-cost unit spends 10
)

type Kind int

const (
	Unit Kind = iota
	Building
	Spell
	Trap
)

func (k Kind) String() string { return [...]string{"Unit", "Building", "Spell", "Trap"}[k] }

// Card is one card on the table. Every number is yours to edit.
type Card struct {
	Name      string
	Kind      Kind
	Archetype string // e.g. ArchetypeI; empty is Neutral
	Cost      int
	ATK       int
	HP        int
	Charges   int
	// When a unit is summoned, its owner's max tokens go up by MaxTokens. Playing a card costs
	// Cost*TokensPerCost tokens, which you take off by hand.
	MaxTokens int
	Limit     int    // most copies a deck may have; 0 is no limit
	Text      string // what the card does; empty for vanilla cards
}

type Row int

const (
	Hand Row = iota
	Spells
	Buildings
	Units
)

func (r Row) String() string { return [...]string{"hand", "spell row", "building row", "unit row"}[r] }

// Spot is a place on the table. For the hand, Idx is a position in the hand.
type Spot struct {
	Player int
	Row    Row
	Idx    int
}

type Side struct {
	Lines [][]*Card // the deck, split into lines
	// Active is the line in hand, or -1. Its cards are Hand; Lines[Active] stays empty.
	Active    int
	Hand      []*Card
	Field     [3][Zones]*Card // indexed by Row-1: spells, buildings, units
	Tokens    int
	MaxTokens int
}

// Consume removes n tokens.
func (s *Side) Consume(n int) { s.Tokens = max(0, s.Tokens-n) }

// Refill sets tokens back to max, for a new turn.
func (s *Side) Refill() { s.Tokens = s.MaxTokens }

type Table struct {
	P [2]*Side
	// FirstAttacker is the player who starts the attack phase; Player 1 (0) to begin with.
	FirstAttacker int
}

// New sets up the table, with a StarterDeck shuffled and dealt into lines for each player.
func New(rng *rand.Rand) *Table {
	t := &Table{}
	for i := range t.P {
		t.P[i] = &Side{Lines: deal(StarterDeck(), rng), Active: -1, Tokens: StartTokens, MaxTokens: StartTokens}
		t.P[i].Field[Buildings-1][HQZone] = Make(Headquarters)
	}
	return t
}

// deal shuffles cards into lines of LineSize; the last line takes what's left over.
func deal(cards []*Card, rng *rand.Rand) [][]*Card {
	rng.Shuffle(len(cards), func(a, b int) { cards[a], cards[b] = cards[b], cards[a] })
	var lines [][]*Card
	for c := range slices.Chunk(cards, LineSize) {
		lines = append(lines, c)
	}
	return lines
}

// Redeal gathers p's lines and hand, shuffles them, and deals them into new lines of LineSize.
// No line is in hand afterwards.
func (t *Table) Redeal(p int, rng *rand.Rand) {
	s := t.P[p]
	cards := slices.Concat(append(s.Lines, s.Hand)...)
	s.Lines, s.Hand, s.Active = deal(cards, rng), nil, -1
}

// Line is the cards in line i: the hand, if i is the line in hand.
func (s *Side) Line(i int) []*Card {
	if i == s.Active {
		return s.Hand
	}
	return s.Lines[i]
}

func (s *Side) setLine(i int, cs []*Card) {
	if i == s.Active {
		s.Hand = cs
	} else {
		s.Lines[i] = cs
	}
}

// dropLine removes line i, if it is empty and not in hand.
func (s *Side) dropLine(i int) {
	if i == s.Active || len(s.Lines[i]) > 0 {
		return
	}
	s.Lines = slices.Delete(s.Lines, i, i+1)
	if s.Active > i {
		s.Active--
	}
}

// PickLine makes p's line i their hand. The hand goes back to its own line, minus the cards
// played from it; a line with nothing left is dropped. A hand that isn't from a line becomes a
// new line.
func (t *Table) PickLine(p, i int) error {
	s := t.P[p]
	if i < 0 || i >= len(s.Lines) {
		return errors.New("no such line")
	}
	if i == s.Active {
		return nil
	}
	old := s.Active
	switch {
	case old >= 0:
		s.Lines[old] = s.Hand
	case len(s.Hand) > 0:
		s.Lines = append(s.Lines, s.Hand)
	}
	s.Hand, s.Lines[i], s.Active = s.Lines[i], nil, i
	if old >= 0 {
		s.dropLine(old)
	}
	return nil
}

// MoveInLines moves card j of p's line from to the end of line to. A to of len(Lines) starts a
// new line. A line left empty is removed, unless it is in hand.
func (t *Table) MoveInLines(p, from, j, to int) error {
	s := t.P[p]
	if from < 0 || from >= len(s.Lines) || j < 0 || j >= len(s.Line(from)) || to < 0 || to > len(s.Lines) {
		return errors.New("no such card")
	}
	c := s.Line(from)[j]
	s.setLine(from, slices.Delete(s.Line(from), j, j+1))
	if to == len(s.Lines) {
		s.Lines = append(s.Lines, nil)
	}
	s.setLine(to, append(s.Line(to), c))
	s.dropLine(from)
	return nil
}

// ToLine puts the card at s at the end of p's line i. An i of len(Lines) starts a new line.
func (t *Table) ToLine(s Spot, p, i int) error {
	side := t.P[p]
	if i < 0 || i > len(side.Lines) {
		return errors.New("no such line")
	}
	c := t.Remove(s)
	if c == nil {
		return errors.New("no card there")
	}
	if i == len(side.Lines) {
		side.Lines = append(side.Lines, nil)
	}
	side.setLine(i, append(side.Line(i), c))
	return nil
}

// LineNames lists p's lines by card name, the line in hand included, for saving.
func (t *Table) LineNames(p int) [][]string {
	s := t.P[p]
	var names [][]string
	for i := range s.Lines {
		var l []string
		for _, c := range s.Line(i) {
			l = append(l, c.Name)
		}
		names = append(names, l)
	}
	return names
}

// SetLines replaces p's lines with fresh cards by name, and empties their hand. Empty lines are
// skipped.
func (t *Table) SetLines(p int, names [][]string) error {
	var lines [][]*Card
	for _, l := range names {
		var line []*Card
		for _, n := range l {
			tmpl := ByName(n)
			if tmpl == nil {
				return fmt.Errorf("no card called %q", n)
			}
			line = append(line, Make(tmpl))
		}
		if len(line) > 0 {
			lines = append(lines, line)
		}
	}
	s := t.P[p]
	s.Lines, s.Hand, s.Active = lines, nil, -1
	return nil
}

// SetDeck gives p a new deck of fresh cards by name, shuffled and dealt into lines, and empties
// their hand.
func (t *Table) SetDeck(p int, names []string, rng *rand.Rand) error {
	var cards []*Card
	for _, n := range names {
		tmpl := ByName(n)
		if tmpl == nil {
			return fmt.Errorf("no card called %q", n)
		}
		cards = append(cards, Make(tmpl))
	}
	s := t.P[p]
	s.Lines, s.Hand, s.Active = deal(cards, rng), nil, -1
	return nil
}

// SwitchFirstAttacker gives the first attack to the other player.
func (t *Table) SwitchFirstAttacker() { t.FirstAttacker = 1 - t.FirstAttacker }

// Clone returns a deep copy, for undo.
func (t *Table) Clone() *Table {
	c := &Table{FirstAttacker: t.FirstAttacker}
	for i, s := range t.P {
		n := *s
		n.Hand, n.Lines = nil, nil
		for _, h := range s.Hand {
			n.Hand = append(n.Hand, copyCard(h))
		}
		for _, l := range s.Lines {
			var nl []*Card
			for _, h := range l {
				nl = append(nl, copyCard(h))
			}
			n.Lines = append(n.Lines, nl)
		}
		for r := range n.Field {
			for z := range n.Field[r] {
				n.Field[r][z] = copyCard(s.Field[r][z])
			}
		}
		c.P[i] = &n
	}
	return c
}

func copyCard(c *Card) *Card {
	if c == nil {
		return nil
	}
	n := *c
	return &n
}

// Copy returns a deep copy of c.
func Copy(c *Card) *Card { return copyCard(c) }

func (t *Table) valid(s Spot) bool {
	if s.Player != 0 && s.Player != 1 {
		return false
	}
	if s.Row == Hand {
		return s.Idx >= 0 && s.Idx <= len(t.P[s.Player].Hand)
	}
	return s.Row >= Spells && s.Row <= Units && s.Idx >= 0 && s.Idx < Zones
}

// At is the card at s, or nil.
func (t *Table) At(s Spot) *Card {
	if !t.valid(s) {
		return nil
	}
	side := t.P[s.Player]
	if s.Row == Hand {
		if s.Idx == len(side.Hand) {
			return nil
		}
		return side.Hand[s.Idx]
	}
	return side.Field[s.Row-1][s.Idx]
}

// Put places c at s: an empty field slot, or the end of a hand. A unit put in a unit slot is
// summoned.
func (t *Table) Put(s Spot, c *Card) error {
	if err := t.place(s, c); err != nil {
		return err
	}
	t.summoned(s, c)
	return nil
}

// summoned runs what happens when c lands in a unit slot at s: p's max tokens go up by c's, an
// archetype II unit gives each of p's Outposts a charge, and a Squire draws an Outpost from p's
// lines if p has none on the field.
func (t *Table) summoned(s Spot, c *Card) {
	if s.Row != Units || c.Kind != Unit {
		return
	}
	side := t.P[s.Player]
	side.MaxTokens += c.MaxTokens
	if c.Archetype != ArchetypeII {
		return
	}
	outposts := 0
	for _, row := range side.Field {
		for _, b := range row {
			if b != nil && b.Name == Outpost.Name {
				b.Charges++
				outposts++
			}
		}
	}
	if c.Name == Squire.Name && outposts == 0 {
		side.draw(Outpost.Name)
	}
}

// draw moves the first card called name from s's lines (not the one in hand) to the end of the
// hand, if there is one. A line left empty is removed.
func (s *Side) draw(name string) {
	for i, l := range s.Lines {
		if i == s.Active {
			continue
		}
		if j := slices.IndexFunc(l, func(c *Card) bool { return c.Name == name }); j >= 0 {
			s.Hand = append(s.Hand, l[j])
			s.Lines[i] = slices.Delete(l, j, j+1)
			s.dropLine(i)
			return
		}
	}
}

func (t *Table) place(s Spot, c *Card) error {
	if !t.valid(s) {
		return errors.New("no such spot")
	}
	side := t.P[s.Player]
	if s.Row == Hand {
		side.Hand = append(side.Hand, c)
		return nil
	}
	if side.Field[s.Row-1][s.Idx] != nil {
		return errors.New("that slot is taken")
	}
	side.Field[s.Row-1][s.Idx] = c
	return nil
}

// Remove takes the card at s off the table and returns it.
func (t *Table) Remove(s Spot) *Card {
	c := t.At(s)
	if c == nil {
		return nil
	}
	side := t.P[s.Player]
	if s.Row == Hand {
		side.Hand = append(side.Hand[:s.Idx], side.Hand[s.Idx+1:]...)
	} else {
		side.Field[s.Row-1][s.Idx] = nil
	}
	return c
}

// Move moves the card at from to an empty field slot or a hand (either player's). A unit moved
// into a unit slot from anywhere but another unit slot is summoned.
func (t *Table) Move(from, to Spot) error {
	c := t.At(from)
	if c == nil {
		return errors.New("no card there")
	}
	if to.Row != Hand && t.At(to) != nil {
		return errors.New("that slot is taken")
	}
	if !t.valid(to) && to.Row != Hand {
		return errors.New("no such spot")
	}
	t.Remove(from)
	if to.Row == Hand {
		to.Idx = len(t.P[to.Player].Hand)
	}
	if err := t.place(to, c); err != nil {
		return err
	}
	if from.Row != Units {
		t.summoned(to, c)
	}
	return nil
}

// HQ returns p's Headquarters, wherever it is, or nil.
func (t *Table) HQ(p int) *Card {
	for _, row := range t.P[p].Field {
		for _, c := range row {
			if c != nil && c.Name == Headquarters.Name {
				return c
			}
		}
	}
	return nil
}
