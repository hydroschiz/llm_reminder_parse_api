# LLM API - Reminder Parsing Service

REST API сервис для парсинга напоминаний на естественном языке (русском) в структурированный JSON с использованием LLM (Large Language Models).

> 📖 **Подробная документация архитектуры:** [ARCHITECTURE.md](ARCHITECTURE.md)

## 🎯 Purpose

Converts human-readable reminder text into machine-readable structured data for reminder/calendar applications.

Example:
Input:  "завтра в 14 — в налоговую"
Output: {
  "description": "в налоговую",
  "type": "one_time",
  "time_spec": {
    "type": "relative",
    "offset_days": 1,
    "time": "14:00",
    "anchor": "today"
  }
}


## 🏗️ Architecture

### Project Structure

llm_api/
├── cmd/
│   └── main.go                    # Application entry point
├── config/
│   ├── config.go                  # Configuration management
│   └── prompts/
│       └── system_prompt.txt      # LLM system prompt
├── internal/
│   ├── handlers/
│   │   └── reminder.go            # HTTP request handlers
│   ├── models/
│   │   └── reminder.model.go      # Data structures
│   ├── router/
│   │   └── router.go              # Route definitions
│   └── services/
│       ├── llm.service.go         # LLM integration
│       ├── llm.service_test.go    # Service tests
│       ├── clean_json_test.go     # JSON parser tests
│       ├── debug_llm_test.go      # Debug utilities
│       └── README_TESTS.md        # Testing documentation
├── .env.example                   # Environment configuration template
├── Dockerfile                     # Container build instructions
├── go.mod                         # Go dependencies
├── RUN_TESTS.md                   # Test execution guide
└── TEST_RESULTS.md                # Test results summary


### Architecture Layers

┌─────────────────────────────────────────┐
│         HTTP Layer (Fiber)              │
│  ┌─────────────────────────────────┐   │
│  │  Router (router.go)             │   │
│  │  - /api/v1/health               │   │
│  │  - /api/v1/parse-reminder       │   │
│  └─────────────────────────────────┘   │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│      Handler Layer (handlers/)          │
│  ┌─────────────────────────────────┐   │
│  │  ReminderHandler                │   │
│  │  - ParseReminder()              │   │
│  │  - HealthCheck()                │   │
│  └─────────────────────────────────┘   │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│      Service Layer (services/)          │
│  ┌─────────────────────────────────┐   │
│  │  LLMService                     │   │
│  │  - ParseReminder()              │   │
│  │  - cleanJSONResponse()          │   │
│  └─────────────────────────────────┘   │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│      External LLM API                   │
│  - OpenAI / OpenRouter / Ollama        │
│  - Groq / Other OpenAI-compatible      │
└─────────────────────────────────────────┘


## 🚀 Quick Start

### Prerequisites

- Go 1.23+
- LLM provider (Ollama, OpenAI, Groq, or OpenRouter)

### Installation

1. Clone the repository:
bash
git clone <repository-url>
cd llm_api


2. Install dependencies:
bash
go mod download


3. Configure environment:
bash
cp .env.example .env
# Edit .env with your LLM provider settings


4. Run the service:
bash
go run cmd/main.go


Server starts at http://localhost:8080

### Docker

bash
# Build
docker build -t llm_api .

# Run
docker run -p 8080:8080 --env-file .env llm_api


## 📡 API Endpoints

### Health Check

http
GET /api/v1/health


Response:
json
{
  "status": "ok"
}


### Parse Reminder

http
POST /api/v1/parse-reminder
Content-Type: application/json

{
  "text": "завтра в 14 — в налоговую",
  "user_timezone": "+07:00",
  "user_datetime": "2025-12-05 00:42"
}


Response (Success):
json
{
  "status": "success",
  "reminder": {
    "description": "в налоговую",
    "type": "one_time",
    "time_spec": {
      "type": "relative",
      "offset_days": 1,
      "time": "14:00",
      "anchor": "today"
    }
  }
}


Response (Error):
json
{
  "status": "error",
  "error": {
    "code": "EMPTY_TEXT",
    "message": "Text is required"
  }
}


## ⚙️ Configuration

### Environment Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| HOST | Server host | 0.0.0.0 | No |
| PORT | Server port | 8080 | No |
| OPENAI_BASE_URL | LLM API endpoint | https://openrouter.ai/api/v1/ | No |
| OPENAI_API_KEY | LLM API key | - | Yes* |
| OPENAI_MODEL | Model name | google/gemma-3-27b-it:free | No |

Not required for Ollama (local LLM)

### LLM Provider Examples

