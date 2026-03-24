package store

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewStore(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "parallelforge-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	dbPath := filepath.Join(tmpDir, "test.db")
	store, err := NewStore(dbPath)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	defer store.Close()

	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Error("database file was not created")
	}
}

func TestRunCRUD(t *testing.T) {
	store, cleanup := testStore(t)
	defer cleanup()

	run := &Run{
		ID:          "test-run-1",
		TaskID:      "task-123",
		Status:      StatusCreated,
		Parallelism: 3,
		CreatedAt:   time.Now(),
	}

	if err := store.CreateRun(run); err != nil {
		t.Fatalf("failed to create run: %v", err)
	}

	got, err := store.GetRun("test-run-1")
	if err != nil {
		t.Fatalf("failed to get run: %v", err)
	}

	if got.ID != run.ID {
		t.Errorf("expected ID %s, got %s", run.ID, got.ID)
	}
	if got.TaskID != run.TaskID {
		t.Errorf("expected TaskID %s, got %s", run.TaskID, got.TaskID)
	}
	if got.Status != run.Status {
		t.Errorf("expected Status %s, got %s", run.Status, got.Status)
	}

	if err := store.UpdateRunStatus("test-run-1", StatusRunning); err != nil {
		t.Fatalf("failed to update run status: %v", err)
	}

	got, _ = store.GetRun("test-run-1")
	if got.Status != StatusRunning {
		t.Errorf("expected Status %s, got %s", StatusRunning, got.Status)
	}

	if err := store.SetSelectedResult("test-run-1", "result-1"); err != nil {
		t.Fatalf("failed to set selected result: %v", err)
	}

	got, _ = store.GetRun("test-run-1")
	if got.SelectedResultID == nil || *got.SelectedResultID != "result-1" {
		t.Errorf("expected SelectedResultID result-1, got %v", got.SelectedResultID)
	}
}

func TestAgentRunCRUD(t *testing.T) {
	store, cleanup := testStore(t)
	defer cleanup()

	run := &Run{
		ID:          "test-run-2",
		TaskID:      "task-456",
		Status:      StatusCreated,
		Parallelism: 3,
		CreatedAt:   time.Now(),
	}
	store.CreateRun(run)

	agentRun := &AgentRun{
		ID:           "agent-run-1",
		RunID:        "test-run-2",
		AgentID:      "agent-1",
		WorktreePath: "/tmp/worktree",
		Branch:       "feature-branch",
		Status:       AgentStatusPending,
	}

	if err := store.CreateAgentRun(agentRun); err != nil {
		t.Fatalf("failed to create agent run: %v", err)
	}

	got, err := store.GetAgentRun("agent-run-1")
	if err != nil {
		t.Fatalf("failed to get agent run: %v", err)
	}

	if got.AgentID != agentRun.AgentID {
		t.Errorf("expected AgentID %s, got %s", agentRun.AgentID, got.AgentID)
	}

	if err := store.UpdateAgentRunStatus("agent-run-1", AgentStatusRunning); err != nil {
		t.Fatalf("failed to update agent run status: %v", err)
	}

	if err := store.UpdateAgentRunStats("agent-run-1", 1000, 0.05); err != nil {
		t.Fatalf("failed to update agent run stats: %v", err)
	}

	got, _ = store.GetAgentRun("agent-run-1")
	if got.TokensUsed != 1000 {
		t.Errorf("expected TokensUsed 1000, got %d", got.TokensUsed)
	}
	if got.CostUSD != 0.05 {
		t.Errorf("expected CostUSD 0.05, got %f", got.CostUSD)
	}
}

func TestResultCRUD(t *testing.T) {
	store, cleanup := testStore(t)
	defer cleanup()

	setupRunAndAgentRun(store)

	result := &Result{
		ID:           "result-1",
		AgentRunID:   "agent-run-2",
		FilesChanged: `["file1.go", "file2.go"]`,
		TestResults:  `{"passed": 10, "failed": 0}`,
		LintResults:  `{"errors": 0, "warnings": 2}`,
		Score:        0.95,
		CommitSHA:    "abc123",
	}

	if err := store.CreateResult(result); err != nil {
		t.Fatalf("failed to create result: %v", err)
	}

	got, err := store.GetResult("result-1")
	if err != nil {
		t.Fatalf("failed to get result: %v", err)
	}

	if got.Score != result.Score {
		t.Errorf("expected Score %f, got %f", result.Score, got.Score)
	}
	if got.CommitSHA != result.CommitSHA {
		t.Errorf("expected CommitSHA %s, got %s", result.CommitSHA, got.CommitSHA)
	}
}

