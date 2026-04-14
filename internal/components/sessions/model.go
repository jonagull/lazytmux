package sessions

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jonathangulliksen/lazytmux/internal/styles"
	"github.com/jonathangulliksen/lazytmux/internal/tmux"
)

// Item wraps a tmux.Session for the list component.
type Item struct {
	Session tmux.Session
}

func (i Item) Title() string       { return i.Session.Name }
func (i Item) Description() string { return "" }
func (i Item) FilterValue() string { return i.Session.Name }

// Delegate renders session items with window count and badges.
type Delegate struct{}

func (d Delegate) Height() int                             { return 1 }
func (d Delegate) Spacing() int                            { return 0 }
func (d Delegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d Delegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(Item)
	if !ok {
		return
	}

	s := i.Session
	suffix := styles.WindowCount.Render(fmt.Sprintf(" (%dw)", s.Windows))

	attachedBadge := ""
	if s.Attached {
		attachedBadge = styles.AttachedBadge.Render(" attached")
	}
	configBadge := ""
	if s.HasConfig {
		configBadge = styles.RunningBadge.Render(" config")
	}

	var line string
	if index == m.Index() {
		cursor := styles.SelectedItem.Render("> ")
		nameStr := styles.SelectedItem.Render(s.Name)
		line = cursor + nameStr + suffix + attachedBadge + configBadge
	} else {
		nameStr := styles.NormalItem.Render("  " + s.Name)
		line = nameStr + suffix + attachedBadge + configBadge
	}

	fmt.Fprint(w, line)
}

// Model is the sessions panel model.
type Model struct {
	list     list.Model
	sessions []tmux.Session
	width    int
	height   int
	active   bool
}

func New(width, height int) Model {
	l := list.New(nil, Delegate{}, width, height)
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetFilteringEnabled(true)
	l.SetShowStatusBar(false)
	l.Styles.NoItems = lipgloss.NewStyle().Foreground(styles.ColorMuted).Padding(0, 2)
	l.SetStatusBarItemName("session", "sessions")

	return Model{
		list:   l,
		width:  width,
		height: height,
	}
}

func (m *Model) SetActive(active bool) {
	m.active = active
}

func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.list.SetSize(width, height)
}

func (m *Model) SetSessions(sessions []tmux.Session) {
	m.sessions = sessions
	items := make([]list.Item, len(sessions))
	for i, s := range sessions {
		items[i] = Item{Session: s}
	}
	m.list.SetItems(items)
}

func (m *Model) MoveUp() {
	idx := m.list.Index()
	if idx > 0 {
		m.list.Select(idx - 1)
	}
}

func (m *Model) MoveDown() {
	idx := m.list.Index()
	if idx < len(m.sessions)-1 {
		m.list.Select(idx + 1)
	}
}

// ClickItem selects the item at a given Y offset within the list content area.
func (m *Model) ClickItem(y int) {
	// Account for list's internal pagination offset
	// The list renders items starting at its top; y=0 is the first visible item
	target := m.list.Index() - m.visibleIndex() + y
	if target >= 0 && target < len(m.sessions) {
		m.list.Select(target)
	}
}

// visibleIndex returns how far the current selection is from the top of the visible area.
func (m *Model) visibleIndex() int {
	// bubbles/list doesn't expose scroll offset, so we approximate:
	// cursor is clamped to [0, height-1] in the visible window
	idx := m.list.Index()
	if idx < m.height {
		return idx
	}
	return m.height - 1
}

// SelectByName moves the cursor to the session with the given name.
// Returns true if found.
func (m *Model) SelectByName(name string) bool {
	for i, s := range m.sessions {
		if s.Name == name {
			m.list.Select(i)
			return true
		}
	}
	return false
}

func (m Model) SelectedSession() *tmux.Session {
	item, ok := m.list.SelectedItem().(Item)
	if !ok {
		return nil
	}
	return &item.Session
}

func (m *Model) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return cmd
}

func (m Model) IsFiltering() bool {
	return m.list.FilterState() == list.Filtering
}

func (m Model) View() string {
	title := "Sessions"
	if m.active {
		title = styles.PanelTitle.Render(title)
	} else {
		title = styles.InactivePanelTitle.Render(title)
	}

	content := m.list.View()

	if len(m.sessions) == 0 {
		content = lipgloss.NewStyle().
			Foreground(styles.ColorMuted).
			Padding(0, 2).
			Render("No active tmux sessions.")
	}

	header := lipgloss.NewStyle().
		Padding(0, 1).
		Render(title)

	body := lipgloss.JoinVertical(lipgloss.Left, header, content)

	border := styles.InactiveBorder
	if m.active {
		border = styles.ActiveBorder
	}

	return border.
		Width(m.width).
		Height(m.height + 2).
		Render(strings.TrimRight(body, "\n"))
}
