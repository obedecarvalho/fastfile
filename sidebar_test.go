package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mattn/go-runewidth"
)

func TestGitSideView(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write(".gitignore", "*.ignored\n")
	write("removed", "old")
	write("modified", "old")
	git("add", ".")
	git("commit", "-qm", "initial")
	write("modified", "new")
	write("new", "new")
	write("file.ignored", "ignored")
	if err := os.Remove(filepath.Join(dir, "removed")); err != nil {
		t.Fatal(err)
	}
	c, err := loadColumn(dir, "", false, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	m := model{columns: []column{c}, initialDir: dir, width: 120, height: 12, start: -1, buffer: []string{filepath.Join(dir, "new")}}
	press := func(key tea.KeyMsg) tea.Cmd {
		t.Helper()
		updated, cmd := m.Update(key)
		m = updated.(model)
		return cmd
	}
	runeKey := func(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }
	press(tea.KeyMsg{Type: tea.KeySpace})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b")})
	press(tea.KeyMsg{Type: tea.KeySpace})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("g")})
	if !m.sideGit || !m.bufferOpen || !m.bufferFocus || m.showGit {
		t.Fatal("Git view should replace buffer independently of Git indicators")
	}
	view := m.View()
	for _, want := range []string{" Git ", "[.M] modified", "[??] new", "[.D] removed"} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q:\n%s", want, view)
		}
	}
	if _, ignored := m.gitViewStatuses[filepath.Join(dir, "file.ignored")]; ignored || len(m.gitViewStatuses) != 3 {
		t.Fatalf("unexpected statuses: %v", m.gitViewStatuses)
	}
	if !strings.Contains(view, "◇") || strings.Contains(view, "★") {
		t.Fatal("Git view should identify its source column without marking buffered items")
	}
	press(runeKey("b"))
	updated, _ := m.Update(bufferTimeoutMsg(m.bufferSequence))
	m = updated.(model)
	if !m.hasBuffered(filepath.Join(dir, "modified")) || strings.Contains(m.View(), "★") {
		t.Fatal("b should add the selected Git item to the buffer")
	}
	press(runeKey("b"))
	updated, _ = m.Update(bufferTimeoutMsg(m.bufferSequence))
	m = updated.(model)
	if !m.hasBuffered(filepath.Join(dir, "modified")) || len(m.buffer) != 2 {
		t.Fatal("adding an existing Git item must not remove or duplicate it")
	}
	press(runeKey("/"))
	press(runeKey("removed"))
	press(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd := press(runeKey("d")); cmd == nil {
		t.Fatal("diff should be available for deleted files")
	}
	press(runeKey("v"))
	if !strings.Contains(m.message, "inaccessible") {
		t.Fatal("viewing a deleted file should report an error")
	}
	git("add", "removed")
	press(runeKey("r"))
	if view := m.View(); !strings.Contains(view, "[D.] removed") {
		t.Errorf("staged deletion missing from view:\n%s", view)
	}
	if got := gitStatuses(dir)[filepath.Join(dir, "removed")].marker(); got != "D." {
		t.Errorf("staged deletion indicator: got %q, want D.", got)
	}
	press(tea.KeyMsg{Type: tea.KeyEsc})
	write("another", "new")
	press(runeKey("r"))
	if len(m.gitViewStatuses) != 4 {
		t.Fatal("refresh should update Git view while focused")
	}
	press(tea.KeyMsg{Type: tea.KeySpace})
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b")})
	if m.sideGit || len(m.buffer) != 2 || !strings.Contains(m.View(), " Buffer ") {
		t.Fatal("switching back must preserve buffer")
	}
}

func TestGitSideViewSections(t *testing.T) {
	root := t.TempDir()
	m := model{gitViewRoot: root, gitViewStatuses: map[string]gitStatus{
		filepath.Join(root, "both"):      {x: 'M', y: 'M'},
		filepath.Join(root, "staged"):    {x: 'A', y: ' '},
		filepath.Join(root, "unstaged"):  {x: ' ', y: 'D'},
		filepath.Join(root, "untracked"): {x: '?', y: '?'},
	}}
	want := []string{"▾ Staged", "[MM] both", "[A.] staged", "▾ Unstaged", "[MM] both", "[.D] unstaged", "[??] untracked"}
	lines := (gitView{}).lines(m)
	if strings.Join(lines, "|") != strings.Join(want, "|") {
		t.Fatalf("sections: got %v, want %v", lines, want)
	}
	m.gitViewSelected = 4
	(gitView{}).setFilter(&m, "both")
	if m.gitViewSelected != 3 || (gitView{}).path(m) != filepath.Join(root, "both") {
		t.Fatal("filter should preserve the selected section for files in both")
	}
	m.gitViewSelected = 0
	(gitView{}).key(&m, "enter")
	if got := strings.Join((gitView{}).lines(m), "|"); got != "▸ Staged|▾ Unstaged|[MM] both" {
		t.Fatalf("collapsed section: %s", got)
	}
	(gitView{}).key(&m, "down")
	(gitView{}).key(&m, "enter")
	if got := strings.Join((gitView{}).lines(m), "|"); got != "▸ Staged|▸ Unstaged" {
		t.Fatalf("both sections collapsed: %s", got)
	}
	(gitView{}).key(&m, "enter")
	if (gitView{}).selected(m) != 1 || (gitView{}).path(m) != "" {
		t.Fatal("expanding should retain the header selection")
	}
}

