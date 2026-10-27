# fd9 · Card table

A sandbox card table in Go ([Ebitengine](https://ebitengine.org)). There are **no rules in the code**: you place, move, edit and remove cards by hand, for both players.

    go run .

- `table/`: the table (hands, slots, action counters) and the card pool in `cards.go`. **All names and numbers are placeholders.**
- `main.go`: draws the table and turns clicks into edits.

## The table

Each side has a hand and three rows of 5 slots: **units**, **buildings**, and **spells** (spells and traps). Each player starts with a **Headquarters** (40 HP) in the middle building slot and an action counter (now / max, both 2), and a shuffled 20-card deck (6 Soldiers, 5 Knights, Shieldbearer, Sentinel, Bulwark, Sparkling, 2 Batteries, Library, Sharpen, Fortify).

The one automatic thing: when a unit with a type (e.g. Lightning) lands in its owner's unit row from anywhere but another unit slot, that player's Headquarters gains a charge of that type. You can edit these on the Headquarters like any other number.

**Attack phase:** "attacks first" beside a player's name marks who starts the attack phase. It starts on Player 1; click it (or press B) to give it to the other player.

## Controls

- **Add a card:** click an empty slot or a hand, then pick a card from the list on the right.
- **Edit a card:** click it, then use − / + for ATK, HP, charges and cost.
- **Move a card:** click it, then click an empty slot or either hand.
- **Deck:** Draw, Draw spell (a random spell from the deck) and Shuffle beside each spell row. A selected card can go back on top of its owner's deck (T).
- **Remove a card:** Remove, or Delete / Backspace.
- **Actions:** − / + beside each building row change actions now and max; Refill sets now to max.
- **First attacker:** click "attacks first", or Switch first attacker (B), to move it to the other player.
- Shift = steps of 5, Ctrl/Cmd+Z = undo, Esc = deselect, Reset table = start over (undoable).
