package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompactDirectories(t *testing.T) {
	root := t.TempDir()
	leaf := filepath.Join(root, "a", "b", "c")
	if err := os.MkdirAll(leaf, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(leaf, "file"), []byte("content"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a", ".hidden"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	c, err := loadColumnCompact(root, "", false, 0, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.entries) != 1 || c.entries[0].name != filepath.Join("a", "b", "c") {
		t.Fatalf("unexpected entries: %+v", c.entries)
	}
	m := model{columns: []column{c}, compactDirs: true, start: -1, width: 120, height: 12}
	if m.selectedPath() != leaf || !strings.Contains(m.View(), "file") {
		t.Fatal("compact selection or lookahead points to wrong directory")
	}
	m.follow()
	if m.current().path != leaf {
		t.Fatal("follow should open the final directory")
	}
	m.back()
	if m.selectedPath() != leaf {
		t.Fatal("back should preserve compact selection")
	}
	c, err = loadColumnCompact(root, "", true, 0, "", true)
	if err != nil || c.entries[0].name != "a" {
		t.Fatal("visible hidden files should stop compaction")
	}
	c, err = loadColumn(root, "", false, 0, "")
	if err != nil || c.entries[0].name != "a" {
		t.Fatal("compaction should be disabled by default")
	}
}

func TestCompactDoesNotFollowSymlinks(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "a"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(root, filepath.Join(root, "a", "loop")); err != nil {
		t.Fatal(err)
	}
	c, err := loadColumnCompact(root, "", false, 0, "", true)
	if err != nil || c.entries[0].name != "a" {
		t.Fatal("symlinks should not be compacted")
	}
}

func TestInitialDirectoryNotCompacted(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "a", "b", "c"), 0700); err != nil {
		t.Fatal(err)
	}
	c, err := loadColumn(root, "", false, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	m := model{columns: []column{c}, initialDir: root, compactDirs: true, start: -1, width: 120, height: 12}
	m.refresh()
	if m.current().chosen().name != "a" {
		t.Fatal("initial directory should not be compacted on refresh")
	}
	m.follow()
	if m.current().chosen().name != filepath.Join("b", "c") {
		t.Fatal("directories below the initial directory should be compacted")
	}
}
