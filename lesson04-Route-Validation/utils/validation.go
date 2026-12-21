package utils

import (
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func HandleValidation(err error) gin.H {
	validationErrors, ok := err.(validator.ValidationErrors)
	if ok {
		errors := map[string]string{}

		for _, fieldError := range validationErrors {
			switch fieldError.Tag() {
			case "gt":
				errors[fieldError.Field()] = fieldError.Field() + " phải lớn hơn " + fieldError.Param()
			case "uuid":
				errors[fieldError.Field()] = fieldError.Field() + " phải là uuid hợp lệ"
			}

		}

		return gin.H{
			"error": errors,
		}

	}
	return gin.H{
		"error": "Yêu cầu không hợp lệ: " + err.Error(),
	}
}
