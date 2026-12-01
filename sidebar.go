package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func parseSidebarWidth(value string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" || value == "auto" {
		return 0, nil
	}
	if !strings.HasSuffix(value, "%") {
		return 0, fmt.Errorf("invalid sidebar_width: use auto or a percentage from 1%% to 99%%")
	}
	n, err := strconv.Atoi(strings.TrimSuffix(value, "%"))
	if err != nil || n < 1 || n > 99 {
		return 0, fmt.Errorf("invalid sidebar_width: use auto or a percentage from 1%% to 99%%")
	}
	return n, nil
}

// sidebarView describes the interchangeable contents of the shared side column.
// Layout, focus and zoom belong to the column; each view owns its list state.
type sidebarView interface {
	title() string
	filter(model) string
	setFilter(*model, string)
	path(model) string
	lines(model) []string
	selected(model) int
	key(*model, string) (bool, tea.Cmd)
}

type bufferView struct{}

func (bufferView) title() string                          { return "Buffer" }
func (bufferView) filter(m model) string                  { return m.bufferFilter }
func (bufferView) setFilter(m *model, s string)           { m.setBufferFilter(s) }
func (bufferView) path(m model) string                    { return m.bufferPath() }
func (bufferView) selected(m model) int                   { return m.bufferSelected }
func (bufferView) key(m *model, s string) (bool, tea.Cmd) { return m.bufferKey(s) }
func (bufferView) lines(m model) []string {
	matches := m.bufferMatches()
	lines := make([]string, 0, len(matches))
	for _, path := range matches {
		lines = append(lines, m.bufferDisplayPath(path))
	}
	return lines
}

type gitView struct{}

func (gitView) title() string         { return "Git" }
func (gitView) filter(m model) string { return m.gitViewFilter }
func (gitView) selected(m model) int  { return m.gitViewSelected }
func (gitView) path(m model) string {
	return m.gitViewSelection().path
}
func (gitView) setFilter(m *model, filter string) {
	selected := m.gitViewSelection()
	m.gitViewFilter = filter
	m.gitViewSelected = min(1, max(0, len(m.gitViewRows())-1))
	for i, entry := range m.gitViewRows() {
		if entry == selected {
			m.gitViewSelected = i
			break
		}
	}
}
func (gitView) lines(m model) []string {
	var lines []string
	for _, entry := range m.gitViewRows() {
		if entry.path == "" {
			arrow := "▾"
			if (entry.staged && m.gitStagedCollapsed) || (!entry.staged && m.gitUnstagedCollapsed) {
				arrow = "▸"
			}
			if entry.staged {
				lines = append(lines, arrow+" Staged")
			} else {
				lines = append(lines, arrow+" Unstaged")
			}
			continue
		}
		path := entry.path
		relative, err := filepath.Rel(m.gitViewRoot, path)
		if err != nil {
			relative = path
		}
		lines = append(lines, "["+m.gitViewStatuses[path].marker()+"] "+relative)
	}
	return lines
}
func (gitView) key(m *model, key string) (bool, tea.Cmd) {
	last := max(0, len(m.gitViewRows())-1)
	switch key {
	case "enter":
		rows := m.gitViewRows()
		if m.gitViewSelected >= 0 && m.gitViewSelected < len(rows) && rows[m.gitViewSelected].path == "" {
			if rows[m.gitViewSelected].staged {
				m.gitStagedCollapsed = !m.gitStagedCollapsed
			} else {
				m.gitUnstagedCollapsed = !m.gitUnstagedCollapsed
			}
		}
	case "up", "k":
		m.gitViewSelected = max(0, m.gitViewSelected-1)
	case "down", "j":
		m.gitViewSelected = min(last, m.gitViewSelected+1)
	case "g":
		m.gitViewSelected = 0
	case "G":
		m.gitViewSelected = last
	case "pgup":
		m.gitViewSelected = max(0, m.gitViewSelected-max(1, m.height-5))
	case "pgdown":
		m.gitViewSelected = min(last, m.gitViewSelected+max(1, m.height-5))
	case "/":
		m.editing = true
	case "esc":
		(gitView{}).setFilter(m, "")
	case "b":
		path := (gitView{}).path(*m)
		if path != "" {
			_, cmd := m.startBufferAdd(path)
			return true, cmd
		}
	case "r":
		m.refresh()
		if m.showGit {
			m.refreshGit()
		}
		m.refreshGitView(true)
	case "v", "e", "d":
		path := (gitView{}).path(*m)
		if path == "" {
			m.message = "No item selected"
			return true, nil
		}
		if key != "d" {
			info, err := os.Stat(path)
			if err != nil {
				m.message = fmt.Sprintf("Item is inaccessible: %v", err)
				return true, nil
			}
			if !info.Mode().IsRegular() {
				m.message = "Select a regular file"
				return true, nil
			}
		}
		return true, externalCommand(key, path, m.gitViewRoot, m.configPath)
	default:
		return false, nil
	}
	return true, nil
}

