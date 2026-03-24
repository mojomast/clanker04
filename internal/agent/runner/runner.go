package runner

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/mojomast/clanker04/internal/agent/protocol"
)

type Agent interface {
	ID() protocol.AgentID
	Name() string
	Provider() protocol.Provider
	Model() string
	Capabilities() protocol.AgentCapabilities
	Initialize(ctx context.Context, params *protocol.InitializeParams) (*protocol.InitializeResult, error)
	Execute(ctx context.Context, params *protocol.ExecuteParams) (*protocol.ExecuteResult, error)
	Shutdown(ctx context.Context) error
}

type Runner struct {
	cmd          *exec.Cmd
	stdin        io.WriteCloser
	stdout       io.Reader
	stderr       io.Reader
	mu           sync.Mutex
	nextID       int
	pending      map[interface{}]chan *protocol.JSONRPCResponse
	progressChan chan protocol.Progress
	errorChan    chan error
	done         chan struct{}
	closed       bool
}

type RunnerConfig struct {
	Command    string
	Args       []string
	Env        map[string]string
	WorkDir    string
	Timeout    time.Duration
	ProgressCB func(protocol.Progress)
}

func NewRunner(config RunnerConfig) *Runner {
	return &Runner{
		pending:      make(map[interface{}]chan *protocol.JSONRPCResponse),
		progressChan: make(chan protocol.Progress, 100),
		errorChan:    make(chan error, 10),
		done:         make(chan struct{}),
	}
}

func (r *Runner) Start(ctx context.Context, config RunnerConfig) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	cmd := exec.CommandContext(ctx, config.Command, config.Args...)

	if config.WorkDir != "" {
		cmd.Dir = config.WorkDir
	}

	cmd.Env = os.Environ()
	for k, v := range config.Env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	r.cmd = cmd
	r.stdin = stdin
	r.stdout = stdout
	r.stderr = stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start command: %w", err)
	}

	go r.readLoop()
	go r.stderrLoop()

	return nil
}

func (r *Runner) readLoop() {
	scanner := bufio.NewScanner(r.stdout)
	scanner.Buffer(make([]byte, 1024*1024), 10*1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var msg json.RawMessage
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			r.errorChan <- fmt.Errorf("failed to parse message: %w", err)
			continue
		}

		resp, err := protocol.ParseResponse([]byte(line))
		if err != nil {
			req, err := protocol.ParseRequest([]byte(line))
			if err != nil {
				r.errorChan <- fmt.Errorf("failed to parse message: %w", err)
				continue
			}

			if req.Method == "progress" {
				var params protocol.ProgressParams
				if err := req.UnmarshalParams(&params); err == nil {
					select {
					case r.progressChan <- params.Progress:
					default:
					}
				}
			}
			continue
		}

		r.mu.Lock()
		if ch, ok := r.pending[resp.ID]; ok {
			ch <- resp
			delete(r.pending, resp.ID)
		}
		r.mu.Unlock()
	}

	close(r.done)
}

func (r *Runner) stderrLoop() {
	scanner := bufio.NewScanner(r.stderr)
	for scanner.Scan() {
		line := scanner.Text()
		r.errorChan <- fmt.Errorf("stderr: %s", line)
	}
}

func (r *Runner) Send(ctx context.Context, method string, params interface{}) (*protocol.JSONRPCResponse, error) {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return nil, fmt.Errorf("runner is closed")
	}

	r.nextID++
	id := r.nextID
	ch := make(chan *protocol.JSONRPCResponse, 1)
	r.pending[id] = ch
	r.mu.Unlock()

	req, err := protocol.NewRequest(id, method, params)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	data, err := protocol.EncodeMessage(req)
	if err != nil {
		return nil, fmt.Errorf("failed to encode request: %w", err)
	}

	r.mu.Lock()
	_, err = r.stdin.Write(append(data, '\n'))
	r.mu.Unlock()

	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}

	select {
	case resp := <-ch:
		return resp, nil
	case <-ctx.Done():
		r.mu.Lock()
		delete(r.pending, id)
		r.mu.Unlock()
		return nil, ctx.Err()
	case <-r.done:
		return nil, fmt.Errorf("runner has stopped")
	}
}

func (r *Runner) Progress() <-chan protocol.Progress {
	return r.progressChan
}

func (r *Runner) Errors() <-chan error {
	return r.errorChan
}

func (r *Runner) Wait() error {
	if r.cmd == nil {
		return nil
	}
	return r.cmd.Wait()
}

func (r *Runner) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.closed {
		return nil
	}
	r.closed = true

	if r.stdin != nil {
		r.stdin.Close()
	}

	if r.cmd != nil && r.cmd.Process != nil {
		r.cmd.Process.Kill()
	}

	return nil
}

func (r *Runner) IsRunning() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cmd != nil && r.cmd.Process != nil && !r.closed
}

func ExecuteAgent(ctx context.Context, agent Agent, worktreePath, task string, timeout time.Duration, progressCB func(protocol.Progress)) (*protocol.AgentResult, error) {
	initParams := &protocol.InitializeParams{
		WorktreePath: worktreePath,
		Task:         task,
	}

	_, err := agent.Initialize(ctx, initParams)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize agent: %w", err)
	}

	execParams := &protocol.ExecuteParams{
		Task:    task,
		Timeout: int(timeout.Seconds()),
	}

	execCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	execResult, err := agent.Execute(execCtx, execParams)
	if err != nil {
		return nil, fmt.Errorf("failed to execute task: %w", err)
	}

	if execResult.Result == nil {
		return nil, fmt.Errorf("agent returned no result")
	}

	return execResult.Result, nil
}
