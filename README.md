# Bentley

A terminal UI (TUI) dashboard for GitHub Pull Requests. View PRs you've authored and PRs where you're requested as a reviewer, all from your terminal.

![Bentley Screenshot](https://img.shields.io/badge/TUI-GitHub%20PRs-blue)

## Features

- **Three View Modes**: 
  - **My PRs** - Pull requests you've authored
  - **Direct Reviews** - PRs where you're explicitly requested as a reviewer
  - **Team Reviews** - PRs where you're requested via team membership
- **User Switching**: View PRs for any GitHub user, not just yourself (press `u` or use `--user` flag)
- **Auto-Refresh**: Polls GitHub every 30 minutes for new PRs
- **NEW Badges**: Visual indicators for PRs that appeared since last check
- **Status Indicators**: See approval status, draft state, and review decisions at a glance
- **Browser Integration**: Open any PR in your browser with a single keystroke
- **Works Anywhere**: Run from any directory on your machine - uses `gh` CLI for authentication

## Prerequisites

Before installing Bentley, ensure you have the following:

### 1. Go (1.21 or later)

```bash
# macOS (Homebrew)
brew install go

# Verify installation
go version
```

### 2. GitHub CLI (`gh`)

```bash
# macOS (Homebrew)
brew install gh

# Linux (Debian/Ubuntu)
sudo apt install gh

# Other platforms: https://cli.github.com/
```

### 3. GitHub CLI Authentication

You must authenticate the GitHub CLI before using Bentley:

```bash
# Login to GitHub (follow the prompts)
gh auth login

# Verify authentication
gh auth status
```

**Note**: Bentley uses your existing `gh` authentication - no additional tokens or credentials needed.

## Installation

### Option 1: Install from Source (Recommended)

```bash
# Clone the repository
git clone https://github.com/adewan/bentley.git
cd bentley

# Build and install (installs to /usr/local/bin)
make install

# Or install to a custom location
make install PREFIX=~/bin
```

### Option 2: Go Install

```bash
go install github.com/adewan/bentley@latest
```

### Verify Installation

```bash
bentley --version
bentley --help
```

## Usage

```bash
# Show PRs for your authenticated GitHub user
bentley

# Show PRs for a specific user
bentley --user octocat

# Show help
bentley --help
```

## Keybindings

| Key | Action |
|-----|--------|
| `↑` / `↓` or `j` / `k` | Navigate up/down |
| `Enter` or `o` | Open selected PR in browser |
| `Tab` | Cycle through views (My PRs → Direct Reviews → Team Reviews) |
| `r` | Refresh PRs now |
| `u` | Switch to a different GitHub user |
| `q` or `Ctrl+C` | Quit |

## Views Explained

### My PRs
Shows all open pull requests that you have authored.

### Direct Reviews
Shows PRs where **you are explicitly requested** as a reviewer. These are PRs where someone specifically added your username to the reviewers list.

### Team Reviews
Shows PRs where you're requested to review **via team membership**. For example, if you're a member of the "Android Team" and a PR requests review from that team, it will appear here. The team name is shown as a purple badge.

## Screenshot

```
┌─────────────────────────────────────────────────────────────────────────────┐
│  BENTLEY - GitHub PR Dashboard                        @username • 14:32:15  │
├─────────────────────────────────────────────────────────────────────────────┤
│  My PRs (3)    Direct Reviews (2)    Team Reviews (8)                       │
├─────────────────────────────────────────────────────────────────────────────┤
│  Direct Review Requests (you are explicitly requested)                      │
│                                                                             │
│  ▶ Add user authentication  NEW                                             │
│    myorg/backend #142 • ○ Review Required • by colleague                    │
│                                                                             │
│    Fix pagination bug                                                       │
│    myorg/frontend #89 • ✓ Approved • by teammate                            │
│                                                                             │
│                                                              1/2            │
╰─────────────────────────────────────────────────────────────────────────────╯
│  ↑/↓ navigate  │  enter open  │  tab switch view  │  r refresh  │  q quit   │
└─────────────────────────────────────────────────────────────────────────────┘
```

## How It Works

Bentley uses the GitHub CLI (`gh`) under the hood, which means:

- **No token management**: Uses your existing `gh` authentication
- **Respects rate limits**: Leverages `gh`'s built-in rate limit handling  
- **Works with GitHub Enterprise**: If your `gh` is configured for GHE, Bentley works too
- **Secure**: No credentials stored by Bentley - everything goes through `gh`

## Development

```bash
# Run without installing
make run

# Run with go run (faster iteration)
make dev

# Run for a specific user
make dev ARGS='--user=octocat'

# Build only
make build

# Format code
make fmt

# Clean build artifacts
make clean

# Uninstall
make uninstall
```

## Troubleshooting

### "gh CLI not found"
Install the GitHub CLI: `brew install gh` (macOS) or see [cli.github.com](https://cli.github.com/)

### "gh CLI not authenticated"
Run `gh auth login` and follow the prompts to authenticate.

### "failed to fetch PRs"
- Ensure you're connected to the internet
- Check that `gh auth status` shows you're logged in
- Try running `gh pr list` manually to verify `gh` is working

### PRs not showing up
- Bentley only shows **open** PRs
- For "Direct Reviews", you must be explicitly added as a reviewer (not just via team)
- For "Team Reviews", you must be a member of the requested team

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

MIT License - see [LICENSE](LICENSE) for details.
