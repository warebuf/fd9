package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// Saved lines: named lineups, each a list of lines of card names, kept in lines.json in the
// user's config directory (~/.config/fd9 on Linux).

const maxSaveName = 24

func savesPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "fd9", "lines.json"), nil
}

// readSaves reads the saved lineups; none saved yet is not an error.
func readSaves() (map[string][][]string, error) {
	saves := map[string][][]string{}
	path, err := savesPath()
	if err != nil {
		return saves, err
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return saves, nil
	}
	if err != nil {
		return saves, err
	}
	return saves, json.Unmarshal(b, &saves)
}

func writeSaves(saves map[string][][]string) error {
	path, err := savesPath()
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(saves, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// saveNames lists the saved lineups, sorted.
func (g *Game) saveNames() []string { return slices.Sorted(maps.Keys(g.saves)) }

// saveLines saves the shown player's lines under the name typed in the field, replacing a save
// of the same name.
func (g *Game) saveLines() {
	name := strings.TrimSpace(g.saveName)
	if name == "" {
		g.msg = "type a name to save under"
		return
	}
	g.saves[name] = g.t.LineNames(g.linesP)
	if err := writeSaves(g.saves); err != nil {
		g.msg = "couldn't save: " + err.Error()
		return
	}
	g.typing, g.msg = false, ""
}

// loadLines replaces the shown player's lines with a saved lineup, and empties their hand.
func (g *Game) loadLines(name string) {
	lines := g.saves[name]
	g.edit(func() error { return g.t.SetLines(g.linesP, lines) })
	g.lineSel = nil
}

// typeName edits the save-name field with this frame's typing.
func (g *Game) typeName(backspace bool) {
	if backspace && g.saveName != "" {
		r := []rune(g.saveName)
		g.saveName = string(r[:len(r)-1])
	}
	for _, r := range ebiten.AppendInputChars(nil) {
		if r >= ' ' && len([]rune(g.saveName)) < maxSaveName {
			g.saveName += string(r)
		}
	}
}

// savesLayout places the saves section of the line editor, below the lines: the name field (with
// Save beside it), and the y of the first saved lineup.
func (g *Game) savesLayout() (field rect, listY float32) {
	_, end := g.layoutLines()
	if g.lineSel != nil {
		end += 30 // the New line button
	}
	return rect{panelX, end + 34, panelW - 86, 26}, end + 68
}
