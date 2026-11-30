package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func TestEmptyDirectoryHasNoExtraPreviewColumn(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "empty"), 0755); err != nil {
		t.Fatal(err)
	}
	c, err := loadColumn(dir, "", false, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	m := model{columns: []column{c}, width: 120, height: 12, start: -1}
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(model)
	if m.focus != 1 || m.current().chosen() != nil {
		t.Fatal("expected to enter the empty directory")
	}
	if got := strings.Count(m.View(), "┌"); got != 2 {
		t.Fatalf("expected parent and empty directory columns, got %d", got)
	}
}

func TestHelp(t *testing.T) {
	if os.Getenv("FASTFILE_TEST_HELP") == "1" {
		os.Args = []string{"fastfile", "--help"}
		main()
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelp$")
	cmd.Env = append(os.Environ(), "FASTFILE_TEST_HELP=1")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("help failed: %v\n%s", err, output)
	}
	for _, want := range []string{
		"fastfile " + version,
		"Usage: fastfile",
		"directory       Starting directory (default: current directory).",
		"--allow-parent  Allow navigation above the starting directory.",
		"--reload[=seconds]  Refresh periodically (default: 5 seconds).",
		"--git           Enable Git status indicators.",
		"--show-hide     Show hidden files at startup.",
		"--config file   Use an alternative configuration file.",
		"--example-config  Print an example configuration and exit.",
		"--help          Show this help and the version.",
	} {
		if !strings.Contains(string(output), want) {
			t.Errorf("help missing %q: %s", want, output)
		}
	}
}

func TestShowHideOption(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".hidden"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want bool
	}{{nil, false}, {[]string{"--show-hide"}, true}} {
		opts, err := parseOptions(tc.args)
		if err != nil || opts.showHidden != tc.want {
			t.Fatalf("parseOptions(%v): showHidden=%v, error=%v", tc.args, opts.showHidden, err)
		}
		c, err := loadColumn(dir, "", opts.showHidden, 0, "")
		if err != nil {
			t.Fatal(err)
		}
		m := model{columns: []column{c}, hidden: opts.showHidden, width: 80, height: 10}
		if got := strings.Contains(m.View(), ".hidden"); got != tc.want {
			t.Fatalf("initial visibility = %v, want %v", got, tc.want)
		}
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(".")})
		if got := strings.Contains(updated.(model).View(), ".hidden"); got == tc.want {
			t.Fatalf("toggle did not change visibility from %v", tc.want)
		}
	}
}

func TestReloadOption(t *testing.T) {
	for _, tc := range []struct {
		args     []string
		interval time.Duration
		path     string
	}{
		{[]string{"--reload"}, 0, "."},
		{[]string{"--reload", "10", "dir"}, 10 * time.Second, "dir"},
		{[]string{"--reload=7", "dir"}, 7 * time.Second, "dir"},
		{[]string{"--reload", "dir"}, 0, "dir"},
		{[]string{"--reload", "./10"}, 0, "./10"},
	} {
		opts, err := parseOptions(tc.args)
		if err != nil || !opts.reload || opts.reloadInterval != tc.interval || opts.path != tc.path {
			t.Errorf("%v: %+v, %v", tc.args, opts, err)
		}
	}
	for _, args := range [][]string{{"--reload=0"}, {"--reload=-1"}, {"--reload", "-1"}, {"--reload=abc"}, {"--reload="}, {"--reload=9223372037"}} {
		if _, err := parseOptions(args); err == nil {
			t.Errorf("%v: expected error", args)
		}
	}
}

