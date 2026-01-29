// Package models содержит модели данных для LLM API сервиса.
//
// Пакет определяет структуры для:
//   - HTTP запросов и ответов (ParseReminderRequest, ReminderResponse)
//   - Доменных моделей (Reminder, TimeSpec, RecurrenceInfo)
//   - Внутренних структур для работы с LLM (LLMResponse, RecurrenceSpec)
//
// Архитектура моделей:
//
//	┌─────────────────────────┐
//	│  ParseReminderRequest   │  ← Входящий HTTP запрос
//	└───────────┬─────────────┘
//	            │
//	            ▼
//	┌─────────────────────────┐
//	│      LLMResponse        │  ← Внутренний формат от LLM
//	└───────────┬─────────────┘
//	            │ (конвертация в handlers)
//	            ▼
//	┌─────────────────────────┐
//	│   ReminderResponse      │  → Исходящий HTTP ответ
//	│   └── Reminder          │
//	│       ├── TimeSpec      │
//	│       └── RecurrenceInfo│
//	└─────────────────────────┘
//
// Разделение на внутренние (LLM*) и публичные (Reminder*) структуры
// позволяет изменять формат взаимодействия с LLM без влияния на API.
package models

// ============================================================================
// HTTP Request/Response Models
// ============================================================================

// ParseReminderRequest представляет входящий запрос на парсинг напоминания.
//
// Поля:
//   - Text: обязательный текст напоминания на русском языке
//   - UserTimezone: опциональная временная зона пользователя
//   - UserDatetime: опциональное текущее время пользователя
//
// Контекст времени (UserTimezone и UserDatetime) помогает LLM
// корректно интерпретировать относительные выражения времени
// ("сегодня", "завтра", "через час").
//
// Пример JSON:
//
//	{
//	  "text": "завтра в 14 — в налоговую",
//	  "user_timezone": "+07:00",
//	  "user_datetime": "2025-12-05 00:42"
//	}
type ParseReminderRequest struct {
	// Text - текст напоминания на естественном языке.
	// Обязательное поле. Примеры:
	//   - "через 20 минут позвонить"
	//   - "завтра в 14 — в налоговую"
	//   - "каждую среду в 17:30 — тренировка"
	Text string `json:"text" binding:"required"`

	// UserTimezone - временная зона пользователя.
	// Опционально. Форматы:
	//   - UTC offset: "+07:00", "-05:00"
	//   - IANA name: "Europe/Moscow", "Asia/Krasnoyarsk"
	UserTimezone string `json:"user_timezone,omitempty"`

	// UserDatetime - текущие дата и время пользователя.
	// Опционально. Формат: "YYYY-MM-DD HH:MM"
	// Пример: "2025-12-05 00:42"
	UserDatetime string `json:"user_datetime,omitempty"`
}

// ReminderResponse представляет ответ API на запрос парсинга.
//
// Структура содержит либо успешный результат (Reminder),
// либо информацию об ошибке (Error), но не оба одновременно.
//
// Успешный ответ:
//
//	{
//	  "status": "success",
//	  "reminder": { ... }
//	}
//
// Ответ с ошибкой:
//
//	{
//	  "status": "error",
//	  "error": {
//	    "code": "EMPTY_TEXT",
//	    "message": "Text is required"
//	  }
//	}
type ReminderResponse struct {
	// Status - статус обработки запроса.
	// Возможные значения: "success", "error"
	Status string `json:"status"`

	// Reminder - распарсенное напоминание.
	// Присутствует только при status="success"
	Reminder *Reminder `json:"reminder,omitempty"`

	// Error - детали ошибки.
	// Присутствует только при status="error"
	Error *ErrorDetail `json:"error,omitempty"`
}

// ErrorDetail содержит информацию об ошибке.
//
// Используется для структурированного представления ошибок в API.
// Код ошибки позволяет клиентам программно обрабатывать различные
// типы ошибок.
//
// Коды ошибок:
//   - INVALID_JSON: невалидный JSON в теле запроса
//   - EMPTY_TEXT: пустое поле text
//   - LLM_ERROR: ошибка взаимодействия с LLM
//   - LLM_PARSE_ERROR: LLM не смог распарсить текст
type ErrorDetail struct {
	// Code - машинно-читаемый код ошибки
	Code string `json:"code"`

	// Message - человеко-читаемое описание ошибки
	Message string `json:"message"`
}

// ============================================================================
// Domain Models (Public API)
// ============================================================================

