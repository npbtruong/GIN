package v1handler

import (
	"fmt"
	"net/http"
	"npbtruong/lesson04/utils"
	"time"
	"uuid"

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

	ctx.JSON(http.StatusOK, gin.H{"message": "List all product (V1)", "Search": params.Search, "Limit": params.Limit, "Email": params.Email, "Date": params.Date})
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

type ProductImage struct {
	ImageName string `json:"image_name" binding:"required"`
	ImageLink string `json:"image_link" binding:"required,file_ext=jpg png gif"`
}

type ProductAttribute struct {
	AttributeName  string `json:"attribute_name" binding:"required"`
	AttributeValue string `json:"attribute_value" binding:"required"`
}

type ProductInfo struct {
	InfoKey   string `json:"info_key" binding:"required"`
	InfoValue string `json:"info_value" binding:"required"`
}

type CreateProductsV1Param struct {
	Name             string                 `json:"product_name" binding:"required,min=3,max=10"`
	Price            int                    `json:"price" binding:"required,min_int=10000"` // sữa handle Validation vướng chử lí tự
	Display          bool                   `json:"display" binding:"omitempty"`            // nếu ko truyền true có truyền false thì phải in ra là false
	Status           *bool                  `json:"status" binding:"omitempty"`             // nếu ko truyền true có truyền false thì phải in ra là false
	ProductImage     ProductImage           `json:"product_image" binding:"required"`       //dive chỉ dành cho slice/array/map
	Tags             []string               `json:"tags" binding:"required,gt=3,lt=5"`
	ProductAttribute []ProductAttribute     `json:"product_attribute" binding:"required,gt=0,dive"` //dive giúp kiểm tra phần bên trong
	ProductInfo      map[string]ProductInfo `json:"product_info" binding:"required,gt=0,dive"`
	ProductMetadata  map[string]any         `json:"product_metadata" binding:"omitempty"` //omitempty nghĩa là: nếu field đang là zero value ("", 0, false, nil) thì bỏ qua các rule đứng sau nó. Vì vậy nó chỉ có tác dụng khi đi kèm rule 
}

func (u *ProductHandler) CreateProductsV1(ctx *gin.Context) {
	param := CreateProductsV1Param{Display: true}

	if err := ctx.ShouldBindJSON(&param); err != nil {
		ctx.JSON(http.StatusBadRequest, utils.HandleValidation(err))
		return
	}

	for key := range param.ProductInfo {
		if _, err := uuid.Parse(key); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": gin.H{
					"product_info": fmt.Sprintf("Key %s không phải uuid hợp lệ", key),
				},
			})
			return
		}
	}

	if param.Status == nil {
		defaultStatus := true
		param.Status = &defaultStatus
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message":           "Create product (V1)",
		"product_name":      param.Name,
		"price":             param.Price,
		"display":           param.Display,
		"product_image":     param.ProductImage,
		"tags":              param.Tags,
		"product_attribute": param.ProductAttribute,
		"product_info":      param.ProductInfo,
		"product_metadata":  param.ProductMetadata,
	})
}

func (u *ProductHandler) UpdateProductsV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Update product (V1)"})
}
func (u *ProductHandler) DeleteProductsV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "delete product (V1)"})
}