func TestExampleConfigOutput(t *testing.T) {
	if os.Getenv("FASTFILE_TEST_EXAMPLE_CONFIG") == "1" {
		os.Args = []string{"fastfile", "--example-config"}
		main()
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestExampleConfigOutput$")
	cmd.Env = append(os.Environ(), "FASTFILE_TEST_EXAMPLE_CONFIG=1")
	output, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	// The test binary adds its own PASS line after main returns.
	text := strings.TrimSuffix(string(output), "PASS\n")
	if text != exampleConfig {
		t.Fatalf("unexpected output: %q", text)
	}
	path := filepath.Join(t.TempDir(), "example.conf")
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	config, _, err := readConfig(path)
	if err != nil || config["git_diff_dir"] != "false" {
		t.Fatalf("invalid example configuration: %v, %v", config, err)
	}
	for _, key := range []string{"editor", "pager", "git_diff", "git_diff_dir"} {
		if !strings.Contains(text, key+" =") {
			t.Errorf("example missing %s", key)
		}
	}
}

func TestInvalidArgumentShowsHelp(t *testing.T) {
	if os.Getenv("FASTFILE_TEST_INVALID_ARGUMENT") == "1" {
		os.Args = []string{"fastfile", "--invalid"}
		main()
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestInvalidArgumentShowsHelp$")
	cmd.Env = append(os.Environ(), "FASTFILE_TEST_INVALID_ARGUMENT=1")
	output, err := cmd.Output()
	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.ExitCode() != 2 {
		t.Fatalf("expected exit code 2, got %v", err)
	}
	if len(output) != 0 || string(exitErr.Stderr) != "invalid argument: --invalid\n"+fmt.Sprintf(usage, version) {
		t.Fatalf("unexpected output: stdout %q, stderr %q", output, exitErr.Stderr)
	}
}

func TestShortcutHelp(t *testing.T) {
	c, err := loadColumn(t.TempDir(), "", false, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	m := model{columns: []column{c}, width: 80, height: 6}
	press := func(key tea.KeyMsg) {
		updated, _ := m.Update(key)
		m = updated.(model)
	}
	question := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")}
	press(question)
	if !m.showHelp || !strings.Contains(m.View(), "Shortcuts") {
		t.Fatal("shortcut help did not open")
	}
	for i := 0; i < len(helpLines); i++ {
		press(tea.KeyMsg{Type: tea.KeyDown})
	}
	if !strings.Contains(m.View(), "Ctrl+c") {
		t.Fatal("last shortcut is not reachable")
	}
	press(tea.KeyMsg{Type: tea.KeyEsc})
	if m.showHelp || m.focus != 0 {
		t.Fatal("escape did not close help without navigating")
	}
	press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})
	press(question)
	if m.showHelp || m.current().filter != "?" {
		t.Fatal("question mark should remain available in the filter")
	}
}

func TestLoadFilterSortAndLinks(t *testing.T) {
	d := t.TempDir()
	if err := os.Mkdir(filepath.Join(d, "Dir"), 0755); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{"z.txt": "1234567890", "Alpha.txt": "1", ".hidden": "x"} {
		if err := os.WriteFile(filepath.Join(d, name), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("missing", filepath.Join(d, "broken")); err != nil {
		t.Fatal(err)
	}
	c, err := loadColumn(d, "", false, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.entries) != 4 || c.entries[0].name != "Dir" || c.entries[1].name != "z.txt" {
		t.Fatalf("unexpected entries: %+v", c.entries)
	}
	c, err = loadColumn(d, "ALPHA", true, 0, "")
	if err != nil || len(c.entries) != 1 || c.entries[0].name != "Alpha.txt" {
		t.Fatalf("filter: %+v %v", c.entries, err)
	}
	c, err = loadColumn(d, "broken", true, 0, "")
	if err != nil || !c.entries[0].link || c.entries[0].err == nil {
		t.Fatalf("broken link: %+v %v", c.entries, err)
	}
}

func TestNavigationFilter(t *testing.T) {
	d := t.TempDir()
	if err := os.Mkdir(filepath.Join(d, "child"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "file"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	c, err := loadColumn(d, "", false, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	m := model{columns: []column{c}, start: -1, width: 80, height: 20}
	m.follow()
	if len(m.columns) != 2 {
		t.Fatal("did not enter")
	}
	m.back()
	if m.current().path != d {
		t.Fatal("did not go back")
	}
	m.refilter("FILE")
	if len(m.current().entries) != 1 {
		t.Fatal("filter failed")
	}
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	result := updated.(model)
	if result.current().filter != "" {
		t.Fatal("escape did not clear filter")
	}
	if got := m.View(); !strings.Contains(got, "file") {
		t.Fatal("missing entry in view")
	}
}

func TestZoomColumn(t *testing.T) {
	d := t.TempDir()
	if err := os.Mkdir(filepath.Join(d, "child"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "child", "inside"), []byte("unique preview content"), 0644); err != nil {
		t.Fatal(err)
	}
	c, err := loadColumn(d, "", false, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	m := model{columns: []column{c}, start: -1, width: 120, height: 12}
	key := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("z")}
	updated, _ := m.Update(key)
	m = updated.(model)
	if !m.zoomColumn || strings.Contains(m.View(), "inside") || strings.Count(strings.Split(m.View(), "\n")[1], "┌") != 1 {
		t.Fatal("zoom should show only the focused column")
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m = updated.(model)
	if !strings.Contains(m.View(), "inside") || strings.Contains(m.View(), "unique preview content") {
		t.Fatal("zoom should follow navigation without showing the preview")
	}
	updated, _ = m.Update(key)
	m = updated.(model)
	if m.zoomColumn || !strings.Contains(m.View(), "unique preview content") {
		t.Fatal("z should restore the normal layout")
	}
	m.editing = true
	updated, _ = m.Update(key)
	m = updated.(model)
	if m.zoomColumn || m.current().filter != "z" {
		t.Fatal("z should remain usable in filters")
	}
}

func TestParseConfigOption(t *testing.T) {
	for _, args := range [][]string{
		{"--config", "custom.conf", "/tmp"},
		{"/tmp", "--config=custom.conf"},
	} {
		opts, err := parseOptions(args)
		if err != nil || opts.configPath != "custom.conf" || opts.path != "/tmp" {
			t.Fatalf("%v: %+v, %v", args, opts, err)
		}
	}
	for _, args := range [][]string{{"--config"}, {"--config="}, {"--config", "--git"}} {
		if _, err := parseOptions(args); err == nil {
			t.Fatalf("%v: expected error", args)
		}
	}
}

func TestLookaheadAndPreservedColumns(t *testing.T) {
	d := t.TempDir()
	if err := os.Mkdir(filepath.Join(d, "child"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "child", "inside"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "other"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	c, err := loadColumn(d, "", false, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	m := model{columns: []column{c}, start: -1, width: 120, height: 12}
	if !strings.Contains(m.View(), "inside") || m.focus != 0 {
		t.Fatal("lookahead should show the child without changing focus")
	}
	m.follow()
	before := strings.Count(strings.Split(m.View(), "\n")[1], "┌")
	m.back()
	if len(m.columns) != 2 || m.focus != 0 || !strings.Contains(m.View(), "inside") {
		t.Fatal("back should preserve the child column")
	}
	if after := strings.Count(strings.Split(m.View(), "\n")[1], "┌"); after != before {
		t.Fatalf("back changed the number of visible columns: %d to %d", before, after)
	}
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(model)
	if len(m.columns) != 1 || strings.Contains(m.View(), "inside") {
		t.Fatal("changing selection should discard stale child columns")
	}
}

func TestInitialDirectoryBoundary(t *testing.T) {
	d := t.TempDir()
	c, err := loadColumn(d, "", false, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	m := model{columns: []column{c}, start: -1}
	m.back()
	if m.current().path != d || len(m.columns) != 1 {
		t.Fatal("default navigation escaped the initial directory")
	}
	m.allowParent = true
	m.back()
	if m.current().path != filepath.Dir(d) || len(m.columns) != 2 {
		t.Fatal("--allow-parent should allow navigation to the parent")
	}
}

func TestSelectedPath(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "file"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	c, err := loadColumn(d, "", false, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	m := model{columns: []column{c}}
	if got := m.selectedPath(); got != filepath.Join(d, "file") {
		t.Fatalf("selected path: %q", got)
	}
	m.refilter("no match")
	if got := m.selectedPath(); got != d {
		t.Fatalf("empty selection path: %q", got)
	}
}

func TestCtrlSpaceSelectsAndQuitDoesNot(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "file"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	c, err := loadColumn(d, "", false, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	m := model{columns: []column{c}}
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlAt})
	selected := updated.(model)
	if !selected.selected || cmd == nil || selected.selectedPath() != filepath.Join(d, "file") {
		t.Fatal("ctrl+space should select the focused path and quit")
	}
	updated, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if updated.(model).selected || cmd == nil {
		t.Fatal("q should quit without selecting")
	}
	m.editing = true
	updated, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(" ")})
	filtered := updated.(model)
	if filtered.selected || cmd != nil || filtered.current().filter != " " {
		t.Fatal("space should be usable in a filter")
	}
}

func TestSpaceShortcutPrefix(t *testing.T) {
	c, err := loadColumn(t.TempDir(), "", false, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	m := model{columns: []column{c}, width: 100}
	press := func(key tea.KeyMsg) tea.Cmd {
		updated, cmd := m.Update(key)
		m = updated.(model)
		return cmd
	}
	space := tea.KeyMsg{Type: tea.KeySpace}
	key := func(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }
	if cmd := press(space); cmd != nil || m.selected {
		t.Fatal("space should only start a shortcut")
	}
	press(key("b"))
	if !m.bufferOpen || !m.bufferFocus {
		t.Fatal("space b should open and focus the buffer")
	}
	press(space)
	press(key("f"))
	if m.bufferFocus || !m.bufferOpen {
		t.Fatal("space f should focus files without closing the buffer")
	}
	press(space)
	press(key("f"))
	if m.bufferFocus {
		t.Fatal("space f must not focus the side column")
	}
	press(tea.KeyMsg{Type: tea.KeyCtrlB})
	press(tea.KeyMsg{Type: tea.KeyCtrlT})
	press(tea.KeyMsg{Type: tea.KeyTab})
	if !m.bufferOpen || m.bufferFocus || m.sideGit {
		t.Fatal("old shortcuts should not change the side column")
	}
	press(space)
	press(key("x"))
	press(key("b"))
	if !m.bufferOpen {
		t.Fatal("unknown space shortcut should clear the prefix")
	}
}

func TestReload(t *testing.T) {
	d := t.TempDir()
	if err := os.Mkdir(filepath.Join(d, "child"), 0755); err != nil {
		t.Fatal(err)
	}
	c, err := loadColumn(d, "", false, 0, "child")
	if err != nil {
		t.Fatal(err)
	}
	m := model{columns: []column{c}, reload: true}
	if m.Init() == nil || (model{}).Init() != nil {
		t.Fatal("reload timer should only start when enabled")
	}
	m.follow()
	if err := os.WriteFile(filepath.Join(d, "child", "new"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	updated, cmd := m.Update(reloadMsg{})
	m = updated.(model)
	if cmd == nil || len(m.current().entries) != 1 || m.current().entries[0].name != "new" {
		t.Fatal("reload did not update the current column and schedule another tick")
	}
	if err := os.Remove(filepath.Join(d, "child", "new")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(d, "child")); err != nil {
		t.Fatal(err)
	}
	updated, _ = m.Update(reloadMsg{})
	m = updated.(model)
	if len(m.columns) != 1 || m.focus != 0 {
		t.Fatal("reload should discard columns for a removed directory")
	}
}
