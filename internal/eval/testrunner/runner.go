package testrunner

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
	"time"
)

type TestRunner struct{}

type TestResults struct {
	Passed   int
	Failed   int
	Skipped  int
	Coverage float64
	Output   string
	Duration time.Duration
}

func NewTestRunner() *TestRunner {
	return &TestRunner{}
}

func (r *TestRunner) Run(ctx context.Context, worktreePath string) (*TestResults, error) {
	framework := r.DetectFramework(worktreePath)
	if framework == "" {
		return &TestResults{
			Output: "No test framework detected",
		}, nil
	}

	start := time.Now()

	switch framework {
	case "npm":
		return r.runNpmTests(ctx, worktreePath, start)
	case "pytest":
		return r.runPytestTests(ctx, worktreePath, start)
	case "go":
		return r.runGoTests(ctx, worktreePath, start)
	default:
		return &TestResults{
			Output: fmt.Sprintf("Unsupported test framework: %s", framework),
		}, nil
	}
}

func (r *TestRunner) DetectFramework(worktreePath string) string {
	if _, err := os.Stat(filepath.Join(worktreePath, "package.json")); err == nil {
		if r.hasNpmTestScript(worktreePath) {
			return "npm"
		}
	}

	if _, err := os.Stat(filepath.Join(worktreePath, "pytest.ini")); err == nil {
		return "pytest"
	}
	if _, err := os.Stat(filepath.Join(worktreePath, "setup.py")); err == nil {
		if _, err := exec.LookPath("pytest"); err == nil {
			return "pytest"
		}
	}
	if _, err := os.Stat(filepath.Join(worktreePath, "pyproject.toml")); err == nil {
		if _, err := exec.LookPath("pytest"); err == nil {
			return "pytest"
		}
	}

	if _, err := os.Stat(filepath.Join(worktreePath, "go.mod")); err == nil {
		return "go"
	}

	return ""
}

func (r *TestRunner) hasNpmTestScript(worktreePath string) bool {
	packageJSONPath := filepath.Join(worktreePath, "package.json")
	data, err := os.ReadFile(packageJSONPath)
	if err != nil {
		return false
	}

	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return false
	}

	_, hasTest := pkg.Scripts["test"]
	return hasTest
}

func (r *TestRunner) runNpmTests(ctx context.Context, worktreePath string, start time.Time) (*TestResults, error) {
	cmd := exec.CommandContext(ctx, "npm", "test", "--", "--json")
	cmd.Dir = worktreePath
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := stdout.String() + stderr.String()
	duration := time.Since(start)

	results := &TestResults{
		Output:   output,
		Duration: duration,
	}

	results.Passed, results.Failed, results.Skipped = r.parseNpmTestOutput(output)
	results.Coverage = r.parseNpmCoverage(output)

	if err != nil && results.Failed == 0 && results.Passed == 0 {
		results.Output = fmt.Sprintf("npm test failed: %v\n%s", err, output)
	}

	return results, nil
}

func (r *TestRunner) parseNpmTestOutput(output string) (passed, failed, skipped int) {
	jsonRe := regexp.MustCompile(`\{[\s\S]*"numPassedTests"[\s\S]*\}`)
	jsonMatch := jsonRe.FindString(output)
	if jsonMatch != "" {
		var result struct {
			NumPassedTests  int `json:"numPassedTests"`
			NumFailedTests  int `json:"numFailedTests"`
			NumPendingTests int `json:"numPendingTests"`
			NumTodoTests    int `json:"numTodoTests"`
		}
		if err := json.Unmarshal([]byte(jsonMatch), &result); err == nil {
			return result.NumPassedTests, result.NumFailedTests, result.NumPendingTests + result.NumTodoTests
		}
	}

	passRe := regexp.MustCompile(`(\d+)\s+(?:passing|passed)`)
	failRe := regexp.MustCompile(`(\d+)\s+(?:failing|failed)`)
	skipRe := regexp.MustCompile(`(\d+)\s+(?:pending|skipped)`)

	if matches := passRe.FindStringSubmatch(output); len(matches) > 1 {
		passed, _ = strconv.Atoi(matches[1])
	}
	if matches := failRe.FindStringSubmatch(output); len(matches) > 1 {
		failed, _ = strconv.Atoi(matches[1])
	}
	if matches := skipRe.FindStringSubmatch(output); len(matches) > 1 {
		skipped, _ = strconv.Atoi(matches[1])
	}

	return passed, failed, skipped
}

