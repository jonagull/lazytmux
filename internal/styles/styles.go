package styles

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	ColorPrimary  = lipgloss.Color("#7C3AED")
	ColorSecondary = lipgloss.Color("#06B6D4")
	ColorSuccess  = lipgloss.Color("#10B981")
	ColorWarning  = lipgloss.Color("#F59E0B")
	ColorDanger   = lipgloss.Color("#EF4444")
	ColorMuted    = lipgloss.Color("#6B7280")
	ColorText     = lipgloss.Color("#F9FAFB")
	ColorSubtle   = lipgloss.Color("#9CA3AF")

	// Borders
	ActiveBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorPrimary)

	InactiveBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorMuted)

	// Panel title
	PanelTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorPrimary)

	InactivePanelTitle = lipgloss.NewStyle().
				Bold(false).
				Foreground(ColorMuted)

	// List items
	SelectedItem = lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Bold(true)

	NormalItem = lipgloss.NewStyle().
			Foreground(ColorText)

	// Badge styles
	RunningBadge = lipgloss.NewStyle().
			Foreground(ColorSuccess).
			Bold(true)

	AttachedBadge = lipgloss.NewStyle().
			Foreground(ColorSecondary).
			Bold(true)

	// Status bar
	StatusBar = lipgloss.NewStyle().
			Foreground(ColorSubtle).
			Background(lipgloss.Color("#1F2937")).
			Padding(0, 1)

	// Help bar
	HelpKey = lipgloss.NewStyle().
		Foreground(ColorSecondary)

	HelpDesc = lipgloss.NewStyle().
			Foreground(ColorMuted)

	HelpSep = lipgloss.NewStyle().
		Foreground(ColorMuted)

	// Preview
	PreviewKey = lipgloss.NewStyle().
			Foreground(ColorSecondary).
			Bold(true)

	PreviewValue = lipgloss.NewStyle().
			Foreground(ColorText)

	PreviewComment = lipgloss.NewStyle().
			Foreground(ColorMuted).
			Italic(true)

	// Error
	ErrorStyle = lipgloss.NewStyle().
			Foreground(ColorDanger).
			Bold(true)

	// Overlay (confirmation dialog)
	OverlayStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorWarning).
			Padding(1, 3)

	OverlayTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorWarning)

	// Window count badge
	WindowCount = lipgloss.NewStyle().
			Foreground(ColorSubtle)

	// Input style
	InputStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorPrimary).
			Padding(0, 1)
)
