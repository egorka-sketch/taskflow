package main

import (
	"database/sql"
	"net/http"
	"strconv"

	"taskflow/internal/auth"
	"taskflow/internal/functional"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type TaskHandler struct {
	DB *sql.DB
}

func (h *TaskHandler) Register(c echo.Context) error {
	var req struct {
		Login    string `json:"login"`
		Password string `json:"password"`
		Name     string `json:"name"`
		Email    string `json:"email"`
		Role     string `json:"role"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	id, err := auth.RegisterUser(h.DB, req.Login, req.Password, req.Name, req.Email, req.Role)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, map[string]int64{"id": id})
}

func (h *TaskHandler) Login(c echo.Context) error {
	var req struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	user, err := auth.LoginUser(h.DB, req.Login, req.Password)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "неверный логин или пароль"})
	}

	return c.JSON(http.StatusOK, user)
}

func (h *TaskHandler) CreateTask(c echo.Context) error {
	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		DueDate     string `json:"due_date"`
		Priority    string `json:"priority"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	id, err := functional.CreateTask(h.DB, req.Title, req.Description, req.DueDate, req.Priority)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, map[string]int64{"id": id})
}

func (h *TaskHandler) ListTasks(c echo.Context) error {
	tasks, err := functional.ListTasks(h.DB)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, tasks)
}

func (h *TaskHandler) GetTask(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}

	task, err := functional.GetTask(h.DB, id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "task not found"})
	}
	return c.JSON(http.StatusOK, task)
}

func (h *TaskHandler) UpdateStatus(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	err = functional.UpdateTaskStatus(h.DB, id, req.Status)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.NoContent(http.StatusOK)
}

func (h *TaskHandler) DeleteTask(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}

	err = functional.DeleteTask(h.DB, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.NoContent(http.StatusOK)
}

func main() {
	database, err := functional.InitDB("./taskflow.db")
	if err != nil {
		panic(err)
	}
	defer database.Close()

	e := echo.New()
	e.Use(middleware.CORS())

	h := &TaskHandler{DB: database}

	// Маршруты авторизации
	e.POST("/register", h.Register)
	e.POST("/login", h.Login)

	// Маршруты задач
	e.POST("/tasks", h.CreateTask)
	e.GET("/tasks", h.ListTasks)
	e.GET("/tasks/:id", h.GetTask)
	e.PATCH("/tasks/:id/status", h.UpdateStatus)
	e.DELETE("/tasks/:id", h.DeleteTask)

	e.Logger.Fatal(e.Start(":8080"))
}
