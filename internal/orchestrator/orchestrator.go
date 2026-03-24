package orchestrator

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mojomast/clanker04/internal/agent/protocol"
	"github.com/mojomast/clanker04/internal/agent/runner"
	"github.com/mojomast/clanker04/internal/config"
	"github.com/mojomast/clanker04/internal/git"
	"github.com/mojomast/clanker04/internal/store"
	"github.com/mojomast/clanker04/internal/worktree"
)

type AgentFactory func(name string, cfg config.AgentDefinition) (runner.Agent, error)

type Orchestrator struct {
	store        *store.Store
	worktreeMgr  *worktree.Manager
	gitClient    *git.Client
	config       *config.Config
	agentFactory AgentFactory

	mu          sync.RWMutex
	runningRuns map[string]context.CancelFunc
}

type OrchestratorConfig struct {
	Store        *store.Store
	ProjectDir   string
	Config       *config.Config
	AgentFactory AgentFactory
}

func NewOrchestrator(cfg OrchestratorConfig) (*Orchestrator, error) {
	if cfg.Store == nil {
		return nil, fmt.Errorf("store is required")
	}

	gitClient, err := git.NewClient(cfg.ProjectDir)
	if err != nil {
		return nil, fmt.Errorf("failed to create git client: %w", err)
	}

	worktreeMgr, err := worktree.NewManager(cfg.ProjectDir)
	if err != nil {
		return nil, fmt.Errorf("failed to create worktree manager: %w", err)
	}

	if cfg.Config == nil {
		cfg.Config = config.DefaultConfig()
	}

	return &Orchestrator{
		store:        cfg.Store,
		worktreeMgr:  worktreeMgr,
		gitClient:    gitClient,
		config:       cfg.Config,
		agentFactory: cfg.AgentFactory,
		runningRuns:  make(map[string]context.CancelFunc),
	}, nil
}

func (o *Orchestrator) CreateRun(ctx context.Context, prompt string, opts RunOptions) (*Run, error) {
	o.mu.Lock()
	defer o.mu.Unlock()

	runID := generateRunID()

	if opts.Parallelism <= 0 {
		opts.Parallelism = 1
	}
	if opts.Parallelism > o.config.Resources.MaxParallelAgents {
		opts.Parallelism = o.config.Resources.MaxParallelAgents
	}

	if opts.BaseBranch == "" {
		branch, err := o.gitClient.CurrentBranch()
		if err != nil {
			return nil, fmt.Errorf("failed to get current branch: %w", err)
		}
		opts.BaseBranch = branch
	}

	if len(opts.Agents) == 0 {
		opts.Agents = o.config.GetEnabledAgents()
	}
	if len(opts.Agents) == 0 {
		return nil, fmt.Errorf("no agents available")
	}

	if len(opts.Agents) < opts.Parallelism {
		opts.Parallelism = len(opts.Agents)
	}

	now := time.Now()
	storeRun := &store.Run{
		ID:          runID,
		TaskID:      prompt,
		Status:      store.StatusCreated,
		Parallelism: opts.Parallelism,
		CreatedAt:   now,
	}

	if err := o.store.CreateRun(storeRun); err != nil {
		return nil, fmt.Errorf("failed to create run in store: %w", err)
	}

	agentRuns := make([]*AgentRun, opts.Parallelism)
	for i := 0; i < opts.Parallelism; i++ {
		agentName := opts.Agents[i%len(opts.Agents)]

		wtInfo, err := o.worktreeMgr.Create(runID, i)
		if err != nil {
			o.cleanupWorktrees(runID)
			o.store.UpdateRunStatus(runID, store.StatusFailed)
			return nil, fmt.Errorf("failed to create worktree for agent %d: %w", i, err)
		}

		agentRunID := generateRunID()
		storeAgentRun := &store.AgentRun{
			ID:           agentRunID,
			RunID:        runID,
			AgentID:      agentName,
			WorktreePath: wtInfo.Path,
			Branch:       wtInfo.Branch,
			Status:       store.AgentStatusPending,
		}

		if err := o.store.CreateAgentRun(storeAgentRun); err != nil {
			o.cleanupWorktrees(runID)
			o.store.UpdateRunStatus(runID, store.StatusFailed)
			return nil, fmt.Errorf("failed to create agent run: %w", err)
		}

		agentRuns[i] = &AgentRun{
			ID:           agentRunID,
			RunID:        runID,
			AgentName:    agentName,
			WorktreePath: wtInfo.Path,
			Branch:       wtInfo.Branch,
			Status:       AgentStatusPending,
		}
	}

	run := &Run{
		ID:          runID,
		Prompt:      prompt,
		Status:      StatusPending,
		Parallelism: opts.Parallelism,
		BaseBranch:  opts.BaseBranch,
		AgentRuns:   agentRuns,
		CreatedAt:   now,
	}

	return run, nil
}

