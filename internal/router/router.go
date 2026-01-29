// Package router определяет HTTP-маршруты для LLM API сервиса.
//
// Маршруты организованы в версионированные группы (api/v1)
// для обеспечения обратной совместимости при обновлениях API.
//
// Доступные эндпоинты:
//   - GET  /api/v1/health        - проверка работоспособности сервиса
//   - POST /api/v1/parse-reminder - парсинг текста напоминания в JSON
//
// Пример использования:
//
//	app := fiber.New()
//	router.SetupRoutes(app)
//	app.Listen(":8080")
package router

import (
	"llm_api/internal/handlers"

	"github.com/gofiber/fiber/v2"
)

// SetupRoutes регистрирует все HTTP-маршруты приложения.
//
// Функция создаёт обработчики и привязывает их к соответствующим путям.
// Все маршруты группируются под префиксом /api/v1 для версионирования API.
//
// Зарегистрированные маршруты:
//
//	GET  /api/v1/health         - Health check endpoint
//	POST /api/v1/parse-reminder - Парсинг напоминания через LLM
//
// Параметры:
//   - app: экземпляр Fiber приложения для регистрации маршрутов
//
// Пример:
//
//	app := fiber.New()
//	router.SetupRoutes(app)
func SetupRoutes(app *fiber.App) {
	// Создание обработчика напоминаний с инжектированным LLM сервисом
	reminderHandler := handlers.NewReminderHandler()

	// Группировка маршрутов под /api/v1 для версионирования
	// Это позволяет в будущем добавить /api/v2 без breaking changes
	api := app.Group("/api/v1")

	// Health check - для мониторинга и load balancer проверок
	api.Get("/health", reminderHandler.HealthCheck)

	// Основной эндпоинт - парсинг естественного языка в структурированный JSON
	api.Post("/parse-reminder", reminderHandler.ParseReminder)
}
