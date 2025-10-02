**Lists API (in-memory, Go).**

**Учебный REST API для управления списками (List):** 
- Формат: application/json; charset=utf-8
- Версионирование: /api/v1
- Идентификаторы: UUID
- Дата/время: RFC3339 (format: date-time)
- Корреляция запросов: поддержка заголовка X-Request-Id в ответах (если передан клиентом)

**Запуск:** 
- go mod tidy
- go run ./cmd/todo-api
- сервис будет запущен на http://localhost:8080

**Эндпоинты/ручки:**
- POST   /api/v1/lists — создать список
- GET    /api/v1/lists — получить списки (пагинация: limit, offset)
- GET    /api/v1/lists/{id} — получить список по id
- PATCH  /api/v1/lists/{id} — обновить title
- DELETE /api/v1/lists/{id} — удалить список
- GET    /health — проверка состояния

**Примеры запросов:**
- health check:
curl -s http://localhost:8080/health

- create list:
curl -s -X POST http://localhost:8080/api/v1/lists \
  -H "Content-Type: application/json" \
  -d '{"title":"Work"}'

- get all lists (с пагинацией):
curl -s "http://localhost:8080/api/v1/lists?limit=5&offset=0"

- get list by ID: 
curl -sS http://localhost:8080/api/v1/lists/<id>

- update title:
curl -sS -X PATCH http://localhost:8080/api/v1/lists/<id> \
  -H "Content-Type: application/json" \
  -d '{"title":"Home"}'

- delete list:
curl -s -X DELETE http://localhost:8080/api/v1/lists/<id>

**Валидация ошибок:** 
- VALIDATION_FAILED (400 Bad Request) - Невалидные входные данные
- NOT_FOUND (404 Not Found) - Список не найден
- METHOD_NOT_ALLOWED (405 Method Not Allowed) - Неправильный метод
- INTERNAL_ERROR (500 Internal Server Error) - Внутренняя ошибка сервера