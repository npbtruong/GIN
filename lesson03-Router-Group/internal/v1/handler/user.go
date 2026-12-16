package v1handler

import (
	"net/http"
	"npbtruong/route-group/utils"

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

	userId, err := utils.ValidationPositiveInt("id", userIdStr)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "User by id (V1)", "user_id": userId})
}

func (u *UserHandler) GetUsersByUUIdV1(ctx *gin.Context) {
	UuidStr := ctx.Param("uuid")
	uuidValue, err := utils.ValidationUuid("uuid", UuidStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "User by uuid (V1)", "UUID": uuidValue})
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
