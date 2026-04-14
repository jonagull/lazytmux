package app

import (
	"fmt"
	"os/exec"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/jonathangulliksen/lazytmux/internal/tmux"
	"github.com/jonathangulliksen/lazytmux/internal/tmuxinator"
)

func execCmd(name string, args ...string) *exec.Cmd {
	return exec.Command(name, args...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.layoutPanels()
		return m, nil

	case ConfigsLoadedMsg:
		m.allConfigs = msg.Configs
		m.syncData()
		m.updatePreview()
		return m, watchConfigs()

	case SessionsRefreshedMsg:
		m.allSessions = msg.Sessions
		m.syncData()
		m.updatePreview()
		return m, tickSessions()

	case WindowsLoadedMsg:
		for _, s := range m.allSessions {
			if s.Name == msg.Session {
				paneOutput, _ := tmux.CapturePane(s.Name)
				m.preview.ShowSession(s, msg.Windows, paneOutput)
				break
			}
		}
		return m, nil

	case ConfigFileChangedMsg:
		return m, loadConfigs()

	case StatusMsg:
		m.status = msg
		return m, nil

	case tmuxinator.CommandFinishedMsg:
		return m.handleTmuxinatorCmd(msg)

	case tmux.CommandFinishedMsg:
		return m.handleTmuxCmd(msg)

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case tmuxinator.OpenEditorMsg:
		return m, tea.ExecProcess(
			execCmd(msg.Editor, msg.Path),
			func(err error) tea.Msg {
				return tmuxinator.CommandFinishedMsg{Action: "edit", Name: msg.Name, Err: err}
			},
		)

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, m.delegateMsg(msg)
}

func (m *Model) delegateMsg(msg tea.Msg) tea.Cmd {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	if m.activePanel == PanelConfigs {
		cmd = m.configs.Update(msg)
		cmds = append(cmds, cmd)
	} else {
		cmd = m.sessions.Update(msg)
		cmds = append(cmds, cmd)
	}

	cmd = m.preview.Update(msg)
	cmds = append(cmds, cmd)

	return tea.Batch(cmds...)
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Input mode
	if m.mode == ModeInput {
		return m.handleInputKey(msg)
	}

	// Confirm mode
	if m.mode == ModeConfirm {
		return m.handleConfirmKey(msg)
	}

	// Let the active list handle filtering first
	if m.activePanel == PanelConfigs && m.configs.IsFiltering() {
		cmd := m.configs.Update(msg)
		m.updatePreview()
		return m, cmd
	}
	if m.activePanel == PanelSessions && m.sessions.IsFiltering() {
		cmd := m.sessions.Update(msg)
		m.updatePreview()
		return m, cmd
	}

	switch msg.String() {
	case "q", "ctrl+c":
		if m.mode == ModeHelp {
			m.mode = ModeNormal
			return m, nil
		}
		return m, tea.Quit

	case "esc":
		if m.mode == ModeHelp {
			m.mode = ModeNormal
			return m, nil
		}

	case "?":
		if m.mode == ModeHelp {
			m.mode = ModeNormal
		} else {
			m.mode = ModeHelp
		}
		return m, nil

	case "tab":
		m.togglePanel()
		m.updatePreview()
		return m, nil

	case "enter":
		return m.handleEnter()

	case "s":
		return m.handleStop()

	case "d":
		return m.handleDelete()

	case "e":
		return m.handleEdit()

	case "r":
		return m.handleRun()

	case "g":
		return m.handleGoToSession()

	case "n":
		return m.handleNew()

	case "up", "k":
		cmd := m.delegateMove(msg)
		m.updatePreview()
		return m, cmd

	case "down", "j":
		cmd := m.delegateMove(msg)
		m.updatePreview()
		return m, cmd

	case "pgup", "ctrl+u":
		m.preview.ScrollUp(m.height / 4)
		return m, nil

	case "pgdown", "ctrl+d":
		m.preview.ScrollDown(m.height / 4)
		return m, nil

	case "/":
		cmd := m.delegateMove(msg)
		return m, cmd
	}

	cmd := m.delegateMsg(msg)
	return m, cmd
}

func (m *Model) delegateMove(msg tea.Msg) tea.Cmd {
	if m.activePanel == PanelConfigs {
		return m.configs.Update(msg)
	}
	return m.sessions.Update(msg)
}

func (m Model) handleInputKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		val := m.input.Value()
		m.mode = ModeNormal
		m.input.Reset()
		if val != "" && m.inputAction != nil {
			return m, m.inputAction(val)
		}
		return m, nil
	case "esc":
		m.mode = ModeNormal
		m.input.Reset()
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m Model) handleConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y":
		m.mode = ModeNormal
		if m.confirmAction != nil {
			return m, m.confirmAction()
		}
		return m, nil
	case "n", "esc":
		m.mode = ModeNormal
		m.confirmAction = nil
		return m, nil
	}
	return m, nil
}

