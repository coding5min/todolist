package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type Todo struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateTodoRequest struct {
	Title string `json:"title"`
}

type UpdateTodoRequest struct {
	Completed bool `json:"completed"`
}

var db *pgxpool.Pool

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env файл не найден, читаем переменные окружения из системы")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL не задан")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbpool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		log.Fatal("Ошибка подключения к PostgreSQL:", err)
	}

	db = dbpool
	defer db.Close()

	err = db.Ping(context.Background())
	if err != nil {
		log.Fatal("PostgreSQL не отвечает:", err)
	}

	log.Println("PostgreSQL подключен")

	r := gin.Default()

	r.Use(corsMiddleware())

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "TodoList API работает",
		})
	})

	r.GET("/todos", getTodos)
	r.POST("/todos", createTodo)
	r.PUT("/todos/:id", updateTodo)
	r.DELETE("/todos/:id", deleteTodo)

	log.Println("Сервер запущен на порту:", port)

	err = r.Run("0.0.0.0:" + port)
	if err != nil {
		log.Fatal("Ошибка запуска сервера:", err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func getTodos(c *gin.Context) {
	rows, err := db.Query(
		context.Background(),
		`
		SELECT id, title, completed, created_at
		FROM todos
		ORDER BY id DESC
		`,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Ошибка получения задач",
		})
		return
	}

	defer rows.Close()

	todos := []Todo{}

	for rows.Next() {
		var todo Todo

		err := rows.Scan(
			&todo.ID,
			&todo.Title,
			&todo.Completed,
			&todo.CreatedAt,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Ошибка чтения задачи",
			})
			return
		}

		todos = append(todos, todo)
	}

	c.JSON(http.StatusOK, todos)
}

func createTodo(c *gin.Context) {
	var req CreateTodoRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Неверный JSON",
		})
		return
	}

	if req.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "title обязателен",
		})
		return
	}

	var todo Todo

	err = db.QueryRow(
		context.Background(),
		`
		INSERT INTO todos (title)
		VALUES ($1)
		RETURNING id, title, completed, created_at
		`,
		req.Title,
	).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Completed,
		&todo.CreatedAt,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Ошибка создания задачи",
		})
		return
	}

	c.JSON(http.StatusCreated, todo)
}

func updateTodo(c *gin.Context) {
	idParam := c.Param("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Неверный id",
		})
		return
	}

	var req UpdateTodoRequest

	err = c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Неверный JSON",
		})
		return
	}

	var todo Todo

	err = db.QueryRow(
		context.Background(),
		`
		UPDATE todos
		SET completed = $1
		WHERE id = $2
		RETURNING id, title, completed, created_at
		`,
		req.Completed,
		id,
	).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Completed,
		&todo.CreatedAt,
	)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Задача не найдена",
		})
		return
	}

	c.JSON(http.StatusOK, todo)
}

func deleteTodo(c *gin.Context) {
	idParam := c.Param("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Неверный id",
		})
		return
	}

	result, err := db.Exec(
		context.Background(),
		`
		DELETE FROM todos
		WHERE id = $1
		`,
		id,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Ошибка удаления задачи",
		})
		return
	}

	if result.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Задача не найдена",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Задача удалена",
	})
}