package main

import (
	"database/sql"
	_ "github.com/lib/pq"

	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Item struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// CRUD Handlers
func createItem(c *gin.Context, db *sql.DB) {

	var newItem Item
	if err := c.BindJSON(&newItem); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Println("Creating item:", newItem.Name)

	query := `INSERT INTO items (name) VALUES ($1) RETURNING id`
	err := db.QueryRow(query, newItem.Name).Scan(&newItem.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, newItem)
}
func getItem(c *gin.Context, db *sql.DB) {
	id := c.Param("id")

	var item Item
	query := `SELECT id, name FROM items WHERE id = $1`
	err := db.QueryRow(query, id).Scan(&item.ID, &item.Name)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, item)

}
func updateItem(c *gin.Context, db *sql.DB) {

	id := c.Param("id")
	var updatedItem Item
	if err := c.BindJSON(&updatedItem); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `UPDATE items SET name = $1 WHERE id = $2`
	_, err := db.Exec(query, updatedItem.Name, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "item updated successfully"})
}
func deleteItem(c *gin.Context, db *sql.DB) {
	id := c.Param("id")

	query := `DELETE FROM items WHERE id = $1`
	_, err := db.Exec(query, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "item deleted successfully"})
}

func main() {

	connStr := "postgresql://postgres:POSTGRES_PASSWORD@localhost:5432/postgres?sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Error creating connection pool:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Cannot connect to DB:", err)
	}
	log.Println("Connected to Postgres ✅")

	// create table if not exists
	createTableQuery := `
	CREATE TABLE IF NOT EXISTS items (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL
	)`
	_, err = db.Exec(createTableQuery)
	if err != nil {
		log.Fatal("Error creating table:", err)
	}

	router := gin.Default()

	router.POST("/items", func(ctx *gin.Context) {
		createItem(ctx, db)
	})
	router.GET("/items/:id", func(ctx *gin.Context) {
		getItem(ctx, db)
	})
	router.PUT("/items/:id", func(ctx *gin.Context) {
		updateItem(ctx, db)
	})
	router.DELETE("/items/:id", func(ctx *gin.Context) {
		deleteItem(ctx, db)
	})

	router.Run("127.0.0.1:42069")

}
