package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

const previewLimit = 256 * 1024

var version = "dev"

type entry struct {
	name   string
	info   os.FileInfo
	link   bool
	err    error
	branch string
}

type column struct {
	path             string
	entries          []entry
	selected, offset int
	filter           string
}

type model struct {
	columns                                  []column
	git                                      map[string]gitStatus
	focus                                    int
	allowParent                              bool
	reload                                   bool
	reloadInterval                           time.Duration
	showGit                                  bool
	hidden                                   bool
	compactDirs                              bool
	order, width, height, start              int
	editing                                  bool
	showHelp                                 bool
	zoomColumn                               bool
	helpOffset                               int
	selected                                 bool
	spacePrefix                              bool
	yankPath                                 string
	yankSequence                             int
	message                                  string
	configPath                               string
	initialDir                               string
	buffer                                   []string
	bufferFilter                             string
	bufferSelected                           int
	bufferIndex                              int
	buffers                                  [10]bufferState
	bufferPrefixPath                         string
	bufferPrefixRemoval                      bool
	bufferSequence                           int
	bufferOpen, bufferFocus, bufferZoom      bool
	bufferAutoZoom, savedColumnZoom          bool
	sideGit                                  bool
	sideWorktrees                            bool
	worktreeRoot, worktreeFilter             string
	worktreeError                            string
	worktreeSelected                         int
	worktrees                                []worktree
	gitViewRoot, gitViewFilter               string
	gitViewBranch                            string
	gitViewError                             string
	gitViewSelected                          int
	gitStagedCollapsed, gitUnstagedCollapsed bool
	gitViewStatuses                          map[string]gitStatus
	sidebarWidthPercent                      int
}

var helpLines = []string{
	"↑/↓ or k/j    Move selection",
	"→, l, Enter   Enter directory",
	"←, h, Backspace   Go to parent directory",
	"g / G         First / last item",
	"[ / ]         Shift columns / switch buffers",
	"z             Zoom / restore focused column",
	"b / b0-b9     Add to buffer 0 / chosen buffer",
	"b / b0-b9     Remove / copy item in buffer sidebar",
	"Space b       Open / close buffer",
	"Space g       Open / close Git view",
	"Space w       Open / close worktrees",
	"Space f       Focus files",
	"Page Up / Page Down   Move through side column",
	".             Toggle hidden files",
	"/             Filter names",
	"Enter / Esc   Confirm / clear filter",
	"s             Change sort order",
	"r             Refresh listing and Git status",
	"v / e / d     View / edit / Git diff",
	"y / yy        Copy item name / absolute path",
	"Ctrl+g        Toggle Git indicators",
	"?             Open / close shortcuts",
	"Ctrl+Space    Select and exit",
	"q / Ctrl+c    Exit",
}

func loadColumn(path, filter string, hidden bool, order int, selected string) (column, error) {
	return loadColumnCompact(path, filter, hidden, order, selected, false)
}

func loadColumnCompact(path, filter string, hidden bool, order int, selected string, compact bool) (column, error) {
	items, err := os.ReadDir(path)
	if err != nil {
		return column{}, err
	}
	c := column{path: path, filter: filter}
	for _, item := range items {
		name := item.Name()
		if !hidden && strings.HasPrefix(name, ".") {
			continue
		}
		link := item.Type()&os.ModeSymlink != 0
		info, err := os.Stat(filepath.Join(path, name))
		if err != nil {
			info, _ = item.Info()
		}
		if compact && err == nil && info.IsDir() && !link {
			name, info = compactDirectory(path, name, info, hidden)
		}
		if !strings.Contains(strings.ToLower(name), strings.ToLower(filter)) {
			continue
		}
		branch := ""
		if err == nil && info.IsDir() {
			dir := filepath.Join(path, name)
			if _, statErr := os.Stat(filepath.Join(dir, ".git")); statErr == nil {
				branch, _ = gitBranch(dir)
			}
		}
		c.entries = append(c.entries, entry{name, info, link, err, branch})
	}
	sort.SliceStable(c.entries, func(i, j int) bool {
		a, b := c.entries[i], c.entries[j]
		ad, bd := a.info != nil && a.info.IsDir(), b.info != nil && b.info.IsDir()
		if ad != bd {
			return ad
		}
		if a.info != nil && b.info != nil {
			if order == 1 && a.info.Size() != b.info.Size() {
				return a.info.Size() > b.info.Size()
			}
			if order == 2 && !a.info.ModTime().Equal(b.info.ModTime()) {
				return a.info.ModTime().After(b.info.ModTime())
			}
		}
		return strings.ToLower(a.name) < strings.ToLower(b.name)
	})
	for i, e := range c.entries {
		if e.name == selected {
			c.selected = i
			break
		}
	}
	return c, nil
}

