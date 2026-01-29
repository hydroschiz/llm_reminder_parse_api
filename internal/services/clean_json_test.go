package services

import (
	"testing"
)

// Тест улучшенной функции cleanJSONResponse
func TestCleanJSONResponse_Advanced(t *testing.T) {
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
			name:     "json with text before",
			input:    "Okay, here is the JSON:\n{\"status\": \"success\"}",
			expected: `{"status": "success"}`,
		},
		{
			name:     "json with text after",
			input:    "{\"status\": \"success\"}\nThis is the result.",
			expected: `{"status": "success"}`,
		},
		{
			name:     "json with text before and after",
			input:    "The result is:\n{\"status\": \"success\"}\nDone!",
			expected: `{"status": "success"}`,
		},
		{
			name:     "nested json",
			input:    `{"status": "success", "data": {"key": "value"}}`,
			expected: `{"status": "success", "data": {"key": "value"}}`,
		},
		{
			name:     "json with nested braces in string",
			input:    `{"description": "позвонить {кому-то}", "status": "success"}`,
			expected: `{"description": "позвонить {кому-то}", "status": "success"}`,
		},
		{
			name:     "complex json with explanation",
			input:    "Okay, I understand. Here's the JSON:\n```json\n{\"status\": \"success\", \"type\": \"one_time\"}\n```\nThis represents a one-time reminder.",
			expected: `{"status": "success", "type": "one_time"}`,
		},
		{
			name:     "json with markdown and text",
			input:    "Sure! ```json\n{\"status\": \"success\"}\n``` Hope this helps!",
			expected: `{"status": "success"}`,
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

// Benchmark улучшенной функции
func BenchmarkCleanJSONResponse_Advanced(b *testing.B) {
	input := "Here is the result:\n```json\n{\"status\": \"success\", \"data\": {\"nested\": \"value\"}}\n```\nDone!"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = cleanJSONResponse(input)
	}
}
