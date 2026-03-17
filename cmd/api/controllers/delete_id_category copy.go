package controllers

import (
	"net/http"

	"github.com/RafaelCruz25/learning-go/internal/repositories"
	"github.com/RafaelCruz25/learning-go/internal/usecases"
	"github.com/gin-gonic/gin"
)

func DeleteByIDCategory(ctx *gin.Context, repository *repositories.Repository) {
	id := ctx.Param("id")

	useCase := usecases.NewDeleteByIDCategoryUseCase(repository)

	category, err := useCase.Execute(ctx, id)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusNotFound,
			gin.H{
				"success": false,
				"error":   err.Error(),
			})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    category,
	})
}