func compactDirectory(parent, name string, info os.FileInfo, hidden bool) (string, os.FileInfo) {
	for {
		if _, err := os.Stat(filepath.Join(parent, name, ".git")); err == nil {
			break
		}
		items, err := os.ReadDir(filepath.Join(parent, name))
		if err != nil {
			break
		}
		var visible []os.DirEntry
		for _, item := range items {
			if hidden || !strings.HasPrefix(item.Name(), ".") {
				visible = append(visible, item)
			}
		}
		if len(visible) != 1 || !visible[0].IsDir() || visible[0].Type()&os.ModeSymlink != 0 {
			break
		}
		next := filepath.Join(name, visible[0].Name())
		nextInfo, err := os.Stat(filepath.Join(parent, next))
		if err != nil {
			break
		}
		name, info = next, nextInfo
	}
	return name, info
}

func (m *model) current() *column { return &m.columns[m.focus] }
func (m model) compactAt(path string) bool {
	return m.compactDirs && filepath.Clean(path) != filepath.Clean(m.initialDir)
}
func (m *model) selectedPath() string {
	c := m.current()
	if e := c.chosen(); e != nil {
		return filepath.Join(c.path, e.name)
	}
	return c.path
}
func (c *column) chosen() *entry {
	if len(c.entries) == 0 {
		return nil
	}
	return &c.entries[c.selected]
}
func (m *model) refresh() {
	for i := range m.columns {
		old := m.columns[i]
		name := ""
		if e := old.chosen(); e != nil {
			name = e.name
		}
		c, err := loadColumnCompact(old.path, old.filter, m.hidden, m.order, name, m.compactAt(old.path))
		if err != nil {
			m.message = err.Error()
			continue
		}
		m.columns[i] = c
		if i+1 < len(m.columns) {
			e := c.chosen()
			if e == nil || e.err != nil || e.info == nil || !e.info.IsDir() || filepath.Join(c.path, e.name) != m.columns[i+1].path {
				m.columns = m.columns[:i+1]
				m.focus = min(m.focus, i)
				break
			}
		}
	}
}
func (m *model) refilter(filter string) {
	c := m.current()
	name := ""
	if e := c.chosen(); e != nil {
		name = e.name
	}
	next, err := loadColumnCompact(c.path, filter, m.hidden, m.order, name, m.compactAt(c.path))
	if err != nil {
		m.message = err.Error()
		return
	}
	*c = next
	newName := ""
	if e := c.chosen(); e != nil {
		newName = e.name
	}
	if name != newName {
		m.columns = m.columns[:m.focus+1]
	}
}
func (m *model) follow() {
	c := m.current()
	e := c.chosen()
	if e == nil {
		return
	}
	if e.err != nil {
		m.message = e.err.Error()
		return
	}
	if e.info == nil || !e.info.IsDir() {
		m.message = "Not a directory"
		return
	}
	path := filepath.Join(c.path, e.name)
	if m.focus+1 < len(m.columns) && m.columns[m.focus+1].path == path {
		m.focus++
		m.start = -1
		return
	}
	next, err := loadColumnCompact(path, "", m.hidden, m.order, "", m.compactAt(path))
	if err != nil {
		m.message = err.Error()
		return
	}
	m.columns = append(m.columns[:m.focus+1], next)
	m.focus++
	if m.showGit {
		for path, status := range gitStatuses(next.path) {
			if m.git == nil {
				m.git = make(map[string]gitStatus)
			}
			m.git[path] = status
		}
	}
	m.start = -1
}
func (m *model) back() {
	if m.focus > 0 {
		m.focus--
		m.start = -1
		return
	}
	if !m.allowParent {
		return
	}
	c := m.current()
	parent := filepath.Dir(c.path)
	if parent == c.path {
		return
	}
	next, err := loadColumnCompact(parent, "", m.hidden, m.order, filepath.Base(c.path), m.compactAt(parent))
	if err != nil {
		m.message = err.Error()
		return
	}
	m.columns = append([]column{next}, m.columns...)
	if m.showGit {
		for path, status := range gitStatuses(next.path) {
			if m.git == nil {
				m.git = make(map[string]gitStatus)
			}
			m.git[path] = status
		}
	}
	m.start = -1
}

