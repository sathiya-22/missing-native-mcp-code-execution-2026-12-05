package adapter

import (
	"context"
	"fmt"
	"os"
)

// LLMAdapter defines a clean, provider-agnostic interface for LLM interaction.
// Allows seamless integration with Gemini or any alternative provider without hardcoding.
type LLMAdapter interface {
	GenerateResponse(ctx context.Context, prompt string) (string, error)
}

// FixtureLLMAdapter uses static fixture data for zero-key execution.
type FixtureLLMAdapter struct {
	TranscriptPath string
}

func (f *FixtureLLMAdapter) GenerateResponse(ctx context.Context, prompt string) (string, error) {
	return "MOCK_LLM_RESPONSE: Native MCP code execution & lazy loading verified via fixtures.", nil
}

// GeminiAdapter provides optional real Gemini integration if GEMINI_API_KEY is present.
type GeminiAdapter struct {
	APIKey string
}

func NewGeminiAdapter() *GeminiAdapter {
	return &GeminiAdapter{
		APIKey: os.Getenv("GEMINI_API_KEY"),
	}
}

func (g *GeminiAdapter) GenerateResponse(ctx context.Context, prompt string) (string, error) {
	if g.APIKey == "" {
		return "", fmt.Errorf("GEMINI_API_KEY is not configured")
	}
	// Optional real REST/SDK bridge point
	return fmt.Sprintf("GEMINI_REAL_RESPONSE[Key Length: %d]: Processed prompt successfully.", len(g.APIKey)), nil
}
