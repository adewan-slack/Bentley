package tui

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	// Colors - Lazygit inspired palette
	primaryColor    = lipgloss.Color("#41a6d9") // Cyan/Blue
	secondaryColor  = lipgloss.Color("#98c379") // Green
	warningColor    = lipgloss.Color("#e5c07b") // Yellow
	errorColor      = lipgloss.Color("#e06c75") // Red
	subtleColor     = lipgloss.Color("#5c6370") // Gray
	highlightColor  = lipgloss.Color("#61afef") // Bright blue
	selectedBgColor = lipgloss.Color("#3e4451") // Dark selection bg
	borderColor     = lipgloss.Color("#5c6370") // Border gray
	activeBorder    = lipgloss.Color("#41a6d9") // Active panel border
	textColor       = lipgloss.Color("#abb2bf") // Main text
	brightTextColor = lipgloss.Color("#ffffff") // Bright text

	// Panel border style (inactive)
	panelBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderColor)

	// Active panel border style
	activePanelBorder = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(activeBorder)

	// Title style for panels
	panelTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(primaryColor).
			Padding(0, 1)

	// Active title style
	activePanelTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(brightTextColor).
				Background(primaryColor).
				Padding(0, 1)

	// Status bar style
	statusBarStyle = lipgloss.NewStyle().
			Foreground(subtleColor).
			Padding(0, 1)

	// Tab styles
	activeTabStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(brightTextColor).
			Background(primaryColor).
			Padding(0, 2)

	inactiveTabStyle = lipgloss.NewStyle().
				Foreground(subtleColor).
				Background(lipgloss.Color("#2c323c")).
				Padding(0, 2)

	// Tab bar container
	tabBarStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("#2c323c")).
			Padding(0, 0)

	// User input style
	userInputStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primaryColor).
			Padding(1, 2)

	// Help style
	helpStyle = lipgloss.NewStyle().
			Foreground(subtleColor)

	// Help key style
	helpKeyStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true)

	// Help description style
	helpDescStyle = lipgloss.NewStyle().
			Foreground(subtleColor)

	// Error style
	errorStyle = lipgloss.NewStyle().
			Foreground(errorColor).
			Bold(true)

	// Loading style
	loadingStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true)

	// New badge style
	newBadgeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#282c34")).
			Background(secondaryColor).
			Bold(true).
			Padding(0, 1)

	// Draft badge style
	draftBadgeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#282c34")).
			Background(warningColor).
			Padding(0, 1)

	// Team badge style (for team-based review requests)
	teamBadgeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#282c34")).
			Background(lipgloss.Color("#c678dd")). // Purple for team
			Padding(0, 1)

	// Direct badge style (for direct review requests)
	directBadgeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#282c34")).
			Background(primaryColor).
			Padding(0, 1)

	// Header/title bar style
	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(brightTextColor).
			Background(lipgloss.Color("#3e4451")).
			Padding(0, 2).
			Width(100)

	// Main container style
	containerStyle = lipgloss.NewStyle()

	// PR item styles
	prTitleStyle = lipgloss.NewStyle().
			Foreground(textColor)

	prTitleSelectedStyle = lipgloss.NewStyle().
				Foreground(brightTextColor).
				Bold(true)

	prDescStyle = lipgloss.NewStyle().
			Foreground(subtleColor)

	prDescSelectedStyle = lipgloss.NewStyle().
				Foreground(textColor)

	// Status styles
	approvedStyle = lipgloss.NewStyle().
			Foreground(secondaryColor).
			Bold(true)

	changesRequestedStyle = lipgloss.NewStyle().
				Foreground(errorColor).
				Bold(true)

	pendingStyle = lipgloss.NewStyle().
			Foreground(warningColor)

	// Repo name style
	repoStyle = lipgloss.NewStyle().
			Foreground(highlightColor)

	// Author style
	authorStyle = lipgloss.NewStyle().
			Foreground(subtleColor).
			Italic(true)

	// PR number style
	prNumberStyle = lipgloss.NewStyle().
			Foreground(primaryColor)

	// Selected item background
	selectedItemStyle = lipgloss.NewStyle().
				Background(selectedBgColor)

	// Cursor style
	cursorStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true)

	// Info panel styles
	infoPanelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderColor).
			Padding(0, 1)

	infoLabelStyle = lipgloss.NewStyle().
			Foreground(subtleColor)

	infoValueStyle = lipgloss.NewStyle().
			Foreground(textColor)
)

// Helper function to create a bordered panel
func createPanel(title string, content string, width, height int, active bool) string {
	var border lipgloss.Style
	var titleStyle lipgloss.Style

	if active {
		border = activePanelBorder
		titleStyle = activePanelTitleStyle
	} else {
		border = panelBorder
		titleStyle = panelTitleStyle
	}

	// Create the title
	renderedTitle := titleStyle.Render(title)

	// Set panel dimensions
	panel := border.
		Width(width - 2).
		Height(height - 2)

	// Render content inside panel
	return renderedTitle + "\n" + panel.Render(content)
}

// Helper to truncate string with ellipsis
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}