type reloadMsg time.Time
type yankTimeoutMsg int
type bufferTimeoutMsg int

func (m model) reloadTick() tea.Cmd {
	interval := m.reloadInterval
	if interval <= 0 {
		interval = 5 * time.Second
	}
	return tea.Tick(interval, func(t time.Time) tea.Msg { return reloadMsg(t) })
}

func (m model) Init() tea.Cmd {
	if m.reload {
		return m.reloadTick()
	}
	return nil
}
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case bufferTimeoutMsg:
		if int(msg) == m.bufferSequence && m.bufferPrefixPath != "" {
			m.finishBufferPrefix()
		}
	case yankTimeoutMsg:
		if int(msg) == m.yankSequence && m.yankPath != "" {
			path := m.yankPath
			m.yankPath = ""
			return m, copyPathCommand(filepath.Base(path))
		}
	case clipboardFinished:
		if msg.err != nil {
			m.message = "Clipboard: " + msg.err.Error()
		} else {
			m.message = "Copied to clipboard"
		}
	case externalFinished:
		m.refresh()
		if m.showGit {
			m.refreshGit()
		}
		m.refreshGitView(true)
		m.refreshWorktrees(true)
		if msg.err != nil {
			m.message = msg.err.Error()
		}
	case reloadMsg:
		if m.reload {
			m.refresh()
			if m.showGit {
				m.refreshGit()
			}
			m.refreshGitView(true)
			m.refreshWorktrees(true)
			return m, m.reloadTick()
		}
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if m.bufferOpen && !m.zoomColumn && msg.Width < 48 && !m.bufferZoom {
			m.bufferFocus, m.bufferZoom, m.bufferAutoZoom = true, true, true
		}
	case tea.KeyMsg:
		key := msg.String()
		if m.bufferPrefixPath != "" {
			if len(key) == 1 && key[0] >= '0' && key[0] <= '9' {
				path := m.bufferPrefixPath
				m.bufferPrefixPath = ""
				index := int(key[0] - '0')
				m.addBufferAt(index, path)
				return m, nil
			}
			m.finishBufferPrefix()
		}
		if m.yankPath != "" && key != "y" {
			path := m.yankPath
			m.yankPath = ""
			updated, cmd := m.Update(msg)
			return updated, tea.Batch(copyPathCommand(filepath.Base(path)), cmd)
		}
		if key == "ctrl+c" {
			return m, tea.Quit
		}
		if m.showHelp {
			switch key {
			case "?", "esc":
				m.showHelp = false
			case "up", "k":
				m.helpOffset = max(0, m.helpOffset-1)
			case "down", "j":
				m.helpOffset = min(max(0, len(helpLines)-max(1, m.height-2)), m.helpOffset+1)
			case "pgup":
				m.helpOffset = max(0, m.helpOffset-max(1, m.height-2))
			case "pgdown":
				m.helpOffset = min(max(0, len(helpLines)-max(1, m.height-2)), m.helpOffset+max(1, m.height-2))
			}
			return m, nil
		}
		if key == "ctrl+g" {
			m.showGit = !m.showGit
			if m.showGit {
				m.refreshGit()
			}
			return m, nil
		}
		if m.editing {
			filter := m.current().filter
			if m.bufferFocus {
				filter = m.sideView().filter(m)
			}
			setFilter := func(value string) {
				if m.bufferFocus {
					m.sideView().setFilter(&m, value)
				} else {
					m.refilter(value)
				}
			}
			switch key {
			case "enter":
				m.editing = false
			case "esc":
				m.editing = false
				setFilter("")
			case "backspace":
				r := []rune(filter)
				if len(r) > 0 {
					setFilter(string(r[:len(r)-1]))
				}
			default:
				if msg.Type == tea.KeyRunes {
					setFilter(filter + string(msg.Runes))
				}
			}
			return m, nil
		}
		m.message = ""
		if m.spacePrefix {
			m.spacePrefix = false
			switch key {
			case "b":
				m.toggleSideView(false)
			case "g":
				m.toggleSideView(true)
			case "w":
				m.toggleWorktrees()
			case "f":
				if !m.bufferZoom {
					m.bufferFocus = false
				}
			}
			return m, nil
		}
		if key == " " {
			m.spacePrefix = true
			return m, nil
		}
		if key == "y" {
			if m.yankPath != "" {
				path := m.yankPath
				m.yankPath = ""
				return m, copyPathCommand(path)
			}
			var path string
			if m.bufferFocus {
				path = m.sideView().path(m)
			} else if e := m.current().chosen(); e != nil {
				path = filepath.Join(m.current().path, e.name)
			}
			if path == "" {
				m.message = "No item selected"
				return m, nil
			}
			path, err := filepath.Abs(path)
			if err != nil {
				m.message = "Clipboard: " + err.Error()
				return m, nil
			}
			m.yankPath = path
			m.yankSequence++
			sequence := m.yankSequence
			return m, tea.Tick(400*time.Millisecond, func(time.Time) tea.Msg {
				return yankTimeoutMsg(sequence)
			})
		}
		if key == "z" && m.bufferFocus {
			if !m.bufferZoom {
				m.bufferZoom = true
				m.bufferAutoZoom = false
			} else if m.width >= 48 {
				m.bufferZoom, m.bufferAutoZoom = false, false
			}
			return m, nil
		}
		if m.bufferFocus {
			if handled, cmd := m.sideView().key(&m, key); handled {
				return m, cmd
			}
			if key != "?" && key != "q" {
				return m, nil
			}
		}
		c := m.current()
		oldDirectory := c.path
		oldSelection := ""
		if e := c.chosen(); e != nil {
			oldSelection = e.name
		}
		switch key {
		case "b":
			if e := c.chosen(); e != nil {
				return m.startBufferAdd(filepath.Join(c.path, e.name))
			}
		case "v", "e", "d":
			e := c.chosen()
			if e == nil {
				m.message = "No item selected"
				break
			}
			if e.err != nil || e.info == nil {
				m.message = "Item is inaccessible"
				break
			}
			if key != "d" && !e.info.Mode().IsRegular() {
				m.message = "Select a regular file"
				break
			}
			return m, externalCommand(key, filepath.Join(c.path, e.name), c.path, m.configPath)
		case "?":
			m.showHelp = true
			m.helpOffset = 0
		case "ctrl+@":
			m.selected = true
			return m, tea.Quit
		case "q":
			return m, tea.Quit
		case "up", "k":
			if c.selected > 0 {
				c.selected--
			}
			m.start = -1
		case "down", "j":
			if c.selected+1 < len(c.entries) {
				c.selected++
			}
			m.start = -1
		case "g":
			c.selected = 0
			m.start = -1
		case "G":
			if len(c.entries) > 0 {
				c.selected = len(c.entries) - 1
			}
			m.start = -1
		case "right", "l", "enter":
			m.follow()
		case "left", "h", "backspace":
			m.back()
		case ".":
			m.hidden = !m.hidden
			m.refresh()
		case "s":
			m.order = (m.order + 1) % 3
			m.refresh()
		case "r":
			m.refresh()
			if m.showGit {
				m.refreshGit()
			}
			m.refreshGitView(true)
			m.refreshWorktrees(true)
		case "/":
			m.editing = true
		case "esc":
			m.refilter("")
		case "z":
			m.zoomColumn = !m.zoomColumn
		case "[":
			if m.start < 0 {
				m.start = m.autoStart()
			}
			m.start = max(0, m.start-1)
		case "]":
			if m.start < 0 {
				m.start = m.autoStart()
			}
			m.start = min(len(m.columns)-1, m.start+1)
		}
		if key == "up" || key == "k" || key == "down" || key == "j" || key == "g" || key == "G" || key == "." || key == "s" || key == "r" {
			newSelection := ""
			if e := m.current().chosen(); e != nil {
				newSelection = e.name
			}
			if oldSelection != newSelection {
				m.columns = m.columns[:m.focus+1]
			}
		}
		if m.current().path != oldDirectory {
			m.refreshGitView(false)
			m.refreshWorktrees(false)
		}
	}
	return m, nil
}

