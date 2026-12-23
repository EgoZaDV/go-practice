# Практическая работа №8. HTTP-сервер на стандартной библиотеке Go

## Содержание

- [Код handler.go](#код-handlergo)
- [Запуск сервера](#запуск-сервера)
- [Маршруты и коды ответов](#маршруты-и-коды-ответов)
- [Примеры запросов](#примеры-запросов)
- [Запуск тестов](#запуск-тестов)
- [Итог](#итог)

## Код handler.go

```go
package httpdemo

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

type createTaskRequest struct {
	Title    string `json:"title"`
	Priority int    `json:"priority"`
}

func NewHandler(store *Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("GET /tasks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(store.List())
	})
	mux.HandleFunc("POST /tasks", func(w http.ResponseWriter, r *http.Request) {
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/json" {
			http.Error(w, "ожидается Content-Type: application/json", http.StatusUnsupportedMediaType)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		defer r.Body.Close()

		var input createTaskRequest
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&input); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				http.Error(w, "тело запроса слишком большое", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "неккоректный JSON", http.StatusBadRequest)
			return
		}

		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			http.Error(w, "лишние данные после JSON-объекта", http.StatusBadRequest)
			return
		}

		task, err := store.Add(input.Title, input.Priority)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(task)
	})
	return mux
}
```

## Запуск сервера

```powershell
go run ./Project_8/cmd/task-http
```

Сервер запускается на `http://localhost:8080` с ограничением `ReadHeaderTimeout: 5s`

## Маршруты и коды ответов

* **`GET /health`** - проверка работоспособности сервера (`200 OK`, `{"status":"ok"}`)
* **`GET /tasks`** - получение списка всех задач в формате JSON (`200 OK`, пустой список возвращается как `[]`)
* **`POST /tasks`** - создание новой задачи (`201 Created`, JSON созданной задачи):
  * `415 Unsupported Media Type` - отсутствует или неверный заголовок `Content-Type` (ожидается `application/json`)
  * `413 Request Entity Too Large` - размер тела запроса превышает 1 Мб (`http.MaxBytesReader`)
  * `400 Bad Request` - синтаксическая ошибка JSON, неизвестные поля (`DisallowUnknownFields`), наличие второго JSON-объекта в теле (`io.EOF`) или нарушение бизнес-правил (пустой `title`, `priority` вне диапазона `1..3`)
* **`404 Not Found` / `405 Method Not Allowed`** - автоматическая обработка неизвестных путей и неподдерживаемых HTTP-методов маршрутизатором `http.ServeMux`

## Примеры запросов

```powershell
#Проверка состояния
curl.exe -i http://localhost:8080/health

#Создание задачи
Invoke-WebRequest -Uri http://localhost:8080/tasks -Method Post -ContentType "application/json; charset=utf-8" -Body '{"title":"Изучить HTTP","priority":2}'

#Список задач
curl.exe -i http://localhost:8080/tasks
```

## Запуск тестов

```powershell
go test -v ./Project_8/internal/httpdemo
go vet ./Project_8/...
```

### Вывод

```powershell
go test -v ./Project_8/internal/httpdemo
=== RUN   TestHealth
--- PASS: TestHealth (0.00s)
=== RUN   TestCreateAndList
--- PASS: TestCreateAndList (0.00s)
=== RUN   TestErrors
=== RUN   TestErrors/no_header
=== RUN   TestErrors/wrong_header
=== RUN   TestErrors/bad_JSON
=== RUN   TestErrors/unknown_field
=== RUN   TestErrors/two_JSON
=== RUN   TestErrors/blank_title
=== RUN   TestErrors/bad_priority
=== RUN   TestErrors/no_priority
--- PASS: TestErrors (0.01s)
    --- PASS: TestErrors/no_header (0.00s)
    --- PASS: TestErrors/wrong_header (0.00s)
    --- PASS: TestErrors/bad_JSON (0.00s)
    --- PASS: TestErrors/unknown_field (0.00s)
    --- PASS: TestErrors/two_JSON (0.00s)
    --- PASS: TestErrors/blank_title (0.00s)
    --- PASS: TestErrors/bad_priority (0.00s)
    --- PASS: TestErrors/no_priority (0.00s)
=== RUN   TestRouting
--- PASS: TestRouting (0.00s)
=== RUN   TestConcurrentStore
--- PASS: TestConcurrentStore (0.00s)
PASS
ok      example.com/go-practice-01/Project_8/internal/httpdemo  0.976s
```

## Итог

Задания выполнены