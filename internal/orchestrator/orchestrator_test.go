package orchestrator

import (
	"context"
	"testing"
	"time"

	"github.com/mojomast/clanker04/internal/agent/protocol"
	"github.com/mojomast/clanker04/internal/agent/runner"
	"github.com/mojomast/clanker04/internal/config"
	"github.com/mojomast/clanker04/internal/store"
)

type mockAgent struct {
	id         protocol.AgentID
	name       string
	initErr    error
	execResult *protocol.ExecuteResult
	execErr    error
}

func (m *mockAgent) ID() protocol.AgentID {
	return m.id
}

func (m *mockAgent) Name() string {
	return m.name
}

func (m *mockAgent) Provider() protocol.Provider {
	return protocol.ProviderCustom
}

func (m *mockAgent) Model() string {
	return "mock-model"
}

func (m *mockAgent) Capabilities() protocol.AgentCapabilities {
	return protocol.AgentCapabilities{}
}

func (m *mockAgent) Initialize(ctx context.Context, params *protocol.InitializeParams) (*protocol.InitializeResult, error) {
	if m.initErr != nil {
		return nil, m.initErr
	}
	return &protocol.InitializeResult{AgentID: m.id}, nil
}

func (m *mockAgent) Execute(ctx context.Context, params *protocol.ExecuteParams) (*protocol.ExecuteResult, error) {
	if m.execErr != nil {
		return nil, m.execErr
	}
	if m.execResult != nil {
		return m.execResult, nil
	}
	return &protocol.ExecuteResult{
		Status: protocol.AgentStatusCompleted,
		Result: &protocol.AgentResult{
			Status:    protocol.AgentStatusCompleted,
			CommitSHA: "abc123",
			Score:     0.8,
		},
	}, nil
}

func (m *mockAgent) Shutdown(ctx context.Context) error {
	return nil
}

func TestRunStatusConstants(t *testing.T) {
	tests := []struct {
		status   RunStatus
		expected string
	}{
		{StatusPending, "pending"},
		{StatusSpawning, "spawning"},
		{StatusRunning, "running"},
		{StatusEvaluating, "evaluating"},
		{StatusCompleted, "completed"},
		{StatusFailed, "failed"},
		{StatusCancelled, "cancelled"},
	}

	for _, tt := range tests {
		if string(tt.status) != tt.expected {
			t.Errorf("expected %s, got %s", tt.expected, tt.status)
		}
	}
}

func TestAgentRunStatusConstants(t *testing.T) {
	tests := []struct {
		status   AgentRunStatus
		expected string
	}{
		{AgentStatusPending, "pending"},
		{AgentStatusRunning, "running"},
		{AgentStatusCompleted, "completed"},
		{AgentStatusFailed, "failed"},
	}

	for _, tt := range tests {
		if string(tt.status) != tt.expected {
			t.Errorf("expected %s, got %s", tt.expected, tt.status)
		}
	}
}

func TestRunStatusConversion(t *testing.T) {
	tests := []struct {
		store    store.RunStatus
		expected RunStatus
	}{
		{store.StatusCreated, StatusPending},
		{store.StatusRunning, StatusRunning},
		{store.StatusCompleted, StatusCompleted},
		{store.StatusFailed, StatusFailed},
	}

	for _, tt := range tests {
		result := runStatusFromStore(tt.store)
		if result != tt.expected {
			t.Errorf("runStatusFromStore(%s) = %s, expected %s", tt.store, result, tt.expected)
		}
	}
}

func TestAgentRunStatusConversion(t *testing.T) {
	tests := []struct {
		store    store.AgentRunStatus
		expected AgentRunStatus
	}{
		{store.AgentStatusPending, AgentStatusPending},
		{store.AgentStatusRunning, AgentStatusRunning},
		{store.AgentStatusCompleted, AgentStatusCompleted},
		{store.AgentStatusFailed, AgentStatusFailed},
	}

	for _, tt := range tests {
		result := agentRunStatusFromStore(tt.store)
		if result != tt.expected {
			t.Errorf("agentRunStatusFromStore(%s) = %s, expected %s", tt.store, result, tt.expected)
		}
	}
}

