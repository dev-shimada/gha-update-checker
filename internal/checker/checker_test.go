package checker

import (
	"testing"

	"gha-update-checker/internal/parser"
)

func TestIsCommitSHA(t *testing.T) {
	tests := []struct {
		name     string
		version  string
		expected bool
	}{
		{
			name:     "valid commit SHA",
			version:  "8e5e7e5ab8b370d6c329ec480221332ada57f0ab",
			expected: true,
		},
		{
			name:     "short SHA",
			version:  "8e5e7e5",
			expected: false,
		},
		{
			name:     "version tag",
			version:  "v3",
			expected: false,
		},
		{
			name:     "semantic version",
			version:  "v3.5.1",
			expected: false,
		},
		{
			name:     "invalid characters in SHA",
			version:  "8e5e7e5ab8b370d6c329ec480221332ada57f0ag",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isCommitSHA(tt.version)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestIsOutdated(t *testing.T) {
	tests := []struct {
		name     string
		current  string
		latest   string
		expected bool
	}{
		{
			name:     "outdated version",
			current:  "v3",
			latest:   "v4",
			expected: true,
		},
		{
			name:     "same version",
			current:  "v3",
			latest:   "v3",
			expected: false,
		},
		{
			name:     "commit SHA should not be marked outdated",
			current:  "8e5e7e5ab8b370d6c329ec480221332ada57f0ab",
			latest:   "v4",
			expected: false,
		},
		{
			name:     "semantic version outdated",
			current:  "v3.5.0",
			latest:   "v3.5.1",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isOutdated(tt.current, tt.latest)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestCheckActions(t *testing.T) {
	// This is a basic test that checks the structure
	// Real API calls should be mocked in production tests
	workflows := []parser.Workflow{
		{
			Name: "Test Workflow",
			File: "test.yml",
			Actions: []parser.Action{
				{
					Name:    "actions/checkout",
					Version: "v3",
					File:    "test.yml",
				},
			},
		},
	}

	// Note: This test will make real API calls
	// In a production environment, you should mock the HTTP client
	results, err := CheckActions(workflows)

	// We don't assert specific results since API responses can change
	// Just verify it doesn't error on valid input
	if err != nil {
		t.Errorf("CheckActions returned error: %v", err)
	}

	// Results should be a valid slice (can be empty or have items)
	if results == nil {
		t.Error("CheckActions returned nil results")
	}
}

func TestGetLatestVersion(t *testing.T) {
	tests := []struct {
		name        string
		actionName  string
		expectError bool
	}{
		{
			name:        "valid action",
			actionName:  "actions/checkout",
			expectError: false,
		},
		{
			name:        "invalid format",
			actionName:  "invalid",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Skip this test if running in CI without internet
			if testing.Short() {
				t.Skip("skipping test that requires internet connection")
			}

			version, err := getLatestVersion(tt.actionName)

			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if version == "" {
				t.Error("expected non-empty version")
			}
		})
	}
}
