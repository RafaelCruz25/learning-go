package controllers

import (
	"net/http"

	"github.com/RafaelCruz25/learning-go/internal/repositories"
	"github.com/RafaelCruz25/learning-go/internal/usecases"
	"github.com/gin-gonic/gin"
)

func ListCategories(ctx *gin.Context, repository *repositories.Repository) {
	useCase := usecases.NewListCategoryUseCase(repository)

	categories, err := useCase.Execute(ctx)

	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest,
			gin.H{
				"success": false,
				"error":   err.Error(),
			})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"success":    true,
		"categories": categories,
	})

}
