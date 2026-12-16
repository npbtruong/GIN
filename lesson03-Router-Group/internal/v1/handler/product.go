package v1handler

import (
	"net/http"
	"regexp"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
}

var slugRegex = regexp.MustCompile(`^[a-z0-9]+(?:[-.][a-z0-9]+)*$`)

var searchRegex = regexp.MustCompile(`^[a-zA-Z0-9\s]+$`)

func NewProductHandler() *ProductHandler {
	return &ProductHandler{}
}

func (u *ProductHandler) GetProductsV1(ctx *gin.Context) {
	//query fillter
	search := ctx.Query("search")

	if search == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Search Required"})
		return
	}

	if len(search) < 3 || len(search) > 50 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Search name between 3 and 50 charactor"})
		return
	}
	if !searchRegex.MatchString(search) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Search must contain only lette,number and spaces"})
		return
	}

	limitStr := ctx.DefaultQuery("Limit", "10")
	limit, err := strconv.Atoi(limitStr)

	if err != nil || limit < 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Limit must be a positive number"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "List all product (V1)",
		"search":  search,
		"limit":   limit,
	})
}

func (u *ProductHandler) GetProductsBySlugV1(ctx *gin.Context) {
	slug := ctx.Param("slug")
	if !slugRegex.MatchString(slug) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Slug must contain only lowercase letter, number, hypens and dots"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Product by id (V1)", "SLug": slug})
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
