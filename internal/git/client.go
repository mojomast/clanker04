package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

type Client struct {
	repoDir string
}

func NewClient(repoDir string) (*Client, error) {
	gitDir := filepath.Join(repoDir, ".git")
	if _, err := exec.LookPath("git"); err != nil {
		return nil, fmt.Errorf("git not found in PATH")
	}

	info, err := filepath.Glob(gitDir)
	if err != nil {
		return nil, err
	}
	if len(info) == 0 {
		fileInfo, _ := exec.Command("git", "-C", repoDir, "rev-parse", "--git-dir").Output()
		if len(fileInfo) == 0 {
			return nil, fmt.Errorf("not a git repository: %s", repoDir)
		}
	}

	return &Client{repoDir: repoDir}, nil
}

func (c *Client) run(args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", c.repoDir}, args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("git %s failed: %w: %s", args[0], err, stderr.String())
	}

	return stdout.String(), nil
}

func (c *Client) CurrentBranch() (string, error) {
	output, err := c.run("branch", "--show-current")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(output), nil
}

func (c *Client) CreateBranch(name string) error {
	_, err := c.run("branch", name)
	return err
}

func (c *Client) DeleteBranch(name string) error {
	_, err := c.run("branch", "-D", name)
	return err
}

func (c *Client) Checkout(branch string) error {
	_, err := c.run("checkout", branch)
	return err
}

func (c *Client) CreateAndCheckout(branch string) error {
	_, err := c.run("checkout", "-b", branch)
	return err
}

type Worktree struct {
	Path   string
	Branch string
	Commit string
}

func (c *Client) CreateWorktree(path string, branch string) error {
	_, err := c.run("worktree", "add", "-b", branch, path)
	return err
}

func (c *Client) CreateWorktreeFromBranch(path string, newBranch string, baseBranch string) error {
	_, err := c.run("worktree", "add", "-b", newBranch, path, baseBranch)
	return err
}

func (c *Client) RemoveWorktree(path string) error {
	_, err := c.run("worktree", "remove", "--force", path)
	return err
}

func (c *Client) ListWorktrees() ([]*Worktree, error) {
	output, err := c.run("worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}

	var worktrees []*Worktree
	var current *Worktree

	for _, line := range strings.Split(output, "\n") {
		if line == "" {
			if current != nil && current.Path != "" {
				worktrees = append(worktrees, current)
			}
			current = &Worktree{}
			continue
		}

		parts := strings.SplitN(line, " ", 2)
		if len(parts) < 2 {
			continue
		}

		switch parts[0] {
		case "worktree":
			current.Path = parts[1]
		case "branch":
			current.Branch = strings.TrimPrefix(parts[1], "refs/heads/")
		case "HEAD":
			current.Commit = parts[1]
		}
	}

	if current != nil && current.Path != "" {
		worktrees = append(worktrees, current)
	}

	return worktrees, nil
}

func (c *Client) Commit(message string) error {
	_, err := c.run("commit", "-m", message)
	return err
}

func (c *Client) CommitAll(message string) error {
	_, err := c.run("add", "-A")
	if err != nil {
		return err
	}
	return c.Commit(message)
}

func (c *Client) Diff(base string, head string) (string, error) {
	output, err := c.run("diff", base+".."+head)
	if err != nil {
		return "", err
	}
	return output, nil
}

func (c *Client) DiffStat(base string, head string) (string, error) {
	output, err := c.run("diff", "--stat", base+".."+head)
	if err != nil {
		return "", err
	}
	return output, nil
}

func (c *Client) Merge(branch string) error {
	_, err := c.run("merge", "--no-ff", branch)
	return err
}

func (c *Client) MergeSquash(branch string) error {
	_, err := c.run("merge", "--squash", branch)
	return err
}

func (c *Client) CherryPick(commit string) error {
	_, err := c.run("cherry-pick", commit)
	return err
}

func (c *Client) CherryPickNoCommit(commit string) error {
	_, err := c.run("cherry-pick", "-n", commit)
	return err
}

func (c *Client) RevParse(ref string) (string, error) {
	output, err := c.run("rev-parse", ref)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(output), nil
}

func (c *Client) HeadCommit() (string, error) {
	return c.RevParse("HEAD")
}

func (c *Client) Fetch() error {
	_, err := c.run("fetch", "--all")
	return err
}

func (c *Client) Push(branch string) error {
	_, err := c.run("push", "-u", "origin", branch)
	return err
}

func (c *Client) Pull() error {
	_, err := c.run("pull")
	return err
}

func (c *Client) Stash() error {
	_, err := c.run("stash")
	return err
}

func (c *Client) StashPop() error {
	_, err := c.run("stash", "pop")
	return err
}

func (c *Client) Status() (string, error) {
	output, err := c.run("status", "--porcelain")
	if err != nil {
		return "", err
	}
	return output, nil
}

func (c *Client) HasChanges() (bool, error) {
	status, err := c.Status()
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(status) != "", nil
}

func (c *Client) ListChangedFiles(base string, head string) ([]string, error) {
	output, err := c.run("diff", "--name-only", base+".."+head)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, f := range strings.Split(output, "\n") {
		if f = strings.TrimSpace(f); f != "" {
			files = append(files, f)
		}
	}
	return files, nil
}

func (c *Client) Add(files ...string) error {
	args := append([]string{"add"}, files...)
	_, err := c.run(args...)
	return err
}

func (c *Client) AddAll() error {
	_, err := c.run("add", "-A")
	return err
}

func (c *Client) ResetHard(ref string) error {
	_, err := c.run("reset", "--hard", ref)
	return err
}

func (c *Client) Clean() error {
	_, err := c.run("clean", "-fd")
	return err
}
