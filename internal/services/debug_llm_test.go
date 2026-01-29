package services

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/openai/openai-go"

	"llm_api/config"
	"llm_api/internal/models"
)

// Отладочный тест для просмотра сырого ответа от LLM
func TestDebugLLMResponse(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping debug test in short mode")
	}

	if err := config.Init(); err != nil {
		t.Skip("Failed to init config:", err)
	}

	service := NewLLMService()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Простой тест
	input := "через 20 минут позвонить руководителю"

	t.Logf("Testing with input: %s", input)
	t.Logf("Model: %s", config.AppConfig.OPENAI_MODEL)
	t.Logf("Base URL: %s", config.AppConfig.OPENAI_BASE_URL)

	// Вызываем Chat Completion напрямую
	chatCompletion, err := service.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(getSystemPrompt()),
			openai.UserMessage(input),
		},
		Model:       service.model,
		Temperature: openai.Float(0.1),
		MaxTokens:   openai.Int(1000),
	})

	if err != nil {
		t.Fatalf("LLM request failed: %v", err)
	}

	if len(chatCompletion.Choices) == 0 {
		t.Fatal("No choices in response")
	}

	rawContent := chatCompletion.Choices[0].Message.Content

	sep := strings.Repeat("=", 80)
	t.Logf("\n%s", sep)
	t.Logf("RAW LLM RESPONSE:")
	t.Logf("%s", sep)
	t.Logf("%s", rawContent)
	t.Logf("%s", sep)

	cleaned := cleanJSONResponse(rawContent)
	t.Logf("\nAFTER cleanJSONResponse():")
	t.Logf("%s", sep)
	t.Logf("%s", cleaned)
	t.Logf("%s", sep)

	// Пробуем распарсить
	var llmResp models.LLMResponse
	if err := json.Unmarshal([]byte(cleaned), &llmResp); err != nil {
		t.Logf("\nJSON PARSE ERROR: %v", err)
		t.Logf("First 100 chars of cleaned: %q", cleaned[:min(100, len(cleaned))])
	} else {
		t.Logf("\nSUCCESS! Parsed:")
		t.Logf("  Status: %s", llmResp.Status)
		t.Logf("  Description: %s", llmResp.Description)
		t.Logf("  Type: %s", llmResp.Type)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
