// Package handlers содержит HTTP-обработчики для LLM API сервиса.
//
// Обработчики реализуют бизнес-логику HTTP-эндпоинтов,
// включая валидацию входных данных, вызов сервисов и формирование ответов.
//
// Архитектура:
//
//	HTTP Request → Handler → Service → LLM API
//	                 ↓
//	HTTP Response ← Handler ← Service ← LLM API
//
// Обработчики не содержат бизнес-логику парсинга - она делегируется
// в services.LLMService для соблюдения принципа единственной ответственности.
package handlers

import (
	"llm_api/internal/models"
	"llm_api/internal/services"

	"github.com/gofiber/fiber/v2"
)

// ReminderHandler обрабатывает HTTP-запросы связанные с напоминаниями.
//
// Структура содержит зависимости, необходимые для обработки запросов,
// в частности LLMService для взаимодействия с языковой моделью.
//
// Пример использования:
//
//	handler := handlers.NewReminderHandler()
//	app.Post("/parse-reminder", handler.ParseReminder)
type ReminderHandler struct {
	// llmService - сервис для взаимодействия с LLM
	llmService *services.LLMService
}

// NewReminderHandler создаёт новый экземпляр ReminderHandler.
//
// Функция-конструктор инициализирует все зависимости обработчика,
// включая LLMService с настройками из конфигурации приложения.
//
// Возвращает готовый к использованию обработчик.
//
// Пример:
//
//	handler := handlers.NewReminderHandler()
func NewReminderHandler() *ReminderHandler {
	return &ReminderHandler{
		llmService: services.NewLLMService(),
	}
}

// ParseReminder обрабатывает POST /api/v1/parse-reminder.
//
// Эндпоинт принимает текст напоминания на естественном языке (русском)
// и возвращает структурированный JSON с разобранной информацией.
//
// Тело запроса (JSON):
//
//	{
//	  "text": "завтра в 14 — в налоговую",
//	  "user_timezone": "+07:00",        // опционально
//	  "user_datetime": "2025-12-05 00:42" // опционально
//	}
//
// Успешный ответ (200 OK):
//
//	{
//	  "status": "success",
//	  "reminder": {
//	    "description": "в налоговую",
//	    "type": "one_time",
//	    "time_spec": { ... }
//	  }
//	}
//
// Ответ с ошибкой (400/500):
//
//	{
//	  "status": "error",
//	  "error": {
//	    "code": "EMPTY_TEXT",
//	    "message": "Text is required"
//	  }
//	}
//
// Коды ошибок:
//   - INVALID_JSON: невалидный JSON в теле запроса
//   - EMPTY_TEXT: пустое поле text
//   - LLM_ERROR: ошибка взаимодействия с LLM
//   - LLM_PARSE_ERROR: LLM не смог распарсить текст
func (h *ReminderHandler) ParseReminder(c *fiber.Ctx) error {
	// Парсим JSON тело запроса в структуру
	var req models.ParseReminderRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ReminderResponse{
			Status: "error",
			Error: &models.ErrorDetail{
				Code:    "INVALID_JSON",
				Message: "Invalid request body",
			},
		})
	}

	// Валидация: текст напоминания обязателен
	if req.Text == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.ReminderResponse{
			Status: "error",
			Error: &models.ErrorDetail{
				Code:    "EMPTY_TEXT",
				Message: "Text is required",
			},
		})
	}

	// Вызываем LLM сервис для парсинга текста напоминания
	// Передаём контекст запроса для корректного timeout/cancellation
	llmResp, err := h.llmService.ParseReminder(c.Context(), req.Text, req.UserTimezone, req.UserDatetime)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ReminderResponse{
			Status: "error",
			Error: &models.ErrorDetail{
				Code:    "LLM_ERROR",
				Message: err.Error(),
			},
		})
	}

	// Проверяем статус ответа от LLM
	// LLM может вернуть status: "error" если не понял запрос
	if llmResp.Status != "success" {
		errorMsg := "LLM could not parse the reminder"
		if llmResp.Error != "" {
			errorMsg = llmResp.Error
		}
		return c.Status(fiber.StatusOK).JSON(models.ReminderResponse{
			Status: "error",
			Error: &models.ErrorDetail{
				Code:    "LLM_PARSE_ERROR",
				Message: errorMsg,
			},
		})
	}

	// Конвертируем внутренний формат LLM ответа в публичный API формат
	reminder := convertLLMResponseToReminder(llmResp)

	// Возвращаем успешный ответ с распарсенным напоминанием
	return c.Status(fiber.StatusOK).JSON(models.ReminderResponse{
		Status:   "success",
		Reminder: reminder,
	})
}

// convertLLMResponseToReminder конвертирует внутренний LLMResponse в публичный Reminder.
//
// Функция выполняет маппинг между внутренним форматом ответа LLM
// и публичным API форматом. Это позволяет изменять внутренний формат
// без влияния на публичный API.
//
// Конвертируемые поля:
//   - Description: описание напоминания (без изменений)
//   - Type: тип напоминания (one_time/recurring)
//   - TimeSpec: спецификация времени (прямое копирование)
//   - Recurrence: информация о повторении (маппинг полей)
//
// Параметры:
//   - llmResp: ответ от LLM сервиса
//
// Возвращает:
//   - *models.Reminder: структурированное напоминание для API ответа
func convertLLMResponseToReminder(llmResp *models.LLMResponse) *models.Reminder {
	reminder := &models.Reminder{
		Description: llmResp.Description,
		Type:        llmResp.Type,
		TimeSpec:    llmResp.Timespec, // Прямое копирование TimeSpec
	}

	// Конвертируем RecurrenceSpec в RecurrenceInfo если есть
	if llmResp.Recurrence != nil {
		reminder.Recurrence = &models.RecurrenceInfo{
			Pattern:      llmResp.Recurrence.Pattern,
			Interval:     llmResp.Recurrence.Interval,
			Filters:      llmResp.Recurrence.Filters,
			IntervalUnit: llmResp.Recurrence.IntervalUnit,
			WeekOfMonth:  llmResp.Recurrence.WeekOfMonth,
			DayPosition:  llmResp.Recurrence.DayPosition,
		}
	}

	return reminder
}

// HealthCheck обрабатывает GET /api/v1/health.
//
// Эндпоинт для проверки работоспособности сервиса.
// Используется load balancer'ами, мониторингом и оркестраторами
// контейнеров для определения готовности сервиса.
//
// Успешный ответ (200 OK):
//
//	{
//	  "status": "ok"
//	}
//
// Эндпоинт всегда возвращает 200 OK если сервис запущен.
// Для более детальной проверки (например, соединения с LLM)
// можно расширить этот метод.
func (h *ReminderHandler) HealthCheck(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "ok",
	})
}
