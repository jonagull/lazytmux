package tmux

import (
	"fmt"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"
)

type CommandFinishedMsg struct {
	Action string
	Name   string
	Err    error
}

// SwitchTo switches to an existing tmux session.
func SwitchTo(name string) tea.Cmd {
	return func() tea.Msg {
		var err error
		if IsInsideTmux() {
			err = exec.Command("tmux", "switch-client", "-t", name).Run()
		} else {
			err = exec.Command("tmux", "attach-session", "-t", name).Run()
		}
		return CommandFinishedMsg{Action: "switch", Name: name, Err: err}
	}
}

// Kill kills a tmux session.
func Kill(name string) tea.Cmd {
	return func() tea.Msg {
		err := exec.Command("tmux", "kill-session", "-t", name).Run()
		return CommandFinishedMsg{Action: "kill", Name: name, Err: err}
	}
}

// NewSession creates a new detached tmux session.
func NewSession(name string) tea.Cmd {
	return func() tea.Msg {
		err := exec.Command("tmux", "new-session", "-d", "-s", name).Run()
		return CommandFinishedMsg{Action: "new", Name: name, Err: err}
	}
}

// RenameSession renames an existing tmux session.
func RenameSession(old, newName string) tea.Cmd {
	return func() tea.Msg {
		err := exec.Command("tmux", "rename-session", "-t", old, newName).Run()
		return CommandFinishedMsg{Action: "rename", Name: newName, Err: err}
	}
}

// SwitchToCmd returns a tea.ExecCommand that attaches to a session
// (used when outside tmux — suspends TUI).
func SwitchToCmd(name string) tea.Cmd {
	if IsInsideTmux() {
		return SwitchTo(name)
	}
	return tea.ExecProcess(
		exec.Command("tmux", "attach-session", "-t", name),
		func(err error) tea.Msg {
			return CommandFinishedMsg{Action: "attach", Name: name, Err: err}
		},
	)
}

// CheckInstalled returns an error if tmux is not installed.
func CheckInstalled() error {
	if !IsInstalled() {
		return fmt.Errorf("tmux is not installed or not in PATH")
	}
	return nil
}