func (m Model) handleEnter() (tea.Model, tea.Cmd) {
	if m.activePanel == PanelConfigs {
		cfg := m.configs.SelectedConfig()
		if cfg == nil {
			return m, nil
		}
		// If session is running, switch to it; otherwise start it
		isRunning := false
		for _, s := range m.allSessions {
			if s.Name == cfg.Name {
				isRunning = true
				break
			}
		}
		if isRunning {
			return m, tmux.SwitchToCmd(cfg.Name)
		}
		// Start with tmuxinator if available, otherwise create a new tmux session
		if m.hasTmuxinator {
			return m, tea.Batch(
				tmuxinator.Start(cfg.Name),
				m.setStatus(fmt.Sprintf("Starting %s...", cfg.Name), false),
			)
		}
		return m, tea.Batch(
			tmux.NewSession(cfg.Name),
			m.setStatus(fmt.Sprintf("Creating session %s...", cfg.Name), false),
		)
	}

	// Sessions panel
	s := m.sessions.SelectedSession()
	if s == nil {
		return m, nil
	}
	return m, tmux.SwitchToCmd(s.Name)
}

func (m Model) handleStop() (tea.Model, tea.Cmd) {
	if m.activePanel == PanelConfigs {
		cfg := m.configs.SelectedConfig()
		if cfg == nil {
			return m, nil
		}
		m.mode = ModeConfirm
		m.confirmMsg = fmt.Sprintf("Stop session '%s'?", cfg.Name)
		name := cfg.Name
		hasTmuxinator := m.hasTmuxinator
		m.confirmAction = func() tea.Cmd {
			if hasTmuxinator {
				return tmuxinator.Stop(name)
			}
			return tmux.Kill(name)
		}
		return m, nil
	}

	s := m.sessions.SelectedSession()
	if s == nil {
		return m, nil
	}
	m.mode = ModeConfirm
	m.confirmMsg = fmt.Sprintf("Kill session '%s'?", s.Name)
	name := s.Name
	m.confirmAction = func() tea.Cmd {
		return tmux.Kill(name)
	}
	return m, nil
}

func (m Model) handleDelete() (tea.Model, tea.Cmd) {
	// Delete only applies to configs (deletes the .yml file)
	if m.activePanel != PanelConfigs {
		return m, nil
	}
	cfg := m.configs.SelectedConfig()
	if cfg == nil {
		return m, nil
	}
	m.mode = ModeConfirm
	m.confirmMsg = fmt.Sprintf("Delete config '%s'? This cannot be undone.", cfg.Name)
	name := cfg.Name
	m.confirmAction = func() tea.Cmd {
		return tmuxinator.Delete(name)
	}
	return m, nil
}

func (m Model) handleEdit() (tea.Model, tea.Cmd) {
	if m.activePanel == PanelConfigs {
		cfg := m.configs.SelectedConfig()
		if cfg == nil {
			return m, nil
		}
		return m, tmuxinator.EditFile(cfg.Name)
	}
	return m, nil
}

func (m Model) handleRun() (tea.Model, tea.Cmd) {
	if m.activePanel != PanelConfigs {
		return m, nil
	}
	cfg := m.configs.SelectedConfig()
	if cfg == nil {
		return m, nil
	}
	// Check if already running
	for _, s := range m.allSessions {
		if s.Name == cfg.Name {
			return m, tea.Batch(
				tmux.SwitchToCmd(cfg.Name),
				m.setStatus(fmt.Sprintf("Attaching to %s...", cfg.Name), false),
			)
		}
	}
	// Not running — start it
	name := cfg.Name
	hasTmuxinator := m.hasTmuxinator
	return m, tea.Batch(
		m.setStatus(fmt.Sprintf("Starting %s...", cfg.Name), false),
		func() tea.Msg {
			var err error
			if hasTmuxinator {
				err = runTmuxinator(name)
			} else {
				err = runTmuxNewSession(name)
			}
			return tmuxinator.CommandFinishedMsg{Action: "start", Name: name, Err: err}
		},
	)
}

