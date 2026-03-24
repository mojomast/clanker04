package integration

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestRunWorkflow(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	repoDir, err := createTempGitRepo(t)
	if err != nil {
		t.Fatalf("Failed to create temp git repo: %v", err)
	}
	defer os.RemoveAll(repoDir)

	pforgePath, err := buildPforge(ctx)
	if err != nil {
		t.Fatalf("Failed to build pforge: %v", err)
	}
	defer os.RemoveAll(filepath.Dir(pforgePath))

	cmd := exec.CommandContext(ctx, pforgePath, "run", "--dry-run", "-n", "2", "test task")
	cmd.Dir = repoDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Logf("Command output: %s", output)
		t.Fatalf("Command failed: %v", err)
	}

	t.Logf("Dry run output: %s", output)

	outputStr := string(output)
	if len(outputStr) == 0 {
		t.Error("Expected non-empty output")
	}
}

func TestWorktreeCreation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	repoDir, err := createTempGitRepo(t)
	if err != nil {
		t.Fatalf("Failed to create temp git repo: %v", err)
	}
	defer os.RemoveAll(repoDir)

	pforgePath, err := buildPforge(ctx)
	if err != nil {
		t.Fatalf("Failed to build pforge: %v", err)
	}
	defer os.RemoveAll(filepath.Dir(pforgePath))

	cmd := exec.CommandContext(ctx, pforgePath, "run", "--dry-run", "-n", "3", "test task")
	cmd.Dir = repoDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Logf("Command output: %s", output)
		t.Fatalf("Command failed: %v", err)
	}

	t.Logf("Dry run output: %s", output)
}

func TestListCommand(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancel()

	pforgePath, err := buildPforge(ctx)
	if err != nil {
		t.Fatalf("Failed to build pforge: %v", err)
	}
	defer os.RemoveAll(filepath.Dir(pforgePath))

	cmd := exec.CommandContext(ctx, pforgePath, "list")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Logf("Command output: %s", output)
		t.Fatalf("Command failed: %v", err)
	}

	t.Logf("List output: %s", output)
}

func createTempGitRepo(t *testing.T) (string, error) {
	t.Helper()

	dir, err := os.MkdirTemp("", "pforge-test-*")
	if err != nil {
		return "", err
	}

	commands := [][]string{
		{"git", "init"},
		{"git", "config", "user.email", "test@test.com"},
		{"git", "config", "user.name", "Test User"},
	}

	for _, args := range commands {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = dir
		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("failed to run %v: %w", args, err)
		}
	}

	testFile := filepath.Join(dir, "main.go")
	content := []byte("package main\n\nfunc main() {}\n")
	if err := os.WriteFile(testFile, content, 0644); err != nil {
		return "", err
	}

	cmd := exec.Command("git", "add", ".")
	cmd.Dir = dir
	if err := cmd.Run(); err != nil {
		return "", err
	}

	cmd = exec.Command("git", "commit", "-m", "initial commit")
	cmd.Dir = dir
	if err := cmd.Run(); err != nil {
		return "", err
	}

	return dir, nil
}

func buildPforge(ctx context.Context) (string, error) {
	tmpDir, err := os.MkdirTemp("", "pforge-build-*")
	if err != nil {
		return "", err
	}

	outputPath := filepath.Join(tmpDir, "pforge")
	cmd := exec.CommandContext(ctx, "go", "build", "-o", outputPath, "./cmd/pforge")
	cmd.Dir = getProjectRoot()

	if err := cmd.Run(); err != nil {
		return "", err
	}

	return outputPath, nil
}

func getProjectRoot() string {
	wd, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(wd, "go.mod")); err == nil {
			return wd
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			break
		}
		wd = parent
	}
	return "."
}