func (m model) sideView() sidebarView {
	if m.sideWorktrees {
		return worktreeView{}
	}
	if m.sideGit {
		return gitView{}
	}
	return bufferView{}
}

type gitViewEntry struct {
	path   string
	staged bool
}

func (m model) gitViewEntries() []gitViewEntry {
	var staged, unstaged []gitViewEntry
	for path, status := range m.gitViewStatuses {
		relative, err := filepath.Rel(m.gitViewRoot, path)
		if err != nil {
			relative = path
		}
		if strings.Contains(strings.ToLower(relative), strings.ToLower(m.gitViewFilter)) {
			if status.x != 0 && status.x != ' ' && status.x != '?' {
				staged = append(staged, gitViewEntry{path, true})
			}
			if status.y != 0 && status.y != ' ' {
				unstaged = append(unstaged, gitViewEntry{path, false})
			}
		}
	}
	sort.Slice(staged, func(i, j int) bool { return staged[i].path < staged[j].path })
	sort.Slice(unstaged, func(i, j int) bool { return unstaged[i].path < unstaged[j].path })
	return append(staged, unstaged...)
}

func (m model) gitViewMatches() []string {
	var paths []string
	for _, entry := range m.gitViewEntries() {
		paths = append(paths, entry.path)
	}
	return paths
}

func (m model) gitViewRows() []gitViewEntry {
	var rows []gitViewEntry
	var previous *bool
	for _, entry := range m.gitViewEntries() {
		if previous == nil || *previous != entry.staged {
			rows = append(rows, gitViewEntry{staged: entry.staged})
			value := entry.staged
			previous = &value
		}
		if (entry.staged && !m.gitStagedCollapsed) || (!entry.staged && !m.gitUnstagedCollapsed) {
			rows = append(rows, entry)
		}
	}
	return rows
}

func (m model) gitViewSelection() gitViewEntry {
	entries := m.gitViewRows()
	if m.gitViewSelected >= 0 && m.gitViewSelected < len(entries) {
		return entries[m.gitViewSelected]
	}
	return gitViewEntry{}
}

// refreshGitView follows the focused directory, retaining selection on refresh.
func (m *model) refreshGitView(force bool) {
	if !m.bufferOpen || !m.sideGit || len(m.columns) == 0 {
		return
	}
	root, err := gitRoot(m.current().path)
	if err == nil && root == m.gitViewRoot && !force && m.gitViewError == "" {
		return
	}
	selected := m.gitViewSelection()
	hadSelection := len(m.gitViewRows()) > 0
	if root != m.gitViewRoot {
		m.gitViewFilter = ""
		selected = gitViewEntry{}
		hadSelection = false
		m.gitStagedCollapsed, m.gitUnstagedCollapsed = false, false
	}
	m.gitViewRoot = root
	m.gitViewStatuses = nil
	m.gitViewError = ""
	m.gitViewBranch = ""
	if err != nil {
		m.gitViewError = err.Error()
	} else if root == "" {
		m.gitViewError = "Not a Git repository"
	} else {
		m.gitViewStatuses, err = gitFileStatuses(root)
		if err != nil {
			m.gitViewError = err.Error()
		} else {
			m.gitViewBranch, err = gitBranch(root)
			if err != nil {
				m.gitViewError = err.Error()
			}
		}
	}
	m.gitViewSelected = min(1, max(0, len(m.gitViewRows())-1))
	for i, entry := range m.gitViewRows() {
		if hadSelection && entry == selected {
			m.gitViewSelected = i
			break
		}
	}
}

func (m *model) toggleSideView(git bool) {
	if !git && len(m.buffer) == 0 {
		m.navigateBuffer(1)
	}
	if m.bufferOpen && !m.sideWorktrees && m.sideGit == git && !m.bufferFocus {
		m.bufferFocus = true
		return
	}
	if m.bufferOpen && (m.sideWorktrees || m.sideGit != git) {
		m.sideWorktrees = false
		m.sideGit = git
		m.bufferFocus = true
		if git {
			m.refreshGitView(true)
		}
		return
	}
	m.sideGit = git
	m.sideWorktrees = false
	m.toggleBuffer()
	if git && m.bufferOpen {
		m.refreshGitView(true)
	}
}
