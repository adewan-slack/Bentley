package tui

import (
	"github.com/charmbracelet/bubbles/key"
)

// KeyMap defines all keybindings
type KeyMap struct {
	Up          key.Binding
	Down        key.Binding
	OpenBrowser key.Binding
	Refresh     key.Binding
	SwitchUser  key.Binding
	ToggleView  key.Binding
	Filter      key.Binding
	Quit        key.Binding
	Enter       key.Binding
	Escape      key.Binding
}

var keyMap = KeyMap{
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "down"),
	),
	OpenBrowser: key.NewBinding(
		key.WithKeys("enter", "o"),
		key.WithHelp("enter/o", "open in browser"),
	),
	Refresh: key.NewBinding(
		key.WithKeys("r"),
		key.WithHelp("r", "refresh"),
	),
	SwitchUser: key.NewBinding(
		key.WithKeys("u"),
		key.WithHelp("u", "switch user"),
	),
	ToggleView: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "toggle view"),
	),
	Filter: key.NewBinding(
		key.WithKeys("/"),
		key.WithHelp("/", "filter"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "confirm"),
	),
	Escape: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "cancel"),
	),
}
