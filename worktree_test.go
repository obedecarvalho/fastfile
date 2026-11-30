package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestWorktreeView(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "repo")
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")
	git("commit", "--allow-empty", "-qm", "initial")
	other := filepath.Join(base, "other worktree")
	git("worktree", "add", "-qb", "feature", other)
	git("worktree", "lock", other)
	c, err := loadColumn(root, "", false, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	m := model{columns: []column{c}, initialDir: root, width: 160, height: 12, start: -1}
	m.toggleWorktrees()
	if len(m.worktrees) != 2 || m.worktreeMatches()[0].path != root {
		t.Fatalf("unexpected worktrees: %+v", m.worktrees)
	}
	if text := strings.Join((worktreeView{}).lines(m), "\n"); !strings.Contains(text, "feature") || !strings.Contains(text, "[locked]") {
		t.Fatal(text)
	}
	(worktreeView{}).setFilter(&m, "feature")
	if (worktreeView{}).path(m) != other {
		t.Fatal("branch filter did not select worktree")
	}
	(worktreeView{}).key(&m, "enter")
	if m.current().path != other || m.bufferFocus || m.worktreeMatches()[0].path != other {
		t.Fatalf("navigation failed: %+v", m)
	}
	(worktreeView{}).setFilter(&m, "")
	if err := os.Rename(root, root+"-missing"); err != nil {
		t.Fatal(err)
	}
	(worktreeView{}).setFilter(&m, "repo")
	(worktreeView{}).key(&m, "enter")
	if !strings.Contains(m.message, "inaccessible") || m.current().path != other {
		t.Fatalf("missing worktree: %q", m.message)
	}
}

func TestWorktreeShortcutAndErrors(t *testing.T) {
	dir := t.TempDir()
	m := model{columns: []column{{path: dir}}, width: 100, height: 10}
	press := func(key tea.KeyMsg) { updated, _ := m.Update(key); m = updated.(model) }
	shortcut := func(s string) {
		press(tea.KeyMsg{Type: tea.KeySpace})
		press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
	}
	shortcut("w")
	if !m.sideWorktrees || m.worktreeError != "Not a Git repository" {
		t.Fatalf("unexpected state: %+v", m)
	}
	shortcut("f")
	shortcut("w")
	if !m.bufferFocus {
		t.Fatal("shortcut should focus view")
	}
	shortcut("w")
	if m.bufferOpen {
		t.Fatal("shortcut should close view")
	}
	t.Setenv("PATH", t.TempDir())
	shortcut("w")
	if m.worktreeError == "" || m.worktreeError == "Not a Git repository" {
		t.Fatal("expected Git error")
	}
}