// Reminder представляет структурированное напоминание.
//
// Это основная доменная модель, возвращаемая клиентам API.
// Содержит всю информацию, извлечённую из текста напоминания.
//
// Типы напоминаний:
//   - one_time: однократное напоминание
//   - recurring: повторяющееся напоминание
//
// Пример one_time:
//
//	{
//	  "description": "в налоговую",
//	  "type": "one_time",
//	  "time_spec": {
//	    "type": "relative",
//	    "offset_days": 1,
//	    "time": "14:00",
//	    "anchor": "today"
//	  }
//	}
//
// Пример recurring:
//
//	{
//	  "description": "тренировка",
//	  "type": "recurring",
//	  "time_spec": {
//	    "type": "weekday",
//	    "weekday": "wednesday",
//	    "time": "17:30"
//	  },
//	  "recurrence": {
//	    "pattern": "weekly",
//	    "interval": 1
//	  }
//	}
type Reminder struct {
	// Description - текстовое описание напоминания.
	// Извлекается из исходного текста, например:
	// "завтра в 14 — в налоговую" → "в налоговую"
	Description string `json:"description"`

	// Type - тип напоминания.
	// Возможные значения:
	//   - "one_time": однократное
	//   - "recurring": повторяющееся
	Type string `json:"type"`

	// TimeSpec - спецификация времени напоминания.
	// Содержит информацию о том, когда должно сработать напоминание.
	TimeSpec *TimeSpec `json:"time_spec,omitempty"`

	// Recurrence - информация о периодичности.
	// Присутствует только для type="recurring"
	Recurrence *RecurrenceInfo `json:"recurrence,omitempty"`
}

// TimeSpec определяет время срабатывания напоминания.
//
// Универсальная структура, поддерживающая различные способы
// указания времени:
//
// Типы TimeSpec:
//   - relative: относительное время ("через 20 минут", "завтра")
//   - weekday: день недели ("в понедельник", "в среду утром")
//   - absolute: конкретная дата ("16 сентября", "17.04.2017")
//   - monthly: ежемесячно ("каждое 28 число")
//   - yearly: ежегодно ("каждое 30 мая")
//
// Система Anchor + Offset:
// Для относительных времён используется точка отсчёта (anchor)
// и смещения (offset_*). Это позволяет вычислять время на клиенте.
//
// Примеры:
//
//	"через 20 минут" → anchor: "now", offset_minutes: 20
//	"завтра в 14:00" → anchor: "today", offset_days: 1, time: "14:00"
//	"в понедельник"  → type: "weekday", weekday: "monday"
type TimeSpec struct {
	// Type - тип спецификации времени.
	// Значения: "relative", "weekday", "absolute", "monthly", "yearly"
	Type string `json:"type"`

	// ========== Точка отсчета ==========

	// Anchor - точка отсчёта для относительного времени.
	// Значения:
	//   - "now": текущий момент (для offset_minutes, offset_hours)
	//   - "today": начало текущего дня (для offset_days с time)
	//   - "current_week": текущая неделя
	//   - "next_week": следующая неделя
	//   - "YYYY-MM-DD": конкретная дата
	//   - "YYYY-MM-DD HH:MM": конкретный момент
	Anchor string `json:"anchor,omitempty"`

	// ========== Offsets (смещения) ==========

	// OffsetMinutes - смещение в минутах.
	// Пример: "через 20 минут" → 20
	OffsetMinutes int `json:"offset_minutes,omitempty"`

	// OffsetHours - смещение в часах.
	// Пример: "через 2 часа" → 2
	OffsetHours int `json:"offset_hours,omitempty"`

	// OffsetDays - смещение в днях.
	// Пример: "через 3 дня" → 3, "завтра" → 1
	OffsetDays int `json:"offset_days,omitempty"`

	// OffsetWeeks - смещение в неделях.
	// Пример: "через 2 недели" → 2
	OffsetWeeks int `json:"offset_weeks,omitempty"`

	// OffsetMonths - смещение в месяцах.
	// Пример: "через 3 месяца" → 3
	OffsetMonths int `json:"offset_months,omitempty"`

	// OffsetYears - смещение в годах.
	// Пример: "через год" → 1
	OffsetYears int `json:"offset_years,omitempty"`

	// ========== Направление смещения ==========

	// OffsetDirection - направление смещения.
	// Значения:
	//   - "after" (по умолчанию): после точки отсчёта
	//   - "before": до точки отсчёта (для "за неделю до")
	OffsetDirection string `json:"offset_direction,omitempty"`

	// ========== Для weekday типа ==========

	// Weekday - день недели.
	// Значения: "monday", "tuesday", "wednesday", "thursday",
	// "friday", "saturday", "sunday"
	Weekday string `json:"weekday,omitempty"`

	// ========== Для monthly/yearly типа ==========

	// Date - дата в формате MM-DD или DD.MM.YYYY.
	// Примеры: "09-16" (16 сентября), "17.04.2017"
	Date string `json:"date,omitempty"`

	// DayOfMonth - число месяца (1-31).
	// Пример: "каждое 28 число" → 28
	DayOfMonth int `json:"day_of_month,omitempty"`

	// ========== Позиционирование ==========

	// WeekOfMonth - номер недели в месяце.
	// Значения: 1 (первая), 2 (вторая), 3 (третья), 4 (четвёртая), -1 (последняя)
	// Пример: "вторая пятница месяца" → 2
	WeekOfMonth int `json:"week_of_month,omitempty"`

	// DayPosition - позиция дня.
	// Значения: "first", "second", "third", "fourth", "last"
	// Пример: "последний день месяца" → "last"
	DayPosition string `json:"day_position,omitempty"`

	// ========== Время ==========

	// Time - конкретное время в формате HH:MM.
	// Примеры: "14:00", "09:15", "17:30"
	Time string `json:"time,omitempty"`

	// TimeOfDay - часть дня (если точное время не указано).
	// Значения: "morning", "afternoon", "evening"
	// Пример: "в среду утром" → "morning"
	TimeOfDay string `json:"time_of_day,omitempty"`
}

