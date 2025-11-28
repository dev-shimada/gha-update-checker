package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Action represents a GitHub Action reference in a workflow
type Action struct {
	Name       string // e.g., "actions/checkout"
	Version    string // e.g., "v3", "v3.1.0"
	File       string // Path to the workflow file
	JobName    string // Name of the job using this action
	StepName   string // Name/ID of the step
}

// Workflow represents a parsed GitHub Actions workflow file
type Workflow struct {
	Name    string
	File    string
	Actions []Action
}

// WorkflowYAML represents the structure of a GitHub Actions workflow YAML
type WorkflowYAML struct {
	Name string                 `yaml:"name"`
	Jobs map[string]JobYAML     `yaml:"jobs"`
}

type JobYAML struct {
	Name  string     `yaml:"name"`
	Steps []StepYAML `yaml:"steps"`
}

type StepYAML struct {
	Name string `yaml:"name"`
	ID   string `yaml:"id"`
	Uses string `yaml:"uses"`
}

// ParseWorkflows parses workflow file(s) from the given path
func ParseWorkflows(path string) ([]Workflow, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("failed to stat path: %w", err)
	}

	if info.IsDir() {
		return parseDirectory(path)
	}

	workflow, err := parseFile(path)
	if err != nil {
		return nil, err
	}

	return []Workflow{workflow}, nil
}

// parseDirectory parses all YAML files in a directory
func parseDirectory(dir string) ([]Workflow, error) {
	var workflows []Workflow

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		ext := filepath.Ext(entry.Name())
		if ext != ".yml" && ext != ".yaml" {
			continue
		}

		filePath := filepath.Join(dir, entry.Name())
		workflow, err := parseFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to parse %s: %w", filePath, err)
		}

		workflows = append(workflows, workflow)
	}

	return workflows, nil
}

// parseFile parses a single workflow YAML file
func parseFile(path string) (Workflow, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Workflow{}, fmt.Errorf("failed to read file: %w", err)
	}

	var wf WorkflowYAML
	if err := yaml.Unmarshal(data, &wf); err != nil {
		return Workflow{}, fmt.Errorf("failed to parse YAML: %w", err)
	}

	workflow := Workflow{
		Name:    wf.Name,
		File:    path,
		Actions: []Action{},
	}

	for jobName, job := range wf.Jobs {
		for _, step := range job.Steps {
			if step.Uses == "" {
				continue
			}

			action := parseActionReference(step.Uses)
			if action == nil {
				continue
			}

			action.File = path
			action.JobName = jobName
			if step.Name != "" {
				action.StepName = step.Name
			} else if step.ID != "" {
				action.StepName = step.ID
			}

			workflow.Actions = append(workflow.Actions, *action)
		}
	}

	return workflow, nil
}

// parseActionReference parses an action reference string
// Examples:
//   - actions/checkout@v3
//   - actions/checkout@v3.1.0
//   - docker://alpine:3.8
func parseActionReference(uses string) *Action {
	// Skip Docker images
	if strings.HasPrefix(uses, "docker://") {
		return nil
	}

	// Skip local actions (./path/to/action)
	if strings.HasPrefix(uses, "./") || strings.HasPrefix(uses, "../") {
		return nil
	}

	parts := strings.Split(uses, "@")
	if len(parts) != 2 {
		return nil
	}

	return &Action{
		Name:    parts[0],
		Version: parts[1],
	}
}
