# Architecture

## System Overview

ParallelForge is a Git worktree agent orchestrator that runs multiple AI coding agents in parallel on isolated worktrees, evaluates their solutions, and merges the best one.

```
┌─────────────────────────────────────────────────────────────────────┐
│                           CLI Layer                                  │
│                    (cmd/pforge/main.go)                              │
└─────────────────────────┬───────────────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────────────────┐
│                        Orchestrator                                  │
│              (internal/orchestrator/)                                │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐                 │
│  │   State     │  │   Run       │  │  Workflow   │                 │
│  │   Machine   │  │   Manager   │  │  Coordinator│                 │
│  └─────────────┘  └─────────────┘  └─────────────┘                 │
└──────────┬──────────────────┬──────────────────┬───────────────────┘
           │                  │                  │
           ▼                  ▼                  ▼
┌──────────────────┐ ┌──────────────────┐ ┌──────────────────┐
│ Worktree Service │ │   Agent Runner   │ │ Evaluation Svc   │
│  (internal/git)  │ │ (internal/agent) │ │  (internal/eval) │
│                  │ │                  │ │                  │
│ • Create/Remove  │ │ • Spawn agents   │ │ • Run tests      │
│ • Branch mgmt    │ │ • Collect output │ │ • Run linters    │
│ • Commit ops     │ │ • Track progress │ │ • Compute scores │
└────────┬─────────┘ └────────┬─────────┘ └────────┬─────────┘
         │                    │                    │
         └────────────────────┴────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────────┐
│                          Store                                       │
│                    (internal/store/)                                 │
│              SQLite database for persistence                         │
└─────────────────────────────────────────────────────────────────────┘
```

## Components

### CLI Layer (`cmd/pforge/`)

User interaction entry point. Commands include:

- `run` - Start a new parallel agent run
- `status` - View run status and results
- `merge` - Merge selected solution
- `agents` - Manage agent configurations

### Orchestrator (`internal/orchestrator/`)

Central coordination component. Responsibilities:

**State Machine:**
```
Created → Running → Evaluating → Completed
                ↓           ↓
              Failed      Failed
```

**Run Manager:**
- Creates and tracks runs
- Coordinates agent execution
- Manages run lifecycle

**Workflow Coordinator:**
- Executes predefined phases
- Handles errors and retries
- Collects results

### Worktree Service (`internal/git/`)

Git worktree management:

- **CreateWorktree**: Creates isolated worktree for each agent
- **RemoveWorktree**: Cleans up after run completion
- **CreateBranch**: Creates feature branch in worktree
- **GetCommitSHA**: Retrieves commit hash for solution
- **GetChanges**: Lists files modified by agent

### Agent Runner (`internal/agent/`)

Agent execution and communication:

**Protocol (`protocol/`):**
- JSON-RPC 2.0 based communication
- Standard messages: `initialize`, `execute`, `progress`, `shutdown`
- Streaming support for real-time progress

**Agent Interface:**
```go
type Agent interface {
    Initialize(ctx context.Context, params InitializeParams) error
    Execute(ctx context.Context, task string) (*AgentResult, error)
    GetProgress() <-chan Progress
    Shutdown(ctx context.Context) error
}
```

**Agent Types:**
- `ProviderAnthropic` - Claude CLI
- `ProviderOpenAI` - GPT-4 via API
- `ProviderGoogle` - Gemini
- `ProviderCustom` - User-defined agents

### Evaluation Service (`internal/eval/`)

Solution quality assessment:

**Phases:**
1. **Test Execution**: Run test suite in worktree
2. **Lint Checks**: Run configured linters
3. **Score Computation**: Weighted scoring

**Scoring Formula:**
```
score = (test_pass_rate * test_weight) +
        (lint_clean_rate * lint_weight) +
        (code_quality * quality_weight)
```

### Merge Engine (`internal/git/`)

Apply selected solution:

- Validates clean merge
- Handles conflicts (manual resolution mode)
- Updates run status

### Store (`internal/store/`)

SQLite-based persistence:

**Tables:**
- `runs` - Parallel run metadata
- `agent_runs` - Individual agent execution records
- `results` - Evaluation results
- `agents` - Configured agent definitions

## Data Flow

### Run Execution Flow

```
1. User runs: pforge run "task description"
                    │
2. CLI parses command, creates Run record
                    │
3. Orchestrator creates N worktrees
   ├── worktree-1/ (branch: pforge/run-123/agent-1)
   ├── worktree-2/ (branch: pforge/run-123/agent-2)
   └── worktree-3/ (branch: pforge/run-123/agent-3)
                    │
4. Agent Runner spawns agents in parallel
   Each agent:
   ├── Receives task via JSON-RPC
   ├── Works in isolated worktree
   ├── Commits changes
   └── Reports completion
                    │
5. Evaluation Service runs on each worktree
   ├── Run tests
   ├── Run linters
   └── Compute score
                    │
6. Orchestrator selects best result
                    │
7. User runs: pforge merge <run-id>
                    │
8. Merge Engine applies solution
   ├── Cherry-pick or merge
   └── Clean up worktrees
```

### Progress Tracking

Agents report progress via notifications:

```json
{
  "jsonrpc": "2.0",
  "method": "progress",
  "params": {
    "stage": "writing",
    "progress": 60,
    "message": "Implementing retry logic"
  }
}
```

## Directory Structure

```
~/.parallelforge/
├── config.yaml          # User configuration
├── data.db              # SQLite database
└── worktrees/
    └── <repo-name>/
        ├── run-123-agent-1/
        ├── run-123-agent-2/
        └── run-123-agent-3/
```

## Error Handling

- Agent timeout: Configurable per-run, default 30m
- Agent failure: Run continues with remaining agents
- Evaluation failure: Agent score set to 0
- Merge conflict: Prompts for manual resolution

## Concurrency Model

- Each agent runs in separate goroutine
- Worktree operations are sequential per worktree
- Database operations use connection pooling
- Progress updates use buffered channels
