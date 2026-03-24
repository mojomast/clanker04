package claude

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/mojomast/clanker04/internal/agent/protocol"
	"github.com/mojomast/clanker04/internal/agent/runner"
)

const (
	defaultClaudeCommand = "claude"
	defaultTimeout       = 10 * time.Minute
)

type ClaudeAdapter struct {
	id           protocol.AgentID
	name         string
	model        string
	config       ClaudeConfig
	capabilities protocol.AgentCapabilities
	initialized  bool
	mu           sync.Mutex
	runner       *runner.Runner
	worktreePath string
}

type ClaudeConfig struct {
	Command      string            `json:"command"`
	Model        string            `json:"model"`
	MaxTokens    int               `json:"maxTokens"`
	Temperature  float64           `json:"temperature"`
	SystemPrompt string            `json:"systemPrompt"`
	Timeout      time.Duration     `json:"timeout"`
	ExtraArgs    []string          `json:"extraArgs"`
	Env          map[string]string `json:"env"`
}

func NewAdapter(id protocol.AgentID, config ClaudeConfig) *ClaudeAdapter {
	if config.Command == "" {
		config.Command = defaultClaudeCommand
	}
	if config.Model == "" {
		config.Model = "claude-3-sonnet"
	}
	if config.Timeout == 0 {
		config.Timeout = defaultTimeout
	}

	return &ClaudeAdapter{
		id:     id,
		name:   fmt.Sprintf("Claude (%s)", config.Model),
		model:  config.Model,
		config: config,
		capabilities: protocol.AgentCapabilities{
			SupportsStreaming:     true,
			SupportsProgress:      true,
			SupportsFileEditing:   true,
			SupportsTestRunning:   true,
			SupportsGitOperations: true,
			MaxConcurrentTasks:    1,
		},
	}
}

func (a *ClaudeAdapter) ID() protocol.AgentID {
	return a.id
}

func (a *ClaudeAdapter) Name() string {
	return a.name
}

func (a *ClaudeAdapter) Provider() protocol.Provider {
	return protocol.ProviderAnthropic
}

func (a *ClaudeAdapter) Model() string {
	return a.model
}

func (a *ClaudeAdapter) Capabilities() protocol.AgentCapabilities {
	return a.capabilities
}

func (a *ClaudeAdapter) Initialize(ctx context.Context, params *protocol.InitializeParams) (*protocol.InitializeResult, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if params.WorktreePath == "" {
		return nil, fmt.Errorf("worktreePath is required")
	}

	if _, err := os.Stat(params.WorktreePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("worktree path does not exist: %s", params.WorktreePath)
	}

	a.worktreePath = params.WorktreePath

	a.initialized = true

	return &protocol.InitializeResult{
		AgentID:      a.id,
		Capabilities: a.capabilities,
	}, nil
}

func (a *ClaudeAdapter) Execute(ctx context.Context, params *protocol.ExecuteParams) (*protocol.ExecuteResult, error) {
	a.mu.Lock()
	if !a.initialized {
		a.mu.Unlock()
		return nil, fmt.Errorf("agent not initialized")
	}
	a.mu.Unlock()

	timeout := a.config.Timeout
	if params.Timeout > 0 {
		timeout = time.Duration(params.Timeout) * time.Second
	}

	execCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	result, err := a.runClaude(execCtx, params.Task)
	if err != nil {
		return &protocol.ExecuteResult{
			Status: protocol.AgentStatusFailed,
			Error:  err.Error(),
		}, nil
	}

	return result, nil
}

func (a *ClaudeAdapter) runClaude(ctx context.Context, task string) (*protocol.ExecuteResult, error) {
	args := a.buildArgs(task)

	cmd := exec.CommandContext(ctx, a.config.Command, args...)
	cmd.Dir = a.worktreePath

	cmd.Env = os.Environ()
	for k, v := range a.config.Env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return &protocol.ExecuteResult{
				Status: protocol.AgentStatusTimeout,
				Error:  "execution timed out",
			}, nil
		}
		return nil, fmt.Errorf("claude command failed: %w, output: %s", err, string(output))
	}

	commitSHA, filesChanged, err := a.extractResult()
	if err != nil {
		return nil, fmt.Errorf("failed to extract result: %w", err)
	}

	return &protocol.ExecuteResult{
		Status: protocol.AgentStatusCompleted,
		Result: &protocol.AgentResult{
			Status:       protocol.AgentStatusCompleted,
			CommitSHA:    commitSHA,
			FilesChanged: filesChanged,
			Score:        0,
		},
	}, nil
}

func (a *ClaudeAdapter) buildArgs(task string) []string {
	args := []string{}

	if a.config.Model != "" {
		args = append(args, "--model", a.config.Model)
	}

	if a.config.MaxTokens > 0 {
		args = append(args, "--max-tokens", fmt.Sprintf("%d", a.config.MaxTokens))
	}

	args = append(args, "--print")

	args = append(args, a.config.ExtraArgs...)

	args = append(args, task)

	return args
}

func (a *ClaudeAdapter) extractResult() (string, []protocol.FileChange, error) {
	cmd := exec.Command("git", "-C", a.worktreePath, "rev-parse", "HEAD")
	output, err := cmd.Output()
	if err != nil {
		return "", nil, fmt.Errorf("failed to get commit SHA: %w", err)
	}
	commitSHA := strings.TrimSpace(string(output))

	cmd = exec.Command("git", "-C", a.worktreePath, "diff", "--name-status", "HEAD~1")
	output, err = cmd.Output()
	if err != nil {
		return commitSHA, nil, nil
	}

	filesChanged := parseGitDiffNameStatus(string(output))
	return commitSHA, filesChanged, nil
}

func parseGitDiffNameStatus(diff string) []protocol.FileChange {
	lines := strings.Split(strings.TrimSpace(diff), "\n")
	var changes []protocol.FileChange

	for _, line := range lines {
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "\t", 3)
		if len(parts) < 2 {
			continue
		}

		status := parts[0]
		var changeType protocol.FileChangeType
		var path string
		var oldPath string

		switch {
		case strings.HasPrefix(status, "A"):
			changeType = protocol.FileChangeAdded
			path = parts[1]
		case strings.HasPrefix(status, "M"):
			changeType = protocol.FileChangeModified
			path = parts[1]
		case strings.HasPrefix(status, "D"):
			changeType = protocol.FileChangeDeleted
			path = parts[1]
		case strings.HasPrefix(status, "R"):
			changeType = protocol.FileChangeRenamed
			if len(parts) >= 3 {
				oldPath = parts[1]
				path = parts[2]
			} else {
				path = parts[1]
			}
		default:
			changeType = protocol.FileChangeModified
			path = parts[1]
		}

		changes = append(changes, protocol.FileChange{
			Path:    path,
			Type:    changeType,
			OldPath: oldPath,
		})
	}

	return changes
}

func (a *ClaudeAdapter) Shutdown(ctx context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.initialized = false
	a.worktreePath = ""

	return nil
}

func (a *ClaudeAdapter) CheckAvailable() bool {
	cmd := exec.Command(a.config.Command, "--version")
	return cmd.Run() == nil
}

func (a *ClaudeAdapter) SetWorktreePath(path string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return fmt.Errorf("path does not exist: %s", absPath)
	}

	a.worktreePath = absPath
	return nil
}