Ollama (Local):
env
OPENAI_BASE_URL=http://localhost:11434/v1
OPENAI_API_KEY=
OPENAI_MODEL=llama3.2


OpenAI:
env
OPENAI_BASE_URL=https://api.openai.com/v1
OPENAI_API_KEY=sk-your-key
OPENAI_MODEL=gpt-4o-mini


Groq (Fast & Free):
env
OPENAI_BASE_URL=https://api.groq.com/openai/v1
OPENAI_API_KEY=gsk_your-key
OPENAI_MODEL=llama-3.1-70b-versatile


OpenRouter:
env
OPENAI_BASE_URL=https://openrouter.ai/api/v1/
OPENAI_API_KEY=sk-or-v1-your-key
OPENAI_MODEL=google/gemma-3-27b-it:free


## 🧪 Testing

### Run Tests

bash
# Unit tests only (fast, no LLM required)
go test ./internal/services -v -short

# All tests (including integration with LLM)
go test ./internal/services -v

# With coverage
go test ./internal/services -cover


See [RUN_TESTS.md](RUNTESTS.md) for detailed testing instructions.

### Test Results

- **33 total tests**
- **25 passing (76%)**
- **100% success** on all specification examples

See [TEST_RESULTS.md](TEST_RESULTS.md) for detailed results.

## 📦 Dependencies

### Core
- [gofiber/fiber/v2](https://github.com/gofiber/fiber) - HTTP framework
- [openai/openai-go](https://github.com/openai/openai-go) - OpenAI client

### Configuration
- [ilyakaznacheev/cleanenv](https://github.com/ilyakaznacheev/cleanenv) - Config management
- [joho/godotenv](https://github.com/joho/godotenv) - .env file support

## 🔧 Key Features

### 1. Flexible LLM Integration
- Supports any OpenAI-compatible API
- Works with local models (Ollama)
- Configurable via environment variables

### 2. Robust JSON Parsing
- Extracts JSON from markdown-wrapped responses
- Handles nested objects and escaped strings
- Ignores explanatory text around JSON

### 3. Rich Time Specifications
- **Relative time**: "через 20 минут", "завтра в 14:00"
- **Weekdays**: "в понедельник в 18:00"
- **Absolute dates**: "16 сентября в 10:20"
- **Recurring**: "каждый день в 18:00", "каждую среду"

### 4. Context-Aware Parsing
- Accepts user timezone and current datetime
- LLM uses context for accurate relative time interpretation

### 5. Production-Ready
- Docker support
- Comprehensive error handling
- Request ID tracking
- CORS enabled
- Health check endpoint

## 🎯 Use Cases

1. Voice Assistants - Parse voice-to-text reminders
2. Chat Bots - Natural language reminder creation
3. Calendar Apps - Smart event parsing
4. Task Managers - Quick task entry with natural language

## 📝 Data Models

### TimeSpec Types

- relative - Offset from anchor point ("через 2 часа")
- weekday - Specific day of week ("в понедельник")
- absolute - Specific date ("16 сентября")
- monthly - Day of month ("каждое 28 число")
- yearly - Annual date ("каждое 30 мая")

### Reminder Types

- one_time - Single occurrence
- recurring - Repeating pattern

### Recurrence Patterns

- daily - Every day
- weekly - Every week
- monthly - Every month
- yearly - Every year
- custom - Custom interval

## 🛠️ Development

### Project Guidelines

1. Clean Architecture - Separation of concerns (handlers, services, models)
2. Dependency Injection - Services injected into handlers
3. Error Handling - Structured error responses
4. Testing - Unit and integration tests
5. Configuration - Environment-based config

### Adding New Features

1. Define models in [internal/models/](internal/models/)
2. Implement business logic in [internal/services/](internal/services/)
3. Create handlers in [internal/handlers/](internal/handlers/)
4. Register routes in [internal/router/](internal/router/)
5. Add tests in *_test.go files

## 📚 Дополнительная документация

- [ARCHITECTURE.md](ARCHITECTURE.md) — подробное описание архитектуры проекта
- [RUN_TESTS.md](RUN_TESTS.md) — инструкции по запуску тестов
- [TEST_RESULTS.md](TEST_RESULTS.md) — результаты тестирования

## � License

MIT License

## 🤝 Contributing

1. Fork репозитория
2. Создайте feature branch (`git checkout -b feature/amazing-feature`)
3. Commit изменения (`git commit -m 'Add amazing feature'`)
4. Push в branch (`git push origin feature/amazing-feature`)
5. Откройте Pull Request

## 📞 Support

Создайте Issue в GitHub репозитории для сообщения об ошибках или предложений.