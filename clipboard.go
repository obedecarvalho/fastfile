package main

import (
	"fmt"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type clipboardFinished struct{ err error }

func copyPathCommand(path string) tea.Cmd {
	return func() tea.Msg {
		commands := [][]string{
			{"wl-copy"},
			{"xclip", "-selection", "clipboard"},
			{"xsel", "--clipboard", "--input"},
			{"pbcopy"},
		}
		var failures []string
		for _, args := range commands {
			if _, err := exec.LookPath(args[0]); err != nil {
				continue
			}
			cmd := exec.Command(args[0], args[1:]...)
			cmd.Stdin = strings.NewReader(path)
			if err := cmd.Run(); err == nil {
				return clipboardFinished{}
			} else {
				failures = append(failures, fmt.Sprintf("%s: %v", args[0], err))
			}
		}
		if len(failures) == 0 {
			return clipboardFinished{fmt.Errorf("install wl-copy, xclip, xsel or pbcopy")}
		}
		return clipboardFinished{fmt.Errorf("%s", strings.Join(failures, "; "))}
	}
}
