package tmuxinator

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

type CommandFinishedMsg struct {
	Action string
	Name   string
	Err    error
}

// Start starts a tmuxinator project.
func Start(name string) tea.Cmd {
	return func() tea.Msg {
		err := exec.Command("tmuxinator", "start", name).Run()
		return CommandFinishedMsg{Action: "start", Name: name, Err: err}
	}
}

// Stop stops a tmuxinator project.
func Stop(name string) tea.Cmd {
	return func() tea.Msg {
		err := exec.Command("tmuxinator", "stop", name).Run()
		return CommandFinishedMsg{Action: "stop", Name: name, Err: err}
	}
}

// Edit opens a config in $EDITOR, suspending the TUI.
func Edit(name string) tea.Cmd {
	path := filepath.Join(ConfigDir(), name+".yml")
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi"
	}
	return tea.ExecProcess(
		exec.Command(editor, path),
		func(err error) tea.Msg {
			return CommandFinishedMsg{Action: "edit", Name: name, Err: err}
		},
	)
}

// New creates a new tmuxinator config and opens it in $EDITOR.
func New(name string) tea.Cmd {
	return func() tea.Msg {
		if err := exec.Command("tmuxinator", "new", name).Run(); err != nil {
			return CommandFinishedMsg{Action: "new", Name: name, Err: err}
		}
		return CommandFinishedMsg{Action: "new", Name: name}
	}
}

// NewAndEdit creates a starter config file and opens it in the editor.
// It first creates the file, then uses tea.ExecProcess to suspend the TUI.
func NewAndEdit(name string) tea.Cmd {
	path := filepath.Join(ConfigDir(), name+".yml")
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi"
	}

	// Step 1: write the file synchronously before returning the ExecProcess cmd
	return func() tea.Msg {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			content := fmt.Sprintf("name: %s\nroot: ~/\n\nwindows:\n  - editor:\n      layout: main-vertical\n      panes:\n        - \"\"\n", name)
			if err := os.MkdirAll(ConfigDir(), 0755); err != nil {
				return CommandFinishedMsg{Action: "new", Name: name, Err: err}
			}
			if err := os.WriteFile(path, []byte(content), 0644); err != nil {
				return CommandFinishedMsg{Action: "new", Name: name, Err: err}
			}
		}
		// Return a special msg that triggers the ExecProcess
		return openEditorMsg{Editor: editor, Path: path, Name: name}
	}
}

// OpenEditorMsg triggers the editor via tea.ExecProcess (must be handled in Update).
type OpenEditorMsg struct {
	Editor string
	Path   string
	Name   string
}

type openEditorMsg = OpenEditorMsg

// EditFile opens the config file directly in the editor (no tmuxinator needed).
func EditFile(name string) tea.Cmd {
	path := filepath.Join(ConfigDir(), name+".yml")
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi"
	}
	return tea.ExecProcess(
		exec.Command(editor, path),
		func(err error) tea.Msg {
			return CommandFinishedMsg{Action: "edit", Name: name, Err: err}
		},
	)
}

// Delete removes a tmuxinator config file.
func Delete(name string) tea.Cmd {
	path := filepath.Join(ConfigDir(), name+".yml")
	return func() tea.Msg {
		err := os.Remove(path)
		return CommandFinishedMsg{Action: "delete", Name: name, Err: err}
	}
}
