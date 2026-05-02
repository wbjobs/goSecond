package controllers

import (
	"net/http"
	"time"

	"todo-app/config"
	"todo-app/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CreateTodoRequest struct {
	Title       string     `json:"title" binding:"required,max=200"`
	Description string     `json:"description"`
	CategoryID  *uuid.UUID `json:"category_id"`
	DueDate     *time.Time `json:"due_date"`
}

type UpdateTodoRequest struct {
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	IsCompleted *bool      `json:"is_completed"`
	CategoryID  *uuid.UUID `json:"category_id"`
	DueDate     *time.Time `json:"due_date"`
}

func CreateTodo(c *gin.Context) {
	user := c.MustGet("user").(models.User)

	var req CreateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.CategoryID != nil {
		var category models.Category
		if err := config.DB.Where("id = ? AND user_id = ?", req.CategoryID, user.ID).First(&category).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Category not found or belongs to another user"})
			return
		}
	}

	todo := models.Todo{
		Title:       req.Title,
		Description: req.Description,
		UserID:      user.ID,
		CategoryID:  req.CategoryID,
		DueDate:     req.DueDate,
		IsCompleted: false,
	}

	if err := config.DB.Create(&todo).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create todo"})
		return
	}

	config.DB.Preload("Category").First(&todo, todo.ID)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Todo created successfully",
		"todo":    todo,
	})
}

func GetTodos(c *gin.Context) {
	user := c.MustGet("user").(models.User)

	query := config.DB.Model(&models.Todo{}).Where("user_id = ?", user.ID)

	isCompletedStr := c.Query("is_completed")
	if isCompletedStr != "" {
		var isCompleted bool
		if isCompletedStr == "true" || isCompletedStr == "1" {
			isCompleted = true
		} else if isCompletedStr == "false" || isCompletedStr == "0" {
			isCompleted = false
		}
		query = query.Where("is_completed = ?", isCompleted)
	}

	categoryIDStr := c.Query("category_id")
	if categoryIDStr != "" {
		categoryID, err := uuid.Parse(categoryIDStr)
		if err == nil {
			query = query.Where("category_id = ?", categoryID)
		}
	}

	startDateStr := c.Query("start_date")
	if startDateStr != "" {
		startDate, err := time.Parse("2006-01-02", startDateStr)
		if err == nil {
			query = query.Where("created_at >= ?", startDate)
		}
	}

	endDateStr := c.Query("end_date")
	if endDateStr != "" {
		endDate, err := time.Parse("2006-01-02", endDateStr)
		if err == nil {
			query = query.Where("created_at <= ?", endDate.Add(24*time.Hour))
		}
	}

	var todos []models.Todo
	if err := query.Preload("Category").Order("created_at DESC").Find(&todos).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get todos"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"todos": todos,
	})
}

func GetTodoByID(c *gin.Context) {
	user := c.MustGet("user").(models.User)

	todoIDStr := c.Param("id")
	todoID, err := uuid.Parse(todoIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo ID"})
		return
	}

	var todo models.Todo
	if err := config.DB.Where("id = ? AND user_id = ?", todoID, user.ID).Preload("Category").First(&todo).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"todo": todo,
	})
}

func UpdateTodo(c *gin.Context) {
	user := c.MustGet("user").(models.User)

	todoIDStr := c.Param("id")
	todoID, err := uuid.Parse(todoIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo ID"})
		return
	}

	var todo models.Todo
	if err := config.DB.Where("id = ? AND user_id = ?", todoID, user.ID).First(&todo).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}

	var req UpdateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updates := make(map[string]interface{})

	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.IsCompleted != nil {
		updates["is_completed"] = *req.IsCompleted
	}
	if req.CategoryID != nil {
		var category models.Category
		if err := config.DB.Where("id = ? AND user_id = ?", req.CategoryID, user.ID).First(&category).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Category not found or belongs to another user"})
			return
		}
		updates["category_id"] = *req.CategoryID
	}
	if req.DueDate != nil {
		updates["due_date"] = *req.DueDate
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No valid fields to update"})
		return
	}

	if err := config.DB.Model(&todo).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update todo"})
		return
	}

	config.DB.Preload("Category").First(&todo, todo.ID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Todo updated successfully",
		"todo":    todo,
	})
}

func DeleteTodo(c *gin.Context) {
	user := c.MustGet("user").(models.User)

	todoIDStr := c.Param("id")
	todoID, err := uuid.Parse(todoIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo ID"})
		return
	}

	var todo models.Todo
	if err := config.DB.Where("id = ? AND user_id = ?", todoID, user.ID).First(&todo).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}

	if err := config.DB.Delete(&todo).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete todo"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Todo deleted successfully",
	})
}

func ToggleTodoStatus(c *gin.Context) {
	user := c.MustGet("user").(models.User)

	todoIDStr := c.Param("id")
	todoID, err := uuid.Parse(todoIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo ID"})
		return
	}

	var todo models.Todo
	if err := config.DB.Where("id = ? AND user_id = ?", todoID, user.ID).First(&todo).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}

	todo.IsCompleted = !todo.IsCompleted

	if err := config.DB.Save(&todo).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update todo status"})
		return
	}

	config.DB.Preload("Category").First(&todo, todo.ID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Todo status updated successfully",
		"todo":    todo,
	})
}

func GetTodoStats(c *gin.Context) {
	user := c.MustGet("user").(models.User)

	var total int64
	config.DB.Model(&models.Todo{}).Where("user_id = ?", user.ID).Count(&total)

	var completed int64
	config.DB.Model(&models.Todo{}).Where("user_id = ? AND is_completed = ?", user.ID, true).Count(&completed)

	var pending int64
	config.DB.Model(&models.Todo{}).Where("user_id = ? AND is_completed = ?", user.ID, false).Count(&pending)

	var overdue int64
	today := time.Now().Truncate(24 * time.Hour)
	config.DB.Model(&models.Todo{}).Where("user_id = ? AND is_completed = ? AND due_date < ?", user.ID, false, today).Count(&overdue)

	c.JSON(http.StatusOK, gin.H{
		"total":     total,
		"completed": completed,
		"pending":   pending,
		"overdue":   overdue,
	})
}