func (m model) slots() int { return max(1, m.width/24) }
func (m model) autoStart() int {
	end := m.focus + 2
	if m.current().chosen() != nil {
		end++
	}
	return max(0, end-m.slots())
}

func humanSize(size int64) string {
	if size < 1024 {
		return fmt.Sprintf("%d bytes", size)
	}
	value := float64(size)
	units := []string{"bytes", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}
	i := 0
	for value >= 1024 && i < len(units)-1 {
		value /= 1024
		i++
	}
	return fmt.Sprintf("%.1f %s (%d bytes)", value, units[i], size)
}

func fit(s string, width int) string {
	if width <= 0 {
		return ""
	}
	return runewidth.FillRight(runewidth.Truncate(s, width, "…"), width)
}
func (m model) View() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	if m.showHelp {
		return m.helpView()
	}
	orders := []string{"name", "size", "date"}
	header := fit(m.current().path+"  | sort: "+orders[m.order], m.width)
	footer := "? shortcuts  Space b buffer  Space g git  Space w worktrees  Space f files  q quit"
	filter := m.current().filter
	if m.bufferFocus {
		filter = m.sideView().filter(m)
	}
	if m.editing {
		footer = "/" + filter + "_"
	} else if m.message != "" {
		footer = m.message
	} else if filter != "" {
		footer = "Filter: " + filter + "  (Esc clears)  " + footer
	}
	if m.height == 1 {
		return header
	}
	metadataHeight := 0
	if m.height >= 3 {
		metadataHeight = 1
	}
	bodyHeight := max(0, m.height-2-metadataHeight)
	columns := append([]column(nil), m.columns...)
	c := &columns[len(columns)-1]
	var next column
	var preview []string
	var previewTruncated bool
	if e := c.chosen(); e != nil {
		path := filepath.Join(c.path, e.name)
		if e.err != nil || e.info == nil {
			preview = []string{"(unable to read file)"}
		} else if e.info.IsDir() {
			var err error
			next, err = loadColumnCompact(path, "", m.hidden, m.order, "", m.compactAt(path))
			if err != nil {
				preview = []string{"(unable to read directory)"}
			} else if len(next.entries) == 0 {
				preview = []string{"(empty)"}
			}
		}
	}
	if c.chosen() != nil {
		columns = append(columns, next)
	}
	slots := m.slots()
	showBuffer := m.bufferOpen && !m.zoomColumn
	if showBuffer {
		slots = max(1, slots-1)
	}
	start := m.start
	if start < 0 {
		end := m.focus + 2
		if c.chosen() != nil {
			end++
		}
		start = max(0, end-slots)
	}
	start = min(start, len(columns)-1)
	count := min(slots, len(columns)-start)
	if m.zoomColumn {
		start = m.focus
		count = 1
	}
	if m.bufferZoom {
		count = 0
	}
	if showBuffer {
		count++
	}
	colWidth := max(1, m.width/count)
	sideWidth := 0
	if showBuffer && !m.bufferZoom && count > 1 && m.sidebarWidthPercent > 0 {
		sideWidth = max(1, min(m.width-(count-1), m.width*m.sidebarWidthPercent/100))
		colWidth = max(1, (m.width-sideWidth)/(count-1))
	}
	rows := make([]string, bodyHeight)
	widthAt := func(n int) int {
		width := colWidth
		if sideWidth > 0 && n < count-1 {
			if n < (m.width-sideWidth)%(count-1) {
				width++
			}
		} else if sideWidth > 0 {
			width = sideWidth
		} else if n == count-1 {
			width = m.width - colWidth*(count-1)
		}
		return width
	}
	for n := 0; n < count; n++ {
		idx := start + n
		width := widthAt(n)
		sharedRight := n < count-1 && width >= 3 && widthAt(n+1) >= 3 && bodyHeight >= 3
		if sharedRight {
			width++
		}
		contentWidth := max(0, width-1)
		boxed := width >= 3 && bodyHeight >= 3
		contentHeight := bodyHeight
		if boxed {
			contentWidth = width - 2
			contentHeight = bodyHeight - 2
		}
		var lines []string
		isBuffer := showBuffer && n == count-1
		if !isBuffer && idx == len(m.columns) && preview == nil && c.chosen() != nil && c.chosen().err == nil && c.chosen().info != nil && !c.chosen().info.IsDir() {
			preview, previewTruncated = filePreview(filepath.Join(c.path, c.chosen().name), c.chosen().info)
		}
		if !isBuffer && idx == len(m.columns) && preview != nil {
			lines = previewLines(preview, previewTruncated, contentHeight, contentWidth)
		} else if !isBuffer {
			c := columns[idx]
			offset := c.offset
			if c.selected < offset {
				offset = c.selected
			}
			if c.selected >= offset+contentHeight && contentHeight > 0 {
				offset = c.selected - contentHeight + 1
			}
			if idx < len(m.columns) {
				m.columns[idx].offset = offset
			}
			for row := 0; row < contentHeight; row++ {
				i := offset + row
				text := ""
				if i < len(c.entries) {
					e := c.entries[i]
					var status gitStatus
					if m.showGit {
						status = m.statusFor(filepath.Join(c.path, e.name))
					}
					text = e.name
					if e.link {
						text += "@"
					}
					if e.info != nil && e.info.IsDir() {
						text += "/"
					}
					if marker := status.marker(); marker != "" {
						text = "[" + marker + "] " + text
					}
					if i == c.selected && idx < len(m.columns) {
						text = "> " + text
					} else {
						text = "  " + text
					}
					branchStart := len(text)
					if e.branch != "" {
						text += " (" + e.branch + ")"
					}
					text = fit(text, contentWidth)
					style := lipgloss.NewStyle()
					if status.modified {
						style = style.Foreground(lipgloss.Color("3"))
					} else if status.added || status.staged {
						style = style.Foreground(lipgloss.Color("2"))
					} else if status.untracked {
						style = style.Foreground(lipgloss.Color("6"))
					} else if status.ignored {
						style = style.Foreground(lipgloss.Color("8"))
					} else if e.info != nil && e.info.IsDir() {
						style = style.Foreground(lipgloss.Color("4"))
					}
					if i == c.selected && idx < len(m.columns) {
						style = style.Reverse(true)
						if idx == m.focus && !m.bufferFocus {
							style = style.Foreground(lipgloss.Color("2")).Bold(true)
						}
					}
					if e.branch != "" && branchStart < len(text) && strings.HasPrefix(text[branchStart:], " (") {
						branchText := text[branchStart+2:]
						suffix := ""
						if end := strings.IndexByte(branchText, ')'); end >= 0 {
							branchText, suffix = branchText[:end], branchText[end:]
						}
						text = style.Render(text[:branchStart+2]) +
							style.Foreground(lipgloss.Color("1")).Render(branchText) + style.Render(suffix)
					} else {
						text = style.Render(text)
					}
				} else {
					text = fit("", contentWidth)
				}
				lines = append(lines, text)
			}
		} else {
			view := m.sideView()
			linesForView := view.lines(m)
			selected := view.selected(m)
			offset := max(0, selected-contentHeight+1)
			for row := 0; row < contentHeight; row++ {
				text := ""
				i := offset + row
				if len(linesForView) == 0 && row == 0 {
					text = "(empty)"
					if m.sideWorktrees && m.worktreeError != "" {
						text = "(" + m.worktreeError + ")"
					} else if m.sideWorktrees && len(m.worktrees) > 0 {
						text = "(no matches)"
					} else if m.sideGit && m.gitViewError != "" {
						text = "(" + m.gitViewError + ")"
					} else if m.sideGit && len(m.gitViewStatuses) == 0 {
						text = "(no changes)"
					} else if (m.sideGit && len(m.gitViewStatuses) > 0) || (!m.sideGit && len(m.buffer) > 0) {
						text = "(no matches)"
					}
				} else if i < len(linesForView) {
					text = "  " + linesForView[i]
					if i == selected {
						text = "> " + linesForView[i]
					}
				}
				text = fit(text, contentWidth)
				style := lipgloss.NewStyle()
				if m.sideGit && !m.sideWorktrees && i < len(m.gitViewRows()) && m.gitViewRows()[i].path == "" {
					style = style.Bold(true).Foreground(lipgloss.Color("6"))
				}
				if i == selected && len(linesForView) > 0 && m.bufferFocus {
					style = style.Reverse(true).Foreground(lipgloss.Color("2")).Bold(true)
				}
				if m.sideWorktrees && i < len(linesForView) {
					items := m.worktreeMatches()
					item := items[i]
					branchStart := len("  ") + len("  ") + len(item.path)
					if item.branch != "" && branchStart+2 <= len(text) && strings.HasPrefix(text[branchStart:], " (") {
						branchText := text[branchStart+2:]
						suffix := ""
						if end := strings.IndexByte(branchText, ')'); end >= 0 {
							branchText, suffix = branchText[:end], branchText[end:]
						}
						text = style.Render(text[:branchStart+2]) +
							style.Foreground(lipgloss.Color("1")).Render(branchText) + style.Render(suffix)
					} else {
						text = style.Render(text)
					}
				} else {
					text = style.Render(text)
				}
				lines = append(lines, text)
			}
		}
		if boxed {
			color := lipgloss.Color("7")
			if (isBuffer && m.bufferFocus) || (!isBuffer && idx == m.focus && !m.bufferFocus) {
				color = lipgloss.Color("2")
			} else if !isBuffer && idx == m.focus && m.bufferFocus {
				// Keep the last focused file column visible while a sidebar has focus.
				color = lipgloss.Color("6")
			}
			border := lipgloss.NewStyle().Foreground(color)
			leftBorder := border
			if !m.bufferFocus && idx-1 == m.focus {
				leftBorder = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
			} else if m.bufferFocus && idx-1 == m.focus {
				leftBorder = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
			}
			rightTop, rightSide, rightBottom := "┐", "│", "┘"
			if sharedRight {
				rightTop, rightSide, rightBottom = "", "", ""
			}
			top := strings.Repeat("─", width-2)
			if !isBuffer && idx == m.focus && width >= 5 {
				top = " ◇ " + strings.Repeat("─", width-5)
			}
			titleText := m.sideView().title()
			if isBuffer && !m.sideGit && !m.sideWorktrees && m.bufferIndex != 0 {
				titleText = fmt.Sprintf("Buffer %d", m.bufferIndex)
			}
			if isBuffer && width >= len(titleText)+4 {
				title := " " + titleText + " "
				if m.sideGit && m.gitViewRoot != "" && m.gitViewBranch != "" {
					title = " Git · " + filepath.Base(m.gitViewRoot) + " · " + m.gitViewBranch + " "
				}
				title = runewidth.Truncate(title, width-2, "…")
				top = title + strings.Repeat("─", width-2-runewidth.StringWidth(title))
			}
			rows[0] += leftBorder.Render("┌") + border.Render(top+rightTop)
			for row, line := range lines {
				rows[row+1] += leftBorder.Render("│") + line + border.Render(rightSide)
			}
			rows[bodyHeight-1] += leftBorder.Render("└") + border.Render(strings.Repeat("─", width-2)+rightBottom)
			continue
		}
		for row := range rows {
			rows[row] += lines[row]
			rows[row] += "│"
		}
	}
	result := []string{header}
	result = append(result, rows...)
	if metadataHeight > 0 {
		path := ""
		if m.bufferFocus {
			path = m.sideView().path(m)
		} else if e := m.current().chosen(); e != nil {
			path = filepath.Join(m.current().path, e.name)
		}
		result = append(result, fit(metadata(path), m.width))
	}
	return strings.Join(append(result, fit(footer, m.width)), "\n")
}

