package v1handler

import (
	"net/http"
	"npbtruong/lesson04/utils"
	"time"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
}

func NewProductHandler() *ProductHandler {
	return &ProductHandler{}
}

type GetProductsBySlugV1Param struct {
	Slug string `uri:"slug" binding:"slug,max=5,min=2"`
}

type GetProductsV1QueryParam struct {
	Search string `form:"search" binding:"required,max=5,min=2,search"`
	Limit  int    `form:"limit" binding:"omitempty,gte=1,lte=100"` //omitempty là để tránh trường hợp ko nhập limit int quy định rỗng là 0 tức bé hơn gte là 1 => lỗi
	Email  string `form:"email" binding:"omitempty,email"`
	Date   string `form:"datetime" binding:"omitempty,datetime=2006-01-02"`
}

func (u *ProductHandler) GetProductsV1(ctx *gin.Context) {

	params := GetProductsV1QueryParam{}

	if err := ctx.ShouldBindQuery(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, utils.HandleValidation(err))

		return
	}

	if params.Limit == 0 {
		params.Limit = 1
	}

	if params.Email == "" {
		params.Email = "No email"
	}

	if params.Date == "" {
		params.Date = time.Now().Format("2006-01-02")
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "List all product (V1)", "Search": params.Search, "Limit": params.Limit, "Email": params.Email,"Date":params.Date})
}

func (u *ProductHandler) GetProductsByIdV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Product by id (V1)"})
}

func (u *ProductHandler) GetProductsBySlugV1(ctx *gin.Context) {
	params := GetProductsBySlugV1Param{}
	if err := ctx.ShouldBindUri(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, utils.HandleValidation(err))

		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Product by slug (V1)", "Slug": params.Slug})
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
