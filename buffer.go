package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type bufferState struct {
	paths    []string
	filter   string
	selected int
}

const bufferShortcutTimeout = 800 * time.Millisecond

func (m *model) switchBuffer(index int) {
	m.buffers[m.bufferIndex] = bufferState{m.buffer, m.bufferFilter, m.bufferSelected}
	m.bufferIndex = index
	state := m.buffers[index]
	m.buffer, m.bufferFilter, m.bufferSelected = state.paths, state.filter, state.selected
}

func (m model) bufferHasItems(index int) bool {
	if index == m.bufferIndex {
		return len(m.buffer) > 0
	}
	return len(m.buffers[index].paths) > 0
}

func (m *model) navigateBuffer(direction int) {
	for step := 1; step <= 10; step++ {
		index := (m.bufferIndex + direction*step + 100) % 10
		if m.bufferHasItems(index) {
			m.switchBuffer(index)
			return
		}
	}
	if m.bufferIndex != 0 {
		m.switchBuffer(0)
	}
}

func (m *model) addBufferAt(index int, path string) bool {
	if path == "" {
		return false
	}
	paths := &m.buffers[index].paths
	if index == m.bufferIndex {
		paths = &m.buffer
	}
	for _, item := range *paths {
		if item == path {
			return false
		}
	}
	*paths = append(*paths, path)
	return true
}

func (m *model) startBufferAdd(path string) (tea.Model, tea.Cmd) {
	m.bufferPrefixPath = path
	m.bufferPrefixRemoval = false
	m.bufferSequence++
	sequence := m.bufferSequence
	return *m, tea.Tick(bufferShortcutTimeout, func(time.Time) tea.Msg {
		return bufferTimeoutMsg(sequence)
	})
}

func (m *model) finishBufferPrefix() {
	path := m.bufferPrefixPath
	m.bufferPrefixPath = ""
	if m.bufferPrefixRemoval {
		m.removeBufferPath(path)
		if len(m.buffer) == 0 {
			m.navigateBuffer(1)
		}
	} else {
		m.addBufferAt(0, path)
	}
}

func (m model) bufferDisplayPath(path string) string {
	root := m.initialDir
	if root == "" && len(m.columns) > 0 {
		root = m.columns[0].path
	}
	if relative, err := filepath.Rel(root, path); err == nil {
		return relative
	}
	return path
}

func (m model) bufferMatches() []string {
	var matches []string
	for _, path := range m.buffer {
		if strings.Contains(strings.ToLower(m.bufferDisplayPath(path)), strings.ToLower(m.bufferFilter)) {
			matches = append(matches, path)
		}
	}
	return matches
}

func (m model) bufferPath() string {
	matches := m.bufferMatches()
	if m.bufferSelected < 0 || m.bufferSelected >= len(matches) {
		return ""
	}
	return matches[m.bufferSelected]
}

func (m *model) setBufferFilter(filter string) {
	selected := m.bufferPath()
	m.bufferFilter = filter
	m.bufferSelected = 0
	for i, path := range m.bufferMatches() {
		if path == selected {
			m.bufferSelected = i
			break
		}
	}
}

func (m *model) removeBufferPath(path string) {
	for i, item := range m.buffer {
		if item == path {
			m.buffer = append(m.buffer[:i], m.buffer[i+1:]...)
			m.bufferSelected = min(m.bufferSelected, max(0, len(m.bufferMatches())-1))
			return
		}
	}
}

func (m model) hasBuffered(path string) bool {
	for _, item := range m.buffer {
		if item == path {
			return true
		}
	}
	return false
}

func (m *model) toggleBuffer() {
	if m.bufferOpen {
		if m.bufferZoom && !m.bufferAutoZoom {
			return
		}
		m.bufferOpen, m.bufferFocus, m.bufferZoom, m.bufferAutoZoom = false, false, false, false
		m.zoomColumn = m.savedColumnZoom
		return
	}
	m.savedColumnZoom = m.zoomColumn
	m.zoomColumn = false
	m.bufferOpen, m.bufferFocus = true, true
	m.bufferAutoZoom = m.width < 48
	m.bufferZoom = m.bufferAutoZoom
}

func (m *model) bufferKey(key string) (bool, tea.Cmd) {
	matches := m.bufferMatches()
	last := max(0, len(matches)-1)
	switch key {
	case "[":
		m.navigateBuffer(-1)
	case "]":
		m.navigateBuffer(1)
	case "up", "k":
		m.bufferSelected = max(0, m.bufferSelected-1)
	case "down", "j":
		m.bufferSelected = min(last, m.bufferSelected+1)
	case "g":
		m.bufferSelected = 0
	case "G":
		m.bufferSelected = last
	case "pgup":
		m.bufferSelected = max(0, m.bufferSelected-max(1, m.height-5))
	case "pgdown":
		m.bufferSelected = min(last, m.bufferSelected+max(1, m.height-5))
	case "/":
		m.editing = true
	case "esc":
		m.setBufferFilter("")
	case "b":
		path := m.bufferPath()
		if path != "" {
			m.bufferPrefixRemoval = true
			m.bufferPrefixPath = path
			m.bufferSequence++
			sequence := m.bufferSequence
			return true, tea.Tick(bufferShortcutTimeout, func(time.Time) tea.Msg {
				return bufferTimeoutMsg(sequence)
			})
		}
	case "v", "e", "d":
		path := m.bufferPath()
		if path == "" {
			m.message = "No item selected"
			return true, nil
		}
		info, err := os.Stat(path)
		if err != nil {
			m.message = fmt.Sprintf("Item is inaccessible: %v", err)
			return true, nil
		}
		if key != "d" && !info.Mode().IsRegular() {
			m.message = "Select a regular file"
			return true, nil
		}
		return true, externalCommand(key, path, filepath.Dir(path), m.configPath)
	default:
		return false, nil
	}
	return true, nil
}

func metadata(path string) string {
	if path == "" {
		return ""
	}
	info, err := os.Stat(path)
	if err != nil {
		return "Item is inaccessible"
	}
	text := fmt.Sprintf("Size: %s | Modified: %s | Permissions: %s", humanSize(info.Size()), info.ModTime().Format("2006-01-02 15:04"), info.Mode())
	if info.Mode().IsRegular() {
		f, err := os.Open(path)
		if err == nil {
			defer f.Close()
			data, err := io.ReadAll(io.LimitReader(f, previewLimit))
			if err == nil && bytes.IndexByte(data, 0) >= 0 {
				text += " | Detected content: " + http.DetectContentType(data)
			}
		}
	}
	return text
}
