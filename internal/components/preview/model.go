package preview

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jonathangulliksen/lazytmux/internal/styles"
	"github.com/jonathangulliksen/lazytmux/internal/tmux"
	"github.com/jonathangulliksen/lazytmux/internal/tmuxinator"
)

type Model struct {
	viewport viewport.Model
	width    int
	height   int
	title    string
}

func New(width, height int) Model {
	vp := viewport.New(width, height)
	vp.Style = lipgloss.NewStyle()
	// Disable all built-in key handling — we control scrolling explicitly
	disabled := key.NewBinding(key.WithDisabled())
	vp.KeyMap = viewport.KeyMap{
		PageDown:     disabled,
		PageUp:       disabled,
		HalfPageUp:   disabled,
		HalfPageDown: disabled,
		Up:           disabled,
		Down:         disabled,
	}
	return Model{
		viewport: vp,
		width:    width,
		height:   height,
		title:    "Preview",
	}
}

func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.viewport.Width = width
	m.viewport.Height = height
}

func (m *Model) ShowConfig(cfg tmuxinator.TmuxinatorConfig) {
	m.title = "Preview — " + cfg.Name
	m.viewport.SetContent(formatConfig(cfg))
	m.viewport.GotoTop()
}

func (m *Model) ShowSession(session tmux.Session, windows []tmux.Window, paneOutput string) {
	m.title = "Preview — " + session.Name
	m.viewport.SetContent(formatSession(session, windows, paneOutput))
	m.viewport.GotoBottom()
}

func (m *Model) ShowEmpty() {
	m.title = "Preview"
	m.viewport.SetContent(
		lipgloss.NewStyle().
			Foreground(styles.ColorMuted).
			Render("Select a config or session to preview."),
	)
}

func (m *Model) ScrollUp(lines int) {
	m.viewport.LineUp(lines)
}

func (m *Model) ScrollDown(lines int) {
	m.viewport.LineDown(lines)
}

func (m *Model) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return cmd
}

func (m Model) View() string {
	title := styles.InactivePanelTitle.Render(m.title)
	header := lipgloss.NewStyle().Padding(0, 1).Render(title)

	body := lipgloss.JoinVertical(lipgloss.Left, header, m.viewport.View())

	return styles.InactiveBorder.
		Width(m.width).
		Height(m.height + 2).
		Render(strings.TrimRight(body, "\n"))
}

// formatConfig renders a tmuxinator config for the preview pane.
func formatConfig(cfg tmuxinator.TmuxinatorConfig) string {
	var sb strings.Builder

	kv := func(key, value string) string {
		return styles.PreviewKey.Render(key+":") + " " + styles.PreviewValue.Render(value)
	}

	sb.WriteString(kv("name", cfg.Name) + "\n")
	if cfg.Root != "" {
		sb.WriteString(kv("root", cfg.Root) + "\n")
	}
	sb.WriteString("\n")

	if len(cfg.Windows) == 0 {
		sb.WriteString(styles.PreviewComment.Render("# no windows defined") + "\n")
		return sb.String()
	}

	sb.WriteString(styles.PreviewKey.Render("windows:") + "\n")
	for _, w := range cfg.Windows {
		sb.WriteString("  " + styles.PreviewKey.Render("- "+w.Name+":") + "\n")
		if w.Layout != "" {
			sb.WriteString("      " + kv("layout", w.Layout) + "\n")
		}
		panes := w.ParsedPanes()
		if len(panes) > 0 {
			sb.WriteString("      " + styles.PreviewKey.Render("panes:") + "\n")
			for _, p := range panes {
				if p == "" {
					p = styles.PreviewComment.Render("(empty)")
				} else {
					p = styles.PreviewValue.Render(p)
				}
				sb.WriteString("        - " + p + "\n")
			}
		}
	}

	return sb.String()
}

// formatSession renders session details + captured pane output for the preview pane.
func formatSession(session tmux.Session, windows []tmux.Window, paneOutput string) string {
	var sb strings.Builder

	kv := func(key, value string) string {
		return styles.PreviewKey.Render(key+":") + " " + styles.PreviewValue.Render(value)
	}

	// Session metadata header
	sb.WriteString(kv("session", session.Name) + "\n")
	sb.WriteString(kv("windows", fmt.Sprintf("%d", session.Windows)) + "\n")

	attached := "no"
	if session.Attached {
		attached = styles.AttachedBadge.Render("yes (attached)")
	}
	sb.WriteString(styles.PreviewKey.Render("attached:") + " " + attached + "\n")

	if session.HasConfig {
		sb.WriteString(styles.PreviewKey.Render("tmuxinator:") + " " + styles.RunningBadge.Render("config found") + "\n")
	}

	if len(windows) > 0 {
		sb.WriteString("\n" + styles.PreviewKey.Render("windows:") + "\n")
		for _, w := range windows {
			active := ""
			if w.Active {
				active = styles.AttachedBadge.Render(" *")
			}
			sb.WriteString(fmt.Sprintf("  [%d] %s%s",
				w.Index,
				styles.PreviewValue.Render(w.Name),
				active,
			))
			if w.Panes > 1 {
				sb.WriteString(styles.PreviewComment.Render(fmt.Sprintf(" (%d panes)", w.Panes)))
			}
			sb.WriteString("\n")
		}
	}

	// Pane output (scrollback)
	if paneOutput != "" {
		divider := styles.PreviewComment.Render(strings.Repeat("─", 40))
		sb.WriteString("\n" + divider + "\n")
		sb.WriteString(styles.PreviewKey.Render("active pane output") + " " +
			styles.PreviewComment.Render("(scroll with ↑↓/pgup/pgdn)") + "\n")
		sb.WriteString(divider + "\n\n")
		sb.WriteString(paneOutput)
	}

	return sb.String()
}
