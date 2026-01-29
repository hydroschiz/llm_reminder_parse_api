package services

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"llm_api/config"
)

// ===========================================
// Unit тесты для вспомогательных функций
// ===========================================

func TestCleanJSONResponse(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "plain json",
			input:    `{"status": "success"}`,
			expected: `{"status": "success"}`,
		},
		{
			name:     "json with markdown",
			input:    "```json\n{\"status\": \"success\"}\n```",
			expected: `{"status": "success"}`,
		},
		{
			name:     "json with markdown no language",
			input:    "```\n{\"status\": \"success\"}\n```",
			expected: `{"status": "success"}`,
		},
		{
			name:     "json with spaces",
			input:    "  \n  {\"status\": \"success\"}  \n  ",
			expected: `{"status": "success"}`,
		},
		{
			name:     "json with markdown and spaces",
			input:    "  ```json\n  {\"status\": \"success\"}  \n```  ",
			expected: `{"status": "success"}`,
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "only spaces",
			input:    "   \n\t  ",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cleanJSONResponse(tt.input)
			if result != tt.expected {
				t.Errorf("cleanJSONResponse() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestGetDefaultSystemPrompt(t *testing.T) {
	prompt := getDefaultSystemPrompt()

	// Проверяем что промпт не пустой
	if prompt == "" {
		t.Fatal("default system prompt should not be empty")
	}

	// Проверяем наличие ключевых элементов
	requiredStrings := []string{
		"reminder parsing assistant",
		"IMPORTANT RULES",
		"Output JSON structure",
		"Examples",
		"status",
		"description",
		"type",
		"time_spec",
		"recurrence",
	}

	for _, required := range requiredStrings {
		if !strings.Contains(prompt, required) {
			t.Errorf("default prompt should contain %q", required)
		}
	}

	// Проверяем что промпт содержит примеры на русском
	russianExamples := []string{
		"через 20 минут",
		"в понедельник",
		"каждую среду",
		"каждое 28 число",
	}

	for _, example := range russianExamples {
		if !strings.Contains(prompt, example) {
			t.Errorf("default prompt should contain Russian example %q", example)
		}
	}
}

// ===========================================
// Тесты загрузки системного промпта
// ===========================================

func TestGetSystemPrompt_DefaultFallback(t *testing.T) {
	// Сброс sync.Once для повторной инициализации
	systemPromptOnce = sync.Once{}
	systemPrompt = ""

	// Вызываем с несуществующим путем (используется дефолт)
	prompt := getSystemPrompt()

	if prompt == "" {
		t.Error("system prompt should not be empty")
	}

	// Должен быть равен дефолтному
	if prompt != getDefaultSystemPrompt() {
		t.Error("should use default prompt when file not found")
	}
}

func TestGetSystemPrompt_FromFile(t *testing.T) {
	// Создаем временную директорию
	tmpDir := t.TempDir()
	configDir := tmpDir + "/config/prompts"
	err := os.MkdirAll(configDir, 0755)
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	testPrompt := "This is a test prompt for testing purposes"
	promptPath := configDir + "/system_prompt.txt"

	err = os.WriteFile(promptPath, []byte(testPrompt), 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Сохраняем текущую директорию
	oldDir, _ := os.Getwd()
	defer os.Chdir(oldDir)

	// Меняем директорию на временную
	os.Chdir(tmpDir)

	// Сброс sync.Once
	systemPromptOnce = sync.Once{}
	systemPrompt = ""

	// Загружаем промпт
	prompt := getSystemPrompt()

	if prompt != testPrompt {
		t.Errorf("getSystemPrompt() = %q, want %q", prompt, testPrompt)
	}
}

// ===========================================
// Integration тесты (требуют реальный LLM)
// ===========================================

// skipIfNoLLM пропускает тест если нет доступа к LLM
func skipIfNoLLM(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode (-short flag)")
	}

	if err := config.Init(); err != nil {
		t.Skip("Skipping: failed to init config:", err)
	}

	if config.AppConfig.OPENAI_BASE_URL == "" && config.AppConfig.OPENAI_API_KEY == "" {
		t.Skip("Skipping: no LLM configuration found. Set OPENAI_BASE_URL or OPENAI_API_KEY in .env")
	}
}

func TestLLMService_ParseReminder_RelativeTime(t *testing.T) {
	skipIfNoLLM(t)

	service := NewLLMService()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	tests := []struct {
		name            string
		input           string
		expectType      string
		expectMinOffset bool
		expectDayOffset bool
	}{
		{
			name:            "через минуты",
			input:           "через 20 минут позвонить руководителю",
			expectType:      "one_time",
			expectMinOffset: true,
		},
		{
			name:            "завтра",
			input:           "завтра в 14 — в налоговую",
			expectType:      "one_time",
			expectDayOffset: true,
		},
		{
			name:       "сегодня в конкретное время",
			input:      "в 13:30 — обед",
			expectType: "one_time",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := service.ParseReminder(ctx, tt.input, "", "")
			if err != nil {
				t.Fatalf("ParseReminder() error = %v", err)
			}

			if resp.Status != "success" {
				t.Errorf("Status = %q, want %q. Error: %s", resp.Status, "success", resp.Error)
			}

			if resp.Type != tt.expectType {
				t.Errorf("Type = %q, want %q", resp.Type, tt.expectType)
			}

			if resp.Description == "" {
				t.Error("Description should not be empty")
			}

			if resp.Timespec == nil {
				t.Fatal("Timespec should not be nil")
			}

			// Проверяем наличие offset если ожидается
			if tt.expectMinOffset && resp.Timespec.OffsetMinutes == 0 {
				t.Error("Expected non-zero offset_minutes")
			}

			if tt.expectDayOffset && resp.Timespec.OffsetDays == 0 {
				t.Error("Expected non-zero offset_days")
			}

			t.Logf("✓ Input: %s", tt.input)
			t.Logf("  Description: %s", resp.Description)
			t.Logf("  Type: %s", resp.Type)
			t.Logf("  TimeSpec Type: %s", resp.Timespec.Type)
		})
	}
}

func TestLLMService_ParseReminder_Weekday(t *testing.T) {
	skipIfNoLLM(t)

	service := NewLLMService()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	tests := []struct {
		name            string
		input           string
		expectedWeekday string
	}{
		{
			name:            "понедельник",
			input:           "в понедельник в 18 — в поликлинику",
			expectedWeekday: "monday",
		},
		{
			name:            "среда утром",
			input:           "в среду утром — оформить документы",
			expectedWeekday: "wednesday",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := service.ParseReminder(ctx, tt.input, "", "")
			if err != nil {
				t.Fatalf("ParseReminder() error = %v", err)
			}

			if resp.Status != "success" {
				t.Errorf("Status = %q, want success", resp.Status)
			}

			if resp.Type != "one_time" {
				t.Errorf("Type = %q, want one_time", resp.Type)
			}

			if resp.Timespec == nil {
				t.Fatal("Timespec should not be nil")
			}

			if resp.Timespec.Weekday != tt.expectedWeekday {
				t.Errorf("Weekday = %q, want %q", resp.Timespec.Weekday, tt.expectedWeekday)
			}

			t.Logf("✓ Input: %s", tt.input)
			t.Logf("  Weekday: %s", resp.Timespec.Weekday)
		})
	}
}