func TestAgentCRUD(t *testing.T) {
	store, cleanup := testStore(t)
	defer cleanup()

	agent := &Agent{
		ID:       "agent-1",
		Name:     "Claude",
		Provider: "anthropic",
		ModelID:  "claude-3-opus",
		Config:   `{"max_tokens": 4096}`,
		IsActive: true,
	}

	if err := store.CreateAgent(agent); err != nil {
		t.Fatalf("failed to create agent: %v", err)
	}

	got, err := store.GetAgent("agent-1")
	if err != nil {
		t.Fatalf("failed to get agent: %v", err)
	}

	if got.Name != agent.Name {
		t.Errorf("expected Name %s, got %s", agent.Name, got.Name)
	}
	if !got.IsActive {
		t.Error("expected IsActive to be true")
	}

	if err := store.UpdateAgentActive("agent-1", false); err != nil {
		t.Fatalf("failed to update agent active: %v", err)
	}

	got, _ = store.GetAgent("agent-1")
	if got.IsActive {
		t.Error("expected IsActive to be false")
	}

	agent2 := &Agent{
		ID:       "agent-2",
		Name:     "GPT-4",
		Provider: "openai",
		ModelID:  "gpt-4",
		Config:   `{"max_tokens": 8192}`,
		IsActive: true,
	}
	store.CreateAgent(agent2)

	active, err := store.ListActiveAgents()
	if err != nil {
		t.Fatalf("failed to list active agents: %v", err)
	}
	if len(active) != 1 {
		t.Errorf("expected 1 active agent, got %d", len(active))
	}

	if err := store.DeleteAgent("agent-1"); err != nil {
		t.Fatalf("failed to delete agent: %v", err)
	}

	_, err = store.GetAgent("agent-1")
	if err == nil {
		t.Error("expected error getting deleted agent")
	}
}

func TestListRuns(t *testing.T) {
	store, cleanup := testStore(t)
	defer cleanup()

	for i := 0; i < 5; i++ {
		run := &Run{
			ID:          fmt.Sprintf("run-%d", i),
			TaskID:      fmt.Sprintf("task-%d", i),
			Status:      StatusCreated,
			Parallelism: 3,
			CreatedAt:   time.Now().Add(time.Duration(i) * time.Second),
		}
		store.CreateRun(run)
	}

	runs, err := store.ListRuns(3)
	if err != nil {
		t.Fatalf("failed to list runs: %v", err)
	}

	if len(runs) != 3 {
		t.Errorf("expected 3 runs, got %d", len(runs))
	}

	if runs[0].ID != "run-4" {
		t.Errorf("expected first run to be run-4 (most recent), got %s", runs[0].ID)
	}
}

func TestListAgentRunsByRun(t *testing.T) {
	store, cleanup := testStore(t)
	defer cleanup()

	run := &Run{
		ID:          "test-run-3",
		TaskID:      "task-789",
		Status:      StatusCreated,
		Parallelism: 3,
		CreatedAt:   time.Now(),
	}
	store.CreateRun(run)

	for i := 0; i < 3; i++ {
		agentRun := &AgentRun{
			ID:           fmt.Sprintf("agent-run-%d", i),
			RunID:        "test-run-3",
			AgentID:      fmt.Sprintf("agent-%d", i),
			WorktreePath: fmt.Sprintf("/tmp/worktree-%d", i),
			Branch:       fmt.Sprintf("branch-%d", i),
			Status:       AgentStatusPending,
		}
		store.CreateAgentRun(agentRun)
	}

	agentRuns, err := store.ListAgentRunsByRun("test-run-3")
	if err != nil {
		t.Fatalf("failed to list agent runs: %v", err)
	}

	if len(agentRuns) != 3 {
		t.Errorf("expected 3 agent runs, got %d", len(agentRuns))
	}
}

func testStore(t *testing.T) (*Store, func()) {
	t.Helper()

	tmpDir, err := os.MkdirTemp("", "parallelforge-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	dbPath := filepath.Join(tmpDir, "test.db")
	store, err := NewStore(dbPath)
	if err != nil {
		os.RemoveAll(tmpDir)
		t.Fatalf("failed to create store: %v", err)
	}

	cleanup := func() {
		store.Close()
		os.RemoveAll(tmpDir)
	}

	return store, cleanup
}

func setupRunAndAgentRun(store *Store) {
	run := &Run{
		ID:          "test-run-result",
		TaskID:      "task-result",
		Status:      StatusCreated,
		Parallelism: 3,
		CreatedAt:   time.Now(),
	}
	store.CreateRun(run)

	agentRun := &AgentRun{
		ID:           "agent-run-2",
		RunID:        "test-run-result",
		AgentID:      "agent-result",
		WorktreePath: "/tmp/worktree",
		Branch:       "branch",
		Status:       AgentStatusPending,
	}
	store.CreateAgentRun(agentRun)
}
