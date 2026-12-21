package v1handler

import (
	"net/http"
	"npbtruong/lesson04/utils"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
}

type GetCategoryByCategoryV1Param struct {
	Category string `uri:"category" binding:"oneof=php python golang"`
}

func NewCategoryHandler() *CategoryHandler {
	return &CategoryHandler{}
}

func (c *CategoryHandler) GetCategoryByCategoryV1(ctx *gin.Context) {
	params := GetCategoryByCategoryV1Param{}
	if err := ctx.ShouldBindUri(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, utils.HandleValidation(err))

		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Category by Category (V1)", "Category": params.Category})
}