func TestLLMService_ParseReminder_Recurring(t *testing.T) {
	skipIfNoLLM(t)

	service := NewLLMService()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	tests := []struct {
		name            string
		input           string
		expectedPattern string
		expectFilters   bool
	}{
		{
			name:            "ежедневно",
			input:           "каждый день в 18 — домой",
			expectedPattern: "daily",
		},
		{
			name:            "еженедельно",
			input:           "каждую среду в 17:30 — на тренировку",
			expectedPattern: "weekly",
		},
		{
			name:            "по будням",
			input:           "по будням в 10 — планёрка",
			expectedPattern: "daily",
			expectFilters:   true,
		},
		{
			name:            "ежемесячно",
			input:           "каждое 28 число в 20 — оплатить интернет",
			expectedPattern: "monthly",
		},
		{
			name:            "ежегодно",
			input:           "каждое 30 мая — подарок на годовщину",
			expectedPattern: "yearly",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := service.ParseReminder(ctx, tt.input, "", "")
			if err != nil {
				t.Fatalf("ParseReminder() error = %v", err)
			}

			if resp.Status != "success" {
				t.Errorf("Status = %q, want success", resp.Status)
			}

			if resp.Type != "recurring" {
				t.Errorf("Type = %q, want recurring", resp.Type)
			}

			if resp.Recurrence == nil {
				t.Fatal("Recurrence should not be nil for recurring reminders")
			}

			if resp.Recurrence.Pattern != tt.expectedPattern {
				t.Errorf("Pattern = %q, want %q", resp.Recurrence.Pattern, tt.expectedPattern)
			}

			if tt.expectFilters && len(resp.Recurrence.Filters) == 0 {
				t.Error("Expected filters for weekdays pattern")
			}

			t.Logf("✓ Input: %s", tt.input)
			t.Logf("  Pattern: %s", resp.Recurrence.Pattern)
			if len(resp.Recurrence.Filters) > 0 {
				t.Logf("  Filters: %v", resp.Recurrence.Filters)
			}
		})
	}
}

