package models

// Todo представляет задачу в списке дел
// @Description Полная информация о задаче пользователя
type Todo struct {
	// ID уникальный идентификатор задачи
	// Example: 123
	ID uint `json:"id" example:"123"`
	
	// Title заголовок задачи (обязательное поле)
	// Example: "Купить молоко"
	// Required: true
	Title string `json:"title" example:"Купить молоко" minLength:"1" maxLength:"200"`
	
	// Description подробное описание задачи
	// Example: "Купить 2 литра молока в магазине у дома"
	Description string `json:"description,omitempty" example:"Купить 2 литра молока в магазине у дома"`
	
	// Completed статус выполнения задачи
	// Example: false
	Completed bool `json:"completed" example:"false"`
	
	// Priority приоритет задачи: низкий, средний, высокий
	// Example: "medium"
	// Enums: low, medium, high
	Priority string `json:"priority" example:"medium" enums:"low,medium,high"`
	
	// CreatedAt дата создания задачи
	// Example: "2024-01-15T10:30:00Z"
	CreatedAt string `json:"created_at" example:"2024-01-15T10:30:00Z"`
	
	// UpdatedAt дата последнего обновления
	// Example: "2024-01-16T14:20:00Z"
	UpdatedAt string `json:"updated_at,omitempty" example:"2024-01-16T14:20:00Z"`
}

// TodoCreate данные для создания новой задачи
// @Description Структура запроса для создания задачи
type TodoCreate struct {
	// Title заголовок задачи (обязательный)
	// Required: true
	Title string `json:"title" example:"Новая задача" minLength:"1" maxLength:"200"`
	
	// Description описание задачи
	Description string `json:"description,omitempty" example:"Описание задачи"`
	
	// Priority приоритет задачи
	// Enums: low, medium, high
	Priority string `json:"priority,omitempty" example:"medium" enums:"low,medium,high"`
}

// TodoUpdate данные для обновления задачи
// @Description Структура запроса для частичного обновления задачи
type TodoUpdate struct {
	// Title новый заголовок задачи
	Title *string `json:"title,omitempty" example:"Обновлённый заголовок"`
	
	// Description новое описание
	Description *string `json:"description,omitempty" example:"Новое описание"`
	
	// Completed статус выполнения
	Completed *bool `json:"completed,omitempty" example:"true"`
	
	// Priority новый приоритет
	// Enums: low, medium, high
	Priority *string `json:"priority,omitempty" example:"high" enums:"low,medium,high"`
}

// ErrorResponse стандартный формат ошибки API
// @Description Структура ответа при ошибке
type ErrorResponse struct {
	// Error код ошибки
	// Example: "validation_failed"
	Error string `json:"error" example:"validation_failed"`
	
	// Message человекочитаемое сообщение об ошибке
	// Example: "Поле 'title' является обязательным"
	Message string `json:"message" example:"Поле 'title' является обязательным"`
	
	// Details дополнительные детали ошибки (опционально)
	Details map[string]interface{} `json:"details,omitempty"`
}