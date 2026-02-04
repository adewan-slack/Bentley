package tui

import (
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/adewan/bentley/internal/gh"
)

// ViewMode represents which PR list is being displayed
type ViewMode int

const (
	ViewMyPRs ViewMode = iota
	ViewDirectReviews
	ViewTeamReviews
)

// InputMode represents the current input state
type InputMode int

const (
	InputNone InputMode = iota
	InputUser
)

// Model is the main Bubble Tea model
type Model struct {
	// Data
	ghClient         *gh.Client
	currentUser      string
	myPRs            []gh.PR
	directReviewPRs  []gh.PR // PRs where user is directly requested
	teamReviewPRs    []gh.PR // PRs where user is requested via team
	seenPRs          map[string]bool // Track seen PRs by URL for NEW badge

	// UI State
	viewMode        ViewMode
	inputMode       InputMode
	list            list.Model
	userInput       textinput.Model
	width           int
	height          int
	selectedIndex   int // Track selected PR index

	// Status
	loading         bool
	err             error
	lastRefresh     string
}

// PRItem implements list.Item for displaying PRs
type PRItem struct {
	pr gh.PR
}

func (i PRItem) Title() string {
	prefix := ""
	if i.pr.IsNew {
		prefix = "🆕 "
	}
	if i.pr.IsDraft {
		prefix += "[DRAFT] "
	}
	return prefix + i.pr.Title
}

func (i PRItem) Description() string {
	status := ""
	switch i.pr.ReviewDecision {
	case "APPROVED":
		status = "✓ Approved"
	case "CHANGES_REQUESTED":
		status = "✗ Changes Requested"
	case "REVIEW_REQUIRED":
		status = "○ Review Required"
	default:
		status = "○ Pending"
	}
	return i.pr.RepoFullName() + " • #" + itoa(i.pr.Number) + " • " + status + " • by " + i.pr.Author.Login
}

func (i PRItem) FilterValue() string {
	return i.pr.Title + " " + i.pr.RepoFullName()
}

// Helper to convert int to string without importing strconv
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

// NewModel creates a new Model with the given initial user
func NewModel(initialUser string) Model {
	// Create text input for user switching
	ti := textinput.New()
	ti.Placeholder = "GitHub username"
	ti.CharLimit = 39 // GitHub username max length
	ti.Width = 30

	// Create list (used for filtering functionality)
	l := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.SetShowHelp(false)

	return Model{
		ghClient:      gh.NewClient(),
		currentUser:   initialUser,
		seenPRs:       make(map[string]bool),
		viewMode:      ViewMyPRs,
		inputMode:     InputNone,
		list:          l,
		userInput:     ti,
		loading:       true,
		selectedIndex: 0,
	}
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.fetchPRs(),
		tickCmd(),
	)
}

// PRsMsg is sent when PRs are fetched
type PRsMsg struct {
	myPRs     []gh.PR
	reviewPRs []gh.PR
	err       error
}

// TickMsg is sent every 10 minutes for polling
type TickMsg struct{}

// fetchPRs creates a command to fetch PRs from GitHub
func (m Model) fetchPRs() tea.Cmd {
	return func() tea.Msg {
		myPRs, err := m.ghClient.GetAuthoredPRs(m.currentUser)
		if err != nil {
			return PRsMsg{err: err}
		}

		reviewPRs, err := m.ghClient.GetReviewRequestedPRs(m.currentUser)
		if err != nil {
			return PRsMsg{err: err}
		}

		return PRsMsg{myPRs: myPRs, reviewPRs: reviewPRs}
	}
}
