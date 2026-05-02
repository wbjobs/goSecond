package routes

import (
	"todo-app/controllers"
	"todo-app/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Todo API is running",
		})
	})

	api := router.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", controllers.Register)
			auth.POST("/login", controllers.Login)
		}

		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.GET("/user", controllers.GetCurrentUser)

			categories := protected.Group("/categories")
			{
				categories.POST("", controllers.CreateCategory)
				categories.GET("", controllers.GetCategories)
				categories.GET("/:id", controllers.GetCategoryByID)
				categories.PUT("/:id", controllers.UpdateCategory)
				categories.DELETE("/:id", controllers.DeleteCategory)
			}

			todos := protected.Group("/todos")
			{
				todos.POST("", controllers.CreateTodo)
				todos.GET("", controllers.GetTodos)
				todos.GET("/stats", controllers.GetTodoStats)
				todos.GET("/:id", controllers.GetTodoByID)
				todos.PUT("/:id", controllers.UpdateTodo)
				todos.DELETE("/:id", controllers.DeleteTodo)
				todos.PATCH("/:id/toggle", controllers.ToggleTodoStatus)
			}
		}
	}
}
