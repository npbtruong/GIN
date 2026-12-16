package v1handler

import (
	"net/http"
	"npbtruong/route-group/utils"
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

	if err := utils.ValidationRequied("search", search); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := utils.ValidationStringLenght("search", search, 3, 20); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := utils.ValidationRegex("search", search, searchRegex, "must contain only letters,number and spaces"); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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
	if err := utils.ValidationRegex("slug", slug, slugRegex, "must contain only lowercase letter, number, hypens, dots"); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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
