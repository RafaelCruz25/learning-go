package main

import (
	"github.com/RafaelCruz25/learning-go/cmd/api/controllers"
	"github.com/RafaelCruz25/learning-go/internal/repositories"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func CategoryRoutes(router *gin.Engine, dbPool *pgxpool.Pool) {
	categoryRoutes := router.Group("/categories")

	categoryRepository := repositories.NewRepository(dbPool)

	categoryRoutes.POST("/", func(ctx *gin.Context) {
		controllers.CreateCategory(ctx, categoryRepository)
	})

	categoryRoutes.GET("/", func(ctx *gin.Context) {
		controllers.ListCategories(ctx, categoryRepository)
	})

	categoryRoutes.GET("/:id", func(ctx *gin.Context) {
		controllers.FindByIDCategory(ctx, categoryRepository)
	})

	categoryRoutes.DELETE("/:id", func(ctx *gin.Context) {
		controllers.DeleteByIDCategory(ctx, categoryRepository)
	})
}
