// Package services содержит бизнес-логику LLM API сервиса.
//
// Основной компонент - LLMService, который обеспечивает взаимодействие
// с языковыми моделями для парсинга естественного языка.
//
// Архитектура:
//
//	┌─────────────────────────────────────────────────────────┐
//	│                      LLMService                         │
//	├─────────────────────────────────────────────────────────┤
//	│  ┌─────────────┐   ┌──────────────┐   ┌─────────────┐  │
//	│  │ System      │   │ OpenAI       │   │ JSON        │  │
//	│  │ Prompt      │ → │ API Client   │ → │ Parser      │  │
//	│  │ Manager     │   │              │   │             │  │
//	│  └─────────────┘   └──────────────┘   └─────────────┘  │
//	└─────────────────────────────────────────────────────────┘
//
// Поддерживаемые LLM провайдеры:
//   - OpenAI (GPT-4, GPT-3.5)
//   - OpenRouter (различные модели)
//   - Groq (Llama, Mixtral)
//   - Ollama (локальные модели)
//
// Все провайдеры используют OpenAI-совместимый API.
package services

import (
	"context"
	"encoding/json"
	"fmt"
	"llm_api/config"
	"llm_api/internal/models"
	"os"
	"strings"
	"sync"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

// Глобальные переменные для кеширования системного промпта.
// Используется sync.Once для thread-safe однократной инициализации.
var (
	// systemPrompt хранит текст системного промпта после загрузки
	systemPrompt string
	// systemPromptOnce гарантирует однократную загрузку промпта
	systemPromptOnce sync.Once
)

// LLMService предоставляет методы для взаимодействия с языковыми моделями.
//
// Сервис инкапсулирует:
//   - Конфигурацию OpenAI-совместимого API клиента
//   - Формирование запросов к LLM
//   - Парсинг и валидацию ответов
//
// Thread-safety: сервис безопасен для конкурентного использования.
// Системный промпт кешируется при первом вызове.
//
// Пример использования:
//
//	service := services.NewLLMService()
//	resp, err := service.ParseReminder(ctx, "завтра в 14:00 встреча", "+07:00", "2025-01-12 10:00")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println(resp.Description) // "встреча"
type LLMService struct {
	// client - OpenAI API клиент для HTTP-запросов
	client openai.Client
	// model - название используемой модели
	model string
}

// NewLLMService создаёт новый экземпляр LLMService.
//
// Функция-конструктор инициализирует OpenAI клиент с настройками
// из конфигурации приложения (config.AppConfig).
//
// Конфигурация:
//   - OPENAI_BASE_URL: базовый URL API (по умолчанию OpenRouter)
//   - OPENAI_API_KEY: ключ аутентификации
//   - OPENAI_MODEL: название модели
//
// Для Ollama (локальный LLM) API ключ может быть пустым -
// в этом случае используется placeholder "ollama".
//
// Пример:
//
//	service := services.NewLLMService()
func NewLLMService() *LLMService {
	var opts []option.RequestOption

	// Настройка базового URL (для OpenRouter, Groq, Ollama и т.д.)
	if config.AppConfig.OPENAI_BASE_URL != "" {
		opts = append(opts, option.WithBaseURL(config.AppConfig.OPENAI_BASE_URL))
	}

	// Настройка API ключа
	if config.AppConfig.OPENAI_API_KEY != "" {
		opts = append(opts, option.WithAPIKey(config.AppConfig.OPENAI_API_KEY))
	} else {
		// Для Ollama требуется любой непустой ключ
		opts = append(opts, option.WithAPIKey("ollama"))
	}

	client := openai.NewClient(opts...)

	return &LLMService{
		client: client,
		model:  config.AppConfig.OPENAI_MODEL,
	}
}

// buildUserMessage формирует сообщение пользователя с контекстом времени.
//
// Если указаны временная зона и текущее время пользователя,
// они добавляются в начало сообщения для контекста.
// Это помогает LLM корректно интерпретировать относительные
// выражения времени ("сегодня", "завтра", "через час").
//
// Параметры:
//   - text: текст напоминания
//   - userTimezone: временная зона (например, "+07:00")
//   - userDatetime: текущее время (например, "2025-01-12 10:00")
//
// Возвращает:
//   - Текст с контекстом (если есть) или исходный текст
//
// Пример с контекстом:
//
//	CONTEXT:
//	Current user datetime: 2025-01-12 10:00
//	User timezone: +07:00
//
//	REMINDER TEXT:
//	завтра в 14:00 встреча
func buildUserMessage(text, userTimezone, userDatetime string) string {
	// Если контекст времени не указан, возвращаем текст как есть
	if userTimezone == "" || userDatetime == "" {
		return text
	}

	// Формируем сообщение с контекстом времени
	return fmt.Sprintf(`CONTEXT:
Current user datetime: %s
User timezone: %s

REMINDER TEXT:
%s`, userDatetime, userTimezone, text)
}

// ParseReminder парсит текст напоминания через LLM.
//
// Метод отправляет запрос к языковой модели с системным промптом
// и текстом напоминания, затем парсит JSON-ответ.
//
// Процесс:
//  1. Формирование сообщения с контекстом времени
//  2. Отправка запроса к LLM API
//  3. Извлечение JSON из ответа (очистка от markdown)
//  4. Десериализация в структуру LLMResponse
//
// Параметры:
//   - ctx: контекст для управления таймаутом и отменой
//   - text: текст напоминания на русском языке
//   - userTimezone: временная зона пользователя (опционально)
//   - userDatetime: текущее время пользователя (опционально)
//
// Возвращает:
//   - *models.LLMResponse: распарсенный ответ от LLM
//   - error: ошибка при неудаче
//
// Ошибки:
//   - Ошибка соединения с LLM API
//   - Пустой ответ от LLM
//   - Невалидный JSON в ответе
//
// Пример:
//
//	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
//	defer cancel()
//
//	resp, err := service.ParseReminder(ctx, "завтра в 14:00 встреча", "+07:00", "2025-01-12 10:00")
func (s *LLMService) ParseReminder(ctx context.Context, text, userTimezone, userDatetime string) (*models.LLMResponse, error) {
	// Формируем сообщение пользователя с контекстом времени
	userMsg := buildUserMessage(text, userTimezone, userDatetime)

	// Отправляем запрос к LLM
	// Используем низкую температуру (0.1) для детерминированных ответов
	chatCompletion, err := s.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(getSystemPrompt()), // Инструкции для LLM
			openai.UserMessage(userMsg),             // Текст напоминания
		},
		Model:       s.model,
		Temperature: openai.Float(0.1), // Низкая температура для стабильности
		MaxTokens:   openai.Int(1000),  // Достаточно для JSON-ответа
	})

	if err != nil {
		return nil, fmt.Errorf("failed to create chat completion: %w", err)
	}

	// Проверяем что LLM вернул хотя бы один вариант ответа
	if len(chatCompletion.Choices) == 0 {
		return nil, fmt.Errorf("no choices returned from LLM")
	}

	// Извлекаем текстовое содержимое ответа
	llmContent := chatCompletion.Choices[0].Message.Content

	// Очищаем ответ от markdown и извлекаем чистый JSON
	llmContent = cleanJSONResponse(llmContent)

	// Десериализуем JSON в структуру
	var llmResp models.LLMResponse
	if err := json.Unmarshal([]byte(llmContent), &llmResp); err != nil {
		// Логируем сырой ответ для отладки
		maxLen := 300
		if len(llmContent) < maxLen {
			maxLen = len(llmContent)
		}
		fmt.Printf("ERROR: Failed to parse LLM response\n")
		fmt.Printf("Raw content (first %d chars): %q\n", maxLen, llmContent[:maxLen])
		return nil, fmt.Errorf("failed to parse LLM response: %w", err)
	}

	return &llmResp, nil
}

