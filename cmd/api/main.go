package main

import (
	"log"
	"net/http"

	"github.com/RafaelCruz25/learning-go/internal/database"
	"github.com/gin-gonic/gin"
)

func main() {
	// Inicializar pool PostgreSQL
	dbPool := database.NewPool("postgres://postgres:postgres@localhost:5433/goapp")
	defer dbPool.Close()

	// Executar migrations
	if err := database.RunMigrations(dbPool); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {

		c.JSON(http.StatusOK, gin.H{
			"success": true,
		})
	})

	CategoryRoutes(router, dbPool)

	router.Run(":8080")
}
