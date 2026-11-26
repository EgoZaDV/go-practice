# Практическая работа №5. Пакеты, Git, JSON и первые тесты

## Содержание

- [Код главной программы](#код-task-cli-json-maingo)
- [Код программы для тестов](#код-json_testgo)
- [Проверки](#таблица-проверок)
- [Одновременный запуск двух экземпляров](#ограничение-при-одновременном-запуске-двух-экземпляров)

## Код "task-cli-json main.go"

```go
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"example.com/go-practice-01/Project_5/internal/persistence"
	"example.com/go-practice-01/Project_5/internal/tasks"
)

func ask(scanner *bufio.Scanner, prompt string) (string, error) {
	fmt.Print(prompt)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return strings.TrimSpace(scanner.Text()), nil
}

func report(err error) {
	switch {
	case errors.Is(err, tasks.ErrNotFound):
		fmt.Println("Задача не найдена")
	case errors.Is(err, tasks.ErrInvalid):
		fmt.Println("Некорректные данные задачи")
	case err != nil:
		fmt.Println("Ошибка:", err)
	}
}

func run() error {
	path := os.Getenv("TASKS_FILE")
	if path == "" {
		path = "tasks.json"
	}
	state, err := persistence.Load(path)
	if err != nil {
		return err
	}
	store := tasks.NewMemoryStore()
	if err := store.Restore(state); err != nil {
		return err
	}

	scanner := bufio.NewScanner(os.Stdin)
	defer fmt.Println("Приложение завершено")
	fmt.Println("Файл данных:", path)
	for {
		fmt.Println("\n1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход")
		command, err := ask(scanner, "Команда: ")
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		switch command {
		case "0":
			return nil
		case "1":
			title, err := ask(scanner, "Название: ")
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				return err
			}
			raw, err := ask(scanner, "Приоритет (1–3): ")
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				return err
			}
			priority, err := strconv.Atoi(raw)
			if err != nil {
				fmt.Println("Приоритет должен быть целым числом")
				continue
			}
			task, err := store.Add(title, priority)
			if err != nil {
				report(err)
				continue
			}
			if err := persistence.Save(path, store.Snapshot()); err != nil {
				return fmt.Errorf("сохранение после добавления: %w", err)
			}
			fmt.Println("Добавлена задача ID:", task.ID)
		case "2":
			list := store.List()
			if len(list) == 0 {
				fmt.Println("Список пуст")
			}
			for _, t := range list {
				fmt.Printf("#%d | %s | %s | приоритет %d\n", t.ID, t.Title, t.Status, t.Priority)
			}
		case "3", "4":
			raw, err := ask(scanner, "ID: ")
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				return err
			}
			id, err := strconv.Atoi(raw)
			if err != nil {
				fmt.Println("ID должен быть целым числом")
				continue
			}
			if command == "3" {
				err = store.Complete(id)
			} else {
				err = store.Delete(id)
			}
			if err != nil {
				report(err)
				continue
			}
			if err := persistence.Save(path, store.Snapshot()); err != nil {
				return fmt.Errorf("сохранение после изменения: %w", err)
			}
			fmt.Println("Изменение сохранено")
		default:
			fmt.Println("Неизвестная команда")
		}
	}
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка приложения:", err)
		os.Exit(1)
	}
}

```

## Код "json_test.go"

```go
package persistence

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/go-practice-01/Project_5/internal/tasks"
)

func TestRoundTripAndNextID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	store := tasks.NewMemoryStore()
	first, err := store.Add("Изучить Go", 2)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = store.Add("Написать API", 3)
	if err := store.Complete(first.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete(first.ID); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, store.Snapshot()); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	restored := tasks.NewMemoryStore()
	if err := restored.Restore(got); err != nil {
		t.Fatal(err)
	}
	if len(restored.List()) != 1 || restored.List()[0].Title != "Написать API" {
		t.Fatalf("unexpected tasks: %+v", restored.List())
	}
	newTask, err := restored.Add("Третья", 1)
	if err != nil || newTask.ID != 3 {
		t.Fatalf("ID after restart: %+v, %v", newTask, err)
	}
}

func TestLoadScenarios(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{"empty file", "", true},
		{"invalid json", "{oops", true},
		{"trailing value", "{} {}", true},
		{"unknown field", "{\"next_id\":1,\"tasks\":[],\"secret\":1}", true},
		{"invalid id counter", "{\"next_id\":0,\"tasks\":[]}", true},
		{"duplicate id", "{\"next_id\":3,\"tasks\":[{\"id\":1,\"title\":\"A\",\"status\":\"new\",\"priority\":1},{\"id\":1,\"title\":\"B\",\"status\":\"done\",\"priority\":2}]}", true},
		{name: "invalid status", content: `{"next_id":2,"tasks":[{"id":1,"title":"Task","status":"unknown","priority":1}]}`, wantErr: true},
		{name: "zero priority", content: `{"next_id":2,"tasks":[{"id":1,"title":"Task","status":"new","priority":0}]}`, wantErr: true},
		{name: "duplicate id", content: `{"next_id":3,"tasks":[{"id":1,"title":"A","status":"new","priority":1},{"id":1,"title":"B","status":"new","priority":1}]}`, wantErr: true},
		{name: "next_id not greater than max id", content: `{"next_id":2,"tasks":[{"id":2,"title":"Task","status":"new","priority":1}]}`, wantErr: true},
		{name: "empty title", content: `{"next_id":2,"tasks":[{"id":1,"title":"","status":"new","priority":1}]}`, wantErr: true},
		{"valid empty", "{\"next_id\":1,\"tasks\":[]}", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "data.json")
			if err := os.WriteFile(path, []byte(tc.content), 0600); err != nil {
				t.Fatal(err)
			}
			_, err := Load(path)
			if (err != nil) != tc.wantErr {
				t.Fatalf("got %v, want error=%t", err, tc.wantErr)
			}
		})
	}
}

func TestMissingFileIsNewStore(t *testing.T) {
	state, err := Load(filepath.Join(t.TempDir(), "absent.json"))
	if err != nil || state.NextID != 1 || len(state.Tasks) != 0 {
		t.Fatalf("got %+v, %v", state, err)
	}
}

func TestInvalidStateDoesNotOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	err := Save(path, tasks.State{NextID: 0})
	if !errors.Is(err, tasks.ErrInvalid) {
		t.Fatalf("expected ErrInvalid: %v", err)
	}
	content, err := os.ReadFile(path)
	if err != nil || strings.TrimSpace(string(content)) != "original" {
		t.Fatalf("file changed: %q; err=%v", content, err)
	}
}

func TestListReturnsIndependentSlice(t *testing.T) {
	store := tasks.NewMemoryStore()

	created, err := store.Add("Оригинал", 2)
	if err != nil {
		t.Fatalf("unexpected Add error: %v", err)
	}

	got := store.List()
	if len(got) != 1 {
		t.Fatalf("expected 1 task, got %d", len(got))
	}

	got[0].Title = "Изменённый заголовок"

	again := store.List()
	if again[0].Title != created.Title {
		t.Fatalf("store mutated externally: got title %q, want %q", again[0].Title, created.Title)
	}
}
```

## Таблица проверок

| № | Действие | Вывод |
| --- | --- | --- |
| 1 | Первый запуск, файла ещё нет | ```Список пуст``` ; ошибки нет |
| 2 | Добавить ```Изучить Go```, приоритет 2 | ```Добавлена задача ID: 1``` : ```#1 / Изучить Go / new / приоритет 2``` |
| 3 | Добавить ```Написать API```, приоритет 3 | ```Добавлена задача ID: 1``` ; ```#2 / Написать API / new / приоритет 3```|
| 4 | Завершить ID=1 | ```Изменение сохранено``` ; статус ```done``` ; запись в JSON |
| 5 | Завершить программу и открыть заново | Обе задачи и статус сохранились |
| 6 | Удалить ID=1, завершить программу | В JSON остаётся ID=2 |
| 7 | Перезапустить и добавить новую задачу | Новый ID=3, не 1 |
| 8 | Ввести пустое название или приоритет 4 | Ошибка ; ```Приоритет должен быть целым числом``` |
| 9 | Ввести нечисловой ID и несуществующий ID | Программа не аварийно завершается |
| 10 | Вручную заменить файл строкой {oops и запустить | Сообщение об ошибке, файл не затёрт |
| 11 | Удалить повреждённый файл (сделав его копию) | Следующий запуск начинается с пустого состояния |
| 12 | Выполнить ```go test ./...``` | Все тесты пройдены |

## Ограничение при одновременном запуске двух экземпляров

Приложение сохраняет всё состояние целиком в JSON-файл при изменении/завершении работы и не использует межпроцессные блокировки (file lock).

Если два экземпляра консольной утилиты запущены параллельно и работают с одним и тем же файлом:
1. Оба процесса при старте считывают исходное состояние в память.
2. Каждый процесс изменяет свою копию состояния и сохраняет её целиком через `Save` (временный файл + `os.Rename`).
3. Тот процесс, который сохранит данные позже, перезапишет файл своим снимком состояния — изменения, сделанные другим экземпляром в это время, могут быть затёрты (`lost update`).

