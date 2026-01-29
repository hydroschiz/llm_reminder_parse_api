# Тесты для LLM Service

## 📋 Типы тестов

### 1. Unit тесты (быстрые, не требуют LLM)
- `TestCleanJSONResponse` - очистка JSON от markdown
- `TestGetDefaultSystemPrompt` - проверка дефолтного промпта
- `TestGetSystemPrompt_*` - загрузка промпта из файла

### 2. Integration тесты (требуют реальный LLM)
- `TestLLMService_ParseReminder_RelativeTime` - относительное время
- `TestLLMService_ParseReminder_Weekday` - дни недели
- `TestLLMService_ParseReminder_Recurring` - периодические напоминания
- `TestLLMService_ParseReminder_AllExamples` - все примеры из задания

### 3. Тесты обработки ошибок
- `TestLLMService_ParseReminder_EmptyInput` - пустой ввод
- `TestLLMService_ParseReminder_ContextTimeout` - таймаут контекста

### 4. Benchmark тесты
- `BenchmarkCleanJSONResponse` - производительность очистки JSON
- `BenchmarkGetSystemPrompt` - производительность загрузки промпта

---

## 🚀 Запуск тестов

### Только unit тесты (без LLM):
```bash
go test ./internal/services -v -short
```

### Все тесты (включая integration с LLM):
```bash
# Убедитесь что LLM доступен (Ollama или OpenAI)
go test ./internal/services -v
```

### Конкретный тест:
```bash
go test ./internal/services -v -run TestCleanJSONResponse
go test ./internal/services -v -run TestLLMService_ParseReminder_RelativeTime
```

### Все integration тесты:
```bash
go test ./internal/services -v -run Integration
```

### С coverage:
```bash
go test ./internal/services -v -cover
go test ./internal/services -v -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Benchmark:
```bash
go test ./internal/services -bench=. -benchmem
```

### С таймаутом:
```bash
go test ./internal/services -v -timeout 5m
```

---

## ⚙️ Настройка для integration тестов

### Вариант 1: Ollama (локально)

1. Установите Ollama:
```bash
# Linux
curl -fsSL https://ollama.com/install.sh | sh

# macOS
brew install ollama
```

2. Запустите Ollama:
```bash
ollama serve
```

3. Загрузите модель:
```bash
ollama pull llama3.2
```

4. Настройте `.env`:
```env
OPENAI_BASE_URL=http://localhost:11434/v1
OPENAI_API_KEY=
OPENAI_MODEL=llama3.2
```

5. Запустите тесты:
```bash
go test ./internal/services -v
```

---

### Вариант 2: OpenAI

1. Получите API ключ на https://platform.openai.com/api-keys

2. Настройте `.env`:
```env
OPENAI_BASE_URL=https://api.openai.com/v1
OPENAI_API_KEY=sk-your-api-key-here
OPENAI_MODEL=gpt-4o-mini
```

3. Запустите тесты:
```bash
go test ./internal/services -v
```

---

### Вариант 3: Groq (быстро и бесплатно)

1. Получите API ключ на https://console.groq.com

2. Настройте `.env`:
```env
OPENAI_BASE_URL=https://api.groq.com/openai/v1
OPENAI_API_KEY=gsk_your-groq-key
OPENAI_MODEL=llama-3.1-70b-versatile
```

3. Запустите тесты:
```bash
go test ./internal/services -v
```

---

## 📊 Ожидаемый вывод

### Unit тесты (быстрые):
```
=== RUN   TestCleanJSONResponse
=== RUN   TestCleanJSONResponse/plain_json
=== RUN   TestCleanJSONResponse/json_with_markdown
--- PASS: TestCleanJSONResponse (0.00s)
=== RUN   TestGetDefaultSystemPrompt
--- PASS: TestGetDefaultSystemPrompt (0.00s)
PASS
ok      llm_api/internal/services    0.002s
```

### Integration тесты (медленные):
```
=== RUN   TestLLMService_ParseReminder_RelativeTime
=== RUN   TestLLMService_ParseReminder_RelativeTime/через_минуты
    llm.service_test.go:XXX: ✓ Input: через 20 минут позвонить руководителю
    llm.service_test.go:XXX:   Description: позвонить руководителю
    llm.service_test.go:XXX:   Type: one_time
    llm.service_test.go:XXX:   TimeSpec Type: relative
--- PASS: TestLLMService_ParseReminder_RelativeTime (5.23s)
=== RUN   TestLLMService_ParseReminder_AllExamples
    llm.service_test.go:XXX: ✓ Test 1 PASSED
    llm.service_test.go:XXX:   Input: через 20 минут позвонить руководителю
    llm.service_test.go:XXX:   Output: позвонить руководителю (type: one_time)
    ...
--- PASS: TestLLMService_ParseReminder_AllExamples (45.67s)
PASS
ok      llm_api/internal/services    52.345s
```

---

## 🔧 Troubleshooting

### Тесты пропускаются (SKIP)
```
--- SKIP: TestLLMService_ParseReminder_RelativeTime (0.00s)
    llm.service_test.go:XXX: Skipping: no LLM configuration found
```

**Решение:** Настройте `.env` файл с параметрами LLM.

---

### Ошибка connection refused
```
failed to create chat completion: Post "http://localhost:11434/v1/chat/completions":
dial tcp 127.0.0.1:11434: connect: connection refused
```

**Решение:** Запустите Ollama: `ollama serve`

---

### Таймаут контекста
```
context deadline exceeded
```

**Решение:** Увеличьте таймаут теста или используйте более быструю модель.

---

### Ошибка парсинга JSON
```
failed to parse LLM response: invalid character 'T' looking for beginning of value
```

**Решение:** LLM вернул невалидный JSON. Попробуйте другую модель или обновите системный промпт.

---

## 📈 Coverage

Проверка покрытия кода тестами:

```bash
# Генерация отчета
go test ./internal/services -coverprofile=coverage.out

# Просмотр покрытия
go tool cover -func=coverage.out

# HTML отчет
go tool cover -html=coverage.out -o coverage.html
```

Целевое покрытие: **>80%**

---

## 🎯 Рекомендации

1. **Всегда запускайте unit тесты** перед коммитом:
   ```bash
   go test ./internal/services -short
   ```

2. **Запускайте integration тесты** перед PR:
   ```bash
   go test ./internal/services -v
   ```

3. **Используйте Ollama для разработки** (бесплатно, локально)

4. **Используйте Groq для CI/CD** (быстро, бесплатный API)

5. **Используйте OpenAI для production** (качество, стабильность)
