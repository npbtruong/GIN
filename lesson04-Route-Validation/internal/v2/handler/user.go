package v2handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

func (u *UserHandler) GetUsersV2(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "List all user (V2)"})
}

func (u *UserHandler) GetUsersByIdV2(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "User by id (V2)"})
}
func (u *UserHandler) CreateUsersV2(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Create user (V2)"})
}
func (u *UserHandler) UpdateUsersV2(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Update user (V2)"})
}
func (u *UserHandler) DeleteUsersV2(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "delete user (V2)"})
}
