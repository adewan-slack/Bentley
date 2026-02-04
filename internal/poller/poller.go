package poller

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// PollInterval is the default polling interval
const PollInterval = 10 * time.Minute

// TickMsg is sent when it's time to poll for new PRs
type TickMsg struct {
	Time time.Time
}

// StartPolling returns a command that will send TickMsg at regular intervals
func StartPolling(interval time.Duration) tea.Cmd {
	return tea.Tick(interval, func(t time.Time) tea.Msg {
		return TickMsg{Time: t}
	})
}

// Poll returns a command that sends a single TickMsg after the specified duration
func Poll(interval time.Duration) tea.Cmd {
	return tea.Tick(interval, func(t time.Time) tea.Msg {
		return TickMsg{Time: t}
	})
}
