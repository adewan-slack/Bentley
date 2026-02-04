package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/adewan/bentley/internal/gh"
	"github.com/adewan/bentley/internal/tui"
)

var (
	version = "dev"
)

func main() {
	// Parse command line flags
	userFlag := flag.String("user", "", "GitHub username to show PRs for (defaults to authenticated user)")
	versionFlag := flag.Bool("version", false, "Print version and exit")
	helpFlag := flag.Bool("help", false, "Show help message")
	flag.Parse()

	if *helpFlag {
		printHelp()
		os.Exit(0)
	}

	if *versionFlag {
		fmt.Printf("bentley %s\n", version)
		os.Exit(0)
	}

	// Create gh client and verify setup
	client := gh.NewClient()

	// Check if gh CLI is installed
	if err := client.CheckInstalled(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Fprintln(os.Stderr, "\nPlease install the GitHub CLI from https://cli.github.com/")
		os.Exit(1)
	}

	// Check if gh CLI is authenticated
	if err := client.CheckAuth(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Fprintln(os.Stderr, "\nPlease run 'gh auth login' to authenticate.")
		os.Exit(1)
	}

	// Determine the user to show PRs for
	username := *userFlag
	if username == "" {
		var err error
		username, err = client.GetCurrentUser()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting current user: %v\n", err)
			os.Exit(1)
		}
	}

	// Create and run the TUI
	model := tui.NewModel(username)
	p := tea.NewProgram(model, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println(`Bentley - GitHub PR Dashboard

A TUI tool to view and manage GitHub Pull Requests.

USAGE:
    bentley [OPTIONS]

OPTIONS:
    --user <username>    GitHub username to show PRs for (defaults to authenticated user)
    --version            Print version and exit
    --help               Show this help message

KEYBINDINGS:
    j/k, ↑/↓             Navigate up/down
    Enter, o             Open selected PR in browser
    Tab                  Toggle between "My PRs" and "Review Requests"
    r                    Refresh PRs
    u                    Switch user
    /                    Filter/search PRs
    q, Ctrl+C            Quit

REQUIREMENTS:
    - GitHub CLI (gh) must be installed: https://cli.github.com/
    - Must be authenticated: run 'gh auth login'

EXAMPLES:
    bentley                    # Show PRs for authenticated user
    bentley --user octocat     # Show PRs for user 'octocat'
`)
}
