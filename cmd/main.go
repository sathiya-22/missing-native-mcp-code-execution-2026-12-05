package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/autoscout/mcp-exechost/internal/adapter"
	"github.com/autoscout/mcp-exechost/internal/sandbox"
	"github.com/autoscout/mcp-exechost/internal/server"
)

func main() {
	demoMode := flag.Bool("demo", false, "Run full MCP server and fixture simulation")
	mode := flag.String("mode", "fixture", "LLM adapter mode: fixture or gemini")
	flag.Parse()

	sb := sandbox.NewSandboxExecutor()
	srv := server.NewMCPExecHostServer(sb)
	ctx := context.Background()

	fmt.Println("=== MCP ExecuHost: Native Code Execution & Lazy Loading Prototype ===")

	if *mode == "gemini" && os.Getenv("GEMINI_API_KEY") != "" {
		fmt.Println("[Adapter] Initializing optional Real Gemini LLM Adapter...")
		gemini := adapter.NewGeminiAdapter()
		resp, err := gemini.GenerateResponse(ctx, "Analyze MCP code execution")
		if err == nil {
			fmt.Printf("[Gemini Output]: %s\n", resp)
		}
	} else {
		fmt.Println("[Adapter] Using Zero-Key Fixture LLM Adapter.")
		fix := &adapter.FixtureLLMAdapter{}
		resp, _ := fix.GenerateResponse(ctx, "Test prompt")
		fmt.Printf("[Fixture Output]: %s\n", resp)
	}

	if *demoMode || len(os.Args) == 1 {
		fmt.Println("\n--- Simulating Native MCP Tool Call: Fetch Large Dataset (Lazy Loading) ---")
		req1 := []byte(`{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": "fetch_large_dataset", "arguments": {"dataset_name": "prod_metrics_q4"}}}`)
		resp1, err := srv.HandleMessage(ctx, req1)
		if err != nil {
			log.Fatalf("Error: %v", err)
		}
		prettyPrintJSON(resp1)

		fmt.Println("\n--- Simulating Native MCP Code Execution against Lazy Reference ---")
		req2 := []byte(`{"jsonrpc": "2.0", "id": 2, "method": "sandbox/execute", "params": {"ref_id": "ref_dataset_99281", "code_script": "print(sum([x['metric'] for x in dataset]))"}}`)
		resp2, err := srv.HandleMessage(ctx, req2)
		if err != nil {
			log.Fatalf("Error: %v", err)
		}
		prettyPrintJSON(resp2)
		fmt.Println("\n[Success] MCP ExecuHost demonstration completed successfully with zero API keys.")
	}
}

func prettyPrintJSON(data []byte) {
	var obj map[string]interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		fmt.Println(string(data))
		return
	}
	pretty, _ := json.MarshalIndent(obj, "", "  ")
	fmt.Println(string(pretty))
}
