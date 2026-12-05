# MCP ExecuHost: Native Code Execution & Lazy Result Loading for Model Context Protocol

## The Real Problem and Who It Affects
Agent frameworks often struggle with native support for Model Context Protocol (MCP) code execution, specifically programmatic tool calling and lazy result loading. Developers are forced to write brittle custom wrappers to orchestrate tools, execute sandboxed helper code, and handle massive tool outputs that choke agent context windows.

This affects AI engineers, agent framework authors, and enterprise developers building autonomous agents that need to interact with dynamic MCP servers efficiently without manual prompt-crafting for every single tool schema.

## Why This Project Shape and Stack Was Chosen
We built a **Go service / lightweight library** implementing the Model Context Protocol over stdio/HTTP with a built-in **Secure Sandbox Code Execution Engine** and **Lazy Result Pointers**. 
- **Go** provides ultra-fast binary compilation, robust concurrency (goroutines) for concurrent MCP tool invocations, and strong memory isolation boundaries.
- **Lazy Loading**: Instead of dumping 50MB of CSV rows or database dumps into an agent's context, tools return `LazyResultReference` handles. The agent can then programmatically execute snippets against these handles via an MCP-native code execution environment.

## Setup and Usage Instructions (Zero API Keys Required)
The project runs completely locally with zero external API dependencies or API keys.

1. **Prerequisites**: Go 1.21+ installed.
2. **Build the daemon/host**:
   ```bash
   go build -o mcp-exechost ./cmd/main.go
   ```
3. **Run the tests with fixtures**:
   ```bash
   go test -v ./...
   ```
4. **Run the reference server/client demonstration**:
   ```bash
   go run ./cmd/main.go --demo
   ```

## Optional Real-LLM Adapter
No LLM API keys are required for the core MCP code execution and lazy loading protocols. However, if you wish to hook up a real LLM via an adapter, set the environment variable:
```bash
export GEMINI_API_KEY="your-api-key"
go run ./cmd/main.go --mode=gemini
```
*(When omitted, the system falls back entirely to deterministic fixture-based agent transcripts and mock tool payloads).*
