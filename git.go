package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

func gitRoot(dir string) (string, error) {
	cmd := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if strings.Contains(stderr.String(), "not a git repository") {
			return "", nil
		}
		return "", fmt.Errorf("Git: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSuffix(string(out), "\n"), nil
}

func gitBranch(root string) (string, error) {
	cmd := exec.Command("git", "-C", root, "symbolic-ref", "--quiet", "--short", "HEAD")
	out, err := cmd.Output()
	if err == nil {
		return strings.TrimSpace(string(out)), nil
	}
	if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
		return "", fmt.Errorf("Git branch: %w", err)
	}
	out, err = exec.Command("git", "-C", root, "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		return "", fmt.Errorf("Git HEAD: %w", err)
	}
	return "detached · " + strings.TrimSpace(string(out)), nil
}

// gitFileStatuses returns only porcelain entries, unlike gitStatuses, which
// also aggregates statuses for ancestor directories.
func gitFileStatuses(root string) (map[string]gitStatus, error) {
	cmd := exec.Command("git", "-C", root, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("Git status: %w", err)
	}
	statuses := make(map[string]gitStatus)
	records := bytes.Split(output, []byte{0})
	for i := 0; i < len(records); i++ {
		record := records[i]
		if len(record) < 4 || record[2] != ' ' {
			continue
		}
		x, y := record[0], record[1]
		status := gitStatus{x: x, y: y}
		if x == '?' && y == '?' {
			status.untracked = true
		} else {
			status.added = x == 'A'
			status.staged = x != ' ' && x != '?' && x != 'A'
			status.modified = y != ' ' && y != '?'
			status.deleted = x == 'D' || y == 'D'
		}
		statuses[filepath.Join(root, string(record[3:]))] = status
		if x == 'R' || x == 'C' || y == 'R' || y == 'C' {
			i++
		}
	}
	return statuses, nil
}

type gitStatus struct {
	added, staged, modified, untracked, ignored, deleted bool
	x, y                                                 byte
}

func (s gitStatus) merge(other gitStatus) gitStatus {
	mergeColumn := func(a, b byte) byte {
		if a == 0 || a == ' ' {
			return b
		}
		if b == 0 || b == ' ' || a == b {
			return a
		}
		return '*'
	}
	return gitStatus{
		added: s.added || other.added, staged: s.staged || other.staged,
		modified: s.modified || other.modified, untracked: s.untracked || other.untracked,
		ignored: s.ignored || other.ignored, deleted: s.deleted || other.deleted,
		x: mergeColumn(s.x, other.x), y: mergeColumn(s.y, other.y),
	}
}

func (s gitStatus) marker() string {
	if s.ignored {
		return "!!"
	}
	x, y := s.x, s.y
	if (x == 0 || x == ' ') && (y == 0 || y == ' ') {
		return ""
	}
	if x == 0 || x == ' ' {
		x = '.'
	}
	if y == 0 || y == ' ' {
		y = '.'
	}
	return string([]byte{x, y})
}

func (m model) statusFor(path string) gitStatus {
	status := m.git[path]
	for parent := filepath.Dir(path); parent != filepath.Dir(parent); parent = filepath.Dir(parent) {
		if m.git[parent].ignored {
			status.ignored = true
			break
		}
	}
	return status
}

// gitStatuses returns statuses for files and all their ancestor directories.
func gitStatuses(dir string) map[string]gitStatus {
	rootOutput, err := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return nil
	}
	root := strings.TrimSuffix(string(rootOutput), "\n")
	output, err := exec.Command("git", "-C", root, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignored=matching").Output()
	if err != nil {
		return nil
	}
	statuses := make(map[string]gitStatus)
	records := bytes.Split(output, []byte{0})
	for i := 0; i < len(records); i++ {
		record := records[i]
		if len(record) < 4 || record[2] != ' ' {
			continue
		}
		x, y := record[0], record[1]
		status := gitStatus{x: x, y: y}
		if x == '!' && y == '!' {
			status.ignored = true
		} else if x == '?' && y == '?' {
			status.untracked = true
		} else {
			status.added = x == 'A'
			status.staged = x != ' ' && x != '?' && x != 'A'
			status.modified = y != ' ' && y != '?'
			status.deleted = x == 'D' || y == 'D'
		}
		path := filepath.Join(root, string(record[3:]))
		for path != root && path != filepath.Dir(path) {
			statuses[path] = statuses[path].merge(status)
			// Ignored status applies to the ignored item, not its containing folders.
			status.ignored = false
			if x == '!' && y == '!' {
				status.x, status.y = 0, 0
			}
			path = filepath.Dir(path)
		}
		// In porcelain -z, a rename/copy includes a second NUL-delimited source path.
		if x == 'R' || x == 'C' || y == 'R' || y == 'C' {
			i++
		}
	}
	return statuses
}

func (m *model) refreshGit() {
	m.git = make(map[string]gitStatus)
	for _, c := range m.columns {
		for path, status := range gitStatuses(c.path) {
			m.git[path] = status
		}
	}
}
