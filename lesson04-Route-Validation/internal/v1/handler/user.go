package v1handler

import (
	"net/http"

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
	ctx.JSON(http.StatusOK, gin.H{"message": "User by id (V1)"})
}
func (u *UserHandler) GetUsersByUuidV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "User by id (V1)"})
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
