package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	ConfigVersion    = 1
	DefaultTimeout   = 30 * time.Minute
	MaxParallelAgent = 4
	PerAgentMemory   = "2GB"
)

type Config struct {
	Version    int              `yaml:"version"`
	Agents     AgentsConfig     `yaml:"agents"`
	Evaluation EvaluationConfig `yaml:"evaluation"`
	Merge      MergeConfig      `yaml:"merge"`
	Resources  ResourcesConfig  `yaml:"resources"`
}

type AgentsConfig struct {
	Defaults    AgentDefaults              `yaml:"defaults"`
	Definitions map[string]AgentDefinition `yaml:"definitions"`
}

type AgentDefaults struct {
	Timeout time.Duration `yaml:"timeout"`
}

type AgentDefinition struct {
	Enabled  bool                   `yaml:"enabled"`
	Provider string                 `yaml:"provider"`
	Model    string                 `yaml:"model"`
	Config   map[string]interface{} `yaml:"config"`
}

type EvaluationConfig struct {
	Criteria []EvaluationCriterion `yaml:"criteria"`
}

type EvaluationCriterion struct {
	Name   string  `yaml:"name"`
	Weight float64 `yaml:"weight"`
}

type MergeConfig struct {
	Strategy    string `yaml:"strategy"`
	AutoCleanup bool   `yaml:"autoCleanup"`
}

type ResourcesConfig struct {
	MaxParallelAgents int    `yaml:"maxParallelAgents"`
	PerAgentMemory    string `yaml:"perAgentMemory"`
}

func DefaultConfig() *Config {
	return &Config{
		Version: ConfigVersion,
		Agents: AgentsConfig{
			Defaults: AgentDefaults{
				Timeout: DefaultTimeout,
			},
			Definitions: map[string]AgentDefinition{
				"claude-opus": {
					Enabled:  true,
					Provider: "anthropic",
					Model:    "claude-3-opus-20240229",
					Config: map[string]interface{}{
						"temperature": 0.2,
					},
				},
				"gpt-4": {
					Enabled:  true,
					Provider: "openai",
					Model:    "gpt-4-turbo",
				},
			},
		},
		Evaluation: EvaluationConfig{
			Criteria: []EvaluationCriterion{
				{Name: "tests_passing", Weight: 0.4},
				{Name: "code_coverage", Weight: 0.2},
				{Name: "lint_clean", Weight: 0.1},
				{Name: "code_quality", Weight: 0.3},
			},
		},
		Merge: MergeConfig{
			Strategy:    "squash",
			AutoCleanup: true,
		},
		Resources: ResourcesConfig{
			MaxParallelAgents: MaxParallelAgent,
			PerAgentMemory:    PerAgentMemory,
		},
	}
}

func Load() (*Config, error) {
	configPath, err := findConfigFile()
	if err != nil {
		return nil, err
	}

	if configPath == "" {
		return DefaultConfig(), nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

func findConfigFile() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	localConfig := filepath.Join(cwd, ".parallelforge.yaml")
	if _, err := os.Stat(localConfig); err == nil {
		return localConfig, nil
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	homeConfig := filepath.Join(homeDir, ".parallelforge", "config.yaml")
	if _, err := os.Stat(homeConfig); err == nil {
		return homeConfig, nil
	}

	return "", nil
}

func (c *Config) Validate() error {
	if c.Version != ConfigVersion {
		return fmt.Errorf("unsupported config version: %d (expected %d)", c.Version, ConfigVersion)
	}

	totalWeight := 0.0
	for _, criterion := range c.Evaluation.Criteria {
		if criterion.Weight < 0 || criterion.Weight > 1 {
			return fmt.Errorf("criterion %q has invalid weight: %f (must be between 0 and 1)", criterion.Name, criterion.Weight)
		}
		totalWeight += criterion.Weight
	}

	if len(c.Evaluation.Criteria) > 0 && totalWeight != 1.0 {
		return fmt.Errorf("evaluation criteria weights must sum to 1.0, got %f", totalWeight)
	}

	for name, agent := range c.Agents.Definitions {
		if agent.Provider == "" {
			return fmt.Errorf("agent %q missing provider", name)
		}
		if agent.Model == "" {
			return fmt.Errorf("agent %q missing model", name)
		}
	}

	if c.Resources.MaxParallelAgents < 1 {
		return fmt.Errorf("maxParallelAgents must be at least 1")
	}

	return nil
}

func (c *Config) GetEnabledAgents() []string {
	var enabled []string
	for name, agent := range c.Agents.Definitions {
		if agent.Enabled {
			enabled = append(enabled, name)
		}
	}
	return enabled
}
