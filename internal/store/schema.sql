CREATE TABLE IF NOT EXISTS runs (
    id TEXT PRIMARY KEY,
    task_id TEXT NOT NULL,
    status TEXT DEFAULT 'created',
    parallelism INTEGER DEFAULT 3,
    created_at INTEGER,
    completed_at INTEGER,
    selected_result_id TEXT,
    total_cost_usd REAL
);

CREATE TABLE IF NOT EXISTS agent_runs (
    id TEXT PRIMARY KEY,
    run_id TEXT NOT NULL,
    agent_id TEXT NOT NULL,
    worktree_path TEXT NOT NULL,
    branch TEXT NOT NULL,
    status TEXT DEFAULT 'pending',
    tokens_used INTEGER,
    cost_usd REAL,
    FOREIGN KEY (run_id) REFERENCES runs(id)
);

CREATE TABLE IF NOT EXISTS results (
    id TEXT PRIMARY KEY,
    agent_run_id TEXT NOT NULL,
    files_changed JSON,
    test_results JSON,
    lint_results JSON,
    score REAL,
    commit_sha TEXT,
    FOREIGN KEY (agent_run_id) REFERENCES agent_runs(id)
);

CREATE TABLE IF NOT EXISTS agents (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    provider TEXT NOT NULL,
    model_id TEXT NOT NULL,
    config JSON,
    is_active BOOLEAN DEFAULT 1
);