func TestLLMService_ParseReminder_AllExamples(t *testing.T) {
	skipIfNoLLM(t)

	service := NewLLMService()

	// Все примеры из задания
	testCases := []struct {
		input        string
		expectedType string
	}{
		{"через 20 минут позвонить руководителю", "one_time"},
		{"в понедельник в 18 — в поликлинику", "one_time"},
		{"в 13:30 — обед", "one_time"},
		{"завтра в 14 — в налоговую", "one_time"},
		{"16 сентября в 10:20 — на почту", "one_time"},
		{"17.04.2017 в 9:15 — поздравить коллегу с днём рождения", "one_time"},
		{"в среду утром — оформить документы", "one_time"},
		{"9 мая в 19:00 — купить билеты", "one_time"},
		{"каждый день в 18 — домой", "recurring"},
		{"каждую среду в 17:30 — на тренировку", "recurring"},
		{"по будням в 10 — планёрка", "recurring"},
		{"каждое 28 число в 20 — оплатить интернет", "recurring"},
		{"каждое 30 мая — подарок на годовщину", "recurring"},
	}

	for i, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			resp, err := service.ParseReminder(ctx, tc.input, "", "")
			if err != nil {
				t.Fatalf("Test %d failed: %v", i+1, err)
			}

			if resp.Status != "success" {
				t.Errorf("Test %d: Status = %q, want success. Error: %s", i+1, resp.Status, resp.Error)
			}

			if resp.Type != tc.expectedType {
				t.Errorf("Test %d: Type = %q, want %q", i+1, resp.Type, tc.expectedType)
			}

			if resp.Description == "" {
				t.Errorf("Test %d: Description is empty", i+1)
			}

			t.Logf("✓ Test %d PASSED", i+1)
			t.Logf("  Input: %s", tc.input)
			t.Logf("  Output: %s (type: %s)", resp.Description, resp.Type)
		})
	}
}

// ===========================================
// Тесты обработки ошибок
// ===========================================

func TestLLMService_ParseReminder_EmptyInput(t *testing.T) {
	skipIfNoLLM(t)

	service := NewLLMService()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Пустой input - LLM должен вернуть ошибку или корректно обработать
	resp, err := service.ParseReminder(ctx, "", "", "")

	// Не должно быть Go ошибки
	if err != nil {
		t.Logf("Got error for empty input: %v (acceptable)", err)
		return
	}

	// Если ответ получен, проверяем что LLM обработал корректно
	if resp != nil {
		t.Logf("LLM response for empty input: status=%s", resp.Status)
	}
}

func TestLLMService_ParseReminder_ContextTimeout(t *testing.T) {
	skipIfNoLLM(t)

	service := NewLLMService()

	// Создаем контекст с очень коротким таймаутом
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()

	// Даем время на срабатывание таймаута
	time.Sleep(10 * time.Millisecond)

	_, err := service.ParseReminder(ctx, "через 20 минут позвонить", "", "")

	if err == nil {
		t.Error("Expected error due to context timeout, got nil")
	}

	if !strings.Contains(err.Error(), "context") && !strings.Contains(err.Error(), "deadline") {
		t.Logf("Got error (may not be context-related): %v", err)
	}
}

func TestLLMService_ParseReminder_InvalidJSON(t *testing.T) {
	// Этот тест проверяет обработку невалидного JSON от LLM
	// Но мы не можем заставить реальный LLM вернуть невалидный JSON
	// Поэтому тестируем только cleanJSONResponse с плохим вводом

	badInputs := []string{
		"not json at all",
		"{incomplete",
		"}wrong",
		"```json\n{bad: json}\n```",
	}

	for _, input := range badInputs {
		cleaned := cleanJSONResponse(input)
		// Просто проверяем что функция не паникует
		t.Logf("Cleaned %q -> %q", input, cleaned)
	}
}

// ===========================================
// Benchmark тесты
// ===========================================

func BenchmarkCleanJSONResponse(b *testing.B) {
	input := "```json\n{\"status\": \"success\", \"data\": \"test\"}\n```"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = cleanJSONResponse(input)
	}
}

func BenchmarkGetSystemPrompt(b *testing.B) {
	// Первый вызов для инициализации
	_ = getSystemPrompt()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = getSystemPrompt()
	}
}
