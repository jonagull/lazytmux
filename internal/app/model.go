package app

import (
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/jonathangulliksen/lazytmux/internal/components/configs"
	"github.com/jonathangulliksen/lazytmux/internal/components/preview"
	"github.com/jonathangulliksen/lazytmux/internal/components/sessions"
	"github.com/jonathangulliksen/lazytmux/internal/tmux"
	"github.com/jonathangulliksen/lazytmux/internal/tmuxinator"
)

type Panel int

const (
	PanelConfigs Panel = iota
	PanelSessions
)

type Mode int

const (
	ModeNormal Mode = iota
	ModeConfirm
	ModeInput
	ModeHelp
)

// Messages
type ConfigsLoadedMsg struct {
	Configs []tmuxinator.TmuxinatorConfig
}

type SessionsRefreshedMsg struct {
	Sessions []tmux.Session
}

type WindowsLoadedMsg struct {
	Session string
	Windows []tmux.Window
}

type ConfigFileChangedMsg struct{}

type StatusMsg struct {
	Text    string
	IsError bool
	Expires time.Time
}

type Model struct {
	configs     configs.Model
	sessions    sessions.Model
	preview     preview.Model
	help        help.Model
	keys        KeyMap
	input       textinput.Model
	activePanel Panel
	mode        Mode
	width       int
	height      int
	err         error
	status      StatusMsg
	confirmMsg  string
	confirmAction func() tea.Cmd
	inputPrompt string
	inputAction func(string) tea.Cmd
	hasTmuxinator bool
	hasTmux       bool
	insideTmux    bool
	allConfigs    []tmuxinator.TmuxinatorConfig
	allSessions   []tmux.Session
	// Panel boundaries for mouse click routing
	leftColW    int // width of left column (sessions + configs)
	sessionsH   int // height of sessions panel including border
}

func New() Model {
	inp := textinput.New()
	inp.CharLimit = 64
	inp.Width = 30

	m := Model{
		configs:  configs.New(40, 10),
		sessions: sessions.New(40, 6),
		preview:  preview.New(60, 20),
		help:     help.New(),
		keys:     DefaultKeys(),
		input:    inp,
		activePanel: PanelSessions,
		hasTmuxinator: tmuxinator.IsInstalled(),
		hasTmux:       tmux.IsInstalled(),
		insideTmux:    tmux.IsInsideTmux(),
	}
	m.sessions.SetActive(true)
	return m
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		loadConfigs(),
		refreshSessions(),
		tickSessions(),
	)
}

func loadConfigs() tea.Cmd {
	return func() tea.Msg {
		cfgs, _ := tmuxinator.LoadAll()
		return ConfigsLoadedMsg{Configs: cfgs}
	}
}

func refreshSessions() tea.Cmd {
	return func() tea.Msg {
		sessions, _ := tmux.ListSessions()
		return SessionsRefreshedMsg{Sessions: sessions}
	}
}

func tickSessions() tea.Cmd {
	return tea.Tick(2*time.Second, func(t time.Time) tea.Msg {
		sessions, _ := tmux.ListSessions()
		return SessionsRefreshedMsg{Sessions: sessions}
	})
}

func watchConfigs() tea.Cmd {
	return tea.Tick(3*time.Second, func(t time.Time) tea.Msg {
		return ConfigFileChangedMsg{}
	})
}
