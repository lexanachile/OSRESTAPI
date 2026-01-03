package http

import (
	"encoding/json"
	"log"
	"net/http"

	"OSRESTAPI/internal/config"
	"OSRESTAPI/internal/database"
	"OSRESTAPI/internal/models"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
)

type TaskHandler struct{}

func NewTaskHandler() *TaskHandler {
	return &TaskHandler{}
}

func (h *TaskHandler) HealthCheck(c echo.Context) error {
	sqlDB, err := database.TaskPostgresDB.DB()
	if err != nil || sqlDB.Ping() != nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "unhealthy", "reason": "db_down"})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "healthy"})
}

func (h *TaskHandler) GetTasks(c echo.Context) error {
	var tasks []models.Task
	if err := database.TaskPostgresDB.Find(&tasks).Error; err != nil {
		log.Printf("Error finding tasks: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Could not get tasks"})
	}
	return c.JSON(http.StatusOK, tasks)
}

func (h *TaskHandler) GetTask(c echo.Context) error {
	id := c.Param("id")
	redisKey := "task:" + id

	val, err := database.TaskRedisClient.Get(database.Ctx, redisKey).Result()
	if err == nil {
		var task models.Task
		if err := json.Unmarshal([]byte(val), &task); err == nil {
			return c.JSON(http.StatusOK, task)
		} else {
			log.Printf("JSON unmarshal error for cache: %v", err)
		}
	} else if err != redis.Nil {
		log.Printf("Redis error: %v", err)
	}

	var task models.Task
	if err := database.TaskPostgresDB.First(&task, "id = ?", id).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Task not found"})
	}

	jsonTask, err := json.Marshal(task)
	if err == nil {
		database.TaskRedisClient.Set(database.Ctx, redisKey, jsonTask, config.CacheTTL)
	}

	return c.JSON(http.StatusOK, task)
}

func (h *TaskHandler) CreateTask(c echo.Context) error {
	var task models.Task
	if err := c.Bind(&task); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}
	task.ID = uuid.New().String()

	if err := database.TaskPostgresDB.Create(&task).Error; err != nil {
		log.Printf("Error creating task: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Could not create task"})
	}
	return c.JSON(http.StatusCreated, task)
}

func (h *TaskHandler) UpdateTask(c echo.Context) error {
	id := c.Param("id")
	var update models.Task
	if err := c.Bind(&update); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	var task models.Task
	if err := database.TaskPostgresDB.First(&task, "id = ?", id).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Task not found"})
	}

	if update.Title != "" {
		task.Title = update.Title
	}
	if update.Description != "" {
		task.Description = update.Description
	}
	if update.Status != "" {
		task.Status = update.Status
	}

	if err := database.TaskPostgresDB.Save(&task).Error; err != nil {
		log.Printf("Error updating task: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Could not save task"})
	}

	database.TaskRedisClient.Del(database.Ctx, "task:"+id)

	return c.JSON(http.StatusOK, task)
}

func (h *TaskHandler) DeleteTask(c echo.Context) error {
	id := c.Param("id")
	var task models.Task
	if err := database.TaskPostgresDB.First(&task, "id = ?", id).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Task not found"})
	}

	if err := database.TaskPostgresDB.Delete(&task).Error; err != nil {
		log.Printf("Error deleting task: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Could not delete task"})
	}

	database.TaskRedisClient.Del(database.Ctx, "task:"+id)

	return c.JSON(http.StatusOK, task)
}
