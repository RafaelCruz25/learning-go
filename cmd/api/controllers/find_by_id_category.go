package controllers

import (
	"net/http"

	"github.com/RafaelCruz25/learning-go/internal/repositories"
	"github.com/RafaelCruz25/learning-go/internal/usecases"
	"github.com/gin-gonic/gin"
)

func FindByIDCategory(ctx *gin.Context, repository *repositories.Repository) {
	id := ctx.Param("id")

	useCase := usecases.NewFindByIDCategoryUseCase(repository)

	category, err := useCase.Execute(ctx, id)
	if err != nil {

		if err == repositories.ErrCategoryNotFound {
			ctx.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"error":   "Category Not Found",
			})
			return
		}

		ctx.JSON(http.StatusBadRequest, gin.H{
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
