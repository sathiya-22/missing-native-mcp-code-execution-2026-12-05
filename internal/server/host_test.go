package server

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/autoscout/mcp-exechost/internal/protocol"
	"github.com/autoscout/mcp-exechost/internal/sandbox"
)

func TestMCPExecHostToolsAndLazyLoading(t *testing.T) {
	sb := sandbox.NewSandboxExecutor()
	srv := NewMCPExecHostServer(sb)
	ctx := context.Background()

	// 1. Test tools/list
	listReq := []byte(`{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}`)
	listRespBytes, err := srv.HandleMessage(ctx, listReq)
	if err != nil {
		t.Fatalf("unexpected error on tools/list: %v", err)
	}

	var rpcResp protocol.JSONRPCResponse
	if err := json.Unmarshal(listRespBytes, &rpcResp); err != nil {
		t.Fatalf("failed to parse json-rpc response: %v", err)
	}

	if rpcResp.Error != nil {
		t.Fatalf("expected no error, got %v", rpcResp.Error)
	}

	// 2. Test fetch_large_dataset returning lazy ref
	callReq := []byte(`{"jsonrpc": "2.0", "id": 2, "method": "tools/call", "params": {"name": "fetch_large_dataset", "arguments": {}}}`)
	callRespBytes, err := srv.HandleMessage(ctx, callReq)
	if err != nil {
		t.Fatalf("unexpected error on tools/call: %v", err)
	}

	if err := json.Unmarshal(callRespBytes, &rpcResp); err != nil {
		t.Fatalf("failed to parse call response: %v", err)
	}

	// 3. Test sandbox code execution against lazy reference
	execReq := []byte(`{"jsonrpc": "2.0", "id": 3, "method": "sandbox/execute", "params": {"ref_id": "ref_dataset_99281", "code_script": "sum(data)"}}`)
	execRespBytes, err := srv.HandleMessage(ctx, execReq)
	if err != nil {
		t.Fatalf("unexpected error on sandbox execution: %v", err)
	}

	if err := json.Unmarshal(execRespBytes, &rpcResp); err != nil {
		t.Fatalf("failed to parse sandbox response: %v", err)
	}

	if rpcResp.Error != nil {
		t.Fatalf("expected successful sandbox execution, got error: %v", rpcResp.Error)
	}
}
