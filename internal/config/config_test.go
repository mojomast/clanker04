package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Version != 1 {
		t.Errorf("expected version 1, got %d", cfg.Version)
	}

	if cfg.Agents.Defaults.Timeout != 30*time.Minute {
		t.Errorf("expected default timeout 30m, got %v", cfg.Agents.Defaults.Timeout)
	}

	if len(cfg.Agents.Definitions) == 0 {
		t.Error("expected some agent definitions")
	}

	if cfg.Resources.MaxParallelAgents != 4 {
		t.Errorf("expected max parallel agents 4, got %d", cfg.Resources.MaxParallelAgents)
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name:    "valid default config",
			config:  DefaultConfig(),
			wantErr: false,
		},
		{
			name: "invalid version",
			config: &Config{
				Version: 2,
			},
			wantErr: true,
		},
		{
			name: "missing provider",
			config: &Config{
				Version: 1,
				Agents: AgentsConfig{
					Definitions: map[string]AgentDefinition{
						"test": {
							Enabled: true,
							Model:   "test-model",
						},
					},
				},
				Evaluation: EvaluationConfig{
					Criteria: []EvaluationCriterion{
						{Name: "test", Weight: 1.0},
					},
				},
				Resources: ResourcesConfig{
					MaxParallelAgents: 1,
				},
			},
			wantErr: true,
		},
		{
			name: "weights dont sum to 1",
			config: &Config{
				Version: 1,
				Evaluation: EvaluationConfig{
					Criteria: []EvaluationCriterion{
						{Name: "test", Weight: 0.5},
					},
				},
				Resources: ResourcesConfig{
					MaxParallelAgents: 1,
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetEnabledAgents(t *testing.T) {
	cfg := &Config{
		Agents: AgentsConfig{
			Definitions: map[string]AgentDefinition{
				"agent1": {Enabled: true},
				"agent2": {Enabled: false},
				"agent3": {Enabled: true},
			},
		},
	}

	enabled := cfg.GetEnabledAgents()
	if len(enabled) != 2 {
		t.Errorf("expected 2 enabled agents, got %d", len(enabled))
	}
}

func TestLoadFromFile(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, ".parallelforge.yaml")

	configContent := `version: 1
agents:
  defaults:
    timeout: 45m
  definitions:
    test-agent:
      enabled: true
      provider: test
      model: test-model
evaluation:
  criteria:
    - name: test_crit
      weight: 1.0
merge:
  strategy: squash
  autoCleanup: true
resources:
  maxParallelAgents: 2
  perAgentMemory: 4GB
`
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("failed to read config file: %v", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("failed to parse config: %v", err)
	}

	if cfg.Version != 1 {
		t.Errorf("expected version 1, got %d", cfg.Version)
	}

	if cfg.Resources.MaxParallelAgents != 2 {
		t.Errorf("expected maxParallelAgents 2, got %d", cfg.Resources.MaxParallelAgents)
	}

	if cfg.Resources.PerAgentMemory != "4GB" {
		t.Errorf("expected perAgentMemory 4GB, got %s", cfg.Resources.PerAgentMemory)
	}
}
