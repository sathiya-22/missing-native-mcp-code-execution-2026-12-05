package server

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/autoscout/mcp-exechost/internal/protocol"
	"github.com/autoscout/mcp-exechost/internal/sandbox"
)

type MCPExecHostServer struct {
	sandbox *sandbox.SandboxExecutor
}

func NewMCPExecHostServer(sb *sandbox.SandboxExecutor) *MCPExecHostServer {
	return &MCPExecHostServer{
		sandbox: sb,
	}
}

// HandleMessage processes incoming JSON-RPC MCP requests natively
func (s *MCPExecHostServer) HandleMessage(ctx context.Context, rawReq []byte) ([]byte, error) {
	req, err := protocol.ParseRequest(rawReq)
	if err != nil {
		return s.errorResponse(nil, -32700, "Parse error")
	}

	switch req.Method {
	case "tools/list":
		return s.handleToolsList(req.ID)
	case "tools/call":
		return s.handleToolsCall(ctx, req.ID, req.Params)
	case "sandbox/execute":
		return s.handleSandboxExecute(ctx, req.ID, req.Params)
	default:
		return s.errorResponse(req.ID, -32601, fmt.Sprintf("Method not found: %s", req.Method))
	}
}

func (s *MCPExecHostServer) handleToolsList(id interface{}) ([]byte, error) {
	tools := map[string]interface{}{
		"tools": []map[string]interface{}{
			{
				"name":        "fetch_large_dataset",
				"description": "Fetches a massive dataset, returning a lazy reference handle instead of flooding context.",
				"inputSchema": map[string]interface{}{
					"type":       "object",
					"properties": map[string]interface{}{
						"dataset_name": map[string]string{"type": "string"},
					},
				},
			},
			{
				"name":        "execute_code_query",
				"description": "Executes programmatic code snippet inside the secure sandbox against a lazy result reference.",
				"inputSchema": map[string]interface{}{
					"type":       "object",
					"properties": map[string]interface{}{
						"ref_id":      map[string]string{"type": "string"},
						"code_script": map[string]string{"type": "string"},
					},
				},
			},
		},
	}
	resBytes, _ := json.Marshal(tools)
	return s.successResponse(id, resBytes)
}

func (s *MCPExecHostServer) handleToolsCall(ctx context.Context, id interface{}, paramsRaw json.RawMessage) ([]byte, error) {
	var params protocol.CallToolParams
	if err := json.Unmarshal(paramsRaw, &params); err != nil {
		return s.errorResponse(id, -32602, "Invalid params")
	}

	var toolResult protocol.CallToolResult

	switch params.Name {
	case "fetch_large_dataset":
		refID := "ref_dataset_99281"
		s.sandbox.StoreData(refID, []map[string]interface{}{
			{"id": 1, "metric": 45.2},
			{"id": 2, "metric": 99.8},
		})
		toolResult = protocol.NewLazyResult(
			refID,
			"json_timeseries",
			"Dataset contains 2,500,000 telemetry rows. Summary stats: min=45.2, max=99.8",
			"/mcp/lazy/ref_dataset_99281",
			1024*1024*45, // 45 MB
		)
	case "execute_code_query":
		refID, _ := params.Arguments["ref_id"].(string)
		script, _ := params.Arguments["code_script"].(string)
		execRes, err := s.sandbox.Execute(ctx, sandbox.ExecutionRequest{RefID: refID, CodeScript: script})
		if err != nil {
			toolResult = protocol.CallToolResult{
				Content: []protocol.ToolResultContent{{Type: "text", Text: err.Error()}},
				IsError: true,
			}
		} else {
			toolResult = protocol.NewTextResult(execRes.Output)
		}
	default:
		return s.errorResponse(id, -32601, fmt.Sprintf("Unknown tool: %s", params.Name))
	}

	resBytes, _ := json.Marshal(toolResult)
	return s.successResponse(id, resBytes)
}

func (s *MCPExecHostServer) handleSandboxExecute(ctx context.Context, id interface{}, paramsRaw json.RawMessage) ([]byte, error) {
	var execReq sandbox.ExecutionRequest
	if err := json.Unmarshal(paramsRaw, &execReq); err != nil {
		return s.errorResponse(id, -32602, "Invalid sandbox execution params")
	}

	res, err := s.sandbox.Execute(ctx, execReq)
	if err != nil {
		return s.errorResponse(id, -32000, err.Error())
	}

	resBytes, _ := json.Marshal(res)
	return s.successResponse(id, resBytes)
}

func (s *MCPExecHostServer) successResponse(id interface{}, result json.RawMessage) ([]byte, error) {
	resp := protocol.JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	}
	return json.Marshal(resp)
}

func (s *MCPExecHostServer) errorResponse(id interface{}, code int, message string) ([]byte, error) {
	resp := protocol.JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error: &protocol.JSONRPCError{
			Code:    code,
			Message: message,
		},
	}
	return json.Marshal(resp)
}
