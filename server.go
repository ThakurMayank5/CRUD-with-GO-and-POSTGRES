package main

import (
	"github.com/gin-gonic/gin"
)

// CRUD Handlers
func createItem(c *gin.Context) {
	// Implementation for creating an item
}
func getItem(c *gin.Context) {
	// Implementation for retrieving an item
}
func updateItem(c *gin.Context) {
	// Implementation for updating an item
}
func deleteItem(c *gin.Context) {
	// Implementation for deleting an item
}

func main() {
	router := gin.Default()

	router.POST("/items", createItem)
	router.GET("/items/:id", getItem)
	router.PUT("/items/:id", updateItem)
	router.DELETE("/items/:id", deleteItem)

	router.Run("127.0.0.1:42069")

}
