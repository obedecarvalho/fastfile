package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type worktree struct {
	path, branch, head         string
	detached, locked, prunable bool
}

func gitWorktrees(root string) ([]worktree, error) {
	cmd := exec.Command("git", "-C", root, "worktree", "list", "--porcelain", "-z")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("Git worktrees: %w", err)
	}
	var result []worktree
	var item worktree
	for _, field := range bytes.Split(output, []byte{0}) {
		s := string(field)
		switch {
		case s == "":
			if item.path != "" {
				result = append(result, item)
				item = worktree{}
			}
		case strings.HasPrefix(s, "worktree "):
			item.path = strings.TrimPrefix(s, "worktree ")
		case strings.HasPrefix(s, "branch "):
			item.branch = strings.TrimPrefix(strings.TrimPrefix(s, "branch "), "refs/heads/")
		case strings.HasPrefix(s, "HEAD "):
			item.head = strings.TrimPrefix(s, "HEAD ")
		case s == "detached":
			item.detached = true
		case s == "locked" || strings.HasPrefix(s, "locked "):
			item.locked = true
		case s == "prunable" || strings.HasPrefix(s, "prunable "):
			item.prunable = true
		}
	}
	return result, nil
}

type worktreeView struct{}

func (worktreeView) title() string         { return "Worktrees" }
func (worktreeView) filter(m model) string { return m.worktreeFilter }
func (worktreeView) selected(m model) int  { return m.worktreeSelected }
func (worktreeView) path(m model) string {
	items := m.worktreeMatches()
	if m.worktreeSelected >= 0 && m.worktreeSelected < len(items) {
		return items[m.worktreeSelected].path
	}
	return ""
}
func (worktreeView) setFilter(m *model, filter string) {
	selected := (worktreeView{}).path(*m)
	m.worktreeFilter = filter
	m.worktreeSelected = 0
	for i, item := range m.worktreeMatches() {
		if item.path == selected {
			m.worktreeSelected = i
			break
		}
	}
}
func (m model) worktreeMatches() []worktree {
	var result []worktree
	filter := strings.ToLower(m.worktreeFilter)
	for _, item := range m.worktrees {
		if strings.Contains(strings.ToLower(item.path), filter) || strings.Contains(strings.ToLower(item.branch), filter) {
			result = append(result, item)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		a, b := result[i].path == m.worktreeRoot, result[j].path == m.worktreeRoot
		if a != b {
			return a
		}
		return result[i].path < result[j].path
	})
	return result
}
func (worktreeView) lines(m model) []string {
	var lines []string
	for _, item := range m.worktreeMatches() {
		marker := "  "
		if item.path == m.worktreeRoot {
			marker = "* "
		}
		text := marker + item.path
		if item.branch != "" {
			text += " (" + item.branch + ")"
		}
		if item.detached {
			text += " [detached]"
		}
		if item.locked {
			text += " [locked]"
		}
		if item.prunable {
			text += " [prunable]"
		}
		if info, err := os.Stat(item.path); err != nil || !info.IsDir() {
			text += " [unavailable]"
		}
		lines = append(lines, text)
	}
	return lines
}
func (worktreeView) key(m *model, key string) (bool, tea.Cmd) {
	last := max(0, len(m.worktreeMatches())-1)
	switch key {
	case "up", "k":
		m.worktreeSelected = max(0, m.worktreeSelected-1)
	case "down", "j":
		m.worktreeSelected = min(last, m.worktreeSelected+1)
	case "g":
		m.worktreeSelected = 0
	case "G":
		m.worktreeSelected = last
	case "pgup":
		m.worktreeSelected = max(0, m.worktreeSelected-max(1, m.height-5))
	case "pgdown":
		m.worktreeSelected = min(last, m.worktreeSelected+max(1, m.height-5))
	case "/":
		m.editing = true
	case "esc":
		(worktreeView{}).setFilter(m, "")
	case "r":
		m.refresh()
		if m.showGit {
			m.refreshGit()
		}
		m.refreshWorktrees(true)
	case "enter":
		path := (worktreeView{}).path(*m)
		if path == "" {
			m.message = "No item selected"
			break
		}
		c, err := loadColumnCompact(path, "", m.hidden, m.order, "", m.compactAt(path))
		if err != nil {
			m.message = fmt.Sprintf("Worktree is inaccessible: %v", err)
			break
		}
		m.columns, m.focus, m.start = []column{c}, 0, -1
		m.bufferFocus, m.bufferZoom, m.bufferAutoZoom = false, false, false
		if m.showGit {
			m.refreshGit()
		}
		m.refreshWorktrees(true)
	default:
		return false, nil
	}
	return true, nil
}

func (m *model) refreshWorktrees(force bool) {
	if !m.bufferOpen || !m.sideWorktrees || len(m.columns) == 0 {
		return
	}
	root, err := gitRoot(m.current().path)
	if err == nil && root == m.worktreeRoot && !force && m.worktreeError == "" {
		return
	}
	selected := (worktreeView{}).path(*m)
	m.worktreeRoot, m.worktreeError, m.worktrees = root, "", nil
	if err != nil {
		m.worktreeError = err.Error()
	} else if root == "" {
		m.worktreeError = "Not a Git repository"
	} else {
		m.worktrees, err = gitWorktrees(root)
		if err != nil {
			m.worktreeError = err.Error()
		}
	}
	m.worktreeSelected = 0
	for i, item := range m.worktreeMatches() {
		if item.path == selected {
			m.worktreeSelected = i
			break
		}
	}
}

func (m *model) toggleWorktrees() {
	if m.bufferOpen && m.sideWorktrees && !m.bufferFocus {
		m.bufferFocus = true
		return
	}
	if m.bufferOpen && !m.sideWorktrees {
		m.sideGit, m.sideWorktrees, m.bufferFocus = false, true, true
		m.refreshWorktrees(true)
		return
	}
	m.sideGit, m.sideWorktrees = false, true
	m.toggleBuffer()
	if m.bufferOpen {
		m.refreshWorktrees(true)
	}
}
