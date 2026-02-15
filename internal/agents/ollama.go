// ollama.go implements the Agent interface for Ollama CLI.
package agents

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// OllamaAgent spawns Ollama CLI for task execution.
type OllamaAgent struct {
	binaryPath string        // Path to ollama binary (default: "ollama")
	model      string        // Model to use (e.g. "llama3")
	timeout    time.Duration // Default timeout
	runner     CommandRunner // Command executor (for testing)
}

// OllamaOption configures an OllamaAgent.
type OllamaOption func(*OllamaAgent)

// WithOllamaBinaryPath sets a custom path to the ollama binary.
func WithOllamaBinaryPath(path string) OllamaOption {
	return func(a *OllamaAgent) {
		a.binaryPath = path
	}
}

// WithOllamaModel sets the model to use.
func WithOllamaModel(model string) OllamaOption {
	return func(a *OllamaAgent) {
		a.model = model
	}
}

// WithOllamaDefaultTimeout sets the default execution timeout.
func WithOllamaDefaultTimeout(d time.Duration) OllamaOption {
	return func(a *OllamaAgent) {
		a.timeout = d
	}
}

// WithOllamaRunner sets a custom command runner (for testing).
func WithOllamaRunner(r CommandRunner) OllamaOption {
	return func(a *OllamaAgent) {
		a.runner = r
	}
}

// NewOllamaAgent creates an Ollama agent.
func NewOllamaAgent(opts ...OllamaOption) *OllamaAgent {
	a := &OllamaAgent{
		binaryPath: "ollama",
		model:      "llama3", // default model
		timeout:    DefaultTimeout,
		runner:     &ExecRunner{},
	}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

// Available checks if the ollama binary is in PATH.
func (a *OllamaAgent) Available() bool {
	_, err := exec.LookPath(a.binaryPath)
	return err == nil
}

// Name returns "ollama".
func (a *OllamaAgent) Name() string {
	return "ollama"
}

// Execute runs 'ollama run <model> "<prompt>"'
func (a *OllamaAgent) Execute(ctx context.Context, opts ExecuteOptions) (*ExecuteResult, error) {
	start := time.Now()

	timeout := a.timeout
	if opts.Timeout > 0 {
		timeout = opts.Timeout
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Construct args: run <model> <prompt>
	args := []string{"run", a.model, opts.Prompt}

	stdout, stderr, exitCode, err := a.runner.Run(ctx, a.binaryPath, args, opts.WorkDir, "")

	res := &ExecuteResult{
		Output:   stdout,
		ExitCode: exitCode,
		Duration: time.Since(start),
	}

	if err != nil {
		res.Error = fmt.Sprintf("%v: %s", err, stderr)
	} else if exitCode != 0 {
		res.Error = stderr
	}

	return res, nil
}