func TestSideViewShortcutFocusAndClose(t *testing.T) {
	for _, tc := range []struct {
		key string
		git bool
	}{{"b", false}, {"g", true}} {
		t.Run(tc.key, func(t *testing.T) {
			dir := t.TempDir()
			m := model{columns: []column{{path: dir}}, width: 100, height: 10}
			press := func(key tea.KeyMsg) {
				t.Helper()
				updated, _ := m.Update(key)
				m = updated.(model)
			}
			shortcut := func(key string) {
				press(tea.KeyMsg{Type: tea.KeySpace})
				press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
			}
			shortcut(tc.key)
			if !m.bufferOpen || !m.bufferFocus || m.sideGit != tc.git {
				t.Fatal("shortcut should open and focus the requested view")
			}
			shortcut("f")
			if !m.bufferOpen || m.bufferFocus {
				t.Fatal("Space f should focus files without closing the sidebar")
			}
			shortcut(tc.key)
			if !m.bufferOpen || !m.bufferFocus || m.sideGit != tc.git {
				t.Fatal("shortcut should refocus the open view")
			}
			shortcut(tc.key)
			if m.bufferOpen {
				t.Fatal("shortcut should close the focused view")
			}
		})
	}
}

func TestSidebarWidth(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  int
		valid bool
	}{
		{"", 0, true}, {"auto", 0, true}, {"1%", 1, true},
		{"35%", 35, true}, {"99%", 99, true}, {"0%", 0, false},
		{"100%", 0, false}, {"35", 0, false}, {"abc%", 0, false},
	} {
		got, err := parseSidebarWidth(tc.input)
		if (err == nil) != tc.valid || got != tc.want {
			t.Errorf("parseSidebarWidth(%q) = %d, %v", tc.input, got, err)
		}
	}
	dir := t.TempDir()
	c, err := loadColumn(dir, "", false, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, percent := range []int{1, 30, 50, 99} {
		m := model{columns: []column{c}, width: 101, height: 10, start: -1, sidebarWidthPercent: percent}
		m.toggleSideView(false)
		for _, line := range strings.Split(m.View(), "\n") {
			if width := runewidth.StringWidth(line); width != m.width {
				t.Fatalf("width %d%%: line width %d, want %d: %q", percent, width, m.width, line)
			}
		}
	}
}

func TestGitSideViewRepositoryChange(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"one", "two"} {
		path := filepath.Join(dir, name)
		if err := os.Mkdir(path, 0755); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command("git", "-C", path, "init", "-q").CombinedOutput(); err != nil {
			t.Fatalf("git init: %v: %s", err, out)
		}
		if err := os.WriteFile(filepath.Join(path, name), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	one, _ := loadColumn(filepath.Join(dir, "one"), "", false, 0, "")
	two, _ := loadColumn(filepath.Join(dir, "two"), "", false, 0, "")
	m := model{columns: []column{one, two}, focus: 1, width: 100, height: 10}
	m.toggleSideView(true)
	(gitView{}).setFilter(&m, "two")
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeySpace})
	m = updated.(model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f")})
	m = updated.(model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m = updated.(model)
	if m.gitViewRoot != one.path || m.gitViewFilter != "" || len(m.gitViewStatuses) != 1 {
		t.Fatalf("repository change should update and clear filter: root=%s filter=%q", m.gitViewRoot, m.gitViewFilter)
	}
	m.columns = []column{{path: dir}}
	m.focus = 0
	m.refreshGitView(false)
	if m.gitViewError != "Not a Git repository" {
		t.Fatalf("unexpected error: %q", m.gitViewError)
	}
}

func TestGitSideViewBranch(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")
	git("checkout", "-qb", "test-branch")
	m := model{columns: []column{{path: dir}}, width: 120, height: 10}
	m.toggleSideView(true)
	if m.gitViewBranch != "test-branch" || !strings.Contains(m.View(), "test-branch") {
		t.Fatalf("branch missing from sidebar: %q\n%s", m.gitViewBranch, m.View())
	}
	git("commit", "--allow-empty", "-qm", "initial")
	hash := git("rev-parse", "--short", "HEAD")
	git("checkout", "-q", "--detach")
	m.refreshGitView(true)
	if want := "detached · " + hash; m.gitViewBranch != want {
		t.Fatalf("detached HEAD: got %q, want %q", m.gitViewBranch, want)
	}
	m.columns[0].path = t.TempDir()
	m.refreshGitView(false)
	if m.gitViewBranch != "" || m.gitViewError != "Not a Git repository" {
		t.Fatalf("stale branch outside repository: %q, %q", m.gitViewBranch, m.gitViewError)
	}
}

func TestGitSideViewErrorsAndCleanRepository(t *testing.T) {
	dir := t.TempDir()
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	m := model{columns: []column{{path: dir}}, width: 100, height: 10}
	m.toggleSideView(true)
	if !strings.Contains(m.View(), "(no changes)") {
		t.Fatal("clean repository should be identified")
	}
	t.Setenv("PATH", t.TempDir())
	m.refreshGitView(true)
	if m.gitViewError == "" || strings.Contains(m.View(), "(no changes)") {
		t.Fatal("Git errors should not look like clean status")
	}
}
