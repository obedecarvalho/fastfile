package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFilePreview(t *testing.T) {
	for _, tc := range []struct {
		name, content, want string
		truncated           bool
	}{
		{"text", "hello\nworld\n", "hello|world", false},
		{"empty", "", "(empty)", false},
		{"binary", "a\x00b", "(binary file)", false},
		{"windows-1252", "ol\xe1 mundo", "olá mundo", false},
		{"utf16le", "\xff\xfeo\x00l\x00\xe1\x00", "olá", false},
		{"utf16be", "\xfe\xff\x00o\x00l\x00\xe1", "olá", false},
		{"controls", "\x1b[31mred\x1b[0m\ttext\x07", "red text", false},
		{"large", strings.Repeat("a", previewLimit) + "b", strings.Repeat("a", previewLimit), true},
		{"utf8 boundary", strings.Repeat("a", previewLimit-1) + "é", strings.Repeat("a", previewLimit-1), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "file")
			if err := os.WriteFile(path, []byte(tc.content), 0600); err != nil {
				t.Fatal(err)
			}
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			lines, truncated := filePreview(path, info)
			if strings.Join(lines, "|") != tc.want || truncated != tc.truncated {
				t.Fatalf("unexpected preview: length %d, truncated %v", len(strings.Join(lines, "|")), truncated)
			}
		})
	}
}

func TestPreviewView(t *testing.T) {
	dir := t.TempDir()
	child := filepath.Join(dir, "child")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(child, ".hidden"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	c, err := loadColumn(dir, "", false, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	m := model{columns: []column{c}, start: -1, width: 120, height: 12}
	if !strings.Contains(m.View(), "(empty)") {
		t.Fatal("directory with only hidden entries should appear empty")
	}
	m.hidden = true
	if !strings.Contains(m.View(), ".hidden") || strings.Contains(m.View(), "(empty)") {
		t.Fatal("hidden entry should appear when enabled")
	}
}

func TestPreviewLinesTruncation(t *testing.T) {
	lines := previewLines([]string{"one", "two", "three"}, false, 2, 20)
	if strings.TrimSpace(lines[0]) != "one" || strings.TrimSpace(lines[1]) != "(truncated)" {
		t.Fatalf("unexpected lines: %q", lines)
	}
}