func (m model) helpView() string {
	rows := []string{fit("Shortcuts", m.width)}
	if m.height == 1 {
		return rows[0]
	}
	bodyHeight := m.height - 2
	offset := min(m.helpOffset, max(0, len(helpLines)-max(1, bodyHeight)))
	for i := 0; i < bodyHeight; i++ {
		line := ""
		if offset+i < len(helpLines) {
			line = helpLines[offset+i]
		}
		rows = append(rows, fit(line, m.width))
	}
	rows = append(rows, fit("↑↓/jk or PgUp/PgDown scroll  ?/Esc close", m.width))
	return strings.Join(rows, "\n")
}

const usage = `fastfile %s
Usage: fastfile [--allow-parent] [--reload[=seconds]] [--git] [--show-hide] [--config file] [--example-config] [--help] [directory]

Argument:
  directory       Starting directory (default: current directory).

Options:
  --allow-parent  Allow navigation above the starting directory.
  --reload[=seconds]  Refresh periodically (default: 5 seconds).
  --git           Enable Git status indicators.
  --show-hide     Show hidden files at startup.
  --config file   Use an alternative configuration file.
  --example-config  Print an example configuration and exit.
  --help          Show this help and the version.
`

const exampleConfig = `# External commands; when unset, editor and pager use $EDITOR and $PAGER.
# editor = vim
# pager = less

# Git difftool name, configured in Git (required for the d shortcut).
# git_diff = meld

# Set to true if the Git difftool supports directory comparisons.
git_diff_dir = false

# Group single-child directory chains.
compact_directories = false

# Side column width: auto or a percentage from 1% to 99%.
sidebar_width = auto
`

