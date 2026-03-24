package protocol

import "time"

type AgentID string

type Provider string

const (
	ProviderAnthropic Provider = "anthropic"
	ProviderOpenAI    Provider = "openai"
	ProviderGoogle    Provider = "google"
	ProviderCustom    Provider = "custom"
)

type Agent struct {
	ID       AgentID     `json:"id"`
	Name     string      `json:"name"`
	Provider Provider    `json:"provider"`
	Model    string      `json:"model"`
	Config   AgentConfig `json:"config"`
}

type AgentConfig struct {
	MaxTokens        int               `json:"maxTokens,omitempty"`
	Temperature      float64           `json:"temperature,omitempty"`
	Timeout          time.Duration     `json:"timeout,omitempty"`
	SystemPrompt     string            `json:"systemPrompt,omitempty"`
	ExtraArgs        []string          `json:"extraArgs,omitempty"`
	Env              map[string]string `json:"env,omitempty"`
	WorkingDirectory string            `json:"workingDirectory,omitempty"`
}

type AgentCapabilities struct {
	SupportsStreaming     bool `json:"supportsStreaming"`
	SupportsProgress      bool `json:"supportsProgress"`
	SupportsFileEditing   bool `json:"supportsFileEditing"`
	SupportsTestRunning   bool `json:"supportsTestRunning"`
	SupportsGitOperations bool `json:"supportsGitOperations"`
	MaxConcurrentTasks    int  `json:"maxConcurrentTasks"`
}

type AgentStatus string

const (
	AgentStatusIdle      AgentStatus = "idle"
	AgentStatusRunning   AgentStatus = "running"
	AgentStatusCompleted AgentStatus = "completed"
	AgentStatusFailed    AgentStatus = "failed"
	AgentStatusTimeout   AgentStatus = "timeout"
	AgentStatusCancelled AgentStatus = "cancelled"
)

type FileChangeType string

const (
	FileChangeAdded    FileChangeType = "added"
	FileChangeModified FileChangeType = "modified"
	FileChangeDeleted  FileChangeType = "deleted"
	FileChangeRenamed  FileChangeType = "renamed"
)

type FileChange struct {
	Path      string         `json:"path"`
	Type      FileChangeType `json:"type"`
	OldPath   string         `json:"oldPath,omitempty"`
	Additions int            `json:"additions"`
	Deletions int            `json:"deletions"`
}

type TestResults struct {
	Total    int           `json:"total"`
	Passed   int           `json:"passed"`
	Failed   int           `json:"failed"`
	Skipped  int           `json:"skipped"`
	Duration time.Duration `json:"duration"`
	Failures []TestFailure `json:"failures,omitempty"`
}

type TestFailure struct {
	TestName string `json:"testName"`
	Message  string `json:"message"`
	File     string `json:"file"`
	Line     int    `json:"line"`
}

type LintResults struct {
	Total    int         `json:"total"`
	Errors   int         `json:"errors"`
	Warnings int         `json:"warnings"`
	Issues   []LintIssue `json:"issues,omitempty"`
}

type LintIssue struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Message  string `json:"message"`
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
}

type AgentResult struct {
	Status       AgentStatus  `json:"status"`
	CommitSHA    string       `json:"commitSha"`
	FilesChanged []FileChange `json:"filesChanged"`
	TestResults  *TestResults `json:"testResults,omitempty"`
	LintResults  *LintResults `json:"lintResults,omitempty"`
	Score        float64      `json:"score"`
	Message      string       `json:"message,omitempty"`
	Error        string       `json:"error,omitempty"`
}

type ProgressStage string

const (
	ProgressStageInitializing ProgressStage = "initializing"
	ProgressStageReading      ProgressStage = "reading"
	ProgressStagePlanning     ProgressStage = "planning"
	ProgressStageWriting      ProgressStage = "writing"
	ProgressStageTesting      ProgressStage = "testing"
	ProgressStageLinting      ProgressStage = "linting"
	ProgressStageCommitting   ProgressStage = "committing"
	ProgressStageComplete     ProgressStage = "complete"
)

type Progress struct {
	Stage    ProgressStage `json:"stage"`
	Progress int           `json:"progress"`
	Message  string        `json:"message"`
}

type InitializeParams struct {
	WorktreePath string `json:"worktreePath"`
	Task         string `json:"task"`
	TaskID       string `json:"taskId,omitempty"`
	Branch       string `json:"branch,omitempty"`
	BaseCommit   string `json:"baseCommit,omitempty"`
}

type InitializeResult struct {
	Capabilities AgentCapabilities `json:"capabilities"`
	AgentID      AgentID           `json:"agentId"`
}

type ExecuteParams struct {
	Task    string `json:"task"`
	TaskID  string `json:"taskId,omitempty"`
	Timeout int    `json:"timeout,omitempty"`
	Context string `json:"context,omitempty"`
}

type ExecuteResult struct {
	Status AgentStatus  `json:"status"`
	Result *AgentResult `json:"result,omitempty"`
	Error  string       `json:"error,omitempty"`
}

type ProgressParams struct {
	Progress Progress `json:"progress"`
}

type ShutdownParams struct{}

type ShutdownResult struct{}
