package gh

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// PR represents a GitHub Pull Request
type PR struct {
	Number         int              `json:"number"`
	Title          string           `json:"title"`
	URL            string           `json:"url"`
	State          string           `json:"state"`
	IsDraft        bool             `json:"isDraft"`
	ReviewDecision string           `json:"reviewDecision"`
	Author         Author           `json:"author"`
	HeadRepository Repository       `json:"headRepository"`
	HeadRefName    string           `json:"headRefName"`
	ReviewRequests []ReviewRequest  `json:"reviewRequests"`
	IsNew          bool             `json:"-"` // Not from API, set by poller
	IsTeamReview   bool             `json:"-"` // True if requested via team, not directly
}

// Author represents the PR author
type Author struct {
	Login string `json:"login"`
}

// Repository represents the repository info
type Repository struct {
	Name  string `json:"name"`
	Owner Owner  `json:"owner"`
}

// Owner represents the repository owner
type Owner struct {
	Login string `json:"login"`
}

// ReviewRequest represents a review request (can be User or Team)
type ReviewRequest struct {
	TypeName string `json:"__typename"` // "User" or "Team"
	Login    string `json:"login"`      // For users
	Name     string `json:"name"`       // For teams
	Slug     string `json:"slug"`       // For teams (org/team-name)
}

// RepoFullName returns the full repository name (owner/repo)
func (pr *PR) RepoFullName() string {
	if pr.HeadRepository.Owner.Login == "" {
		return pr.HeadRepository.Name
	}
	return pr.HeadRepository.Owner.Login + "/" + pr.HeadRepository.Name
}

// IsUserDirectlyRequested checks if the given user is directly requested (not via team)
func (pr *PR) IsUserDirectlyRequested(username string) bool {
	for _, req := range pr.ReviewRequests {
		if req.TypeName == "User" && strings.EqualFold(req.Login, username) {
			return true
		}
	}
	return false
}

// GetRequestedTeams returns the names of teams that are requested for review
func (pr *PR) GetRequestedTeams() []string {
	var teams []string
	for _, req := range pr.ReviewRequests {
		if req.TypeName == "Team" {
			teams = append(teams, req.Name)
		}
	}
	return teams
}

// Client wraps the gh CLI
type Client struct{}

// NewClient creates a new gh CLI client
func NewClient() *Client {
	return &Client{}
}

// CheckAuth verifies that gh CLI is authenticated
func (c *Client) CheckAuth() error {
	cmd := exec.Command("gh", "auth", "status")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("gh CLI not authenticated. Run 'gh auth login' first")
	}
	return nil
}

// CheckInstalled verifies that gh CLI is installed
func (c *Client) CheckInstalled() error {
	_, err := exec.LookPath("gh")
	if err != nil {
		return fmt.Errorf("gh CLI not found. Install it from https://cli.github.com/")
	}
	return nil
}

// GetCurrentUser returns the authenticated GitHub username
func (c *Client) GetCurrentUser() (string, error) {
	cmd := exec.Command("gh", "api", "user", "--jq", ".login")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get current user: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// GetAuthoredPRs returns PRs authored by the given user
func (c *Client) GetAuthoredPRs(username string) ([]PR, error) {
	cmd := exec.Command("gh", "pr", "list",
		"--author", username,
		"--state", "open",
		"--limit", "100",
		"--json", "number,title,url,state,isDraft,reviewDecision,author,headRepository,headRefName",
	)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch authored PRs: %w", err)
	}

	var prs []PR
	if err := json.Unmarshal(output, &prs); err != nil {
		return nil, fmt.Errorf("failed to parse PR data: %w", err)
	}
	return prs, nil
}

// GetReviewRequestedPRs returns PRs where the user is requested as a reviewer
// It fetches reviewRequests to distinguish between direct requests and team requests
func (c *Client) GetReviewRequestedPRs(username string) ([]PR, error) {
	cmd := exec.Command("gh", "pr", "list",
		"--search", fmt.Sprintf("review-requested:%s", username),
		"--state", "open",
		"--limit", "100",
		"--json", "number,title,url,state,isDraft,reviewDecision,author,headRepository,headRefName,reviewRequests",
	)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch review-requested PRs: %w", err)
	}

	var prs []PR
	if err := json.Unmarshal(output, &prs); err != nil {
		return nil, fmt.Errorf("failed to parse PR data: %w", err)
	}

	// Mark PRs that are requested via team (not directly)
	for i := range prs {
		if !prs[i].IsUserDirectlyRequested(username) {
			prs[i].IsTeamReview = true
		}
	}

	return prs, nil
}

// OpenPRInBrowser opens the given PR URL in the default browser
func (c *Client) OpenPRInBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return fmt.Errorf("unsupported platform")
	}
	return cmd.Start()
}

// GetCurrentRepo returns the current repository in owner/repo format
// Returns empty string if not in a git repo or not a GitHub repo
func (c *Client) GetCurrentRepo() string {
	cmd := exec.Command("git", "remote", "get-url", "origin")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	url := strings.TrimSpace(string(output))
	return parseGitHubRepo(url)
}

// parseGitHubRepo extracts owner/repo from a GitHub URL
func parseGitHubRepo(url string) string {
	// Handle SSH format: git@github.com:owner/repo.git
	if strings.HasPrefix(url, "git@github.com:") {
		repo := strings.TrimPrefix(url, "git@github.com:")
		repo = strings.TrimSuffix(repo, ".git")
		return repo
	}

	// Handle HTTPS format: https://github.com/owner/repo.git
	if strings.Contains(url, "github.com/") {
		parts := strings.Split(url, "github.com/")
		if len(parts) > 1 {
			repo := parts[1]
			repo = strings.TrimSuffix(repo, ".git")
			return repo
		}
	}

	return ""
}