func runTmuxinator(name string) error {
	cmd := execCmd("tmuxinator", "start", name)
	return cmd.Run()
}

func runTmuxNewSession(name string) error {
	cmd := execCmd("tmux", "new-session", "-d", "-s", name)
	return cmd.Run()
}

// panelHeaderRows is the number of rows consumed by border+title before list items.
const panelHeaderRows = 2

func (m Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	x, y := msg.X, msg.Y

	inLeftCol := x < m.leftColW
	inSessions := inLeftCol && y < m.sessionsH
	inConfigs := inLeftCol && y >= m.sessionsH

	switch msg.Button {
	case tea.MouseButtonWheelUp:
		if inSessions {
			m.focusPanel(PanelSessions)
			m.sessions.MoveUp()
		} else if inConfigs {
			m.focusPanel(PanelConfigs)
			m.configs.MoveUp()
		} else {
			m.preview.ScrollUp(3)
		}
		m.updatePreview()
		return m, nil

	case tea.MouseButtonWheelDown:
		if inSessions {
			m.focusPanel(PanelSessions)
			m.sessions.MoveDown()
		} else if inConfigs {
			m.focusPanel(PanelConfigs)
			m.configs.MoveDown()
		} else {
			m.preview.ScrollDown(3)
		}
		m.updatePreview()
		return m, nil

	case tea.MouseButtonLeft:
		if msg.Action != tea.MouseActionPress {
			return m, nil
		}
		if inSessions {
			m.focusPanel(PanelSessions)
			// y relative to the start of the sessions list content
			itemY := y - panelHeaderRows
			if itemY >= 0 {
				m.sessions.ClickItem(itemY)
			}
			m.updatePreview()
		} else if inConfigs {
			m.focusPanel(PanelConfigs)
			itemY := y - m.sessionsH - panelHeaderRows
			if itemY >= 0 {
				m.configs.ClickItem(itemY)
			}
			m.updatePreview()
		}
		return m, nil
	}

	return m, nil
}

func (m *Model) focusPanel(p Panel) {
	if m.activePanel == p {
		return
	}
	m.activePanel = p
	m.configs.SetActive(p == PanelConfigs)
	m.sessions.SetActive(p == PanelSessions)
}

func (m Model) handleGoToSession() (tea.Model, tea.Cmd) {
	// From configs panel: jump to the matching running session
	if m.activePanel == PanelConfigs {
		cfg := m.configs.SelectedConfig()
		if cfg == nil {
			return m, nil
		}
		if m.sessions.SelectByName(cfg.Name) {
			m.activePanel = PanelSessions
			m.configs.SetActive(false)
			m.sessions.SetActive(true)
			m.updatePreview()
		}
		return m, nil
	}
	// From sessions panel: jump to the matching config (if any)
	s := m.sessions.SelectedSession()
	if s == nil {
		return m, nil
	}
	for i, c := range m.allConfigs {
		if c.Name == s.Name {
			m.configs.SelectByIndex(i)
			m.activePanel = PanelConfigs
			m.sessions.SetActive(false)
			m.configs.SetActive(true)
			m.updatePreview()
			return m, nil
		}
	}
	return m, nil
}

func (m Model) handleNew() (tea.Model, tea.Cmd) {
	m.mode = ModeInput
	m.inputPrompt = "New config name: "
	m.inputAction = func(name string) tea.Cmd {
		return tmuxinator.NewAndEdit(name)
	}
	m.input.Focus()
	m.input.Placeholder = "project-name"
	return m, textinput.Blink
}

