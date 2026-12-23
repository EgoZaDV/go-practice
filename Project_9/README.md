# Практическая работа №9. HTTP API на Gin: маршруты и валидация

## Содержание

- [Код handler.go](#код-handlergo)
- [Запуск сервера](#запуск-сервера)
- [Таблица маршрутов](#таблица-маршрутов)
- [Примеры ошибочных запросов](#примеры-ошибочных-запросов)
- [Проверка ошибочных запросов](#проверка-ошибочных-запросов-пункт-6)
- [Запуск тестов](#запуск-тестов)
- [Итог](#итог)

## Код handler.go

```go
package main

import "github.com/gin-gonic/gin"

type createRequest struct {
	Title    string `json:"title" binding:"required"`
	Priority int    `json:"priority" binding:"required,min=1,max=3"`
}

func newRouter(store *Store) *gin.Engine {
	r := baseRouter()
	api := r.Group("/api/v1")
	api.GET("/tasks", listTasks(store))
	api.GET("/tasks/:id", getTask(store))
	api.POST("/tasks", createTask(store))
	return r
}

func listTasks(store *Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		status := c.Query("status")
		if status != "" && !validStatus(status) {
			fail(c, 400, "invalid status")
			return
		}
		c.JSON(200, store.list(status))
	}
}

func getTask(store *Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := positiveID(c.Param("id"))
		if !ok {
			fail(c, 400, "invalid id")
			return
		}
		task, ok := store.get(id)
		if !ok {
			fail(c, 404, "task not found")
			return
		}
		c.JSON(200, task)
	}
}

func createTask(store *Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input createRequest
		if !readJSON(c, &input) {
			return
		}
		title := cleanTitle(input.Title)
		if title == "" {
			fail(c, 400, "title is required")
			return
		}
		task := store.add(title, input.Priority)
		c.JSON(201, task)
	}
}
```

## Запуск сервера

```powershell
go run ./Project_9/task-gin
```

Сервер запустится по адресу `http://127.0.0.1:8080`

## Таблица маршрутов

| Метод | Путь | Описание | Успешный ответ | Возможные ошибки |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/health` | Проверка работоспособности сервера | `200 OK` `{"status":"ok"}` | - |
| `GET` | `/api/v1/tasks` | Список всех задач (поддерживает фильтр `?status=new\|done`) | `200 OK` + массив задач (`[]`, если пусто) | `400` (некорректный `status`) |
| `GET` | `/api/v1/tasks/:id` | Получение одной задачи по числовому ID | `200 OK` + JSON задачи | `400` (неверный формат ID), `404` (задача не найдена) |
| `POST` | `/api/v1/tasks` | Создание новой задачи (`title` - строка, `priority` - 1..3) | `201 Created` + JSON созданной задачи | `400` (ошибка JSON/валидации), `413` (>1 МБ), `415` (не JSON) |

## Примеры ошибочных запросов

Все ошибки возвращаются в едином формате: `{"error": "<описание>"}`.

1. **Некорректный query-параметр статуса (`400 Bad Request`):**
   `GET /api/v1/tasks?status=bad` -> `{"error": "invalid status"}`
2. **Неверный формат ID в пути (`400 Bad Request`):**
   `GET /api/v1/tasks/abc` или `GET /api/v1/tasks/0` -> `{"error": "invalid id"}`
3. **Запрос несуществующей задачи (`404 Not Found`):**
   `GET /api/v1/tasks/99` -> `{"error": "task not found"}`
4. **Неподдерживаемый HTTP-метод (`405 Method Not Allowed`):**
   `PUT /api/v1/tasks` -> `{"error": "method not allowed"}`
5. **Неверный заголовок Content-Type (`415 Unsupported Media Type`):**
   `POST /api/v1/tasks` с заголовком `Content-Type: text/plain` -> `{"error": "expected application/json"}`
6. **Пустое название из пробелов или выход priority за границы 1..3 (`400 Bad Request`):**
   `POST /api/v1/tasks` с телом `{"title": "   ", "priority": 2}` -> `{"error": "title is required"}`
7. **Попытка передать системное поле `id` (`400 Bad Request`):**
   `POST /api/v1/tasks` с телом `{"title": "Test", "priority": 1, "id": 9}` -> `{"error": "invalid JSON"}`

## Проверка ошибочных запросов (пункт 6)

```powershell
#Пустое название или из одних пробелов (ошибка 400)
'{"title":"   ","priority":2}' | curl.exe -i -X POST http://localhost:8080/api/v1/tasks -H "Content-Type: application/json" --data-binary "@-"
HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8
Date: Wed, 23 Dec 2026 13:03:59 GMT
Content-Length: 29

{"error":"title is required"}

#Приоритет вне границ (ошибка 400)
curl.exe -i -X POST http://localhost:8080/api/v1/tasks -H "Content-Type: application/json" -d '{\"title\":\"Test\",\"priority\":4}'
HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8
Date: Wed, 23 Dec 2026 12:52:15 GMT
Content-Length: 26

{"error":"invalid fields"}

#Лишнее поле id (ошибка 400)
curl.exe -i -X POST http://localhost:8080/api/v1/tasks -H "Content-Type: application/json" -d '{\"title\":\"Test\",\"priority\":2,\"id\":9}'
HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8
Date: Wed, 23 Dec 2026 12:52:27 GMT
Content-Length: 24

{"error":"invalid JSON"}

#Поврежденный JSON - не закрыта скобка (ошибка 400)
curl.exe -i -X POST http://localhost:8080/api/v1/tasks -H "Content-Type: application/json" -d '{\"title\":\"Test\"'
HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8
Date: Wed, 23 Dec 2026 12:52:34 GMT
Content-Length: 24

{"error":"invalid JSON"}

#Неверный заголовок Content-Type (ошибка 415)
curl.exe -i -X POST http://localhost:8080/api/v1/tasks -H "Content-Type: text/plain" -d '{}'
HTTP/1.1 415 Unsupported Media Type
Content-Type: application/json; charset=utf-8
Date: Wed, 23 Dec 2026 12:52:40 GMT
Content-Length: 37

{"error":"expected application/json"}

#Неверный ID в пути (ошибка 400)
curl.exe -i http://localhost:8080/api/v1/tasks/abc
HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8
Date: Wed, 23 Dec 2026 12:52:46 GMT
Content-Length: 22

{"error":"invalid id"}

#Отсутствующая задача (ошибка 404)
curl.exe -i http://localhost:8080/api/v1/tasks/99
HTTP/1.1 404 Not Found
Content-Type: application/json; charset=utf-8
Date: Wed, 23 Dec 2026 12:52:51 GMT
Content-Length: 26

{"error":"task not found"}

#Неизвестный маршрут (ошибка 404)
curl.exe -i http://localhost:8080/unknown
HTTP/1.1 404 Not Found
Content-Type: application/json; charset=utf-8
Date: Wed, 23 Dec 2026 12:52:57 GMT
Content-Length: 27

{"error":"route not found"}

#Неподдерживаемый HTTP-метод PUT (ошибка 405)
curl.exe -i -X PUT http://localhost:8080/api/v1/tasks
HTTP/1.1 405 Method Not Allowed
Allow: GET, POST
Content-Type: application/json; charset=utf-8
Date: Wed, 23 Dec 2026 12:53:03 GMT
Content-Length: 30

{"error":"method not allowed"}
```

## Запуск тестов

```powershell
go test -v ./Project_9/task-gin
go test -race ./Project_9/task-gin
go vet ./Project_9/task-gin
```

### Вывод

```powershell
=== RUN   TestAPI
[GIN-debug] [WARNING] Running in "debug" mode. Switch to "release" mode in production.
 - using env:   export GIN_MODE=release
 - using code:  gin.SetMode(gin.ReleaseMode)

[GIN-debug] GET    /health                   --> example.com/go-practice-01/Project_9/task-gin.baseRouter.func3 (2 handlers)
[GIN-debug] GET    /api/v1/tasks             --> example.com/go-practice-01/Project_9/task-gin.listTasks.func1 (2 handlers)
[GIN-debug] GET    /api/v1/tasks/:id         --> example.com/go-practice-01/Project_9/task-gin.getTask.func1 (2 handlers)
[GIN-debug] POST   /api/v1/tasks             --> example.com/go-practice-01/Project_9/task-gin.createTask.func1 (2 handlers)
--- PASS: TestAPI (0.02s)
PASS
ok      example.com/go-practice-01/Project_9/task-gin   3.082s
```

## Итог

Задания выполнены, было сложно

Отвечу на вопрос из методички: почему после перезапуска задачи исчезают?

- Все задачи хранятся в оперативной памяти внутри среза `tasks []Task` структуры `Store` (in-memory хранилище), без записи на диск или в базу данных. При остановке процесса ОС освобождает выделенную программе оперативную память, поэтому при следующем запуске создаётся новый пустой экземпляр `Store`
