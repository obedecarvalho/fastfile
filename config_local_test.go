package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStartingDirectoryConfigPrecedence(t *testing.T) {
	dir := t.TempDir()
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.MkdirAll(filepath.Join(home, ".config"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".config", "fastfile.conf"), []byte("editor = global\nsidebar_width = 20%\n"), 0600); err != nil {
		t.Fatal(err)
	}
	local := filepath.Join(dir, ".fastfile.conf")
	if got := selectConfigPath(dir, ""); got != "" {
		t.Fatalf("expected default config, got %q", got)
	}
	if err := os.WriteFile(local, []byte("editor = local\ncompact_directories = true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	selected := selectConfigPath(dir, "")
	if selected != local {
		t.Fatalf("expected local config, got %q", selected)
	}
	config, _, err := readConfig(selected)
	if err != nil || config["editor"] != "local" || config["compact_directories"] != "true" || config["sidebar_width"] != "" {
		t.Fatalf("local config should replace global: %v, %v", config, err)
	}
	if got := selectConfigPath(dir, "custom.conf"); got != "custom.conf" {
		t.Fatalf("explicit config should take precedence, got %q", got)
	}
}
