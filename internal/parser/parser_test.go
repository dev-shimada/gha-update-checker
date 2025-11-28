package parser

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseActionReference(t *testing.T) {
	tests := []struct {
		name     string
		uses     string
		expected *Action
	}{
		{
			name: "standard action with version",
			uses: "actions/checkout@v3",
			expected: &Action{
				Name:    "actions/checkout",
				Version: "v3",
			},
		},
		{
			name: "action with semantic version",
			uses: "actions/setup-node@v3.5.1",
			expected: &Action{
				Name:    "actions/setup-node",
				Version: "v3.5.1",
			},
		},
		{
			name: "action with commit SHA",
			uses: "actions/checkout@8e5e7e5ab8b370d6c329ec480221332ada57f0ab",
			expected: &Action{
				Name:    "actions/checkout",
				Version: "8e5e7e5ab8b370d6c329ec480221332ada57f0ab",
			},
		},
		{
			name:     "docker image",
			uses:     "docker://alpine:3.8",
			expected: nil,
		},
		{
			name:     "local action",
			uses:     "./path/to/action",
			expected: nil,
		},
		{
			name:     "parent directory action",
			uses:     "../path/to/action",
			expected: nil,
		},
		{
			name:     "invalid format",
			uses:     "invalid-action",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseActionReference(tt.uses)

			if tt.expected == nil {
				if result != nil {
					t.Errorf("expected nil, got %+v", result)
				}
				return
			}

			if result == nil {
				t.Errorf("expected %+v, got nil", tt.expected)
				return
			}

			if result.Name != tt.expected.Name {
				t.Errorf("expected name %s, got %s", tt.expected.Name, result.Name)
			}

			if result.Version != tt.expected.Version {
				t.Errorf("expected version %s, got %s", tt.expected.Version, result.Version)
			}
		})
	}
}

func TestParseFile(t *testing.T) {
	// Create a temporary workflow file
	tmpDir := t.TempDir()
	workflowPath := filepath.Join(tmpDir, "test-workflow.yml")

	workflowContent := `name: Test Workflow
on: [push]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout code
        uses: actions/checkout@v3

      - name: Setup Node
        uses: actions/setup-node@v3.5.1

      - name: Run tests
        run: npm test

      - uses: actions/upload-artifact@v3
        with:
          name: test-results
`

	if err := os.WriteFile(workflowPath, []byte(workflowContent), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	workflow, err := parseFile(workflowPath)
	if err != nil {
		t.Fatalf("parseFile failed: %v", err)
	}

	if workflow.Name != "Test Workflow" {
		t.Errorf("expected workflow name 'Test Workflow', got %s", workflow.Name)
	}

	if workflow.File != workflowPath {
		t.Errorf("expected file path %s, got %s", workflowPath, workflow.File)
	}

	expectedActions := 3
	if len(workflow.Actions) != expectedActions {
		t.Errorf("expected %d actions, got %d", expectedActions, len(workflow.Actions))
	}

	// Check first action
	if len(workflow.Actions) > 0 {
		action := workflow.Actions[0]
		if action.Name != "actions/checkout" {
			t.Errorf("expected first action name 'actions/checkout', got %s", action.Name)
		}
		if action.Version != "v3" {
			t.Errorf("expected first action version 'v3', got %s", action.Version)
		}
		if action.StepName != "Checkout code" {
			t.Errorf("expected step name 'Checkout code', got %s", action.StepName)
		}
	}
}

func TestParseDirectory(t *testing.T) {
	tmpDir := t.TempDir()

	// Create multiple workflow files
	workflows := map[string]string{
		"ci.yml": `name: CI
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
`,
		"deploy.yml": `name: Deploy
jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
`,
		"readme.md": "This should be ignored",
	}

	for name, content := range workflows {
		path := filepath.Join(tmpDir, name)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("failed to create test file %s: %v", name, err)
		}
	}

	results, err := parseDirectory(tmpDir)
	if err != nil {
		t.Fatalf("parseDirectory failed: %v", err)
	}

	expectedWorkflows := 2
	if len(results) != expectedWorkflows {
		t.Errorf("expected %d workflows, got %d", expectedWorkflows, len(results))
	}

	totalActions := 0
	for _, wf := range results {
		totalActions += len(wf.Actions)
	}

	expectedActions := 3
	if totalActions != expectedActions {
		t.Errorf("expected %d total actions, got %d", expectedActions, totalActions)
	}
}
