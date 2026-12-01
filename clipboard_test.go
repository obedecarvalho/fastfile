package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestCopySelectedPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file with spaces")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	clipboard := filepath.Join(dir, "clipboard")
	bin := t.TempDir()
	script := "#!/bin/sh\nexec /bin/cat > \"$CLIPBOARD_TEST_OUTPUT\"\n"
	if err := os.WriteFile(filepath.Join(bin, "wl-copy"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("CLIPBOARD_TEST_OUTPUT", clipboard)
	c, err := loadColumn(dir, "", false, 0, "file with spaces")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []model{
		{columns: []column{c}},
		{columns: []column{c}, bufferFocus: true, buffer: []string{path}},
		{columns: []column{c}, bufferFocus: true, sideGit: true, gitViewRoot: dir, gitViewSelected: 1, gitViewStatuses: map[string]gitStatus{path: {x: ' ', y: 'M'}}},
	} {
		y := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")}
		updated, cmd := m.Update(y)
		if cmd == nil {
			t.Fatal("y should start the shortcut timer")
		}
		pending := updated.(model)
		_, cmd = pending.Update(yankTimeoutMsg(pending.yankSequence))
		if result := cmd().(clipboardFinished); result.err != nil {
			t.Fatal(result.err)
		}
		data, err := os.ReadFile(clipboard)
		if err != nil || string(data) != filepath.Base(path) {
			t.Fatalf("clipboard = %q, error = %v", data, err)
		}
		_, cmd = pending.Update(y)
		if result := cmd().(clipboardFinished); result.err != nil {
			t.Fatal(result.err)
		}
		data, err = os.ReadFile(clipboard)
		if err != nil || string(data) != path {
			t.Fatalf("clipboard = %q, error = %v", data, err)
		}
	}
}

func TestClipboardUnavailable(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	result := copyPathCommand("/some/path")().(clipboardFinished)
	if result.err == nil || !strings.Contains(result.err.Error(), "install") {
		t.Fatalf("expected missing clipboard tool error, got %v", result.err)
	}
}
