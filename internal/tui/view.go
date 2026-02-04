package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"

	"github.com/adewan/bentley/internal/gh"
)

// View renders the UI
func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	// Build the main layout
	var sections []string

	// Header bar
	sections = append(sections, m.renderHeader())

	// Tab bar
	sections = append(sections, m.renderTabs())

	// Main content area with border
	if m.err != nil {
		sections = append(sections, m.renderError())
	} else if m.inputMode == InputUser {
		sections = append(sections, m.renderUserInputPanel())
	} else if m.loading {
		sections = append(sections, m.renderLoading())
	} else {
		sections = append(sections, m.renderMainPanel())
	}

	// Help bar at bottom
	sections = append(sections, m.renderHelpBar())

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

// renderHeader renders the top header bar
func (m Model) renderHeader() string {
	title := "  BENTLEY - GitHub PR Dashboard"
	userInfo := fmt.Sprintf("@%s", m.currentUser)
	if m.lastRefresh != "" {
		userInfo += fmt.Sprintf(" • %s", m.lastRefresh)
	}

	// Calculate spacing
	titleLen := lipgloss.Width(title)
	userLen := lipgloss.Width(userInfo)
	spacing := m.width - titleLen - userLen - 2
	if spacing < 0 {
		spacing = 0
	}

	header := lipgloss.NewStyle().
		Background(lipgloss.Color("#3e4451")).
		Foreground(lipgloss.Color("#ffffff")).
		Bold(true).
		Width(m.width).
		Render(title + strings.Repeat(" ", spacing) + userInfo + "  ")

	return header
}

// renderTabs renders the tab bar with three sections
func (m Model) renderTabs() string {
	myCount := len(m.myPRs)
	directCount := len(m.directReviewPRs)
	teamCount := len(m.teamReviewPRs)

	myLabel := fmt.Sprintf(" My PRs (%d) ", myCount)
	directLabel := fmt.Sprintf(" Direct Reviews (%d) ", directCount)
	teamLabel := fmt.Sprintf(" Team Reviews (%d) ", teamCount)

	var myTab, directTab, teamTab string

	switch m.viewMode {
	case ViewMyPRs:
		myTab = activeTabStyle.Render(myLabel)
		directTab = inactiveTabStyle.Render(directLabel)
		teamTab = inactiveTabStyle.Render(teamLabel)
	case ViewDirectReviews:
		myTab = inactiveTabStyle.Render(myLabel)
		directTab = activeTabStyle.Render(directLabel)
		teamTab = inactiveTabStyle.Render(teamLabel)
	case ViewTeamReviews:
		myTab = inactiveTabStyle.Render(myLabel)
		directTab = inactiveTabStyle.Render(directLabel)
		teamTab = activeTabStyle.Render(teamLabel)
	}

	tabs := myTab + directTab + teamTab

	// Fill the rest with background
	tabWidth := lipgloss.Width(tabs)
	remaining := m.width - tabWidth
	if remaining > 0 {
		filler := lipgloss.NewStyle().
			Background(lipgloss.Color("#2c323c")).
			Width(remaining).
			Render("")
		tabs += filler
	}

	return tabs
}