func (o *Orchestrator) StartRun(ctx context.Context, runID string) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	run, err := o.store.GetRun(runID)
	if err != nil {
		return fmt.Errorf("failed to get run: %w", err)
	}

	if run.Status != store.StatusCreated {
		return fmt.Errorf("run is not in pending state: %s", run.Status)
	}

	if _, exists := o.runningRuns[runID]; exists {
		return fmt.Errorf("run is already running")
	}

	agentRuns, err := o.store.ListAgentRunsByRun(runID)
	if err != nil {
		return fmt.Errorf("failed to get agent runs: %w", err)
	}

	if err := o.store.UpdateRunStatus(runID, store.StatusRunning); err != nil {
		return fmt.Errorf("failed to update run status: %w", err)
	}

	runCtx, cancel := context.WithCancel(context.Background())
	o.runningRuns[runID] = cancel

	go o.executeRun(runCtx, runID, run.TaskID, agentRuns)

	return nil
}

func (o *Orchestrator) executeRun(ctx context.Context, runID string, prompt string, agentRuns []*store.AgentRun) {
	defer func() {
		o.mu.Lock()
		delete(o.runningRuns, runID)
		o.mu.Unlock()
	}()

	o.store.UpdateRunStatus(runID, store.StatusRunning)

	agents := make([]runner.Agent, len(agentRuns))
	for i, ar := range agentRuns {
		agentDef, ok := o.config.Agents.Definitions[ar.AgentID]
		if !ok {
			o.handleAgentFailure(ar.ID, fmt.Errorf("agent %s not found in config", ar.AgentID))
			continue
		}

		agent, err := o.createAgent(ar.AgentID, agentDef)
		if err != nil {
			o.handleAgentFailure(ar.ID, err)
			continue
		}
		agents[i] = agent
	}

	var wg sync.WaitGroup
	results := make([]*protocol.AgentResult, len(agentRuns))
	errors := make([]error, len(agentRuns))

	for i, ar := range agentRuns {
		if agents[i] == nil {
			continue
		}

		wg.Add(1)
		go func(idx int, agentRun *store.AgentRun, agent runner.Agent) {
			defer wg.Done()

			result, err := o.executeAgent(ctx, agentRun, agent, prompt)
			results[idx] = result
			errors[idx] = err
		}(i, ar, agents[i])
	}

	wg.Wait()

	allFailed := true
	for i, err := range errors {
		if err != nil {
			o.handleAgentFailure(agentRuns[i].ID, err)
		} else {
			allFailed = false
			o.handleAgentSuccess(agentRuns[i].ID, results[i])
		}
	}

	if allFailed {
		o.store.UpdateRunStatus(runID, store.StatusFailed)
		return
	}

	if err := o.evaluateResults(ctx, runID); err != nil {
		o.store.UpdateRunStatus(runID, store.StatusFailed)
		return
	}

	o.store.UpdateRunStatus(runID, store.StatusCompleted)
}

