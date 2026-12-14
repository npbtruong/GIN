package v2handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
}

func NewProductHandler() *ProductHandler {
	return &ProductHandler{}
}

func (u *ProductHandler) GetProductsV2(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "List all product (V2)"})
}

func (u *ProductHandler) GetProductsByIdV2(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Product by id (V2)"})
}
func (u *ProductHandler) CreateProductsV2(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Create product (V2)"})
}
func (u *ProductHandler) UpdateProductsV2(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Update product (V2)"})
}
func (u *ProductHandler) DeleteProductsV2(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "delete product (V2)"})
}
