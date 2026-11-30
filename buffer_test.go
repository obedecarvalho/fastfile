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
	if !strings.Contains(m.View(), "◇") {
		t.Fatal("file focus indicator should be visible when files are focused")
	}
	press := func(key tea.KeyMsg) tea.Cmd {
		t.Helper()
		updated, cmd := m.Update(key)
		m = updated.(model)
		return cmd
	}
	runeKey := func(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }
	press(runeKey("b"))
	press(runeKey("b"))
	if len(m.buffer) != 1 {
		t.Fatal("adding an existing item must not remove or duplicate it")
	}
	press(tea.KeyMsg{Type: tea.KeyDown})
	press(runeKey("b"))
	updated, _ := m.Update(bufferTimeoutMsg(m.bufferSequence))
	m = updated.(model)
	if len(m.buffer) != 2 || strings.Contains(m.View(), "★") {
		t.Fatal("items should be added without a star in the file explorer")
	}
	press(tea.KeyMsg{Type: tea.KeySpace})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b")})
	if !m.bufferOpen || !m.bufferFocus || !strings.Contains(m.View(), "Buffer") || m.bufferPath() != filepath.Join(dir, "alpha") {
		t.Fatal("buffer should be visible and focused")
	}
	if !strings.Contains(m.View(), "◇") {
		t.Fatal("file focus indicator should be visible when the buffer is focused")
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
	updated, _ = m.Update(bufferTimeoutMsg(m.bufferSequence))
	m = updated.(model)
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

func TestNumberedBuffers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file")
	if err := os.WriteFile(path, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}
	c, err := loadColumn(dir, "", false, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	m := model{columns: []column{c}, width: 120, height: 12, start: -1}
	press := func(key string) {
		t.Helper()
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		m = updated.(model)
	}
	press("b")
	if len(m.buffer) != 0 || len(m.buffers[3].paths) != 0 {
		t.Fatal("pending addition must not change any buffer")
	}
	press("3")
	if len(m.buffer) != 0 || len(m.buffers[3].paths) != 1 {
		t.Fatal("b3 must add only to buffer 3")
	}
	press("b")
	press("0")
	press("b")
	press("3")
	if len(m.buffer) != 1 || len(m.buffers[3].paths) != 1 {
		t.Fatal("adding to another buffer must preserve existing buffer 0 items")
	}
	m.toggleSideView(false)
	press("]")
	press("]")
	press("]")
	if m.bufferIndex != 3 || m.bufferPath() != path || !strings.Contains(m.View(), "Buffer 3") {
		t.Fatal("sidebar should display the selected numbered buffer")
	}
	m.setBufferFilter("file")
	press("b")
	press("7")
	if len(m.buffer) != 1 || len(m.buffers[7].paths) != 1 || m.bufferPath() != path {
		t.Fatal("b7 in the buffer sidebar must copy the item and preserve the original")
	}
	press("b")
	press("3")
	if len(m.buffer) != 1 {
		t.Fatal("copying to the current buffer must preserve the item without duplicates")
	}
	press("]")
	press("[")
	if m.bufferFilter != "file" {
		t.Fatal("each buffer should retain its own filter")
	}
	press("b")
	if len(m.buffer) != 1 {
		t.Fatal("pending removal must not change the buffer")
	}
	updated, _ := m.Update(bufferTimeoutMsg(m.bufferSequence))
	m = updated.(model)
	if m.bufferIndex != 7 || len(m.buffers[3].paths) != 0 || len(m.buffers[0].paths) != 1 {
		t.Fatal("removal must affect only the current buffer")
	}
	press("[")
	if m.bufferIndex != 0 || !strings.Contains(m.View(), " Buffer ") || strings.Contains(m.View(), "Buffer 0") {
		t.Fatal("navigation should skip empty buffers and show Buffer for buffer 0")
	}
	press("[")
	if m.bufferIndex != 7 {
		t.Fatal("buffer navigation should wrap around and skip empty buffers")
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
