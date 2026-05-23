package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	
	// ВАЖНО: models лежит в корне, а не в internal!
	"todo-api/models" 
	"todo-api/internal/service"
)

// Handler содержит зависимости для обработки HTTP-запросов
type Handler struct {
	service  *service.TodoService
	validate *validator.Validate
}

// NewHandler создаёт новый экземпляр обработчика
func NewHandler(svc *service.TodoService) *Handler {
	return &Handler{
		service:  svc,
		validate: validator.New(),
	}
}

// ==================== ВСЕ ЗАДАЧИ ====================

// GetAllTodos возвращает список всех задач с пагинацией и фильтрацией
// @Summary      Получить все задачи
// @Description  Возвращает пагинированный список задач с поддержкой фильтрации по статусу и приоритету
// @Tags         todos
// @Accept       json
// @Produce      json

// @Param        page     query    int     false  "Номер страницы"         minimum(1)    default(1)
// @Param        limit    query    int     false  "Количество на странице" minimum(1)    maximum(100)  default(20)
// @Param        status   query    string  false  "Фильтр по статусу"      Enums(all, completed, active)
// @Param        priority query    string  false  "Фильтр по приоритету"   Enums(low, medium, high)

// @Success      200  {array}   models.Todo  "Список задач успешно получен"
// @Success      204  {string}  string       "Список пуст"
// @Failure      400  {object}  models.ErrorResponse  "Ошибка валидации параметров"
// @Failure      401  {object}  models.ErrorResponse  "Неавторизованный запрос"
// @Failure      500  {object}  models.ErrorResponse  "Внутренняя ошибка сервера"

// @Security     ApiKeyAuth
// @Router       /todos [get]
func (h *Handler) GetAllTodos(c *gin.Context) {
	// Парсинг параметров запроса
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil || limit < 1 || limit > 100 {
		limit = 20
	}

	status := c.Query("status")
	priority := c.Query("priority")

	// Валидация фильтров
	allowedStatuses := map[string]bool{"all": true, "completed": true, "active": true, "": true}
	if !allowedStatuses[status] {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_parameter",
			Message: "Параметр 'status' должен быть одним из: all, completed, active",
		})
		return
	}

	allowedPriorities := map[string]bool{"low": true, "medium": true, "high": true, "": true}
	if !allowedPriorities[priority] {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_parameter",
			Message: "Параметр 'priority' должен быть одним из: low, medium, high",
		})
		return
	}

	// Получение задач из сервиса
	todos, err := h.service.GetAllTodos(c.Request.Context(), service.GetTodosFilter{
		Page:     page,
		Limit:    limit,
		Status:   status,
		Priority: priority,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "internal_error",
			Message: "Не удалось получить список задач",
			Details: map[string]interface{}{"error": err.Error()},
		})
		return
	}

	// Пустой результат
	if len(todos) == 0 {
		c.Status(http.StatusNoContent)
		return
	}

	c.JSON(http.StatusOK, todos)
}

// ==================== ПОЛУЧЕНИЕ ПО ID ====================

// GetTodoByID возвращает задачу по уникальному идентификатору
// @Summary      Получить задачу по ID
// @Description  Возвращает полную информацию о задаче по её ID
// @Tags         todos
// @Accept       json
// @Produce      json

// @Param        id   path      uint  true  "ID задачи"  minimum(1)  example(123)

// @Success      200  {object}  models.Todo           "Задача найдена"
// @Failure      400  {object}  models.ErrorResponse  "Некорректный формат ID"
// @Failure      404  {object}  models.ErrorResponse  "Задача не найдена"
// @Failure      401  {object}  models.ErrorResponse  "Неавторизованный запрос"
// @Failure      500  {object}  models.ErrorResponse  "Внутренняя ошибка сервера"

// @Security     ApiKeyAuth
// @Router       /todos/{id} [get]
func (h *Handler) GetTodoByID(c *gin.Context) {
	// Парсинг ID из пути
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_id",
			Message: "ID задачи должен быть положительным числом",
		})
		return
	}

	// Поиск задачи
	todo, err := h.service.GetTodoByID(c.Request.Context(), uint(id))
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error:   "not_found",
				Message: "Задача с указанным ID не найдена",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "internal_error",
			Message: "Не удалось получить задачу",
			Details: map[string]interface{}{"error": err.Error()},
		})
		return
	}

	c.JSON(http.StatusOK, todo)
}

// ==================== СОЗДАНИЕ ЗАДАЧИ ====================

// CreateTodo создаёт новую задачу
// @Summary      Создать новую задачу
// @Description  Создаёт новую задачу с переданными параметрами
// @Tags         todos
// @Accept       json
// @Produce      json

// @Param        todo  body  models.TodoCreate  true  "Данные для создания задачи"

// @Success      201  {object}  models.Todo           "Задача успешно создана"
// @Failure      400  {object}  models.ErrorResponse  "Ошибка валидации входных данных"
// @Failure      401  {object}  models.ErrorResponse  "Неавторизованный запрос"
// @Failure      422  {object}  models.ErrorResponse  "Ошибка бизнес-логики"
// @Failure      500  {object}  models.ErrorResponse  "Внутренняя ошибка сервера"

