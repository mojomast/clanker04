package lintrunner

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type LintRunner struct{}

type LintResults struct {
	Errors   int
	Warnings int
	Output   string
}

func NewLintRunner() *LintRunner {
	return &LintRunner{}
}

func (r *LintRunner) Run(ctx context.Context, worktreePath string) (*LintResults, error) {
	linter := r.DetectLinter(worktreePath)
	if linter == "" {
		return &LintResults{
			Output: "No linter detected",
		}, nil
	}

	switch linter {
	case "eslint":
		return r.runEslint(ctx, worktreePath)
	case "ruff":
		return r.runRuff(ctx, worktreePath)
	case "golangci-lint":
		return r.runGolangciLint(ctx, worktreePath)
	default:
		return &LintResults{
			Output: fmt.Sprintf("Unsupported linter: %s", linter),
		}, nil
	}
}

func (r *LintRunner) DetectLinter(worktreePath string) string {
	if _, err := os.Stat(filepath.Join(worktreePath, "package.json")); err == nil {
		if _, err := exec.LookPath("eslint"); err == nil {
			return "eslint"
		}
		if r.hasEslintConfig(worktreePath) {
			if _, err := exec.LookPath("npx"); err == nil {
				return "eslint"
			}
		}
	}

	if _, err := os.Stat(filepath.Join(worktreePath, "pyproject.toml")); err == nil {
		if _, err := exec.LookPath("ruff"); err == nil {
			return "ruff"
		}
	}
	if _, err := os.Stat(filepath.Join(worktreePath, "setup.py")); err == nil {
		if _, err := exec.LookPath("ruff"); err == nil {
			return "ruff"
		}
	}

	if _, err := os.Stat(filepath.Join(worktreePath, "go.mod")); err == nil {
		if _, err := exec.LookPath("golangci-lint"); err == nil {
			return "golangci-lint"
		}
	}

	return ""
}

func (r *LintRunner) hasEslintConfig(worktreePath string) bool {
	configFiles := []string{
		".eslintrc",
		".eslintrc.json",
		".eslintrc.js",
		".eslintrc.yml",
		".eslintrc.yaml",
	}

	for _, f := range configFiles {
		if _, err := os.Stat(filepath.Join(worktreePath, f)); err == nil {
			return true
		}
	}

	packageJSONPath := filepath.Join(worktreePath, "package.json")
	data, err := os.ReadFile(packageJSONPath)
	if err != nil {
		return false
	}

	return bytes.Contains(data, []byte(`"eslintConfig"`))
}

func (r *LintRunner) runEslint(ctx context.Context, worktreePath string) (*LintResults, error) {
	cmd := exec.CommandContext(ctx, "eslint", ".", "--format", "json", "--ext", ".js,.jsx,.ts,.tsx")
	cmd.Dir = worktreePath
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	_ = cmd.Run()

	output := stdout.String() + stderr.String()
	results := &LintResults{
		Output: output,
	}

	results.Errors, results.Warnings = r.parseEslintOutput(stdout.String())

	return results, nil
}

func (r *LintRunner) parseEslintOutput(output string) (errors, warnings int) {
	if output == "" {
		return 0, 0
	}

	var results []struct {
		ErrorCount   int `json:"errorCount"`
		WarningCount int `json:"warningCount"`
	}

	if err := json.Unmarshal([]byte(output), &results); err != nil {
		errorRe := regexp.MustCompile(`(\d+)\s+error`)
		warningRe := regexp.MustCompile(`(\d+)\s+warning`)

		if matches := errorRe.FindStringSubmatch(output); len(matches) > 1 {
			errors, _ = strconv.Atoi(matches[1])
		}
		if matches := warningRe.FindStringSubmatch(output); len(matches) > 1 {
			warnings, _ = strconv.Atoi(matches[1])
		}
		return errors, warnings
	}

	for _, r := range results {
		errors += r.ErrorCount
		warnings += r.WarningCount
	}

	return errors, warnings
}

func (r *LintRunner) runRuff(ctx context.Context, worktreePath string) (*LintResults, error) {
	cmd := exec.CommandContext(ctx, "ruff", "check", ".", "--output-format", "json")
	cmd.Dir = worktreePath
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	_ = cmd.Run()

	output := stdout.String() + stderr.String()
	results := &LintResults{
		Output: output,
	}

	results.Errors, results.Warnings = r.parseRuffOutput(stdout.String())

	return results, nil
}

func (r *LintRunner) parseRuffOutput(output string) (errors, warnings int) {
	if output == "" {
		return 0, 0
	}

	var results []struct {
		Severity string `json:"severity"`
	}

	if err := json.Unmarshal([]byte(output), &results); err != nil {
		errorRe := regexp.MustCompile(`error|Error|ERROR`)
		warningRe := regexp.MustCompile(`warning|Warning|WARNING`)

		for _, line := range strings.Split(output, "\n") {
			if errorRe.MatchString(line) {
				errors++
			} else if warningRe.MatchString(line) {
				warnings++
			}
		}
		return errors, warnings
	}

	for _, r := range results {
		switch strings.ToLower(r.Severity) {
		case "error":
			errors++
		case "warning":
			warnings++
		}
	}

	return errors, warnings
}

func (r *LintRunner) runGolangciLint(ctx context.Context, worktreePath string) (*LintResults, error) {
	cmd := exec.CommandContext(ctx, "golangci-lint", "run", "--out-format", "json")
	cmd.Dir = worktreePath
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	_ = cmd.Run()

	output := stdout.String() + stderr.String()
	results := &LintResults{
		Output: output,
	}

	results.Errors, results.Warnings = r.parseGolangciLintOutput(stdout.String())

	return results, nil
}

func (r *LintRunner) parseGolangciLintOutput(output string) (errors, warnings int) {
	if output == "" {
		return 0, 0
	}

	var result struct {
		Issues []struct {
			Severity string `json:"Severity"`
		} `json:"Issues"`
	}

	if err := json.Unmarshal([]byte(output), &result); err != nil {
		errorRe := regexp.MustCompile(`error|Error|ERROR`)
		warningRe := regexp.MustCompile(`warning|Warning|WARNING`)

		for _, line := range strings.Split(output, "\n") {
			if errorRe.MatchString(line) {
				errors++
			} else if warningRe.MatchString(line) {
				warnings++
			}
		}
		return errors, warnings
	}

	for _, issue := range result.Issues {
		sev := strings.ToLower(issue.Severity)
		switch sev {
		case "error", "critical":
			errors++
		case "warning", "warn":
			warnings++
		default:
			errors++
		}
	}

	return errors, warnings
}
