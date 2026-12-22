package utils

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

/*
thư viện validate https://github.com/go-playground/validator package này sài gọi struct và tags
ShouldBindUri thì tag là `uri:"param" binding:"luật"`
ShouldBindQuery thì tag là `from:"query" binding:"luật"`

*/

func HandleValidation(err error) gin.H {
	validationErrors, ok := err.(validator.ValidationErrors)
	if ok {
		errors := map[string]string{}

		for _, fieldError := range validationErrors {
			switch fieldError.Tag() {
			case "gt":
				errors[fieldError.Field()] = fieldError.Field() + " phải lớn hơn " + fieldError.Param()
			case "lt":
				errors[fieldError.Field()] = fieldError.Field() + " phải nhỏ hơn " + fieldError.Param()
			case "gte":
				errors[fieldError.Field()] = fieldError.Field() + " phải lớn hơn hoặc bằng " + fieldError.Param()
			case "lte":
				errors[fieldError.Field()] = fieldError.Field() + " phải nhỏ hơn hoặc bằng " + fieldError.Param()
			case "uuid":
				errors[fieldError.Field()] = fieldError.Field() + " phải là uuid hợp lệ"
			case "slug":
				errors[fieldError.Field()] = fieldError.Field() + " chỉ được chữ thường ,số, dâu sgachj , dấu chấm"

			case "min":
				errors[fieldError.Field()] = fmt.Sprintf("%s không được ít hơn %s kí tự", fieldError.Field(), fieldError.Param())
			case "max":
				errors[fieldError.Field()] = fmt.Sprintf("%s không được nhiều hơn %s kí tự", fieldError.Field(), fieldError.Param())
			case "oneof":
				allowedValue := strings.Join(strings.Split(fieldError.Param(), " "), ",")
				errors[fieldError.Field()] = fmt.Sprintf("%s phải là một trong các giá trị: %s", fieldError.Field(), allowedValue)
			case "required":
				errors[fieldError.Field()] = fieldError.Field() + " là bắc buộc"

			case "search":
				errors[fieldError.Field()] = fieldError.Field() + " chỉ được chữ thường,in hoa ,số, khoảnh trắng"
			case "email":
				errors[fieldError.Field()] = fieldError.Field() + " phải nhập đúng kiểu email"
			case "datetime":
				errors[fieldError.Field()] = fieldError.Field() + " phải nhập đúng kiểu YYYY-MM-DD"
			case "min-price":
				errors[fieldError.Field()] = fmt.Sprintf("%s không được ít hơn %s", fieldError.Field(), fieldError.Param())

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

func RegisterValidators() error {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return fmt.Errorf("failed to get validator engine")
	}

	var slugRegex = regexp.MustCompile(`^[a-z0-9]+(?:[-.][a-z0-9]+)*$`)
	v.RegisterValidation("slug", func(fl validator.FieldLevel) bool {
		return slugRegex.MatchString(fl.Field().String())
	})

	var searchRegex = regexp.MustCompile(`^[a-zA-Z0-9\s]+$`)
	v.RegisterValidation("search", func(fl validator.FieldLevel) bool {
		return searchRegex.MatchString(fl.Field().String())
	})

	v.RegisterValidation("min-price", func(fl validator.FieldLevel) bool {
		minPrice, err := strconv.ParseInt(fl.Param(), 10, 64)
		if err != nil {
			return false
		}
		return fl.Field().Int() >= minPrice
	})
	return nil
}
