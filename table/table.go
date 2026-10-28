// Package table is a sandbox card table: no rules, just cards you place, move, edit and remove
// by hand. You play both sides.
//
// Each side has a hand and three rows of 5 slots: units, buildings, and spells (spells and traps).
// Each player starts with a Headquarters in the middle building slot, an action counter, and
// their deck split into lines. On a turn you draw one whole line; it is then gone.
package table

import (
	"errors"
	"slices"
)

const (
	Zones      = 5
	HQZone     = Zones / 2
	StartHQ    = 40
	StartMaxAP = 2 // starting max actions per player
	StartLines = 4 // the starter deck is split into this many lines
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
	Name    string
	Kind    Kind
	Type    string // e.g. "Lightning"; units only
	Cost    int
	ATK     int
	HP      int
	Charges int
	// TypeCharges counts charges by unit type, e.g. "Lightning". The Headquarters gains one of a
	// unit's type whenever its owner summons that unit.
	TypeCharges map[string]int
	Text        string // what the card does; empty for vanilla cards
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
	Lines      [][]*Card // the deck, split into lines; drawing a line empties it
	Hand       []*Card
	Field      [3][Zones]*Card // indexed by Row-1: spells, buildings, units
	Actions    int
	MaxActions int
}

type Table struct {
	P [2]*Side
	// FirstAttacker is the player who starts the attack phase; Player 1 (0) to begin with.
	FirstAttacker int
}

// New sets up the table, with the StarterDeck split into StartLines lines for each player.
func New() *Table {
	t := &Table{}
	for i := range t.P {
		t.P[i] = &Side{Lines: split(StarterDeck(), StartLines), Actions: StartMaxAP, MaxActions: StartMaxAP}
		t.P[i].Field[Buildings-1][HQZone] = Make(Headquarters)
	}
	return t
}

// split deals cards round-robin into n lines, so each line gets a mix.
func split(cards []*Card, n int) [][]*Card {
	lines := make([][]*Card, n)
	for i, c := range cards {
		lines[i%n] = append(lines[i%n], c)
	}
	return lines
}

// DrawLine moves every card in p's line i to their hand; the line is then gone.
func (t *Table) DrawLine(p, i int) error {
	s := t.P[p]
	if i < 0 || i >= len(s.Lines) {
		return errors.New("no such line")
	}
	s.Hand = append(s.Hand, s.Lines[i]...)
	s.Lines = slices.Delete(s.Lines, i, i+1)
	return nil
}

// MoveInLines moves card j of p's line from to the end of line to. A to of len(Lines) starts a
// new line. A line left empty is removed.
func (t *Table) MoveInLines(p, from, j, to int) error {
	s := t.P[p]
	if from < 0 || from >= len(s.Lines) || j < 0 || j >= len(s.Lines[from]) || to < 0 || to > len(s.Lines) {
		return errors.New("no such card")
	}
	c := s.Lines[from][j]
	s.Lines[from] = slices.Delete(s.Lines[from], j, j+1)
	if to == len(s.Lines) {
		s.Lines = append(s.Lines, nil)
	}
	s.Lines[to] = append(s.Lines[to], c)
	if len(s.Lines[from]) == 0 {
		s.Lines = slices.Delete(s.Lines, from, from+1)
	}
	return nil
}

// ToLine puts the card at s at the end of p's line i. An i of len(Lines) starts a new line.
func (t *Table) ToLine(s Spot, p, i int) error {
	if i < 0 || i > len(t.P[p].Lines) {
		return errors.New("no such line")
	}
	c := t.Remove(s)
	if c == nil {
		return errors.New("no card there")
	}
	if i == len(t.P[p].Lines) {
		t.P[p].Lines = append(t.P[p].Lines, nil)
	}
	t.P[p].Lines[i] = append(t.P[p].Lines[i], c)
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
	if c.TypeCharges != nil {
		n.TypeCharges = map[string]int{}
		for k, v := range c.TypeCharges {
			n.TypeCharges[k] = v
		}
	}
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

// summoned gives p's Headquarters a charge of c's type when c lands in a unit slot at s.
func (t *Table) summoned(s Spot, c *Card) {
	if s.Row != Units || c.Kind != Unit || c.Type == "" {
		return
	}
	hq := t.HQ(s.Player)
	if hq == nil {
		return
	}
	if hq.TypeCharges == nil {
		hq.TypeCharges = map[string]int{}
	}
	hq.TypeCharges[c.Type]++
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