func TestNewOrchestrator(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := tmpDir + "/test.db"

	s, err := store.NewStore(dbPath)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	defer s.Close()

	cfg := &OrchestratorConfig{
		Store:      s,
		ProjectDir: tmpDir,
		Config:     config.DefaultConfig(),
	}

	_, err = NewOrchestrator(*cfg)
	if err == nil {
		t.Error("expected error for non-git directory")
	}
}

func TestRunOptions(t *testing.T) {
	opts := RunOptions{
		Parallelism: 3,
		BaseBranch:  "main",
		Timeout:     30 * time.Minute,
		Agents:      []string{"agent1", "agent2", "agent3"},
	}

	if opts.Parallelism != 3 {
		t.Errorf("expected Parallelism 3, got %d", opts.Parallelism)
	}
	if opts.BaseBranch != "main" {
		t.Errorf("expected BaseBranch main, got %s", opts.BaseBranch)
	}
	if len(opts.Agents) != 3 {
		t.Errorf("expected 3 agents, got %d", len(opts.Agents))
	}
}

func TestFromStoreRun(t *testing.T) {
	now := time.Now()
	sr := &store.Run{
		ID:          "test-run",
		TaskID:      "test prompt",
		Status:      store.StatusRunning,
		Parallelism: 2,
		CreatedAt:   now,
	}

	agentRuns := []*store.AgentRun{
		{ID: "agent1", RunID: "test-run", AgentID: "claude", Status: store.AgentStatusRunning},
		{ID: "agent2", RunID: "test-run", AgentID: "gpt4", Status: store.AgentStatusPending},
	}

	results := []*store.Result{
		{ID: "result1", AgentRunID: "agent1", Score: 0.9},
		nil,
	}

	run := fromStoreRun(sr, agentRuns, results)

	if run.ID != "test-run" {
		t.Errorf("expected ID test-run, got %s", run.ID)
	}
	if run.Prompt != "test prompt" {
		t.Errorf("expected Prompt 'test prompt', got %s", run.Prompt)
	}
	if run.Status != StatusRunning {
		t.Errorf("expected Status %s, got %s", StatusRunning, run.Status)
	}
	if len(run.AgentRuns) != 2 {
		t.Errorf("expected 2 AgentRuns, got %d", len(run.AgentRuns))
	}
	if run.AgentRuns[0].AgentName != "claude" {
		t.Errorf("expected AgentName claude, got %s", run.AgentRuns[0].AgentName)
	}
	if run.AgentRuns[0].Result == nil {
		t.Error("expected Result for agent1")
	}
	if run.AgentRuns[0].Result.Score != 0.9 {
		t.Errorf("expected Score 0.9, got %f", run.AgentRuns[0].Result.Score)
	}
}

func TestGenerateRunID(t *testing.T) {
	id1 := generateRunID()
	id2 := generateRunID()

	if len(id1) != 8 {
		t.Errorf("expected ID length 8, got %d", len(id1))
	}
	if id1 == id2 {
		t.Error("expected different IDs")
	}
}

func TestRunStatusInfo(t *testing.T) {
	now := time.Now()
	run := &Run{
		ID:        "test",
		Prompt:    "test prompt",
		Status:    StatusRunning,
		CreatedAt: now,
	}

	statusInfo := &RunStatusInfo{
		Run:      run,
		Progress: 50.0,
		Stage:    "running",
	}

	if statusInfo.Run.ID != "test" {
		t.Errorf("expected Run.ID test, got %s", statusInfo.Run.ID)
	}
	if statusInfo.Progress != 50.0 {
		t.Errorf("expected Progress 50.0, got %f", statusInfo.Progress)
	}
}

func TestAgentFactory(t *testing.T) {
	factory := func(name string, cfg config.AgentDefinition) (runner.Agent, error) {
		return &mockAgent{id: protocol.AgentID(name), name: name}, nil
	}

	agent, err := factory("test-agent", config.AgentDefinition{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if agent.Name() != "test-agent" {
		t.Errorf("expected name test-agent, got %s", agent.Name())
	}
}
