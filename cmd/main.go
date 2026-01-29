// Package main является точкой входа для LLM API сервиса.
//
// LLM API - это REST API сервис для парсинга естественного языка напоминаний
// (на русском языке) в структурированный JSON с использованием LLM (Large Language Models).
//
// Основные возможности:
//   - Парсинг относительного времени ("через 20 минут", "завтра в 14:00")
//   - Парсинг дней недели ("в понедельник в 18:00")
//   - Парсинг абсолютных дат ("16 сентября в 10:20")
//   - Парсинг повторяющихся напоминаний ("каждый день в 18:00")
//
// Сервер использует Fiber v2 как HTTP-фреймворк и поддерживает
// различные LLM провайдеры (OpenAI, OpenRouter, Ollama, Groq).
//
// Пример запуска:
//
//	go run cmd/main.go
//
// Или через Docker:
//
//	docker build -t llm_api .
//	docker run -p 8080:8080 --env-file .env llm_api
package main

import (
	"fmt"
	"llm_api/config"
	"llm_api/internal/router"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/joho/godotenv"
)

// main инициализирует и запускает HTTP-сервер.
//
// Процесс инициализации:
//  1. Загрузка переменных окружения из .env файла (опционально)
//  2. Инициализация конфигурации приложения
//  3. Создание Fiber приложения с middleware
//  4. Регистрация маршрутов API
//  5. Запуск HTTP-сервера
//
// Middleware:
//   - logger: логирование всех HTTP-запросов
//   - recover: восстановление после паник
//   - requestid: добавление уникального ID к каждому запросу
//   - cors: настройка Cross-Origin Resource Sharing
func main() {
	// Загрузка переменных окружения из .env файла
	// Файл .env опционален - переменные могут быть переданы напрямую через окружение
	if err := godotenv.Load(".env"); err != nil {
		log.Printf("Note: .env file not found, using environment variables")
	}

	// Инициализация конфигурации приложения
	// Читает переменные окружения и заполняет структуру AppConfig
	if err := config.Init(); err != nil {
		log.Fatalf("Failed to initialize configuration: %v", err)
	}

	// Создание нового Fiber приложения
	// Fiber - высокопроизводительный HTTP-фреймворк, вдохновлённый Express.js
	app := fiber.New()

	// Подключение middleware
	app.Use(logger.New())    // Логирование запросов в stdout
	app.Use(recover.New())   // Восстановление после паник
	app.Use(requestid.New()) // Генерация уникальных ID для трейсинга

	// Настройка CORS для кросс-доменных запросов
	// Разрешает запросы с любых источников (для API)
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))

	// Регистрация маршрутов API
	router.SetupRoutes(app)

	// Запуск HTTP-сервера
	// Адрес формируется из конфигурации (HOST:PORT)
	log.Fatal(app.Listen(fmt.Sprintf("%s:%s", config.AppConfig.Host, config.AppConfig.Port)))
}
