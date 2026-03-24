# Configuration Reference

Configuration file location: `~/.parallelforge/config.yaml`

## Configuration Structure

```yaml
agents:
  - name: string          # Agent identifier
    provider: string      # Provider type
    model: string         # Model identifier
    active: bool          # Whether agent is active
    config:               # Agent-specific config
      maxTokens: int
      temperature: float
      timeout: duration
      systemPrompt: string
      extraArgs: []string
      env: map[string]string
      workingDirectory: string

defaults:
  parallelism: int        # Number of parallel agents (default: 3)
  timeout: duration       # Max time per agent (default: 30m)

evaluation:
  testCommand: string     # Command to run tests
  lintCommand: string     # Command to run linter
  scoring:                # Scoring weights
    testPassWeight: float
    lintCleanWeight: float
    codeQualityWeight: float

storage:
  databasePath: string    # SQLite database path
  worktreeBase: string    # Base directory for worktrees

logging:
  level: string           # Log level: debug, info, warn, error
  format: string          # Log format: json, text
  output: string          # Output path, empty for stdout
```

## Agents Configuration

### Agent Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | Yes | Unique identifier for the agent |
| `provider` | string | Yes | Provider type: `anthropic`, `openai`, `google`, `custom` |
| `model` | string | Yes | Model identifier (e.g., `claude-3-opus-20240229`) |
| `active` | bool | No | Whether to use this agent (default: `true`) |
| `config` | object | No | Agent-specific configuration |

### Provider Types

| Provider | Description | Required CLI Tool |
|----------|-------------|-------------------|
| `anthropic` | Claude models | `claude` CLI |
| `openai` | GPT models | OpenAI API access |
| `google` | Gemini models | Google AI API access |
| `custom` | User-defined | Custom executable |

### Agent Config Options

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `maxTokens` | int | 4096 | Maximum tokens in response |
| `temperature` | float | 0.7 | Sampling temperature (0.0-1.0) |
| `timeout` | duration | 30m | Maximum execution time |
| `systemPrompt` | string | "" | Custom system prompt |
| `extraArgs` | []string | [] | Additional CLI arguments |
| `env` | map | {} | Environment variables |
| `workingDirectory` | string | "" | Override working directory |

### Example Agent Configurations

```yaml
agents:
  - name: claude
    provider: anthropic
    model: claude-3-opus-20240229
    active: true
    config:
      maxTokens: 8192
      temperature: 0.7
      systemPrompt: |
        You are an expert Go developer.
        Focus on clean, idiomatic code.
      env:
        ANTHROPIC_API_KEY: ${ANTHROPIC_API_KEY}

  - name: gpt4
    provider: openai
    model: gpt-4-turbo
    active: true
    config:
      maxTokens: 4096
      temperature: 0.5

  - name: custom-agent
    provider: custom
    model: my-agent-v1
    active: false
    config:
      extraArgs:
        - "--verbose"
        - "--strict"
```

## Defaults Configuration

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `parallelism` | int | 3 | Number of agents to run in parallel |
| `timeout` | duration | 30m | Maximum time per agent execution |

```yaml
defaults:
  parallelism: 5
  timeout: 45m
```

## Evaluation Configuration

### Evaluation Fields

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `testCommand` | string | `go test ./...` | Command to run tests |
| `lintCommand` | string | `golangci-lint run` | Command to run linter |
| `scoring` | object | See below | Scoring weight configuration |

### Scoring Weights

Weights must sum to 1.0.

| Weight | Type | Default | Description |
|--------|------|---------|-------------|
| `testPassWeight` | float | 0.6 | Weight for test pass rate |
| `lintCleanWeight` | float | 0.2 | Weight for lint cleanliness |
| `codeQualityWeight` | float | 0.2 | Weight for code quality metrics |

```yaml
evaluation:
  testCommand: "npm test"
  lintCommand: "eslint ."
  scoring:
    testPassWeight: 0.7
    lintCleanWeight: 0.2
    codeQualityWeight: 0.1
```

### Language-Specific Examples

**Go:**
```yaml
evaluation:
  testCommand: "go test -race ./..."
  lintCommand: "golangci-lint run"
```

**Python:**
```yaml
evaluation:
  testCommand: "pytest"
  lintCommand: "ruff check ."
```

**Node.js:**
```yaml
evaluation:
  testCommand: "npm test"
  lintCommand: "npm run lint"
```

**Rust:**
```yaml
evaluation:
  testCommand: "cargo test"
  lintCommand: "cargo clippy"
```

## Storage Configuration

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `databasePath` | string | `~/.parallelforge/data.db` | SQLite database path |
| `worktreeBase` | string | `~/.parallelforge/worktrees` | Base directory for worktrees |

```yaml
storage:
  databasePath: /custom/path/data.db
  worktreeBase: /tmp/parallelforge-worktrees
```

## Logging Configuration

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `level` | string | `info` | Log level: `debug`, `info`, `warn`, `error` |
| `format` | string | `text` | Log format: `json`, `text` |
| `output` | string | `""` | Output file path (empty = stdout) |

```yaml
logging:
  level: debug
  format: json
  output: /var/log/parallelforge.log
```

## Environment Variables

Configuration values can reference environment variables:

```yaml
agents:
  - name: claude
    provider: anthropic
    model: claude-3-opus-20240229
    config:
      env:
        ANTHROPIC_API_KEY: ${ANTHROPIC_API_KEY}
```

## Complete Example

```yaml
agents:
  - name: claude
    provider: anthropic
    model: claude-3-opus-20240229
    active: true
    config:
      maxTokens: 8192
      temperature: 0.7

  - name: gpt4
    provider: openai
    model: gpt-4-turbo
    active: true
    config:
      maxTokens: 4096
      temperature: 0.5

  - name: gemini
    provider: google
    model: gemini-pro
    active: false

defaults:
  parallelism: 3
  timeout: 30m

evaluation:
  testCommand: go test -race ./...
  lintCommand: golangci-lint run
  scoring:
    testPassWeight: 0.6
    lintCleanWeight: 0.2
    codeQualityWeight: 0.2

storage:
  databasePath: ~/.parallelforge/data.db
  worktreeBase: ~/.parallelforge/worktrees

logging:
  level: info
  format: text
```

## CLI Overrides

Most configuration options can be overridden via CLI flags:

```bash
# Override parallelism
pforge run -n 5 "task"

# Override timeout
pforge run --timeout 1h "task"

# Use specific agents
pforge run --agents claude,gpt4 "task"

# Override test command
pforge run --test-command "pytest -v" "task"
```

## Configuration Priority

1. CLI flags (highest priority)
2. Environment variables
3. Config file values
4. Default values (lowest priority)
