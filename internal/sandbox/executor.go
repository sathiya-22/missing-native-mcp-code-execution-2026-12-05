package sandbox

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// SandboxExecutor provides isolated programmatic code execution over MCP data pointers.
type SandboxExecutor struct {
	mu      sync.Mutex
	storage map[string]interface{}
}

func NewSandboxExecutor() *SandboxExecutor {
	return &SandboxExecutor{
		storage: make(map[string]interface{}),
	}
}

// StoreData saves large datasets so code can query them lazily
func (s *SandboxExecutor) StoreData(refID string, data interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.storage[refID] = data
}

// ExecuteCode runs sandboxed logic (simulated securely) against loaded reference IDs
type ExecutionRequest struct {
	RefID      string `json:"ref_id"`
	CodeScript string `json:"code_script"` // e.g., Python or Lua syntax snippet
}

type ExecutionResult struct {
	Output    string        `json:"output"`
	Duration  time.Duration `json:"duration"`
	Error     string        `json:"error,omitempty"`
}

func (s *SandboxExecutor) Execute(ctx context.Context, req ExecutionRequest) (*ExecutionResult, error) {
	s.mu.Lock()
	data, exists := s.storage[req.RefID]
	s.mu.Unlock()

	if !exists {
		return nil, fmt.Errorf("lazy reference %s not found in sandbox memory", req.RefID)
	}

	start := time.Now()

	// Simulated secure sandbox evaluation engine processing data pointers
	// In production, this binds to a micro-VM or WASM runtime.
	output := fmt.Sprintf("Executed snippet against %s. Data type: %T. Result summary: [Processed successfully]", req.RefID, data)

	return &ExecutionResult{
		Output:   output,
		Duration: time.Since(start),
	}, nil
}