func (m Model) handleTmuxinatorCmd(msg tmuxinator.CommandFinishedMsg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	cmds = append(cmds, loadConfigs(), refreshSessions())

	if msg.Err != nil {
		cmds = append(cmds, m.setStatus(fmt.Sprintf("Error: %s", msg.Err), true))
	} else {
		switch msg.Action {
		case "start":
			cmds = append(cmds, m.setStatus(fmt.Sprintf("Started %s", msg.Name), false))
			// Switch to the session after starting
			cmds = append(cmds, tmux.SwitchToCmd(msg.Name))
		case "stop":
			cmds = append(cmds, m.setStatus(fmt.Sprintf("Stopped %s", msg.Name), false))
		case "edit":
			cmds = append(cmds, m.setStatus(fmt.Sprintf("Saved %s", msg.Name), false))
		case "new":
			cmds = append(cmds, m.setStatus(fmt.Sprintf("Created %s", msg.Name), false))
		case "delete":
			cmds = append(cmds, m.setStatus(fmt.Sprintf("Deleted %s", msg.Name), false))
		}
	}
	return m, tea.Batch(cmds...)
}

func (m Model) handleTmuxCmd(msg tmux.CommandFinishedMsg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	cmds = append(cmds, refreshSessions())

	if msg.Err != nil {
		cmds = append(cmds, m.setStatus(fmt.Sprintf("Error: %s", msg.Err), true))
	} else {
		switch msg.Action {
		case "switch", "attach":
			// Don't show status, we've switched
		case "kill":
			cmds = append(cmds, m.setStatus(fmt.Sprintf("Killed %s", msg.Name), false))
		case "new":
			cmds = append(cmds, m.setStatus(fmt.Sprintf("Created session %s", msg.Name), false))
			cmds = append(cmds, tmux.SwitchToCmd(msg.Name))
		}
	}
	return m, tea.Batch(cmds...)
}

func (m *Model) togglePanel() {
	if m.activePanel == PanelConfigs {
		m.activePanel = PanelSessions
		m.configs.SetActive(false)
		m.sessions.SetActive(true)
	} else {
		m.activePanel = PanelConfigs
		m.configs.SetActive(true)
		m.sessions.SetActive(false)
	}
}

func (m *Model) syncData() {
	// Build running session map
	runningMap := make(map[string]bool)
	for _, s := range m.allSessions {
		runningMap[s.Name] = true
	}

	// Mark HasConfig on sessions
	configMap := make(map[string]bool)
	for _, c := range m.allConfigs {
		configMap[c.Name] = true
	}
	sessions := make([]tmux.Session, len(m.allSessions))
	for i, s := range m.allSessions {
		s.HasConfig = configMap[s.Name]
		sessions[i] = s
	}
	m.allSessions = sessions

	m.configs.SetConfigs(m.allConfigs, runningMap)
	m.sessions.SetSessions(m.allSessions)
}

func (m *Model) updatePreview() {
	if m.activePanel == PanelConfigs {
		cfg := m.configs.SelectedConfig()
		if cfg != nil {
			m.preview.ShowConfig(*cfg)
			return
		}
	} else {
		s := m.sessions.SelectedSession()
		if s != nil {
			name := s.Name
			windows, _ := tmux.GetWindowDetails(name)
			paneOutput, _ := tmux.CapturePane(name)
			m.preview.ShowSession(*s, windows, paneOutput)
			return
		}
	}
	m.preview.ShowEmpty()
}

func (m *Model) layoutPanels() {
	// Left column: 35% of width, right column: 65%
	leftW := m.width * 35 / 100
	rightW := m.width - leftW - 4

	// Sessions on top (60%), configs below (40%)
	totalH := m.height - 4
	sessionsH := totalH * 60 / 100
	configsH := totalH - sessionsH - 4

	m.configs.SetSize(leftW-2, configsH)
	m.sessions.SetSize(leftW-2, sessionsH)
	m.preview.SetSize(rightW-2, totalH)

	// Store boundaries for mouse routing (panels have 2-row overhead: border+title)
	m.leftColW = leftW
	m.sessionsH = sessionsH + 4 // +4 for border and title rows
}

func (m Model) setStatus(text string, isErr bool) tea.Cmd {
	return func() tea.Msg {
		return StatusMsg{
			Text:    text,
			IsError: isErr,
			Expires: time.Now().Add(3 * time.Second),
		}
	}
}