type options struct {
	path, configPath                                              string
	allowParent, reload, showGit, showHidden, help, exampleConfig bool
	reloadInterval                                                time.Duration
}

func parseOptions(args []string) (options, error) {
	opts := options{path: "."}
	hasPath := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--allow-parent" {
			opts.allowParent = true
		} else if arg == "--reload" || strings.HasPrefix(arg, "--reload=") {
			opts.reload = true
			value := ""
			hasValue := strings.HasPrefix(arg, "--reload=")
			if hasValue {
				value = strings.TrimPrefix(arg, "--reload=")
			} else if i+1 < len(args) && len(args[i+1]) > 0 &&
				(args[i+1][0] >= '0' && args[i+1][0] <= '9' ||
					strings.HasPrefix(args[i+1], "-") && len(args[i+1]) > 1 && args[i+1][1] >= '0' && args[i+1][1] <= '9') {
				i++
				value, hasValue = args[i], true
			}
			if hasValue {
				seconds, err := strconv.ParseInt(value, 10, 64)
				if err != nil || seconds <= 0 || seconds > int64((1<<63-1)/int64(time.Second)) {
					return opts, fmt.Errorf("--reload requires a positive whole number of seconds")
				}
				opts.reloadInterval = time.Duration(seconds) * time.Second
			}
		} else if arg == "--git" {
			opts.showGit = true
		} else if arg == "--show-hide" {
			opts.showHidden = true
		} else if arg == "--help" {
			opts.help = true
		} else if arg == "--example-config" {
			opts.exampleConfig = true
		} else if arg == "--config" {
			i++
			if i == len(args) || args[i] == "" || strings.HasPrefix(args[i], "--") {
				return opts, fmt.Errorf("--config requires a file path")
			}
			opts.configPath = args[i]
		} else if strings.HasPrefix(arg, "--config=") {
			opts.configPath = strings.TrimPrefix(arg, "--config=")
			if opts.configPath == "" {
				return opts, fmt.Errorf("--config requires a file path")
			}
		} else if !hasPath && !strings.HasPrefix(arg, "-") {
			opts.path, hasPath = arg, true
		} else {
			return opts, fmt.Errorf("invalid argument: %s", arg)
		}
	}
	return opts, nil
}