// @Security     ApiKeyAuth
// @Router       /todos [post]
func (h *Handler) CreateTodo(c *gin.Context) {
	var input models.TodoCreate

	// Парсинг JSON тела запроса
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_json",
			Message: "Некорректный формат запроса",
			Details: map[string]interface{}{"error": err.Error()},
		})
		return
	}

	// Валидация входных данных
	if err := h.validate.Struct(input); err != nil {
		var errs []string
		for _, e := range err.(validator.ValidationErrors) {
			errs = append(errs, formatValidationError(e))
		}
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "validation_failed",
			Message: "Ошибка валидации данных",
			Details: map[string]interface{}{"fields": errs},
		})
		return
	}

	// Нормализация данных
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	// Создание задачи через сервис
	todo, err := h.service.CreateTodo(c.Request.Context(), &input)
	if err != nil {
		if errors.Is(err, service.ErrValidation) {
			c.JSON(http.StatusUnprocessableEntity, models.ErrorResponse{
				Error:   "business_error",
				Message: err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "internal_error",
			Message: "Не удалось создать задачу",
			Details: map[string]interface{}{"error": err.Error()},
		})
		return
	}

	c.JSON(http.StatusCreated, todo)
}

// ==================== ОБНОВЛЕНИЕ ЗАДАЧИ ====================

// UpdateTodo обновляет существующую задачу
// @Summary      Обновить задачу
// @Description  Частичное или полное обновление данных задачи
// @Tags         todos
// @Accept       json
// @Produce      json

// @Param        id    path   uint               true  "ID задачи"  minimum(1)
// @Param        todo  body   models.TodoUpdate  true  "Данные для обновления"

// @Success      200  {object}  models.Todo           "Задача успешно обновлена"
// @Failure      400  {object}  models.ErrorResponse  "Ошибка валидации"
// @Failure      404  {object}  models.ErrorResponse  "Задача не найдена"
// @Failure      401  {object}  models.ErrorResponse  "Неавторизованный запрос"
// @Failure      500  {object}  models.ErrorResponse  "Внутренняя ошибка сервера"

// @Security     ApiKeyAuth
// @Router       /todos/{id} [put]
func (h *Handler) UpdateTodo(c *gin.Context) {
	// Парсинг ID
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_id",
			Message: "ID задачи должен быть положительным числом",
		})
		return
	}

	var input models.TodoUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_json",
			Message: "Некорректный формат запроса",
		})
		return
	}

	// Валидация если поле указано
	if input.Title != nil {
		*input.Title = strings.TrimSpace(*input.Title)
		if err := h.validate.Var(*input.Title, "required,min=1,max=200"); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "validation_failed",
				Message: "Поле 'title' должно быть от 1 до 200 символов",
			})
			return
		}
	}

	if input.Priority != nil {
		if err := h.validate.Var(*input.Priority, "oneof=low medium high"); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "validation_failed",
				Message: "Поле 'priority' должно быть: low, medium или high",
			})
			return
		}
	}

	// Обновление через сервис
	updated, err := h.service.UpdateTodo(c.Request.Context(), uint(id), &input)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error:   "not_found",
				Message: "Задача не найдена",
			})
			return
		}
		if errors.Is(err, service.ErrValidation) {
			c.JSON(http.StatusUnprocessableEntity, models.ErrorResponse{
				Error:   "business_error",
				Message: err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "internal_error",
			Message: "Не удалось обновить задачу",
		})
		return
	}

	c.JSON(http.StatusOK, updated)
}

// ==================== УДАЛЕНИЕ ЗАДАЧИ ====================

// DeleteTodo удаляет задачу по ID
// @Summary      Удалить задачу
// @Description  Безвозвратно удаляет задачу по её ID
// @Tags         todos
// @Accept       json
// @Produce      json

// @Param        id   path  uint  true  "ID задачи"  minimum(1)

// @Success      204  {string}  string              "Задача успешно удалена"
// @Failure      400  {object}  models.ErrorResponse  "Некорректный формат ID"
// @Failure      404  {object}  models.ErrorResponse  "Задача не найдена"
// @Failure      401  {object}  models.ErrorResponse  "Неавторизованный запрос"
// @Failure      500  {object}  models.ErrorResponse  "Внутренняя ошибка сервера"

// @Security     ApiKeyAuth
// @Router       /todos/{id} [delete]
func (h *Handler) DeleteTodo(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_id",
			Message: "ID задачи должен быть положительным числом",
		})
		return
	}

	if err := h.service.DeleteTodo(c.Request.Context(), uint(id)); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error:   "not_found",
				Message: "Задача не найдена",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "internal_error",
			Message: "Не удалось удалить задачу",
		})
		return
	}

	c.Status(http.StatusNoContent)
}

// ==================== ВСПОМОГАТЕЛЬНЫЕ ФУНКЦИИ ====================

// formatValidationError форматирует ошибку валидации в человекочитаемый вид
func formatValidationError(e validator.FieldError) string {
	field := e.Field()
	tag := e.Tag()

	switch tag {
	case "required":
		return field + " является обязательным"
	case "min":
		return field + " должно быть не менее " + e.Param() + " символов"
	case "max":
		return field + " не должно превышать " + e.Param() + " символов"
	case "oneof":
		return field + " должно быть одним из: " + e.Param()
	default:
		return field + " не прошло валидацию: " + tag
	}
}

// ==================== HEALTH CHECK ====================

// HealthCheck возвращает статус работы API
// @Summary      Проверка здоровья API
// @Description  Возвращает статус работы сервиса и версию API
// @Tags         system
// @Produce      json

// @Success      200  {object}  map[string]interface{}  "API работает"
// @Router       /health [get]
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"service":   "todo-api",
		"version":   "1.0.0",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}