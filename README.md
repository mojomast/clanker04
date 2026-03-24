# ParallelForge

[![Go Report Card](https://goreportcard.com/badge/github.com/mojomast/clanker04)](https://goreportcard.com/report/github.com/mojomast/clanker04)
[![GoDoc](https://godoc.org/github.com/mojomast/clanker04?status.svg)](https://godoc.org/github.com/mojomast/clanker04)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

**Git worktree agent orchestrator.**

Spawn multiple AI coding agents in parallel on isolated git worktrees, automatically evaluate their solutions, and merge the best one to your branch.

```
┌─ ParallelForge ────────────────────────────────────────────────────────┐
│ Task: Add retry logic to API client                                    │
│ Agents: 3                                                              │
├────────────────────────────────────────────────────────────────────────┤
│ 🚀 Spawning agents...                                                  │
│    ✓ claude-opus    → agent-1                                          │
│    ✓ gpt-4          → agent-2                                          │
│    ✓ gemini-pro     → agent-3                                          │
│                                                                        │
│ ⏱️  Running...                                                         │
│  1 [████████████████░░░░] 78%  "Writing tests..."                      │
│  2 [███████████████████░] 92%  "Running linter..."                     │
│  3 [████████░░░░░░░░░░░░] 40%  "Analyzing codebase..."                 │
└────────────────────────────────────────────────────────────────────────┘
```

## Why ParallelForge?

- **🚀 Speed**: Run multiple AI agents in parallel instead of sequentially
- **🎯 Quality**: Compare solutions and pick the best one automatically
- **🔒 Safety**: Each agent works in an isolated git worktree
- **📊 Evaluation**: Automatic scoring based on tests, lint, and code quality
- **🔄 Easy Integration**: Works with Claude Code, GPT-4, Gemini, and custom agents

## Installation

```bash
go install github.com/mojomast/clanker04@latest
```

Or build from source:

```bash
git clone https://github.com/mojomast/clanker04.git
cd clanker04
go build -o pforge ./cmd/pforge
```

## Quick Start

```bash
# Run 3 agents in parallel on a task
pforge run "Add retry logic to API client"

# View run status and results
pforge list

# Merge the best solution
pforge merge <run-id>
```

## Usage

### Run a Task

```bash
# Basic run with default agents
pforge run "Implement user authentication"

# Specify number of parallel agents
pforge run -n 5 "Fix the race condition in worker pool"

# Run with timeout
pforge run --timeout 10m "Complex refactoring task"

# Dry run to preview
pforge run --dry-run "Preview this task"
```

### View Status

```bash
# List recent runs
pforge list

# Show details of a specific run
pforge status <run-id>

# Watch live progress (TUI)
pforge watch <run-id>
```

### Merge Results

```bash
# Merge the best result automatically
pforge merge <run-id>

# Merge a specific agent's result
pforge merge <run-id> --agent claude-opus

# Force merge without confirmation
pforge merge <run-id> --force
```

### Manage Agents

```bash
# List configured agents
pforge agent list

# Show agent details
pforge agent show claude-opus
```

### Cleanup

```bash
# Clean up old worktrees
pforge cleanup

# Clean up specific run
pforge cleanup <run-id>
```

## Configuration

ParallelForge stores configuration in `~/.parallelforge/config.yaml`. See [docs/configuration.md](docs/configuration.md) for full reference.

### Example Configuration

```yaml
# ~/.parallelforge/config.yaml
version: 1

agents:
  defaults:
    timeout: 30m
  
  definitions:
    claude-opus:
      enabled: true
      provider: anthropic
      model: claude-3-opus-20240229
      config:
        temperature: 0.2
        
    gpt-4:
      enabled: true
      provider: openai
      model: gpt-4-turbo
      config:
        temperature: 0.1

evaluation:
  criteria:
    - name: tests_passing
      weight: 0.4
    - name: code_coverage
      weight: 0.2
    - name: lint_clean
      weight: 0.1
    - name: code_quality
      weight: 0.3

merge:
  strategy: squash
  autoCleanup: true

resources:
  maxParallelAgents: 4
  perAgentMemory: 2GB
```

## How It Works

```
1. User runs: pforge run "Add retry logic to API client"
   │
   ├─► Orchestrator creates Task record
   │
   ├─► Worktree Service creates N isolated worktrees
   │     .pforge/run-abc/agent-1/
   │     .pforge/run-abc/agent-2/
   │     .pforge/run-abc/agent-3/
   │
   ├─► Agent Runner spawns N agents in parallel
   │     Each agent: reads codebase, modifies files, commits changes
   │
   ├─► Evaluation Service tests each solution
   │     Run tests, linter, compute scores
   │
   ├─► Comparator ranks solutions
   │     Score = test_pass_rate × 0.4 + coverage × 0.2 + lint × 0.1 + ...
   │
   ├─► User reviews and selects winner (or auto-select)
   │
   ├─► Merge Engine applies winning solution
   │     Cherry-pick or merge to target branch
   │
   └─► Cleanup: remove worktrees, archive run
```

## Architecture

See [docs/architecture.md](docs/architecture.md) for detailed system design.

### Components

| Component | Responsibility |
|-----------|---------------|
| **CLI Layer** | User interaction, command parsing, TUI rendering |
| **Orchestrator** | Coordination, state machine, event publishing |
| **Worktree Service** | Git worktree creation/deletion, branch management |
| **Agent Runner** | Spawn agent processes, collect output, enforce timeouts |
| **Evaluation Service** | Run tests, linters, compute scores |
| **Merge Engine** | Apply selected solution, handle conflicts |
| **State Store** | Persist runs, results, configuration |

## Requirements

- Go 1.21+
- Git 2.17+ (for worktree support)
- Configured AI agent CLI tools (e.g., `claude`, `aider`, custom agents)

## Project Structure

```
parallelforge/
├── cmd/pforge/           # CLI entry points
├── internal/
│   ├── agent/           # Agent protocol and adapters
│   ├── config/          # Configuration loading
│   ├── eval/            # Evaluation service (tests, lint, scoring)
│   ├── git/             # Git operations wrapper
│   ├── orchestrator/    # Core orchestration logic
│   ├── store/           # SQLite state persistence
│   ├── tui/             # Terminal UI (bubbletea)
│   └── worktree/        # Git worktree management
├── docs/                # Documentation
└── tests/               # Integration tests
```

## Development

```bash
# Build
go build ./...

# Test
go test ./...

# Run integration tests
go test -tags=integration ./tests/...

# Run locally
go run ./cmd/pforge --help
```

## Roadmap

### v0.1 (Current - MVP)
- [x] Core orchestration with worktree management
- [x] SQLite state persistence
- [x] Agent protocol (JSON-RPC over stdio)
- [x] CLI commands (run, status, list, merge, cleanup)
- [x] TUI for monitoring
- [x] Evaluation service (tests, lint, scoring)
- [ ] Real agent adapters (Claude Code, OpenAI, Gemini)

### v0.2
- [ ] Auto-selection with confidence scores
- [ ] Conflict detection and resolution
- [ ] Additional LLM providers
- [ ] CI/CD integration

### v1.0
- [ ] LLM-as-judge evaluation
- [ ] Cost management and optimization
- [ ] Web dashboard
- [ ] GitHub App integration

## Contributing

Contributions are welcome! Please read our contributing guidelines and submit pull requests.

## License

MIT License - see [LICENSE](LICENSE) for details.

---

Made with ❤️ by the ParallelForge team
