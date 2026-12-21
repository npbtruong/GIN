package v1handler

import (
	"net/http"
	"npbtruong/lesson04/utils"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
}

/*
thư viện validate https://github.com/go-playground/validator package này sài gọi struct và tags

/users/100 ctx.ShoulBinfUrri(&params) ID int `uri:"id" binding:"gt=0"` (uri là param ,gt là greater than có thể sài lt less than)
/users?search=tuan ctx.ShouldBindQuery(&params) Search string `form:"search" binding:"required"`
*/
type GetUsersByIdV1Param struct {
	ID int `uri:"id" binding:"gt=0"` // có binding so sánh nên uri bắt buộc phải int
}

type GetUsersByUuidV1Param struct {
	UUID string `uri:"uuid" binding:"uuid"`
}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

func (u *UserHandler) GetUsersV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "List all user (V1)"})
}

func (u *UserHandler) GetUsersByIdV1(ctx *gin.Context) {
	params := GetUsersByIdV1Param{}

	if err := ctx.ShouldBindUri(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, utils.HandleValidation(err))

		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "User by id (V1)", "id": params.ID})
}

func (u *UserHandler) GetUsersByUuidV1(ctx *gin.Context) {
	params := GetUsersByUuidV1Param{}
	if err := ctx.ShouldBindUri(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, utils.HandleValidation(err))

		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "User by id (V1)", "Uuid": params.UUID})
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