// renderMainPanel renders the main PR list panel
func (m Model) renderMainPanel() string {
	// Calculate panel dimensions
	panelWidth := m.width
	panelHeight := m.height - 5 // Account for header, tabs, help bar

	if panelHeight < 5 {
		panelHeight = 5
	}

	// Build the PR list content
	var content strings.Builder
	
	// Get PRs based on view mode
	var prs []gh.PR
	switch m.viewMode {
	case ViewMyPRs:
		prs = m.myPRs
	case ViewDirectReviews:
		prs = m.directReviewPRs
	case ViewTeamReviews:
		prs = m.teamReviewPRs
	}

	// Get panel title based on view mode
	var panelTitle string
	switch m.viewMode {
	case ViewMyPRs:
		panelTitle = "My Pull Requests"
	case ViewDirectReviews:
		panelTitle = "Direct Review Requests (you are explicitly requested)"
	case ViewTeamReviews:
		panelTitle = "Team Review Requests (via team membership)"
	}

	// Add panel title
	titleLine := lipgloss.NewStyle().
		Foreground(primaryColor).
		Bold(true).
		Render(panelTitle)
	content.WriteString(titleLine + "\n\n")

	if len(prs) == 0 {
		emptyMsg := lipgloss.NewStyle().
			Foreground(subtleColor).
			Italic(true).
			Render("No pull requests found")
		content.WriteString(emptyMsg)
	} else {
		maxVisible := (panelHeight - 6) / 2 // Each PR takes 2 lines, minus title
		if maxVisible < 1 {
			maxVisible = 1
		}

		// Calculate scroll offset to keep selection visible
		startIdx := 0
		if m.selectedIndex >= maxVisible {
			startIdx = m.selectedIndex - maxVisible + 1
		}
		endIdx := startIdx + maxVisible
		if endIdx > len(prs) {
			endIdx = len(prs)
			startIdx = endIdx - maxVisible
			if startIdx < 0 {
				startIdx = 0
			}
		}

		for i := startIdx; i < endIdx; i++ {
			pr := prs[i]
			content.WriteString(m.renderPRItem(pr, i == m.selectedIndex, panelWidth-4))
			if i < endIdx-1 {
				content.WriteString("\n")
			}
		}

		// Show scroll indicator if needed
		if len(prs) > maxVisible {
			scrollInfo := fmt.Sprintf("\n %d/%d", m.selectedIndex+1, len(prs))
			content.WriteString(lipgloss.NewStyle().Foreground(subtleColor).Render(scrollInfo))
		}
	}

	// Create bordered panel
	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(activeBorder).
		Width(panelWidth - 2).
		Height(panelHeight - 2).
		Render(content.String())

	return panel
}

// renderPRItem renders a single PR item
func (m Model) renderPRItem(pr gh.PR, selected bool, maxWidth int) string {
	cursor := "  "
	if selected {
		cursor = cursorStyle.Render("▶ ")
	}

	// Build badges
	var badges []string
	if pr.IsNew {
		badges = append(badges, newBadgeStyle.Render("NEW"))
	}
	if pr.IsDraft {
		badges = append(badges, draftBadgeStyle.Render("DRAFT"))
	}
	// Show TEAM badge for team reviews to make it clear
	if pr.IsTeamReview {
		teams := pr.GetRequestedTeams()
		if len(teams) > 0 {
			// Show first team name
			teamName := teams[0]
			if len(teamName) > 15 {
				teamName = teamName[:12] + "..."
			}
			badges = append(badges, teamBadgeStyle.Render(teamName))
		}
	}

	// Status indicator
	var status string
	switch pr.ReviewDecision {
	case "APPROVED":
		status = approvedStyle.Render("✓ Approved")
	case "CHANGES_REQUESTED":
		status = changesRequestedStyle.Render("✗ Changes")
	case "REVIEW_REQUIRED":
		status = pendingStyle.Render("○ Review Required")
	default:
		status = pendingStyle.Render("○ Pending")
	}

	// Title line
	titleMaxLen := maxWidth - 10
	title := truncate(pr.Title, titleMaxLen)
	if selected {
		title = prTitleSelectedStyle.Render(title)
	} else {
		title = prTitleStyle.Render(title)
	}

	// Badge string
	badgeStr := ""
	if len(badges) > 0 {
		badgeStr = " " + strings.Join(badges, " ")
	}

	// Info line
	repo := repoStyle.Render(pr.RepoFullName())
	prNum := prNumberStyle.Render(fmt.Sprintf("#%d", pr.Number))
	author := authorStyle.Render("by " + pr.Author.Login)

	infoLine := fmt.Sprintf("   %s %s • %s • %s", repo, prNum, status, author)
	if selected {
		infoLine = prDescSelectedStyle.Render(infoLine)
	}

	// Combine
	line1 := cursor + title + badgeStr
	line2 := infoLine

	if selected {
		// Highlight the entire item
		return selectedItemStyle.Width(maxWidth).Render(line1 + "\n" + line2)
	}

	return line1 + "\n" + line2
}

