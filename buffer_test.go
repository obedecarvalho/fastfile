package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestBufferNavigationAndFilter(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"alpha", "beta", "gamma"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	c, err := loadColumn(dir, "", false, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	m := model{columns: []column{c}, start: -1, width: 120, height: 12}
	press := func(key tea.KeyMsg) tea.Cmd {
		t.Helper()
		updated, cmd := m.Update(key)
		m = updated.(model)
		return cmd
	}
	runeKey := func(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }
	press(runeKey("b"))
	press(tea.KeyMsg{Type: tea.KeyDown})
	press(runeKey("b"))
	if len(m.buffer) != 2 || !strings.Contains(m.View(), "★") {
		t.Fatal("items should be added and marked")
	}
	press(tea.KeyMsg{Type: tea.KeySpace})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b")})
	if !m.bufferOpen || !m.bufferFocus || !strings.Contains(m.View(), "Buffer") || m.bufferPath() != filepath.Join(dir, "alpha") {
		t.Fatal("buffer should be visible and focused")
	}
	if !strings.Contains(m.View(), "> alpha") || strings.Contains(m.View(), "> "+filepath.Join(dir, "alpha")) {
		t.Fatal("buffer should show paths relative to the starting directory")
	}
	press(tea.KeyMsg{Type: tea.KeyDown})
	if m.bufferPath() != filepath.Join(dir, "beta") {
		t.Fatal("buffer selection did not move")
	}
	press(runeKey("/"))
	press(runeKey("ALPHA"))
	press(tea.KeyMsg{Type: tea.KeyEnter})
	if m.bufferPath() != filepath.Join(dir, "alpha") || len(m.bufferMatches()) != 1 {
		t.Fatal("buffer filter should be case insensitive")
	}
	press(runeKey("b"))
	if len(m.buffer) != 1 || m.bufferFilter != "ALPHA" || !strings.Contains(m.View(), "(no matches)") {
		t.Fatal("removal should preserve filter")
	}
	press(tea.KeyMsg{Type: tea.KeyEsc})
	if m.bufferPath() != filepath.Join(dir, "beta") {
		t.Fatal("escape should clear buffer filter")
	}
	if cmd := press(runeKey("v")); cmd == nil {
		t.Fatal("view should launch for a regular buffered file")
	}
	if cmd := press(runeKey(" ")); cmd != nil || m.selected {
		t.Fatal("space must not select a buffered item")
	}
	press(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.bufferFocus || m.focus != 0 {
		t.Fatal("enter must not navigate")
	}
	if err := os.Remove(filepath.Join(dir, "beta")); err != nil {
		t.Fatal(err)
	}
	press(runeKey("e"))
	if !strings.Contains(m.message, "inaccessible") || len(m.buffer) != 1 {
		t.Fatal("missing item should remain in buffer and report an error")
	}
	press(tea.KeyMsg{Type: tea.KeySpace})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f")})
	if m.bufferFocus {
		t.Fatal("tab should return focus to files")
	}
	press(tea.KeyMsg{Type: tea.KeySpace})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b")})
	if !m.bufferOpen || !m.bufferFocus {
		t.Fatal("Space b should focus the open buffer")
	}
	press(tea.KeyMsg{Type: tea.KeySpace})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b")})
	if m.bufferOpen {
		t.Fatal("Space b should close the focused buffer")
	}
}

func TestBufferPathsUseStartingDirectory(t *testing.T) {
	root := t.TempDir()
	m := model{initialDir: root, columns: []column{{path: filepath.Dir(root)}}}
	path := filepath.Join(root, "nested", "file")
	if got := m.bufferDisplayPath(path); got != filepath.Join("nested", "file") {
		t.Fatalf("relative path: %q", got)
	}
	outside := filepath.Join(filepath.Dir(root), "outside")
	if got := m.bufferDisplayPath(outside); got != filepath.Join("..", "outside") {
		t.Fatalf("outside path: %q", got)
	}
	m.buffer = []string{path}
	m.bufferFilter = filepath.Base(root)
	if len(m.bufferMatches()) != 0 {
		t.Fatal("filter should match displayed paths, not the hidden absolute prefix")
	}
}

func TestBufferZoomAndResize(t *testing.T) {
	c, err := loadColumn(t.TempDir(), "", false, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	m := model{columns: []column{c}, start: -1, width: 40, height: 10, zoomColumn: true}
	press := func(key tea.KeyMsg) {
		updated, _ := m.Update(key)
		m = updated.(model)
	}
	press(tea.KeyMsg{Type: tea.KeySpace})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b")})
	if !m.bufferZoom || !m.bufferAutoZoom || m.zoomColumn {
		t.Fatal("narrow buffer should open in automatic zoom")
	}
	press(tea.KeyMsg{Type: tea.KeySpace})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f")})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("z")})
	if !m.bufferFocus || !m.bufferZoom {
		t.Fatal("narrow zoom must retain focus")
	}
	press(tea.KeyMsg{Type: tea.KeySpace})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b")})
	if m.bufferOpen || !m.zoomColumn {
		t.Fatal("closing automatic zoom should restore previous file zoom")
	}
	m.width = 100
	press(tea.KeyMsg{Type: tea.KeySpace})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b")})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("z")})
	press(tea.KeyMsg{Type: tea.KeySpace})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b")})
	press(tea.KeyMsg{Type: tea.KeySpace})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f")})
	if !m.bufferZoom || !m.bufferOpen || !m.bufferFocus {
		t.Fatal("manual zoom should ignore ctrl+b and tab")
	}
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("z")})
	press(tea.KeyMsg{Type: tea.KeySpace})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b")})
	if m.bufferOpen || !m.zoomColumn {
		t.Fatal("closing buffer should restore previous file zoom")
	}
}

func TestMetadataBar(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "image")
	data := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 512)...)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
	text := metadata(path)
	for _, want := range []string{"Size:", "Modified:", "Permissions:", "Detected content: image/png"} {
		if !strings.Contains(text, want) {
			t.Errorf("metadata missing %q: %s", want, text)
		}
	}
	c, err := loadColumn(dir, "", false, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	m := model{columns: []column{c}, width: 160, height: 8, start: -1}
	lines := strings.Split(m.View(), "\n")
	if len(lines) != m.height || !strings.Contains(lines[len(lines)-2], "Size:") {
		t.Fatal("metadata should appear above the footer")
	}
}
