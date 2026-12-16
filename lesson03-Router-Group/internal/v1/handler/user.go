package v1handler

import (
	"net/http"
	"strconv"
	"uuid"

	/*
		Auto-increment ID:  app nhỏ DB nội bộ, ID không lộ ra ngoài nhưng dễ đoán và khó merge giữa nhiều DB.
		UUIDv7: ID công khai qua API/URL, hệ thống phân tán, hoặc client cần tự sinh ID.
	*/

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

func (u *UserHandler) GetUsersV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "List all user (V1)"})
}

func (u *UserHandler) GetUsersByIdV1(ctx *gin.Context) {
	userIdStr := ctx.Param("id") // string
	userId, err := strconv.Atoi(userIdStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "ID must be a number",
			"user_id": userId,
		})
		return
	}

	if userId <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID must be a positive number"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "User by id (V1)", "user_id": userId})
}

func (u *UserHandler) GetUsersByUUIdV1(ctx *gin.Context) {
	UUIdStr := ctx.Param("uuid")
	_, err := uuid.Parse(UUIdStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "ID must be a valid UUId", // nó parse được là uuid đúng ko được là tào lao
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "User by uuid (V1)", "UUID": UUIdStr})
}

func (u *UserHandler) CreateUsersV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Create user (V1)"})
}

func (u *UserHandler) UpdateUsersV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Update user (V1)"})
}

func (u *UserHandler) DeleteUsersV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "delete user (V1)"})
}
