package orchestrator

import (
	"time"

	"github.com/mojomast/clanker04/internal/agent/protocol"
	"github.com/mojomast/clanker04/internal/store"
)

type RunStatus string

const (
	StatusPending    RunStatus = "pending"
	StatusSpawning   RunStatus = "spawning"
	StatusRunning    RunStatus = "running"
	StatusEvaluating RunStatus = "evaluating"
	StatusCompleted  RunStatus = "completed"
	StatusFailed     RunStatus = "failed"
	StatusCancelled  RunStatus = "cancelled"
)

type AgentRunStatus string

const (
	AgentStatusPending   AgentRunStatus = "pending"
	AgentStatusRunning   AgentRunStatus = "running"
	AgentStatusCompleted AgentRunStatus = "completed"
	AgentStatusFailed    AgentRunStatus = "failed"
)

type Run struct {
	ID          string
	Prompt      string
	Status      RunStatus
	Parallelism int
	BaseBranch  string
	AgentRuns   []*AgentRun
	CreatedAt   time.Time
	CompletedAt *time.Time
	WinnerID    string
	TotalCost   float64
}

type AgentRun struct {
	ID           string
	RunID        string
	AgentName    string
	WorktreePath string
	Branch       string
	Status       AgentRunStatus
	Progress     int
	Message      string
	Result       *AgentResult
}

type AgentResult struct {
	CommitSHA    string
	FilesChanged []protocol.FileChange
	TestResults  *protocol.TestResults
	LintResults  *protocol.LintResults
	Score        float64
	Message      string
}

type RunOptions struct {
	Parallelism int
	BaseBranch  string
	Timeout     time.Duration
	Agents      []string
}

type RunStatusInfo struct {
	Run           *Run
	AgentStatuses []*AgentStatus
	Progress      float64
	Stage         string
}

type AgentStatus struct {
	AgentName string
	Status    AgentRunStatus
	Progress  int
	Message   string
}

func runStatusFromStore(s store.RunStatus) RunStatus {
	switch s {
	case store.StatusCreated:
		return StatusPending
	case store.StatusRunning:
		return StatusRunning
	case store.StatusCompleted:
		return StatusCompleted
	case store.StatusFailed:
		return StatusFailed
	default:
		return StatusPending
	}
}

func runStatusToStore(s RunStatus) store.RunStatus {
	switch s {
	case StatusPending, StatusSpawning:
		return store.StatusCreated
	case StatusRunning, StatusEvaluating:
		return store.StatusRunning
	case StatusCompleted:
		return store.StatusCompleted
	case StatusFailed, StatusCancelled:
		return store.StatusFailed
	default:
		return store.StatusCreated
	}
}

func agentRunStatusFromStore(s store.AgentRunStatus) AgentRunStatus {
	switch s {
	case store.AgentStatusPending:
		return AgentStatusPending
	case store.AgentStatusRunning:
		return AgentStatusRunning
	case store.AgentStatusCompleted:
		return AgentStatusCompleted
	case store.AgentStatusFailed:
		return AgentStatusFailed
	default:
		return AgentStatusPending
	}
}

func agentRunStatusToStore(s AgentRunStatus) store.AgentRunStatus {
	switch s {
	case AgentStatusPending:
		return store.AgentStatusPending
	case AgentStatusRunning:
		return store.AgentStatusRunning
	case AgentStatusCompleted:
		return store.AgentStatusCompleted
	case AgentStatusFailed:
		return store.AgentStatusFailed
	default:
		return store.AgentStatusPending
	}
}
