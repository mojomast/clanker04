package store

import (
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaFS embed.FS

type RunStatus string

const (
	StatusCreated   RunStatus = "created"
	StatusRunning   RunStatus = "running"
	StatusCompleted RunStatus = "completed"
	StatusFailed    RunStatus = "failed"
)

type AgentRunStatus string

const (
	AgentStatusPending   AgentRunStatus = "pending"
	AgentStatusRunning   AgentRunStatus = "running"
	AgentStatusCompleted AgentRunStatus = "completed"
	AgentStatusFailed    AgentRunStatus = "failed"
)

type Run struct {
	ID               string
	TaskID           string
	Status           RunStatus
	Parallelism      int
	CreatedAt        time.Time
	CompletedAt      *time.Time
	SelectedResultID *string
	TotalCostUSD     float64
}

type AgentRun struct {
	ID           string
	RunID        string
	AgentID      string
	WorktreePath string
	Branch       string
	Status       AgentRunStatus
	TokensUsed   int64
	CostUSD      float64
}

type Result struct {
	ID           string
	AgentRunID   string
	FilesChanged string
	TestResults  string
	LintResults  string
	Score        float64
	CommitSHA    string
}

type Agent struct {
	ID       string
	Name     string
	Provider string
	ModelID  string
	Config   string
	IsActive bool
}

type Store struct {
	db *sql.DB
}

func NewStore(dbPath string) (*Store, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	store := &Store{db: db}
	if err := store.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return store, nil
}

func DefaultDBPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".parallelforge", "data.db")
}

