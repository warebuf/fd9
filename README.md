# fd9 · Card table

A sandbox card table in Go ([Ebitengine](https://ebitengine.org)). There are **no rules in the code**: you place, move, edit and remove cards by hand, for both players.

    go run .

- `table/`: the table (hands, slots, lines, tokens) and the card pool in `cards.go`. **All names and numbers are placeholders.**
- `main.go`: draws the table and turns clicks into edits; `saves.go`: saved lines.

## The table

Each side has a hand and three rows of 5 slots: **units**, **buildings**, and **spells** (spells and traps). Each player starts with a **Headquarters** (40 HP) in the middle building slot, **10 tokens** (max 10), and a 17-card deck (6 Soldiers, 5 Knights, Shieldbearer, Sentinel, Wilfork, Sparkling, Sharpen, Fortify) shuffled and dealt into **lines**.

The one automatic thing: when a unit lands in its owner's unit row from anywhere but another unit slot (a summon), that player's **max tokens** go up by 1 (Max +1 on the card) You can edit a unit's max tokens like any other number. Playing a card costs **5 tokens per point of cost** (1 cost = 5, 2 cost = 10); you take those off yourself with the − beside your tokens.

**Archetypes:** every card can belong to an archetype, like a genre: **I** (all the units so far) or **II** (no cards yet); cards with none are **Neutral**. They're labels only. The deck editor can filter its cards by archetype.

**Tokens:** each player starts with 10 tokens and a max of 10. Refill sets tokens back to max (a new turn). Cards can **consume** tokens, removing them.

**Lines:** like lines in hockey, each player's deck is split into lines, four to start (5, 5, 5 and 2) (shuffled each game), and your hand is one of them: pick a line and it becomes your hand. Picking another line puts the hand back in its own line, minus whatever you played from it, and brings the new line out; a line with nothing left is dropped when you switch away from it. Lines can be any size and there can be any number of them; set them up in the line editor. **Redeal** gathers a player's lines and hand, shuffles them, and deals new lines of 5 (the last takes what's left).

**Attack phase:** "attacks first" beside a player's name marks who starts the attack phase. It starts on Player 1; click it (or press B) to give it to the other player.

## Controls

- **Add a card:** click an empty slot or a hand, then pick a card from the list on the right.
- **Edit a card:** click it, then use − / + for ATK, HP, charges, cost and (units) max tokens.
- **Move a card:** click it, then click an empty slot or either hand.
- **Lines:** beside each spell row is a button per line (hover to see its cards, click to make it the hand; the one in hand is outlined), and Redeal deals that player's remaining cards into new lines of 5 (undoable). **Edit lines** (bottom right) opens the line editor: pick a player, click a card, then Move here on another line or New line; a line left empty is removed. Each line there has a Pick button too, and the one in hand can be edited like the rest. A selected card on the table can go into any of its owner's lines, or a new one.
- **Saved lines:** in the line editor, type a name and Save to keep the shown player's lines (the hand counts as its line). Load puts a saved lineup on the shown player, replacing their lines and hand (undoable). Saves keep card names only, not edited numbers, and live in `lines.json` in your config directory (`~/.config/fd9/` on Linux); saving under an existing name replaces it.
- **Decks:** **Decks** (bottom right, beside Edit lines) opens the deck editor over the board: every card as a tile on top (left-click adds one, right-click takes one out; cards in the deck show a ×count), and the deck itself below (click a card to take one out). Hover a card to read it in the panel. Name the deck and Save. Each saved deck has **Load** (gives the chosen player that deck, shuffled and dealt into lines, and empties their hand; undoable), **Edit** (copies it into the editor) and **Del** (click twice). The starter deck is always listed. Saved decks live in `decks.json` next to `lines.json`.
- **Remove a card:** Remove, or Delete / Backspace.
- **Tokens:** beside each building row; − / + change tokens and max, Refill sets tokens to max.
- **First attacker:** click "attacks first", or Switch first attacker (B), to move it to the other player.
- Shift = steps of 5, Ctrl/Cmd+Z = undo, Esc = deselect (or close the line editor), Reset table = start over (undoable).
