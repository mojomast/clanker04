package worktree

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mojomast/clanker04/internal/git"
)

type Manager struct {
	gitClient  *git.Client
	basePath   string
	projectDir string
}

func NewManager(projectDir string) (*Manager, error) {
	gitClient, err := git.NewClient(projectDir)
	if err != nil {
		return nil, fmt.Errorf("failed to create git client: %w", err)
	}

	basePath := filepath.Join(projectDir, ".pforge")

	return &Manager{
		gitClient:  gitClient,
		basePath:   basePath,
		projectDir: projectDir,
	}, nil
}

type WorktreeInfo struct {
	Path       string
	Branch     string
	RunID      string
	AgentIndex int
}

func (m *Manager) Create(runID string, agentIndex int) (*WorktreeInfo, error) {
	branchName := fmt.Sprintf("pforge/%s/agent-%d", runID, agentIndex)
	dirName := fmt.Sprintf("run-%s/agent-%d", runID, agentIndex)
	worktreePath := filepath.Join(m.basePath, dirName)

	if err := os.MkdirAll(filepath.Dir(worktreePath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create worktree directory: %w", err)
	}

	if err := m.gitClient.CreateWorktree(worktreePath, branchName); err != nil {
		return nil, fmt.Errorf("failed to create worktree: %w", err)
	}

	return &WorktreeInfo{
		Path:       worktreePath,
		Branch:     branchName,
		RunID:      runID,
		AgentIndex: agentIndex,
	}, nil
}

func (m *Manager) Delete(worktreePath string) error {
	if !strings.HasPrefix(worktreePath, m.basePath) {
		return fmt.Errorf("worktree path must be under .pforge directory")
	}

	if err := m.gitClient.RemoveWorktree(worktreePath); err != nil {
		return fmt.Errorf("failed to remove worktree: %w", err)
	}

	if err := os.RemoveAll(worktreePath); err != nil {
		return fmt.Errorf("failed to remove worktree directory: %w", err)
	}

	return nil
}

func (m *Manager) List(runID string) ([]*WorktreeInfo, error) {
	worktrees, err := m.gitClient.ListWorktrees()
	if err != nil {
		return nil, fmt.Errorf("failed to list worktrees: %w", err)
	}

	var result []*WorktreeInfo
	prefix := fmt.Sprintf("pforge/%s/agent-", runID)

	for _, wt := range worktrees {
		if strings.HasPrefix(wt.Branch, prefix) {
			var agentIndex int
			_, err := fmt.Sscanf(wt.Branch, prefix+"%d", &agentIndex)
			if err != nil {
				continue
			}

			result = append(result, &WorktreeInfo{
				Path:       wt.Path,
				Branch:     wt.Branch,
				RunID:      runID,
				AgentIndex: agentIndex,
			})
		}
	}

	return result, nil
}

func (m *Manager) Cleanup(runID string) error {
	worktrees, err := m.List(runID)
	if err != nil {
		return fmt.Errorf("failed to list worktrees for cleanup: %w", err)
	}

	var errs []error
	for _, wt := range worktrees {
		if err := m.Delete(wt.Path); err != nil {
			errs = append(errs, err)
		}

		branchName := fmt.Sprintf("pforge/%s/agent-%d", runID, wt.AgentIndex)
		if err := m.gitClient.DeleteBranch(branchName); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("cleanup encountered %d errors: %v", len(errs), errs[0])
	}

	return nil
}

func (m *Manager) GetPath(runID string, agentIndex int) string {
	return filepath.Join(m.basePath, fmt.Sprintf("run-%s/agent-%d", runID, agentIndex))
}

func (m *Manager) Exists(worktreePath string) bool {
	_, err := os.Stat(filepath.Join(worktreePath, ".git"))
	return err == nil
}

func (m *Manager) ProjectDir() string {
	return m.projectDir
}