func (s *Store) initSchema() error {
	schema, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		return fmt.Errorf("failed to read schema: %w", err)
	}

	_, err = s.db.Exec(string(schema))
	return err
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) CreateRun(run *Run) error {
	var completedAt interface{}
	if run.CompletedAt != nil {
		completedAt = run.CompletedAt.Unix()
	}

	_, err := s.db.Exec(`
		INSERT INTO runs (id, task_id, status, parallelism, created_at, completed_at, selected_result_id, total_cost_usd)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		run.ID, run.TaskID, string(run.Status), run.Parallelism,
		run.CreatedAt.Unix(), completedAt, run.SelectedResultID, run.TotalCostUSD)

	return err
}

func (s *Store) GetRun(id string) (*Run, error) {
	run := &Run{}
	var createdAt int64
	var completedAt sql.NullInt64
	var selectedResultID sql.NullString

	err := s.db.QueryRow(`
		SELECT id, task_id, status, parallelism, created_at, completed_at, selected_result_id, total_cost_usd
		FROM runs WHERE id = ?`, id).Scan(
		&run.ID, &run.TaskID, &run.Status, &run.Parallelism,
		&createdAt, &completedAt, &selectedResultID, &run.TotalCostUSD)

	if err != nil {
		return nil, err
	}

	run.CreatedAt = time.Unix(createdAt, 0)
	if completedAt.Valid {
		t := time.Unix(completedAt.Int64, 0)
		run.CompletedAt = &t
	}
	if selectedResultID.Valid {
		run.SelectedResultID = &selectedResultID.String
	}

	return run, nil
}

func (s *Store) UpdateRunStatus(id string, status RunStatus) error {
	var completedAt interface{}
	if status == StatusCompleted || status == StatusFailed {
		completedAt = time.Now().Unix()
	}

	_, err := s.db.Exec(`
		UPDATE runs SET status = ?, completed_at = ? WHERE id = ?`,
		string(status), completedAt, id)

	return err
}

func (s *Store) SetSelectedResult(runID string, resultID string) error {
	_, err := s.db.Exec(`
		UPDATE runs SET selected_result_id = ? WHERE id = ?`,
		resultID, runID)

	return err
}

func (s *Store) UpdateRunCost(runID string, costUSD float64) error {
	_, err := s.db.Exec(`
		UPDATE runs SET total_cost_usd = total_cost_usd + ? WHERE id = ?`,
		costUSD, runID)

	return err
}

func (s *Store) ListRuns(limit int) ([]*Run, error) {
	rows, err := s.db.Query(`
		SELECT id, task_id, status, parallelism, created_at, completed_at, selected_result_id, total_cost_usd
		FROM runs ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var runs []*Run
	for rows.Next() {
		run := &Run{}
		var createdAt int64
		var completedAt sql.NullInt64
		var selectedResultID sql.NullString

		err := rows.Scan(
			&run.ID, &run.TaskID, &run.Status, &run.Parallelism,
			&createdAt, &completedAt, &selectedResultID, &run.TotalCostUSD)
		if err != nil {
			return nil, err
		}

		run.CreatedAt = time.Unix(createdAt, 0)
		if completedAt.Valid {
			t := time.Unix(completedAt.Int64, 0)
			run.CompletedAt = &t
		}
		if selectedResultID.Valid {
			run.SelectedResultID = &selectedResultID.String
		}

		runs = append(runs, run)
	}

	return runs, nil
}

func (s *Store) CreateAgentRun(ar *AgentRun) error {
	_, err := s.db.Exec(`
		INSERT INTO agent_runs (id, run_id, agent_id, worktree_path, branch, status, tokens_used, cost_usd)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		ar.ID, ar.RunID, ar.AgentID, ar.WorktreePath, ar.Branch,
		string(ar.Status), ar.TokensUsed, ar.CostUSD)

	return err
}

func (s *Store) GetAgentRun(id string) (*AgentRun, error) {
	ar := &AgentRun{}
	var status string

	err := s.db.QueryRow(`
		SELECT id, run_id, agent_id, worktree_path, branch, status, tokens_used, cost_usd
		FROM agent_runs WHERE id = ?`, id).Scan(
		&ar.ID, &ar.RunID, &ar.AgentID, &ar.WorktreePath, &ar.Branch,
		&status, &ar.TokensUsed, &ar.CostUSD)

	if err != nil {
		return nil, err
	}

	ar.Status = AgentRunStatus(status)
	return ar, nil
}

func (s *Store) UpdateAgentRunStatus(id string, status AgentRunStatus) error {
	_, err := s.db.Exec(`
		UPDATE agent_runs SET status = ? WHERE id = ?`,
		string(status), id)

	return err
}

func (s *Store) UpdateAgentRunStats(id string, tokensUsed int64, costUSD float64) error {
	_, err := s.db.Exec(`
		UPDATE agent_runs SET tokens_used = ?, cost_usd = ? WHERE id = ?`,
		tokensUsed, costUSD, id)

	return err
}

func (s *Store) ListAgentRunsByRun(runID string) ([]*AgentRun, error) {
	rows, err := s.db.Query(`
		SELECT id, run_id, agent_id, worktree_path, branch, status, tokens_used, cost_usd
		FROM agent_runs WHERE run_id = ?`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var agentRuns []*AgentRun
	for rows.Next() {
		ar := &AgentRun{}
		var status string

		err := rows.Scan(
			&ar.ID, &ar.RunID, &ar.AgentID, &ar.WorktreePath, &ar.Branch,
			&status, &ar.TokensUsed, &ar.CostUSD)
		if err != nil {
			return nil, err
		}

		ar.Status = AgentRunStatus(status)
		agentRuns = append(agentRuns, ar)
	}

	return agentRuns, nil
}

func (s *Store) CreateResult(r *Result) error {
	_, err := s.db.Exec(`
		INSERT INTO results (id, agent_run_id, files_changed, test_results, lint_results, score, commit_sha)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.AgentRunID, r.FilesChanged, r.TestResults, r.LintResults, r.Score, r.CommitSHA)

	return err
}

func (s *Store) GetResult(id string) (*Result, error) {
	r := &Result{}
	err := s.db.QueryRow(`
		SELECT id, agent_run_id, files_changed, test_results, lint_results, score, commit_sha
		FROM results WHERE id = ?`, id).Scan(
		&r.ID, &r.AgentRunID, &r.FilesChanged, &r.TestResults,
		&r.LintResults, &r.Score, &r.CommitSHA)

	if err != nil {
		return nil, err
	}

	return r, nil
}

func (s *Store) ListResultsByAgentRun(agentRunID string) ([]*Result, error) {
	rows, err := s.db.Query(`
		SELECT id, agent_run_id, files_changed, test_results, lint_results, score, commit_sha
		FROM results WHERE agent_run_id = ?`, agentRunID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*Result
	for rows.Next() {
		r := &Result{}
		err := rows.Scan(
			&r.ID, &r.AgentRunID, &r.FilesChanged, &r.TestResults,
			&r.LintResults, &r.Score, &r.CommitSHA)
		if err != nil {
			return nil, err
		}
		results = append(results, r)
	}

	return results, nil
}

func (s *Store) CreateAgent(a *Agent) error {
	activeInt := 0
	if a.IsActive {
		activeInt = 1
	}

	_, err := s.db.Exec(`
		INSERT INTO agents (id, name, provider, model_id, config, is_active)
		VALUES (?, ?, ?, ?, ?, ?)`,
		a.ID, a.Name, a.Provider, a.ModelID, a.Config, activeInt)

	return err
}

func (s *Store) GetAgent(id string) (*Agent, error) {
	a := &Agent{}
	var isActive int

	err := s.db.QueryRow(`
		SELECT id, name, provider, model_id, config, is_active
		FROM agents WHERE id = ?`, id).Scan(
		&a.ID, &a.Name, &a.Provider, &a.ModelID, &a.Config, &isActive)

	if err != nil {
		return nil, err
	}

	a.IsActive = isActive == 1
	return a, nil
}

func (s *Store) ListActiveAgents() ([]*Agent, error) {
	rows, err := s.db.Query(`
		SELECT id, name, provider, model_id, config, is_active
		FROM agents WHERE is_active = 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var agents []*Agent
	for rows.Next() {
		a := &Agent{}
		var isActive int

		err := rows.Scan(
			&a.ID, &a.Name, &a.Provider, &a.ModelID, &a.Config, &isActive)
		if err != nil {
			return nil, err
		}

		a.IsActive = isActive == 1
		agents = append(agents, a)
	}

	return agents, nil
}

func (s *Store) UpdateAgentActive(id string, active bool) error {
	activeInt := 0
	if active {
		activeInt = 1
	}

	_, err := s.db.Exec(`
		UPDATE agents SET is_active = ? WHERE id = ?`,
		activeInt, id)

	return err
}

func (s *Store) DeleteAgent(id string) error {
	_, err := s.db.Exec(`DELETE FROM agents WHERE id = ?`, id)
	return err
}
