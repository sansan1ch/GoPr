package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"todo-api/models" // models в корне
)

// Ошибки сервиса
var (
	ErrNotFound    = errors.New("entity not found")
	ErrValidation  = errors.New("validation error")
	ErrConflict    = errors.New("resource conflict")
)

// TodoService управляет бизнес-логикой задач
type TodoService struct {
	mu      sync.RWMutex
	todos   map[uint]*models.Todo
	nextID  uint
}

// NewTodoService создаёт новый сервис
func NewTodoService() *TodoService {
	return &TodoService{
		todos:  make(map[uint]*models.Todo),
		nextID: 1,
	}
}

// GetTodosFilter параметры фильтрации для GetAllTodos
type GetTodosFilter struct {
	Page     int
	Limit    int
	Status   string // "all", "completed", "active"
	Priority string // "low", "medium", "high"
}

// GetAllTodos возвращает отфильтрованный список задач
func (s *TodoService) GetAllTodos(ctx context.Context, filter GetTodosFilter) ([]*models.Todo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*models.Todo

	for _, todo := range s.todos {
		// Фильтр по статусу
		if filter.Status == "completed" && !todo.Completed {
			continue
		}
		if filter.Status == "active" && todo.Completed {
			continue
		}

		// Фильтр по приоритету
		if filter.Priority != "" && todo.Priority != filter.Priority {
			continue
		}

		result = append(result, todo)
	}

	// Пагинация
	start := (filter.Page - 1) * filter.Limit
	end := start + filter.Limit

	if start >= len(result) {
		return []*models.Todo{}, nil
	}
	if end > len(result) {
		end = len(result)
	}

	return result[start:end], nil
}

// GetTodoByID находит задачу по ID
func (s *TodoService) GetTodoByID(ctx context.Context, id uint) (*models.Todo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	todo, exists := s.todos[id]
	if !exists {
		return nil, ErrNotFound
	}
	return todo, nil
}

// CreateTodo создаёт новую задачу
func (s *TodoService) CreateTodo(ctx context.Context, input *models.TodoCreate) (*models.Todo, error) {
	// Валидация
	if input.Title == "" {
		return nil, fmt.Errorf("%w: title is required", ErrValidation)
	}
	if len(input.Title) > 200 {
		return nil, fmt.Errorf("%w: title too long", ErrValidation)
	}
	if input.Priority != "" {
		valid := map[string]bool{"low": true, "medium": true, "high": true}
		if !valid[input.Priority] {
			return nil, fmt.Errorf("%w: invalid priority", ErrValidation)
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	todo := &models.Todo{
		ID:          s.nextID,
		Title:       input.Title,
		Description: input.Description,
		Completed:   false,
		Priority:    input.Priority,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}

	s.todos[s.nextID] = todo
	s.nextID++

	return todo, nil
}

// UpdateTodo обновляет существующую задачу
func (s *TodoService) UpdateTodo(ctx context.Context, id uint, input *models.TodoUpdate) (*models.Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	todo, exists := s.todos[id]
	if !exists {
		return nil, ErrNotFound
	}

	// Применяем обновления только если поля указаны
	if input.Title != nil {
		if *input.Title == "" || len(*input.Title) > 200 {
			return nil, fmt.Errorf("%w: invalid title", ErrValidation)
		}
		todo.Title = *input.Title
	}
	if input.Description != nil {
		todo.Description = *input.Description
	}
	if input.Completed != nil {
		todo.Completed = *input.Completed
	}
	if input.Priority != nil {
		valid := map[string]bool{"low": true, "medium": true, "high": true}
		if !valid[*input.Priority] {
			return nil, fmt.Errorf("%w: invalid priority", ErrValidation)
		}
		todo.Priority = *input.Priority
	}

	todo.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	return todo, nil
}

// DeleteTodo удаляет задачу
func (s *TodoService) DeleteTodo(ctx context.Context, id uint) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.todos[id]; !exists {
		return ErrNotFound
	}

	delete(s.todos, id)
	return nil
}