func (o *Orchestrator) executeAgent(ctx context.Context, ar *store.AgentRun, agent runner.Agent, prompt string) (*protocol.AgentResult, error) {
	o.store.UpdateAgentRunStatus(ar.ID, store.AgentStatusRunning)

	initParams := &protocol.InitializeParams{
		WorktreePath: ar.WorktreePath,
		Task:         prompt,
		Branch:       ar.Branch,
	}

	if _, err := agent.Initialize(ctx, initParams); err != nil {
		return nil, fmt.Errorf("failed to initialize agent: %w", err)
	}

	timeout := o.config.Agents.Defaults.Timeout
	execParams := &protocol.ExecuteParams{
		Task:    prompt,
		Timeout: int(timeout.Seconds()),
	}

	execCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	execResult, err := agent.Execute(execCtx, execParams)
	if err != nil {
		return nil, fmt.Errorf("agent execution failed: %w", err)
	}

	agent.Shutdown(ctx)

	if execResult.Status == protocol.AgentStatusTimeout {
		return nil, fmt.Errorf("agent execution timed out")
	}

	if execResult.Status == protocol.AgentStatusFailed {
		errMsg := execResult.Error
		if errMsg == "" {
			errMsg = "agent execution failed"
		}
		return nil, fmt.Errorf("%s", errMsg)
	}

	if execResult.Result == nil {
		return nil, fmt.Errorf("agent returned no result")
	}

	o.store.UpdateAgentRunStatus(ar.ID, store.AgentStatusCompleted)

	return execResult.Result, nil
}

func (o *Orchestrator) handleAgentFailure(agentRunID string, err error) {
	o.store.UpdateAgentRunStatus(agentRunID, store.AgentStatusFailed)
}

func (o *Orchestrator) handleAgentSuccess(agentRunID string, result *protocol.AgentResult) {
	if result != nil {
		storeResult := &store.Result{
			ID:         uuid.New().String(),
			AgentRunID: agentRunID,
			CommitSHA:  result.CommitSHA,
			Score:      result.Score,
		}
		o.store.CreateResult(storeResult)
	}
}

func (o *Orchestrator) evaluateResults(ctx context.Context, runID string) error {
	agentRuns, err := o.store.ListAgentRunsByRun(runID)
	if err != nil {
		return fmt.Errorf("failed to get agent runs: %w", err)
	}

	var bestResult *store.Result
	var bestScore float64

	for _, ar := range agentRuns {
		if ar.Status != store.AgentStatusCompleted {
			continue
		}

		results, err := o.store.ListResultsByAgentRun(ar.ID)
		if err != nil {
			continue
		}

		for _, r := range results {
			if r.Score > bestScore {
				bestScore = r.Score
				bestResult = r
			}
		}
	}

	if bestResult != nil {
		o.store.SetSelectedResult(runID, bestResult.ID)
	}

	return nil
}

func fromStoreRun(sr *store.Run, agentRuns []*store.AgentRun, results []*store.Result) *Run {
	run := &Run{
		ID:          sr.ID,
		Prompt:      sr.TaskID,
		Status:      runStatusFromStore(sr.Status),
		Parallelism: sr.Parallelism,
		CreatedAt:   sr.CreatedAt,
		CompletedAt: sr.CompletedAt,
		TotalCost:   sr.TotalCostUSD,
		AgentRuns:   make([]*AgentRun, len(agentRuns)),
	}

	for i, ar := range agentRuns {
		run.AgentRuns[i] = &AgentRun{
			ID:           ar.ID,
			RunID:        ar.RunID,
			AgentName:    ar.AgentID,
			WorktreePath: ar.WorktreePath,
			Branch:       ar.Branch,
			Status:       agentRunStatusFromStore(ar.Status),
		}

		if sr.SelectedResultID != nil && ar.ID == *sr.SelectedResultID {
			run.WinnerID = ar.ID
		}

		if i < len(results) && results[i] != nil {
			run.AgentRuns[i].Result = &AgentResult{
				CommitSHA: results[i].CommitSHA,
				Score:     results[i].Score,
			}
		}
	}

	return run
}

