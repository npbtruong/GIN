package v1handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
}

func NewProductHandler() *ProductHandler {
	return &ProductHandler{}
}

func (u *ProductHandler) GetProductsV1(ctx *gin.Context) {
	limit := ctx.DefaultQuery("limit", "10")
	ctx.JSON(http.StatusOK, gin.H{
		"message": "List all product (V1)",
		"limit":   limit})
}

func (u *ProductHandler) GetProductsByIdV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Product by id (V1)"})
}
func (u *ProductHandler) GetProductsBySlugV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Product by slug (V1)"})
}
func (u *ProductHandler) CreateProductsV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Create product (V1)"})
}
func (u *ProductHandler) UpdateProductsV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Update product (V1)"})
}
func (u *ProductHandler) DeleteProductsV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "delete product (V1)"})
}