func main() {
	opts, err := parseOptions(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprintf(os.Stderr, usage, version)
		os.Exit(2)
	}
	if opts.help {
		fmt.Printf(usage, version)
		return
	}
	if opts.exampleConfig {
		fmt.Print(exampleConfig)
		return
	}
	abs, err := filepath.Abs(opts.path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	compact := false
	sidebarWidth := 0
	configPath := selectConfigPath(abs, opts.configPath)
	if config, _, configErr := readConfig(configPath); configErr == nil {
		if config["compact_directories"] != "" {
			compact, err = strconv.ParseBool(config["compact_directories"])
			if err != nil {
				fmt.Fprintln(os.Stderr, "invalid compact_directories value: use true or false")
				os.Exit(1)
			}
		}
		sidebarWidth, err = parseSidebarWidth(config["sidebar_width"])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	c, err := loadColumn(abs, "", opts.showHidden, 0, "")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	m := model{columns: []column{c}, start: -1, allowParent: opts.allowParent, reload: opts.reload, reloadInterval: opts.reloadInterval, showGit: opts.showGit, hidden: opts.showHidden, configPath: configPath, initialDir: abs, compactDirs: compact, sidebarWidthPercent: sidebarWidth}
	if m.showGit {
		m.refreshGit()
	}
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		fmt.Fprintln(os.Stderr, "terminal unavailable:", err)
		os.Exit(1)
	}
	defer tty.Close()
	final, err := tea.NewProgram(m, tea.WithAltScreen(), tea.WithInput(tty), tea.WithOutput(tty)).Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if result := final.(model); result.selected {
		fmt.Println(result.selectedPath())
	}
}