// RecurrenceInfo содержит информацию о периодичности повторения.
//
// Используется только для напоминаний типа "recurring".
// Определяет паттерн повторения и интервал.
//
// Паттерны:
//   - daily: каждый день
//   - weekly: каждую неделю
//   - monthly: каждый месяц
//   - yearly: каждый год
//   - custom: пользовательский интервал
//
// Примеры:
//
//	"каждый день" → pattern: "daily", interval: 1
//	"каждую среду" → pattern: "weekly", interval: 1
//	"каждую вторую пятницу" → pattern: "weekly", interval: 2
//	"по будням" → pattern: "daily", interval: 1, filters: ["weekdays"]
type RecurrenceInfo struct {
	// Pattern - паттерн повторения.
	// Значения: "daily", "weekly", "monthly", "yearly", "custom"
	Pattern string `json:"pattern"`

	// Interval - интервал повторения.
	// Значения: 1 (каждый), 2 (каждый второй), и т.д.
	// Пример: "каждую вторую пятницу" → 2
	Interval int `json:"interval"`

	// Filters - фильтры для ограничения повторений.
	// Значения: ["weekdays"] (только будни), ["weekends"] (только выходные)
	// Пример: "по будням" → ["weekdays"]
	Filters []string `json:"filters,omitempty"`

	// ========== Для сложных периодичностей ==========

	// IntervalUnit - единица интервала для pattern="custom".
	// Значения: "days", "weeks", "months", "years"
	IntervalUnit string `json:"interval_unit,omitempty"`

	// WeekOfMonth - номер недели в месяце для позиционирования.
	// Значения: 1, 2, 3, 4, -1 (последняя)
	// Пример: "каждую вторую пятницу месяца" → 2
	WeekOfMonth int `json:"week_of_month,omitempty"`

	// DayPosition - позиция дня для сложных паттернов.
	// Значения: "first", "second", "third", "fourth", "last"
	// Пример: "последний день каждого месяца" → "last"
	DayPosition string `json:"day_position,omitempty"`
}

// ============================================================================
// Internal LLM Models
// ============================================================================

// LLMResponse представляет сырой ответ от LLM.
//
// Это внутренняя структура, используемая для десериализации
// JSON-ответа от языковой модели. После парсинга конвертируется
// в публичную модель Reminder.
//
// Формат определяется системным промптом (config/prompts/system_prompt.txt).
//
// Пример JSON от LLM:
//
//	{
//	  "status": "success",
//	  "description": "в налоговую",
//	  "type": "one_time",
//	  "time_spec": { ... },
//	  "recurrence": null
//	}
type LLMResponse struct {
	// Status - статус парсинга.
	// Значения: "success", "error"
	Status string `json:"status"`

	// Description - извлечённое описание напоминания
	Description string `json:"description"`

	// Type - тип напоминания.
	// Значения: "one_time", "recurring"
	Type string `json:"type"`

	// Timespec - спецификация времени (переиспользует публичную структуру)
	Timespec *TimeSpec `json:"time_spec"`

	// Recurrence - спецификация периодичности
	Recurrence *RecurrenceSpec `json:"recurrence"`

	// Error - сообщение об ошибке (только при status="error")
	Error string `json:"error,omitempty"`
}

// RecurrenceSpec представляет спецификацию периодичности от LLM.
//
// Внутренняя структура, аналогичная RecurrenceInfo,
// но используемая для парсинга ответов LLM.
type RecurrenceSpec struct {
	// Pattern - паттерн повторения
	Pattern string `json:"pattern"`

	// Interval - интервал повторения
	Interval int `json:"interval"`

	// Filters - фильтры повторений
	Filters []string `json:"filters,omitempty"`

	// IntervalUnit - единица интервала
	IntervalUnit string `json:"interval_unit,omitempty"`

	// WeekOfMonth - номер недели в месяце
	WeekOfMonth int `json:"week_of_month,omitempty"`

	// DayPosition - позиция дня
	DayPosition string `json:"day_position,omitempty"`
}