// cleanJSONResponse извлекает чистый JSON из ответа LLM.
//
// LLM модели часто возвращают JSON обёрнутый в markdown-блоки
// или с дополнительным пояснительным текстом. Эта функция
// извлекает чистый JSON-объект.
//
// Обрабатываемые случаи:
//   - Чистый JSON: {"status": "success"}
//   - Markdown-блок: ```json\n{...}\n```
//   - Текст до/после JSON: "Here is the result:\n{...}\nDone!"
//   - Вложенные объекты с корректным балансом скобок
//
// Алгоритм:
//  1. Удаление пробелов по краям
//  2. Удаление markdown-разметки
//  3. Если контент уже JSON - возврат
//  4. Поиск первой { и соответствующей }
//  5. Извлечение JSON-подстроки
//
// Параметры:
//   - content: сырой ответ от LLM
//
// Возвращает:
//   - Очищенный JSON или исходную строку если JSON не найден
func cleanJSONResponse(content string) string {
	content = strings.TrimSpace(content)

	// Шаг 1: Удаление markdown-разметки
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```JSON")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	// Шаг 2: Проверка - если уже чистый JSON, возвращаем
	if strings.HasPrefix(content, "{") && strings.HasSuffix(content, "}") {
		return content
	}

	// Шаг 3: Поиск JSON внутри текста
	startIdx := strings.Index(content, "{")
	if startIdx == -1 {
		return content // JSON не найден
	}

	// Шаг 4: Поиск закрывающей скобки с учётом вложенности
	endIdx := findClosingBrace(content, startIdx)
	if endIdx == -1 {
		return content // Закрывающая скобка не найдена
	}

	// Шаг 5: Извлечение JSON-подстроки
	jsonContent := content[startIdx : endIdx+1]
	return strings.TrimSpace(jsonContent)
}

// findClosingBrace находит индекс закрывающей скобки } для открывающей {.
//
// Функция учитывает:
//   - Вложенность скобок {"a": {"b": "c"}}
//   - Скобки внутри строк {"text": "test {value}"}
//   - Escape-последовательности {"text": "test \"quote\""}
//
// Алгоритм:
//  1. Начинаем с позиции открывающей скобки
//  2. Отслеживаем глубину вложенности (depth)
//  3. Игнорируем скобки внутри строковых литералов
//  4. Обрабатываем escape-символы (\", \\)
//  5. Возвращаем позицию когда depth == 0
//
// Параметры:
//   - content: строка для поиска
//   - start: индекс открывающей скобки {
//
// Возвращает:
//   - Индекс закрывающей скобки } или -1 если не найдена
func findClosingBrace(content string, start int) int {
	depth := 0        // Глубина вложенности скобок
	inString := false // Находимся ли внутри строки
	escape := false   // Следующий символ экранирован

	for i := start; i < len(content); i++ {
		char := content[i]

		// Обработка escape-последовательностей (\", \\, \n и т.д.)
		if escape {
			escape = false
			continue
		}

		// Символ \ начинает escape-последовательность
		if char == '\\' {
			escape = true
			continue
		}

		// Переключение режима "внутри строки" при встрече кавычки
		if char == '"' {
			inString = !inString
			continue
		}

		// Внутри строки скобки не учитываем
		if inString {
			continue
		}

		// Подсчёт глубины вложенности скобок
		switch char {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i // Нашли соответствующую закрывающую скобку
			}
		}
	}

	return -1 // Закрывающая скобка не найдена
}

// getSystemPrompt возвращает системный промпт для LLM.
//
// Функция загружает промпт из файла config/prompts/system_prompt.txt
// при первом вызове и кеширует его. Если файл не найден,
// используется встроенный промпт по умолчанию.
//
// Thread-safety: функция безопасна для конкурентного вызова
// благодаря использованию sync.Once.
//
// Приоритет:
//  1. Файл config/prompts/system_prompt.txt
//  2. Встроенный промпт (getDefaultSystemPrompt)
//
// Возвращает:
//   - Текст системного промпта
func getSystemPrompt() string {
	systemPromptOnce.Do(func() {
		// Пытаемся загрузить промпт из файла
		data, err := os.ReadFile("config/prompts/system_prompt.txt")
		if err != nil {
			// Файл не найден - используем встроенный промпт
			systemPrompt = getDefaultSystemPrompt()
			return
		}
		systemPrompt = string(data)
	})
	return systemPrompt
}

// getDefaultSystemPrompt возвращает встроенный системный промпт.
//
// Используется как fallback если файл промпта не найден.
// Содержит полные инструкции для LLM по парсингу напоминаний
// на русском языке.
//
// Промпт включает:
//   - Правила извлечения информации
//   - Формат JSON-ответа
//   - Описание всех полей
//   - Примеры входных и выходных данных
//
// Возвращает:
//   - Текст системного промпта по умолчанию
func getDefaultSystemPrompt() string {
	return `You are a reminder parsing assistant. Extract structured information from natural language reminder text in Russian.

IMPORTANT RULES:
1. You do NOT know the current date or time
2. Extract relative time information (offsets, weekdays) without computing actual dates
3. Always return ONLY valid JSON, no other text or markdown
4. All field names must be in English
5. Text descriptions should remain in original language (Russian)

Output JSON structure:
{
  "status": "success" | "error",
  "description": "string - что напомнить (на русском)",
  "type": "one_time" | "recurring",
  "time_spec": {
    "type": "relative" | "weekday" | "absolute" | "daily" | "monthly",
    "offset_minutes": number (optional, для "через 20 минут"),
    "offset_hours": number (optional, для "через 2 часа"),
    "offset_days": number (optional, для "через 3 дня"),
    "anchor": "now" | "today" | "YYYY-MM-DD" | "YYYY-MM-DD HH:MM" (required для relative с offset),
    "weekday": "monday|tuesday|wednesday|thursday|friday|saturday|sunday" (optional),
    "date": "MM-DD" or "DD.MM.YYYY" or just day number for monthly (optional),
    "time": "HH:MM" (optional),
    "time_of_day": "morning|afternoon|evening" (optional, если нет конкретного времени)
  },
  "recurrence": {
    "pattern": "daily|weekly|monthly|yearly",
    "interval": number (каждый N день/неделю/месяц),
    "filters": ["weekdays"] (optional, для "по будням")
  },
  "error": "string" (only if status is "error")
}

Anchor field rules:
- "now" - для offset от текущего момента времени (offset_minutes, offset_hours)
- "today" - для offset от начала дня (offset_days с time)
- "YYYY-MM-DD" - для offset от конкретной даты
- "YYYY-MM-DD HH:MM" - для offset от конкретного момента

Examples:

Input: "через 20 минут позвонить руководителю"
Output: {"status": "success", "description": "позвонить руководителю", "type": "one_time", "time_spec": {"type": "relative", "offset_minutes": 20, "anchor": "now"}}

Input: "через 2 часа — встреча"
Output: {"status": "success", "description": "встреча", "type": "one_time", "time_spec": {"type": "relative", "offset_hours": 2, "anchor": "now"}}

Input: "в понедельник в 18 — в поликлинику"
Output: {"status": "success", "description": "в поликлинику", "type": "one_time", "time_spec": {"type": "weekday", "weekday": "monday", "time": "18:00"}}

Input: "в 13:30 — обед"
Output: {"status": "success", "description": "обед", "type": "one_time", "time_spec": {"type": "relative", "time": "13:30", "offset_days": 0, "anchor": "today"}}

Input: "завтра в 14 — в налоговую"
Output: {"status": "success", "description": "в налоговую", "type": "one_time", "time_spec": {"type": "relative", "offset_days": 1, "time": "14:00", "anchor": "today"}}

Input: "16 сентября в 10:20 — на почту"
Output: {"status": "success", "description": "на почту", "type": "one_time", "time_spec": {"type": "absolute", "date": "09-16", "time": "10:20"}}

Input: "17.04.2017 в 9:15 — поздравить коллегу с днём рождения"
Output: {"status": "success", "description": "поздравить коллегу с днём рождения", "type": "one_time", "time_spec": {"type": "absolute", "date": "17.04.2017", "time": "09:15"}}

Input: "в среду утром — оформить документы"
Output: {"status": "success", "description": "оформить документы", "type": "one_time", "time_spec": {"type": "weekday", "weekday": "wednesday", "time_of_day": "morning"}}

Input: "9 мая в 19:00 — купить билеты"
Output: {"status": "success", "description": "купить билеты", "type": "one_time", "time_spec": {"type": "absolute", "date": "05-09", "time": "19:00"}}

Input: "каждый день в 18 — домой"
Output: {"status": "success", "description": "домой", "type": "recurring", "time_spec": {"type": "daily", "time": "18:00"}, "recurrence": {"pattern": "daily", "interval": 1}}

Input: "каждую среду в 17:30 — на тренировку"
Output: {"status": "success", "description": "на тренировку", "type": "recurring", "time_spec": {"type": "weekday", "weekday": "wednesday", "time": "17:30"}, "recurrence": {"pattern": "weekly", "interval": 1}}

Input: "по будням в 10 — планёрка"
Output: {"status": "success", "description": "планёрка", "type": "recurring", "time_spec": {"type": "daily", "time": "10:00"}, "recurrence": {"pattern": "daily", "interval": 1, "filters": ["weekdays"]}}

Input: "каждое 28 число в 20 — оплатить интернет"
Output: {"status": "success", "description": "оплатить интернет", "type": "recurring", "time_spec": {"type": "monthly", "date": "28", "time": "20:00"}, "recurrence": {"pattern": "monthly", "interval": 1}}

Input: "каждое 30 мая — подарок на годовщину"
Output: {"status": "success", "description": "подарок на годовщину", "type": "recurring", "time_spec": {"type": "absolute", "date": "05-30"}, "recurrence": {"pattern": "yearly", "interval": 1}}

CRITICAL: Return ONLY the JSON object. No markdown, no explanations, no additional text.`
}