// renderError renders the error panel
func (m Model) renderError() string {
	panelWidth := m.width
	panelHeight := m.height - 5

	content := errorStyle.Render("Error: "+m.err.Error()) + "\n\n" +
		helpStyle.Render("Press 'r' to retry or 'q' to quit")

	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(errorColor).
		Width(panelWidth - 2).
		Height(panelHeight - 2).
		Padding(1, 2).
		Render(content)

	return panel
}

// renderLoading renders the loading panel
func (m Model) renderLoading() string {
	panelWidth := m.width
	panelHeight := m.height - 5

	spinner := "⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏"
	content := loadingStyle.Render(string(spinner[0])+" Loading pull requests...")

	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(primaryColor).
		Width(panelWidth - 2).
		Height(panelHeight - 2).
		Padding(1, 2).
		Render(content)

	return panel
}

// renderUserInputPanel renders the user input panel
func (m Model) renderUserInputPanel() string {
	panelWidth := m.width
	panelHeight := m.height - 5

	content := lipgloss.NewStyle().
		Foreground(textColor).
		Render("Switch to GitHub user:") + "\n\n" +
		m.userInput.View() + "\n\n" +
		helpStyle.Render("Enter to confirm • Esc to cancel")

	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(primaryColor).
		Width(panelWidth - 2).
		Height(panelHeight - 2).
		Padding(1, 2).
		Render(content)

	return panel
}

// renderHelpBar renders the bottom help bar
func (m Model) renderHelpBar() string {
	helps := []struct {
		key  string
		desc string
	}{
		{"↑/↓", "navigate"},
		{"enter", "open"},
		{"tab", "switch view"},
		{"r", "refresh"},
		{"u", "user"},
		{"q", "quit"},
	}

	var parts []string
	for _, h := range helps {
		key := helpKeyStyle.Render(h.key)
		desc := helpDescStyle.Render(h.desc)
		parts = append(parts, key+" "+desc)
	}

	helpText := strings.Join(parts, "  │  ")

	return lipgloss.NewStyle().
		Background(lipgloss.Color("#2c323c")).
		Foreground(subtleColor).
		Width(m.width).
		Padding(0, 1).
		Render(helpText)
}

// updateListItems updates the list with current PRs based on view mode
func (m *Model) updateListItems() {
	var items []list.Item

	switch m.viewMode {
	case ViewMyPRs:
		m.list.Title = "My Pull Requests"
		for _, pr := range m.myPRs {
			items = append(items, PRItem{pr: pr})
		}
	case ViewDirectReviews:
		m.list.Title = "Direct Review Requests"
		for _, pr := range m.directReviewPRs {
			items = append(items, PRItem{pr: pr})
		}
	case ViewTeamReviews:
		m.list.Title = "Team Review Requests"
		for _, pr := range m.teamReviewPRs {
			items = append(items, PRItem{pr: pr})
		}
	}

	m.list.SetItems(items)
}

// SetSize sets the terminal size
func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height

	// Account for header, tabs, user info, and padding
	headerHeight := 6
	listHeight := height - headerHeight
	if listHeight < 5 {
		listHeight = 5
	}

	m.list.SetSize(width-4, listHeight)
}

// countNewPRs counts how many PRs are marked as new
func countNewPRs(prs []gh.PR) int {
	count := 0
	for _, pr := range prs {
		if pr.IsNew {
			count++
		}
	}
	return count
}

// renderNewBadge renders a NEW badge if there are new PRs
func renderNewBadge(count int) string {
	if count == 0 {
		return ""
	}
	return newBadgeStyle.Render(fmt.Sprintf(" [%d NEW]", count))
}
