package main

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	
	_ "todo-api/docs" 
	
	"todo-api/handlers"       // handlers в корне
	"todo-api/internal/service" // service внутри internal
)

// @title           Todo API
// @version         1.0.0
// @description     REST API для управления списком задач с полной Swagger-документацией
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    https://your-project.com/support
// @contact.email  support@your-project.com

// @license.name   MIT
// @license.url    https://opensource.org/licenses/MIT

// @host          localhost:8080
// @BasePath      /api/v1
// @schemes       http https

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
// @description Введите токен в формате: "Bearer <ваш_токен>". Для теста используйте: Bearer test123

func main() {
	// Инициализация
	svc := service.NewTodoService()
	h := handlers.NewHandler(svc)

	// Настройка Gin
	r := gin.Default()
	r.Use(handlers.LoggerMiddleware())
	r.Use(handlers.CORSMiddleware())

	// Публичные маршруты
	r.GET("/health", h.HealthCheck)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API v1 с аутентификацией
	api := r.Group("/api/v1")
	api.Use(handlers.AuthMiddleware("test123", "demo456")) // В продакшене: загрузка из конфига/БД
	{
		// CRUD для задач
		api.GET("/todos", h.GetAllTodos)
		api.GET("/todos/:id", h.GetTodoByID)
		api.POST("/todos", h.CreateTodo)
		api.PUT("/todos/:id", h.UpdateTodo)
		api.DELETE("/todos/:id", h.DeleteTodo)
	}

	// Запуск сервера
	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}