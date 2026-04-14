package tmux

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// IsInstalled returns true if tmux is available.
func IsInstalled() bool {
	_, err := exec.LookPath("tmux")
	return err == nil
}

// IsInsideTmux returns true if we're running inside a tmux session.
func IsInsideTmux() bool {
	return os.Getenv("TMUX") != ""
}

// ListSessions returns all active tmux sessions.
func ListSessions() ([]Session, error) {
	if !IsInstalled() {
		return nil, fmt.Errorf("tmux is not installed")
	}

	out, err := exec.Command("tmux", "list-sessions",
		"-F", "#{session_name}\t#{session_windows}\t#{session_attached}\t#{session_created}",
	).Output()
	if err != nil {
		// No sessions is not a real error
		if strings.Contains(err.Error(), "no server running") ||
			strings.Contains(err.Error(), "exit status 1") {
			return nil, nil
		}
		return nil, fmt.Errorf("list sessions: %w", err)
	}

	var sessions []Session
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 4 {
			continue
		}
		windows, _ := strconv.Atoi(parts[1])
		attached := parts[2] == "1"
		created, _ := strconv.ParseInt(parts[3], 10, 64)
		sessions = append(sessions, Session{
			Name:     parts[0],
			Windows:  windows,
			Attached: attached,
			Created:  time.Unix(created, 0),
		})
	}
	return sessions, nil
}

// GetWindowDetails returns window details for a given session.
func GetWindowDetails(session string) ([]Window, error) {
	out, err := exec.Command("tmux", "list-windows",
		"-t", session,
		"-F", "#{window_index}\t#{window_name}\t#{window_active}\t#{window_panes}\t#{window_layout}",
	).Output()
	if err != nil {
		return nil, fmt.Errorf("list windows: %w", err)
	}

	var windows []Window
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 5 {
			continue
		}
		idx, _ := strconv.Atoi(parts[0])
		active := parts[2] == "1"
		panes, _ := strconv.Atoi(parts[3])
		// Layout string can be long; trim it to the layout name
		layout := parts[4]
		if comma := strings.Index(layout, ","); comma > 0 {
			layout = layout[:comma]
		}
		windows = append(windows, Window{
			Index:  idx,
			Name:   parts[1],
			Active: active,
			Panes:  panes,
			Layout: layout,
		})
	}
	return windows, nil
}

// CapturePane captures the visible content + scrollback of the active pane in a session.
func CapturePane(session string) (string, error) {
	// Get the active window first
	out, err := exec.Command("tmux", "display-message", "-t", session, "-p",
		"#{window_index}").Output()
	if err != nil {
		return "", err
	}
	winIdx := strings.TrimSpace(string(out))
	target := fmt.Sprintf("%s:%s", session, winIdx)

	// Capture last 200 lines of scrollback from active pane
	captured, err := exec.Command("tmux", "capture-pane",
		"-t", target,
		"-p",        // print to stdout
		"-e",        // include escape sequences (color)
		"-S", "-200", // 200 lines of scrollback
	).Output()
	if err != nil {
		// Try without escape sequences if that fails
		captured, err = exec.Command("tmux", "capture-pane",
			"-t", target,
			"-p",
			"-S", "-200",
		).Output()
		if err != nil {
			return "", err
		}
	}
	return string(captured), nil
}

// GetPaneDetails returns pane details for a given session/window.
func GetPaneDetails(session string, windowIdx int) ([]Pane, error) {
	target := fmt.Sprintf("%s:%d", session, windowIdx)
	out, err := exec.Command("tmux", "list-panes",
		"-t", target,
		"-F", "#{pane_index}\t#{pane_current_command}\t#{pane_active}\t#{pane_current_path}",
	).Output()
	if err != nil {
		return nil, fmt.Errorf("list panes: %w", err)
	}

	var panes []Pane
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 4 {
			continue
		}
		idx, _ := strconv.Atoi(parts[0])
		active := parts[2] == "1"
		panes = append(panes, Pane{
			Index:   idx,
			Command: parts[1],
			Active:  active,
			CWD:     parts[3],
		})
	}
	return panes, nil
}
