package utils

import (
	"fmt"
	"path/filepath"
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

			root := strings.Split(fieldError.Namespace(), ".")[0]

			rawPath := strings.TrimPrefix(fieldError.Namespace(), root+".")

			parts := strings.Split(rawPath, ".")

			for i, part := range parts {
				if strings.Contains("part", "[") {
					idx := strings.Index(part, "[")
					base := camelToSnake(part[:idx])
					index := part[:idx]
					parts[i] = base + index
				} else {
					parts[i] = camelToSnake(part)
				}

			}

			fieldPart := strings.Join(parts, ".")

			switch fieldError.Tag() {
			case "gt":
				errors[fieldPart] = fmt.Sprintf("%s phải lớn hơn %s", fieldPart, fieldError.Param())
			case "lt":
				errors[fieldPart] = fmt.Sprintf("%s phải nhỏ hơn %s", fieldPart, fieldError.Param())
			case "gte":
				errors[fieldPart] = fmt.Sprintf("%s phải lớn hơn hoặc bằng %s", fieldPart, fieldError.Param())
			case "lte":
				errors[fieldPart] = fmt.Sprintf("%s phải nhỏ hơn hoặc bằng %s", fieldPart, fieldError.Param())
			case "uuid":
				errors[fieldPart] = fmt.Sprintf("%s phải là uuid hợp lệ", fieldPart)
			case "slug":
				errors[fieldPart] = fmt.Sprintf("%s chỉ được chữ thường ,số, dâu sgachj , dấu chấm", fieldPart)

			case "min":
				errors[fieldPart] = fmt.Sprintf("%s không được ít hơn %s kí tự", fieldPart, fieldError.Param())
			case "max":
				errors[fieldPart] = fmt.Sprintf("%s không được nhiều hơn %s kí tự", fieldPart, fieldError.Param())
			case "oneof":
				allowedValue := strings.Join(strings.Split(fieldError.Param(), " "), ",")
				errors[fieldPart] = fmt.Sprintf("%s phải là một trong các giá trị: %s", fieldPart, allowedValue)
			case "required":
				errors[fieldPart] = fmt.Sprintf("%s  là bắc buộc", fieldPart)

			case "search":
				errors[fieldPart] = fmt.Sprintf("%s  chỉ được chữ thường,in hoa ,số, khoảnh trắng", fieldPart)
			case "email":
				errors[fieldPart] = fmt.Sprintf("%s  phải nhập đúng kiểu email", fieldPart)
			case "datetime":
				errors[fieldPart] = fmt.Sprintf("%s  phải nhập đúng kiểu YYYY-MM-DD", fieldPart)
			case "min_int":
				errors[fieldPart] = fmt.Sprintf("%s không nhỏ hơn %s", fieldPart, fieldError.Param())
			case "max_int":
				errors[fieldPart] = fmt.Sprintf("%s không lớn hơn %s", fieldPart, fieldError.Param())
			case "file_ext":
				errors[fieldPart] = fmt.Sprintf("%s chỉ cho phép %s", fieldPart, fieldError.Param())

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

	v.RegisterValidation("min_int", func(fl validator.FieldLevel) bool {
		min, err := strconv.ParseInt(fl.Param(), 10, 64) // base : 10 hệ thập phân , 16 là hex á , còn 64 la fbit
		if err != nil {
			return false
		}
		return fl.Field().Int() >= min
	})

	v.RegisterValidation("max_int", func(fl validator.FieldLevel) bool {
		max, err := strconv.ParseInt(fl.Param(), 10, 64) // base : 10 hệ thập phân , 16 là hex á , còn 64 la fbit
		if err != nil {
			return false
		}
		return fl.Field().Int() <= max
	})

	v.RegisterValidation("file_ext", func(fl validator.FieldLevel) bool {
		filename := fl.Field().String()

		allowedStr := fl.Param()
		if allowedStr == "" {
			return false
		}
		allowedExt := strings.Fields(allowedStr)
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(filename)), ".")

		for _, allowed := range allowedExt {
			if ext == strings.ToLower(allowed) {
				return true
			}
		}
		return false
	})

	return nil
}
