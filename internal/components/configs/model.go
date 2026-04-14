package configs

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jonathangulliksen/lazytmux/internal/styles"
	"github.com/jonathangulliksen/lazytmux/internal/tmuxinator"
)

// Item wraps a TmuxinatorConfig for the list component.
type Item struct {
	Config    tmuxinator.TmuxinatorConfig
	IsRunning bool
}

func (i Item) Title() string       { return i.Config.Name }
func (i Item) Description() string { return i.Config.Root }
func (i Item) FilterValue() string { return i.Config.Name }

// Delegate is a custom list delegate that renders config items with [R] badges.
type Delegate struct{}

func (d Delegate) Height() int                             { return 1 }
func (d Delegate) Spacing() int                            { return 0 }
func (d Delegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d Delegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(Item)
	if !ok {
		return
	}

	name := i.Config.Name
	badge := ""
	if i.IsRunning {
		badge = styles.RunningBadge.Render(" running")
	}

	var line string
	if index == m.Index() {
		cursor := styles.SelectedItem.Render("> ")
		nameStr := styles.SelectedItem.Render(name)
		line = cursor + nameStr + badge
	} else {
		nameStr := styles.NormalItem.Render("  " + name)
		line = nameStr + lipgloss.NewStyle().Foreground(styles.ColorSuccess).Render(badge)
	}

	fmt.Fprint(w, line)
}

// Model is the configs panel model.
type Model struct {
	list     list.Model
	configs  []tmuxinator.TmuxinatorConfig
	running  map[string]bool
	width    int
	height   int
	active   bool
	Selected int
}

func New(width, height int) Model {
	l := list.New(nil, Delegate{}, width, height)
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetFilteringEnabled(true)
	l.SetShowStatusBar(false)
	l.Styles.NoItems = lipgloss.NewStyle().Foreground(styles.ColorMuted).Padding(0, 2)
	l.SetStatusBarItemName("config", "configs")

	return Model{
		list:    l,
		running: make(map[string]bool),
		width:   width,
		height:  height,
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

func (m *Model) SetConfigs(cfgs []tmuxinator.TmuxinatorConfig, running map[string]bool) {
	m.configs = cfgs
	m.running = running

	items := make([]list.Item, len(cfgs))
	for i, c := range cfgs {
		items[i] = Item{Config: c, IsRunning: running[c.Name]}
	}
	m.list.SetItems(items)
}

func (m *Model) MarkRunning(names map[string]bool) {
	m.running = names
	items := make([]list.Item, len(m.configs))
	for i, c := range m.configs {
		items[i] = Item{Config: c, IsRunning: names[c.Name]}
	}
	m.list.SetItems(items)
}

func (m *Model) SelectByIndex(i int) {
	m.list.Select(i)
}

func (m *Model) MoveUp() {
	idx := m.list.Index()
	if idx > 0 {
		m.list.Select(idx - 1)
	}
}

func (m *Model) MoveDown() {
	idx := m.list.Index()
	if idx < len(m.configs)-1 {
		m.list.Select(idx + 1)
	}
}

func (m *Model) ClickItem(y int) {
	target := m.list.Index() - m.visibleIndex() + y
	if target >= 0 && target < len(m.configs) {
		m.list.Select(target)
	}
}

func (m *Model) visibleIndex() int {
	idx := m.list.Index()
	if idx < m.height {
		return idx
	}
	return m.height - 1
}

func (m Model) SelectedConfig() *tmuxinator.TmuxinatorConfig {
	item, ok := m.list.SelectedItem().(Item)
	if !ok {
		return nil
	}
	return &item.Config
}

func (m Model) SelectedIndex() int {
	return m.list.Index()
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
	title := "Configs"
	if m.active {
		title = styles.PanelTitle.Render(title)
	} else {
		title = styles.InactivePanelTitle.Render(title)
	}

	content := m.list.View()

	// Show empty state if no configs
	if len(m.configs) == 0 {
		content = lipgloss.NewStyle().
			Foreground(styles.ColorMuted).
			Padding(1, 2).
			Render("No tmuxinator configs found.\nPress n to create one.")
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
		Height(m.height + 2). // +2 for header
		Render(strings.TrimRight(body, "\n"))
}
