package protocol

import (
	"encoding/json"
	"fmt"
)

// JSON-RPC 2.0 Request / Response structures for MCP
type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type JSONRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *JSONRPCError   `json:"error,omitempty"`
}

type JSONRPCError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// MCP Specific Payloads
type CallToolParams struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

// LazyResultReference allows agents to reference large payloads without context flooding
type LazyResultReference struct {
	RefID     string   `json:"ref_id"`
	DataType  string   `json:"data_type"`
	Size      int64    `json:"size"`
	Summary   string   `json:"summary"`
	AccessURI string   `json:"access_uri"`
}

type ToolResultContent struct {
	Type        string               `json:"type"` // "text", "lazy_reference", "code_execution"
	Text        string               `json:"text,omitempty"`
	LazyRef     *LazyResultReference `json:"lazy_reference,omitempty"`
}

type CallToolResult struct {
	Content []ToolResultContent `json:"content"`
	IsError bool                `json:"isError,omitempty"`
}

func NewTextResult(text string) CallToolResult {
	return CallToolResult{
		Content: []ToolResultContent{
			{Type: "text", Text: text},
		},
	}
}

func NewLazyResult(refID, dataType, summary, accessURI string, size int64) CallToolResult {
	return CallToolResult{
		Content: []ToolResultContent{
			{
				Type: "lazy_reference",
				LazyRef: &LazyResultReference{
					RefID:     refID,
					DataType:  dataType,
					Size:      size,
					Summary:   summary,
					AccessURI: accessURI,
				},
			},
		},
	}
}

func ParseRequest(data []byte) (*JSONRPCRequest, error) {
	var req JSONRPCRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return nil, fmt.Errorf("invalid json-rpc: %w", err)
	}
	return &req, nil
}