func (o *Orchestrator) GetStatus(ctx context.Context, runID string) (*RunStatusInfo, error) {
	o.mu.RLock()
	defer o.mu.RUnlock()

	run, err := o.store.GetRun(runID)
	if err != nil {
		return nil, fmt.Errorf("failed to get run: %w", err)
	}

	agentRuns, err := o.store.ListAgentRunsByRun(runID)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent runs: %w", err)
	}

	results := make([]*store.Result, len(agentRuns))
	for i, ar := range agentRuns {
		rs, _ := o.store.ListResultsByAgentRun(ar.ID)
		if len(rs) > 0 {
			results[i] = rs[0]
		}
	}

	orchRun := fromStoreRun(run, agentRuns, results)

	agentStatuses := make([]*AgentStatus, len(agentRuns))
	completedCount := 0

	for i, ar := range agentRuns {
		agentStatuses[i] = &AgentStatus{
			AgentName: ar.AgentID,
			Status:    agentRunStatusFromStore(ar.Status),
			Progress:  0,
		}

		if ar.Status == store.AgentStatusCompleted || ar.Status == store.AgentStatusFailed {
			completedCount++
		}
	}

	progress := 0.0
	if len(agentRuns) > 0 {
		progress = float64(completedCount) / float64(len(agentRuns)) * 100
	}

	stage := string(orchRun.Status)
	if orchRun.Status == StatusRunning && progress > 0 {
		stage = fmt.Sprintf("running (%.0f%%)", progress)
	}

	return &RunStatusInfo{
		Run:           orchRun,
		AgentStatuses: agentStatuses,
		Progress:      progress,
		Stage:         stage,
	}, nil
}

func (o *Orchestrator) ListRuns(ctx context.Context) ([]*Run, error) {
	o.mu.RLock()
	defer o.mu.RUnlock()

	runs, err := o.store.ListRuns(100)
	if err != nil {
		return nil, fmt.Errorf("failed to list runs: %w", err)
	}

	orchRuns := make([]*Run, len(runs))
	for i, r := range runs {
		agentRuns, err := o.store.ListAgentRunsByRun(r.ID)
		if err != nil {
			continue
		}

		results := make([]*store.Result, len(agentRuns))
		for j, ar := range agentRuns {
			rs, _ := o.store.ListResultsByAgentRun(ar.ID)
			if len(rs) > 0 {
				results[j] = rs[0]
			}
		}

		orchRuns[i] = fromStoreRun(r, agentRuns, results)
	}

	return orchRuns, nil
}

func (o *Orchestrator) CancelRun(ctx context.Context, runID string) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	run, err := o.store.GetRun(runID)
	if err != nil {
		return fmt.Errorf("failed to get run: %w", err)
	}

	status := runStatusFromStore(run.Status)
	if status == StatusCompleted || status == StatusFailed {
		return fmt.Errorf("run cannot be cancelled in state: %s", status)
	}

	if cancel, exists := o.runningRuns[runID]; exists {
		cancel()
		delete(o.runningRuns, runID)
	}

	agentRuns, _ := o.store.ListAgentRunsByRun(runID)
	for _, ar := range agentRuns {
		if ar.Status == store.AgentStatusRunning || ar.Status == store.AgentStatusPending {
			o.store.UpdateAgentRunStatus(ar.ID, store.AgentStatusFailed)
		}
	}

	o.store.UpdateRunStatus(runID, store.StatusFailed)

	return nil
}

func (o *Orchestrator) CleanupRun(ctx context.Context, runID string) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	if cancel, exists := o.runningRuns[runID]; exists {
		cancel()
		delete(o.runningRuns, runID)
	}

	return o.cleanupWorktrees(runID)
}

func (o *Orchestrator) Close() error {
	o.mu.Lock()
	defer o.mu.Unlock()

	for runID, cancel := range o.runningRuns {
		cancel()
		delete(o.runningRuns, runID)
	}

	return nil
}

func (o *Orchestrator) createAgent(name string, def config.AgentDefinition) (runner.Agent, error) {
	if o.agentFactory != nil {
		return o.agentFactory(name, def)
	}
	return nil, fmt.Errorf("no agent factory configured")
}

func (o *Orchestrator) cleanupWorktrees(runID string) error {
	return o.worktreeMgr.Cleanup(runID)
}

func generateRunID() string {
	return uuid.New().String()[:8]
}
