// Package config содержит конфигурацию приложения LLM API.
//
// Конфигурация загружается из переменных окружения с использованием
// библиотеки cleanenv. Все параметры имеют значения по умолчанию,
// кроме OPENAI_API_KEY, который обязателен для большинства LLM провайдеров.
//
// Поддерживаемые LLM провайдеры:
//   - OpenAI (https://api.openai.com/v1)
//   - OpenRouter (https://openrouter.ai/api/v1/)
//   - Groq (https://api.groq.com/openai/v1)
//   - Ollama (http://localhost:11434/v1) - не требует API ключа
//
// Пример использования:
//
//	if err := config.Init(); err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println(config.AppConfig.Port) // "8080"
package config

import (
	cleanenv "github.com/ilyakaznacheev/cleanenv"
)

// Config содержит все настройки приложения.
//
// Структура использует теги env для автоматического чтения
// переменных окружения и env-default для значений по умолчанию.
//
// Переменные окружения:
//   - HOST: адрес для привязки сервера (по умолчанию "0.0.0.0")
//   - PORT: порт для прослушивания (по умолчанию "8080")
//   - OPENAI_API_KEY: API ключ для LLM провайдера
//   - OPENAI_BASE_URL: базовый URL для API LLM
//   - OPENAI_MODEL: название модели для использования
type Config struct {
	// Host - адрес для привязки HTTP-сервера.
	// По умолчанию "0.0.0.0" (все интерфейсы).
	Host string `env:"HOST" env-default:"0.0.0.0"`

	// Port - порт для прослушивания HTTP-запросов.
	// По умолчанию "8080".
	Port string `env:"PORT" env-default:"8080"`

	// OPENAI_API_KEY - ключ аутентификации для LLM API.
	// Обязателен для OpenAI, OpenRouter, Groq.
	// Для Ollama можно оставить пустым (будет использован "ollama").
	OPENAI_API_KEY string `env:"OPENAI_API_KEY"`

	// OPENAI_BASE_URL - базовый URL для OpenAI-совместимого API.
	// По умолчанию используется OpenRouter.
	// Примеры:
	//   - https://api.openai.com/v1 (OpenAI)
	//   - https://openrouter.ai/api/v1/ (OpenRouter)
	//   - https://api.groq.com/openai/v1 (Groq)
	//   - http://localhost:11434/v1 (Ollama)
	OPENAI_BASE_URL string `env:"OPENAI_BASE_URL" env-default:"https://openrouter.ai/api/v1/"`

	// OPENAI_MODEL - название модели для парсинга напоминаний.
	// По умолчанию используется бесплатная модель Google Gemma на OpenRouter.
	// Примеры моделей:
	//   - google/gemma-3-27b-it:free (OpenRouter, бесплатно)
	//   - gpt-4o-mini (OpenAI)
	//   - llama-3.1-70b-versatile (Groq)
	//   - llama3.2 (Ollama)
	OPENAI_MODEL string `env:"OPENAI_MODEL" env-default:"google/gemma-3-27b-it:free"`
}

// AppConfig - глобальная переменная с конфигурацией приложения.
// Инициализируется функцией Init() и используется во всех компонентах.
var AppConfig Config

// Init загружает конфигурацию из переменных окружения.
//
// Функция читает все переменные окружения, указанные в структуре Config,
// и заполняет глобальную переменную AppConfig.
//
// Возвращает ошибку, если чтение переменных окружения не удалось.
//
// Пример:
//
//	if err := config.Init(); err != nil {
//	    log.Fatalf("Failed to initialize configuration: %v", err)
//	}
func Init() error {
	err := cleanenv.ReadEnv(&AppConfig)
	if err != nil {
		return err
	}
	return nil
}
