# fd9 · Card table

A sandbox card table in Go ([Ebitengine](https://ebitengine.org)). There are **no rules in the code**: you place, move, edit and remove cards by hand, for both players.

    go run .

- `table/`: the table (hands, slots, lines, tokens) and the card pool in `cards.go`. **All names and numbers are placeholders.**
- `main.go`: draws the table and turns clicks into edits; `saves.go`: saved lines.

## The table

Each side has a hand and three rows of 5 slots: **units**, **buildings**, and **spells** (spells and traps). Each player starts with a **Headquarters** (40 HP) in the middle building slot, **10 tokens**, and a 19-card deck (6 Soldiers, 5 Knights, Shieldbearer, Sentinel, Bulwark, Sparkling, 2 Batteries, Sharpen, Fortify) shuffled and dealt into **lines**.

The one automatic thing: when a unit lands in its owner's unit row from anywhere but another unit slot, that player gains the unit's **tokens** (shown as Tok on the card; every unit is 1 for now). You can edit a unit's tokens like any other number.

**Tokens and actions:** every 5 tokens gives 1 action per turn, so 10 tokens is 2 actions. Taking an action **occupies** a token until Refill (the new turn). Cards can **consume** a token, removing it for good: at 9 tokens you get 1 action a turn. Consuming takes free tokens first.

**Lines:** like lines in hockey, each player's deck is split into lines, four to start (5, 5, 5 and 4) (shuffled each game), and your hand is one of them: pick a line and it becomes your hand. Picking another line puts the hand back in its own line, minus whatever you played from it, and brings the new line out; a line with nothing left is dropped when you switch away from it. Lines can be any size and there can be any number of them; set them up in the line editor. **Redeal** gathers a player's lines and hand, shuffles them, and deals new lines of 5 (the last takes what's left).

**Attack phase:** "attacks first" beside a player's name marks who starts the attack phase. It starts on Player 1; click it (or press B) to give it to the other player.

## Controls

- **Add a card:** click an empty slot or a hand, then pick a card from the list on the right.
- **Edit a card:** click it, then use − / + for ATK, HP, charges, cost and (units) tokens.
- **Move a card:** click it, then click an empty slot or either hand.
- **Lines:** beside each spell row is a button per line (hover to see its cards, click to make it the hand; the one in hand is outlined), and Redeal deals that player's remaining cards into new lines of 5 (undoable). **Edit lines** (bottom right) opens the line editor: pick a player, click a card, then Move here on another line or New line; a line left empty is removed. Each line there has a Pick button too, and the one in hand can be edited like the rest. A selected card on the table can go into any of its owner's lines, or a new one.
- **Saved lines:** in the line editor, type a name and Save to keep the shown player's lines (the hand counts as its line). Load puts a saved lineup on the shown player, replacing their lines and hand (undoable). Saves keep card names only, not edited numbers, and live in `lines.json` in your config directory (`~/.config/fd9/` on Linux); saving under an existing name replaces it.
- **Remove a card:** Remove, or Delete / Backspace.
- **Tokens:** beside each building row. Act takes an action (occupies a token), Refill frees every occupied token, and − / + beside the tokens remove one for good (consume) or add one.
- **First attacker:** click "attacks first", or Switch first attacker (B), to move it to the other player.
- Shift = steps of 5, Ctrl/Cmd+Z = undo, Esc = deselect (or close the line editor), Reset table = start over (undoable).
