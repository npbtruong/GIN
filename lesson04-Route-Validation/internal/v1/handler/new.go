package v1handler

import (
	"fmt"
	"net/http"
	"npbtruong/lesson04/utils"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

type NewsHandler struct {
}

type PostNewsV1Param struct {
	Title  string `form:"title" binding:"required"`
	Status string `form:"status" binding:"required,oneof=1 2"`
}

func NewNewsHandler() *NewsHandler {
	return &NewsHandler{}
}

func (n NewsHandler) GetNewsV1(ctx *gin.Context) {
	slug := ctx.Param("slug")

	if slug != "" {
		ctx.JSON(http.StatusOK, gin.H{"message": "New data (V1)", "slug": "NO NEW"})

	} else {
		ctx.JSON(http.StatusOK, gin.H{"message": "New data (V1)", "slug": slug})
	}
}

func (n NewsHandler) PostNewsV1(ctx *gin.Context) {
	var params PostNewsV1Param

	if err := ctx.ShouldBind(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, utils.HandleValidation(err))
		return
	}

	image, err := ctx.FormFile("image")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "File is required"})
		return
	}

	// <<20 là 1^20 tức 1MB á
	if image.Size > 5<<20 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "File is too large maximum 5MB"})
		return
	}

	err = os.MkdirAll("./uploads", os.ModePerm)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Cannot create upload folder"})
		return
	}

	dst := fmt.Sprintf("./uploads/%s", filepath.Base(image.Filename))

	if err := ctx.SaveUploadedFile(image, dst); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Cannot save file"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Post News V1",
		"title":   params.Title,
		"status":  params.Status,
		"image":   image.Filename,
		"path":    dst,
	})
}

func (n NewsHandler) PostUploadFileNewsV1(ctx *gin.Context) {
	var params PostNewsV1Param

	if err := ctx.ShouldBind(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, utils.HandleValidation(err))
		return
	}

	image, err := ctx.FormFile("image")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "File is required"})
		return
	}

	fileName, err := utils.ValidateFile(image, "./uploads")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Post News V1",
		"title":   params.Title,
		"status":  params.Status,
		"image":   fileName,
		"path":    "/uploads/" + fileName,
	})
}

func (n NewsHandler) PostUploadMultipleFileNewsV1(ctx *gin.Context) {
	var params PostNewsV1Param

	if err := ctx.ShouldBind(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, utils.HandleValidation(err))
		return
	}

	form, err := ctx.MultipartForm()
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Multipart form"})
		return
	}

	images := form.File["images"]
	if len(images) == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "No file provide"})
		return
	}

	var successFiles []string
	var failFiles []map[string]string

	// images là slice gồm index và phần tử
	for _, image := range images {
		fileName, err := utils.ValidateFile(image, "./uploads")
		if err != nil {
			failFiles = append(failFiles, map[string]string{
				"filename": image.Filename,
				"error":    err.Error(),
			})
			continue
		}

		tempFilePath := "http://localhost:8080/images/" + fileName

		successFiles = append(successFiles, tempFilePath)
	}

	response := gin.H{
		"message": "Post News V1",
		"title":   params.Title,
		"status":  params.Status,
		"images":  successFiles,
	}

	if len(failFiles) > 0 {
		response["message"] = "Upload complete with partial error!"
		response["error_files"] = failFiles
	}

	ctx.JSON(http.StatusOK, response)
}
