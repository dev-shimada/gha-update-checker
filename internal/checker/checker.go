package checker

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"gha-update-checker/internal/parser"
)

// OutdatedAction represents an action that has a newer version available
type OutdatedAction struct {
	Action         string
	CurrentVersion string
	LatestVersion  string
	File           string
}

// CheckActions checks if actions are outdated
func CheckActions(workflows []parser.Workflow) ([]OutdatedAction, error) {
	var outdated []OutdatedAction
	checked := make(map[string]string) // cache: action name -> latest version

	for _, workflow := range workflows {
		for _, action := range workflow.Actions {
			// Skip if we already checked this action
			if _, ok := checked[action.Name]; ok {
				if isOutdated(action.Version, checked[action.Name]) {
					outdated = append(outdated, OutdatedAction{
						Action:         action.Name,
						CurrentVersion: action.Version,
						LatestVersion:  checked[action.Name],
						File:           action.File,
					})
				}
				continue
			}

			// Fetch latest version
			latest, err := getLatestVersion(action.Name)
			if err != nil {
				// Skip actions we can't check (e.g., private repos)
				continue
			}

			checked[action.Name] = latest

			if isOutdated(action.Version, latest) {
				outdated = append(outdated, OutdatedAction{
					Action:         action.Name,
					CurrentVersion: action.Version,
					LatestVersion:  latest,
					File:           action.File,
				})
			}
		}
	}

	return outdated, nil
}

// getLatestVersion fetches the latest release version for an action from GitHub
func getLatestVersion(actionName string) (string, error) {
	// Parse owner/repo from action name
	parts := strings.SplitN(actionName, "/", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid action name format: %s", actionName)
	}

	owner, repo := parts[0], parts[1]
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", owner, repo)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// Add User-Agent header (required by GitHub API)
	req.Header.Set("User-Agent", "gha-update-checker")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch latest release: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	var release struct {
		TagName string `json:"tag_name"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return release.TagName, nil
}

// isOutdated checks if the current version is outdated compared to the latest
func isOutdated(current, latest string) bool {
	// Simple string comparison for now
	// This will catch most cases where versions are different
	return current != latest && !isCommitSHA(current)
}

// isCommitSHA checks if a version string is a commit SHA
func isCommitSHA(version string) bool {
	// Commit SHAs are typically 40 characters long and hexadecimal
	if len(version) != 40 {
		return false
	}

	for _, c := range version {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}

	return true
}
