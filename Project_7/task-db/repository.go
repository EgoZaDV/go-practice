package main

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// Возвращаем список всех проектов, отсортированного по ID
func listProjects(ctx context.Context, db *gorm.DB) ([]Project, error) {
	var projects []Project
	err := db.WithContext(ctx).
		Order("id ASC").
		Find(&projects).Error
	if err != nil {
		return nil, fmt.Errorf("Получение проектов: %w", err)
	}
	return projects, nil
}

// Возвращаем все задачи с предварительной загрузкой Project
func listTasks(ctx context.Context, db *gorm.DB) ([]Task, error) {
	var tasks []Task
	err := db.WithContext(ctx).
		Preload("Project").
		Order("id ASC").
		Find(&tasks).Error
	if err != nil {
		return nil, fmt.Errorf("Получение задач: %w", err)
	}
	return tasks, nil
}

// Возвращаем задачи конкретного проекта с предзагрузкой и сортировкой
func listProjectTasks(ctx context.Context, db *gorm.DB, id int64) ([]Task, error) {
	var tasks []Task
	err := db.WithContext(ctx).
		Preload("Project").
		Where("Project_id = ?", id).
		Order("priority DESC, id ASC").
		Find(&tasks).Error
	if err != nil {
		return nil, fmt.Errorf("Получение задач проекта %d: %w", id, err)
	}
	return tasks, nil
}

// Ищем задачу по id, отдельно рассматриваем отсутствие записи
func getTask(ctx context.Context, db *gorm.DB, id int64) (Task, error) {
	var task Task
	err := db.WithContext(ctx).
		Preload("Project").
		Where("id = ?", id).
		First(&task).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Task{}, fmt.Errorf("Задача %d не найдена: %w", id, err)
		}
		return Task{}, fmt.Errorf("Поиск задачи %d: %w", id, err)
	}
	return task, nil
}

// Проверяем данные, существование проекта, создаем задачу и возвращаем ее с проектом
func createTask(ctx context.Context, db *gorm.DB, projectID int64, title string, priority int16) (Task, error) {
	CleanTitle, err := validateNewTask(title, priority)
	if err != nil {
		return Task{}, err
	}
	var project Project
	if err := db.WithContext(ctx).First(&project, projectID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Task{}, fmt.Errorf("Проект %d не найден: %w", projectID, err)
		}
		return Task{}, fmt.Errorf("Проверка проекта %d: %w", projectID, err)
	}

	task := Task{
		ProjectID: project.ID,
		Title:     CleanTitle,
		Status:    "new",
		Priority:  priority,
	}
	if err := db.WithContext(ctx).Create(&task).Error; err != nil {
		return Task{}, fmt.Errorf("Создание задачи: %w", err)
	}
	task.Project = project
	return task, nil
}

// Переводим задачу в статус done и проверяем существование строки
func completeTask(ctx context.Context, db *gorm.DB, id int64) error {
	res := db.WithContext(ctx).
		Model(&Task{}).
		Where("id = ?", id).
		Update("status", "done")
	if res.Error != nil {
		return fmt.Errorf("Обновление задачи %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("Задача %d не найдена: %w", id, gorm.ErrRecordNotFound)
	}
	return nil
}

// Удаляем задачу по ID и проверяем, что мы и правда что-то удалили
func deleteTask(ctx context.Context, db *gorm.DB, id int64) error {
	res := db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&Task{})
	if res.Error != nil {
		return fmt.Errorf("Удаление задачи %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("Задача %d не найдена: %w", id, gorm.ErrRecordNotFound)
	}
	return nil
}