func (r *TestRunner) parseNpmCoverage(output string) float64 {
	coverageRe := regexp.MustCompile(`All files[^\d]*(\d+(?:\.\d+)?)\s*%`)
	if matches := coverageRe.FindStringSubmatch(output); len(matches) > 1 {
		coverage, _ := strconv.ParseFloat(matches[1], 64)
		return coverage
	}

	linesRe := regexp.MustCompile(`Lines\s*:\s*(\d+(?:\.\d+)?)\s*%`)
	if matches := linesRe.FindStringSubmatch(output); len(matches) > 1 {
		coverage, _ := strconv.ParseFloat(matches[1], 64)
		return coverage
	}

	return 0
}

func (r *TestRunner) runPytestTests(ctx context.Context, worktreePath string, start time.Time) (*TestResults, error) {
	cmd := exec.CommandContext(ctx, "pytest", "-v", "--tb=short", "-q")
	cmd.Dir = worktreePath
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := stdout.String() + stderr.String()
	duration := time.Since(start)

	results := &TestResults{
		Output:   output,
		Duration: duration,
	}

	results.Passed, results.Failed, results.Skipped = r.parsePytestOutput(output)
	results.Coverage = r.parsePytestCoverage(output)

	if err != nil && results.Failed == 0 && results.Passed == 0 {
		if strings.Contains(output, "pytest: command not found") || strings.Contains(output, "not found") {
			results.Output = "pytest not found in PATH"
		} else {
			results.Output = fmt.Sprintf("pytest failed: %v\n%s", err, output)
		}
	}

	return results, nil
}

func (r *TestRunner) parsePytestOutput(output string) (passed, failed, skipped int) {
	summaryRe := regexp.MustCompile(`(\d+)\s+passed`)
	if matches := summaryRe.FindStringSubmatch(output); len(matches) > 1 {
		passed, _ = strconv.Atoi(matches[1])
	}

	failRe := regexp.MustCompile(`(\d+)\s+failed`)
	if matches := failRe.FindStringSubmatch(output); len(matches) > 1 {
		failed, _ = strconv.Atoi(matches[1])
	}

	skipRe := regexp.MustCompile(`(\d+)\s+skipped`)
	if matches := skipRe.FindStringSubmatch(output); len(matches) > 1 {
		skipped, _ = strconv.Atoi(matches[1])
	}

	return passed, failed, skipped
}

func (r *TestRunner) parsePytestCoverage(output string) float64 {
	coverageRe := regexp.MustCompile(`TOTAL\s+\d+\s+\d+\s+(\d+)%`)
	if matches := coverageRe.FindStringSubmatch(output); len(matches) > 1 {
		coverage, _ := strconv.ParseFloat(matches[1], 64)
		return coverage
	}
	return 0
}

func (r *TestRunner) runGoTests(ctx context.Context, worktreePath string, start time.Time) (*TestResults, error) {
	cmd := exec.CommandContext(ctx, "go", "test", "./...", "-v", "-cover")
	cmd.Dir = worktreePath
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := stdout.String() + stderr.String()
	duration := time.Since(start)

	results := &TestResults{
		Output:   output,
		Duration: duration,
	}

	results.Passed, results.Failed, results.Skipped = r.parseGoTestOutput(output)
	results.Coverage = r.parseGoCoverage(output)

	if err != nil && results.Failed == 0 && results.Passed == 0 {
		results.Output = fmt.Sprintf("go test failed: %v\n%s", err, output)
	}

	return results, nil
}

func (r *TestRunner) parseGoTestOutput(output string) (passed, failed, skipped int) {
	passRe := regexp.MustCompile(`---\s*PASS:`)
	failRe := regexp.MustCompile(`---\s*FAIL:`)
	skipRe := regexp.MustCompile(`---\s*SKIP:`)

	passed = len(passRe.FindAllString(output, -1))
	failed = len(failRe.FindAllString(output, -1))
	skipped = len(skipRe.FindAllString(output, -1))

	return passed, failed, skipped
}

func (r *TestRunner) parseGoCoverage(output string) float64 {
	coverageRe := regexp.MustCompile(`coverage:\s*(\d+(?:\.\d+)?)\s*%`)
	if matches := coverageRe.FindStringSubmatch(output); len(matches) > 1 {
		coverage, _ := strconv.ParseFloat(matches[1], 64)
		return coverage
	}
	return 0
}
