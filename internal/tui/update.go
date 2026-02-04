package tui

import (
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/adewan/bentley/internal/gh"
)

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Handle user input mode
		if m.inputMode == InputUser {
			return m.handleUserInput(msg)
		}

		// Handle list filtering mode
		if m.list.FilterState() == list.Filtering {
			var cmd tea.Cmd
			m.list, cmd = m.list.Update(msg)
			return m, cmd
		}

		// Handle normal mode
		switch {
		case key.Matches(msg, keyMap.Quit):
			return m, tea.Quit

		case key.Matches(msg, keyMap.Up):
			m.moveSelection(-1)
			return m, nil

		case key.Matches(msg, keyMap.Down):
			m.moveSelection(1)
			return m, nil

		case key.Matches(msg, keyMap.OpenBrowser):
			pr := m.getSelectedPR()
			if pr != nil {
				m.ghClient.OpenPRInBrowser(pr.URL)
			}
			return m, nil

		case key.Matches(msg, keyMap.Refresh):
			m.loading = true
			return m, m.fetchPRs()

		case key.Matches(msg, keyMap.SwitchUser):
			m.inputMode = InputUser
			m.userInput.SetValue(m.currentUser)
			m.userInput.Focus()
			return m, nil

		case key.Matches(msg, keyMap.ToggleView):
			// Cycle through: My PRs -> Direct Reviews -> Team Reviews -> My PRs
			switch m.viewMode {
			case ViewMyPRs:
				m.viewMode = ViewDirectReviews
			case ViewDirectReviews:
				m.viewMode = ViewTeamReviews
			case ViewTeamReviews:
				m.viewMode = ViewMyPRs
			}
			m.selectedIndex = 0 // Reset selection when switching views
			m.updateListItems()
			return m, nil
		}

	case tea.WindowSizeMsg:
		m.SetSize(msg.Width, msg.Height)
		return m, nil

	case PRsMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}

		// Mark new PRs
		m.myPRs = m.markNewPRs(msg.myPRs)
		
		// Split review PRs into direct and team-based
		var directPRs, teamPRs []gh.PR
		for _, pr := range msg.reviewPRs {
			if pr.IsTeamReview {
				teamPRs = append(teamPRs, pr)
			} else {
				directPRs = append(directPRs, pr)
			}
		}
		m.directReviewPRs = m.markNewPRs(directPRs)
		m.teamReviewPRs = m.markNewPRs(teamPRs)

		// Update last refresh time
		m.lastRefresh = time.Now().Format("15:04:05")

		// Update list items
		m.updateListItems()
		
		// Reset selection if out of bounds
		m.clampSelection()
		
		m.err = nil
		return m, nil

	case TickMsg:
		// Refresh PRs on tick
		return m, tea.Batch(m.fetchPRs(), tickCmd())
	}

	// Update list for filtering
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

// moveSelection moves the selection up or down
func (m *Model) moveSelection(delta int) {
	prs := m.getCurrentPRs()
	if len(prs) == 0 {
		return
	}

	m.selectedIndex += delta
	m.clampSelection()
}

// clampSelection ensures selection is within bounds
func (m *Model) clampSelection() {
	prs := m.getCurrentPRs()
	if len(prs) == 0 {
		m.selectedIndex = 0
		return
	}

	if m.selectedIndex < 0 {
		m.selectedIndex = 0
	}
	if m.selectedIndex >= len(prs) {
		m.selectedIndex = len(prs) - 1
	}
}

// getCurrentPRs returns the current list of PRs based on view mode
func (m *Model) getCurrentPRs() []gh.PR {
	switch m.viewMode {
	case ViewMyPRs:
		return m.myPRs
	case ViewDirectReviews:
		return m.directReviewPRs
	case ViewTeamReviews:
		return m.teamReviewPRs
	default:
		return m.myPRs
	}
}

// getSelectedPR returns the currently selected PR or nil
func (m *Model) getSelectedPR() *gh.PR {
	prs := m.getCurrentPRs()
	if len(prs) == 0 || m.selectedIndex >= len(prs) {
		return nil
	}
	return &prs[m.selectedIndex]
}

// handleUserInput handles keyboard input when in user input mode
func (m Model) handleUserInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keyMap.Escape):
		m.inputMode = InputNone
		m.userInput.Blur()
		return m, nil

	case key.Matches(msg, keyMap.Enter):
		newUser := m.userInput.Value()
		if newUser != "" && newUser != m.currentUser {
			m.currentUser = newUser
			m.loading = true
			m.inputMode = InputNone
			m.userInput.Blur()
			// Clear seen PRs when switching users
			m.seenPRs = make(map[string]bool)
			m.selectedIndex = 0
			return m, m.fetchPRs()
		}
		m.inputMode = InputNone
		m.userInput.Blur()
		return m, nil
	}

	// Update text input
	var cmd tea.Cmd
	m.userInput, cmd = m.userInput.Update(msg)
	return m, cmd
}

// markNewPRs marks PRs as new if they haven't been seen before
func (m *Model) markNewPRs(prs []gh.PR) []gh.PR {
	result := make([]gh.PR, len(prs))
	for i, pr := range prs {
		result[i] = pr
		if !m.seenPRs[pr.URL] {
			result[i].IsNew = true
			m.seenPRs[pr.URL] = true
		}
	}
	return result
}

// tickCmd returns a command that sends a TickMsg after 10 minutes
func tickCmd() tea.Cmd {
	return tea.Tick(30*time.Minute, func(t time.Time) tea.Msg {
		return TickMsg{}
	})
}
