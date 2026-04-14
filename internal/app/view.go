package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/jonathangulliksen/lazytmux/internal/styles"
)

func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	if !m.hasTmux {
		return styles.ErrorStyle.Render("tmux is not installed. Please install tmux first.")
	}

	// When an overlay is active, center it over a dimmed full-screen background
	switch m.mode {
	case ModeConfirm:
		return m.renderCenteredOverlay(m.renderConfirmDialog())
	case ModeInput:
		return m.renderCenteredOverlay(m.renderInputDialog())
	case ModeHelp:
		return m.renderCenteredOverlay(m.renderHelpOverlay())
	}

	leftCol := m.renderLeftColumn()
	rightCol := m.preview.View()
	mainRow := lipgloss.JoinHorizontal(lipgloss.Top, leftCol, rightCol)
	helpBar := m.renderHelpBar()

	return lipgloss.JoinVertical(lipgloss.Left, mainRow, helpBar)
}

func (m Model) renderCenteredOverlay(content string) string {
	// Dim background
	bg := lipgloss.NewStyle().
		Width(m.width).
		Height(m.height).
		Background(lipgloss.Color("#111111")).
		Foreground(lipgloss.Color("#444444")).
		Render("")

	_ = bg // lipgloss.Place renders on blank space, which is clean enough

	return lipgloss.Place(
		m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		content,
	)
}

func (m Model) renderLeftColumn() string {
	sessionsView := m.sessions.View()
	configsView := m.configs.View()
	return lipgloss.JoinVertical(lipgloss.Left, sessionsView, configsView)
}

func (m Model) renderHelpBar() string {
	var parts []string

	if m.status.Text != "" && time.Now().Before(m.status.Expires) {
		textStyle := styles.HelpDesc
		if m.status.IsError {
			textStyle = styles.ErrorStyle
		}
		parts = append(parts, textStyle.Render(m.status.Text))
	} else {
		bindings := []struct{ key, desc string }{
			{"tab", "switch panel"},
			{"r", "run config"},
			{"enter", "attach"},
			{"g", "go to session"},
			{"s", "stop/kill"},
			{"d", "delete"},
			{"e", "edit"},
			{"n", "new"},
			{"?", "help"},
			{"q", "quit"},
		}
		for _, b := range bindings {
			k := styles.HelpKey.Render(b.key)
			sep := styles.HelpSep.Render(":")
			d := styles.HelpDesc.Render(b.desc)
			parts = append(parts, k+sep+d)
		}
	}

	sep := styles.HelpSep.Render("  ")
	line := strings.Join(parts, sep)

	indicator := ""
	if !m.hasTmuxinator {
		indicator = styles.WindowCount.Render("  [tmux only]")
	}

	return styles.StatusBar.
		Width(m.width).
		Render(line + indicator)
}

func (m Model) renderConfirmDialog() string {
	body := lipgloss.JoinVertical(lipgloss.Left,
		styles.OverlayTitle.Render("Confirm"),
		"",
		styles.PreviewValue.Render(m.confirmMsg),
		"",
		styles.HelpKey.Render("y")+" "+styles.HelpDesc.Render("yes")+"   "+
			styles.HelpKey.Render("n / esc")+" "+styles.HelpDesc.Render("cancel"),
	)
	return styles.OverlayStyle.Render(body)
}

func (m Model) renderInputDialog() string {
	body := lipgloss.JoinVertical(lipgloss.Left,
		styles.OverlayTitle.Render(m.inputPrompt),
		"",
		m.input.View(),
		"",
		styles.HelpDesc.Render("enter  confirm    esc  cancel"),
	)
	return styles.OverlayStyle.Render(body)
}

func (m Model) renderHelpOverlay() string {
	rows := []struct{ key, desc string }{
		{"tab", "Switch active panel (Sessions / Configs)"},
		{"j / ↓  or scroll", "Move down"},
		{"k / ↑  or scroll", "Move up"},
		{"r", "Run config (start tmuxinator session)"},
		{"enter", "Attach to running session"},
		{"g", "Jump to matching session / config"},
		{"s", "Stop session (tmuxinator) / Kill tmux session"},
		{"d", "Delete config file (configs panel only)"},
		{"e", "Edit config in $EDITOR"},
		{"n", "New tmuxinator config"},
		{"/", "Filter / search"},
		{"pgup / ctrl+u", "Scroll preview up"},
		{"pgdn / ctrl+d", "Scroll preview down"},
		{"scroll wheel", "Scroll lists or preview"},
		{"?", "Toggle this help"},
		{"q / ctrl+c", "Quit"},
	}

	keyW := 16
	var rowLines []string
	for _, r := range rows {
		key := lipgloss.NewStyle().
			Foreground(styles.ColorSecondary).
			Width(keyW).
			Render(r.key)
		desc := styles.PreviewValue.Render(r.desc)
		rowLines = append(rowLines, "  "+key+"  "+desc)
	}

	legend := ""
	if m.activePanel == PanelSessions {
		legend = "\n" + styles.PreviewComment.Render(
			"  Session badges:  attached  config",
		)
	} else {
		legend = "\n" + styles.PreviewComment.Render(
			"  Config badges:  running",
		)
	}

	body := lipgloss.JoinVertical(lipgloss.Left,
		append(
			[]string{styles.OverlayTitle.Render("Keybindings"), ""},
			append(rowLines, legend, "", styles.HelpDesc.Render("  press ? or esc to close"))...,
		)...,
	)

	return styles.OverlayStyle.Render(body)
}

// legendItem renders a colored badge label pair for the help overlay.
func legendItem(badge, label string, badgeStyle lipgloss.Style) string {
	return fmt.Sprintf("  %s %s", badgeStyle.Render(badge), label)
}
