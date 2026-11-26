package persistence

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"example.com/go-practice-01/Project_5/internal/tasks"
)

type Task struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Priority int    `json:"priority"`
}

type State struct {
	NextID int    `json:"next_id"`
	Tasks  []Task `json:"tasks"`
}

func Load(path string) (tasks.State, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return tasks.State{NextID: 1}, nil
	}
	if err != nil {
		return tasks.State{}, fmt.Errorf("Чтение %s: %w", path, err)
	}

	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var state tasks.State
	if err := dec.Decode(&state); err != nil {
		return tasks.State{}, fmt.Errorf("Разбор JSON: %w", err)
	}

	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return tasks.State{}, fmt.Errorf("Лишние данные после JSON: %w", err)
	}

	store := tasks.NewMemoryStore()
	if err := store.Restore(state); err != nil {
		return tasks.State{}, fmt.Errorf("Проверка данных: %w", err)
	}
	return store.Snapshot(), nil
}

func Save(path string, state tasks.State) error {
	store := tasks.NewMemoryStore()
	if err := store.Restore(state); err != nil {
		return fmt.Errorf("Нельзя сохранить неккоректное состояние: %w", err)
	}
	data, err := json.MarshalIndent(store.Snapshot(), "", " ")
	if err != nil {
		return fmt.Errorf("Кодирование JSON: %w", err)
	}
	data = append(data, '\n')

	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tasks-*.tmp")
	if err != nil {
		return fmt.Errorf("Временный файл: %w", err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(data); err != nil {
		return fmt.Errorf("Запись JSON: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("Синхронизация файла: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("Закрытие файла: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("Замена: %w", err)
	}
	return nil
}
