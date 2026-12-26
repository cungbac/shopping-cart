package validation

import (
	"fmt"
	"strings"

	"example.com/shopping-cart/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func InitValidator() error {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return fmt.Errorf("failed to get validator engine")
	}

	RegisterCustomValidation(v)

	return nil
}

func HandleValidationErrors(err error) gin.H {
	if validationError, ok := err.(validator.ValidationErrors); ok {
		errors := make(map[string]string)

		for _, e := range validationError {
			root := strings.Split(e.Namespace(), ".")[0]

			rawPath := strings.TrimPrefix(e.Namespace(), root+".")

			parts := strings.Split(rawPath, ".")

			for i, part := range parts {
				if strings.Contains(part, "[") {
					idx := strings.Index(part, "[")
					base := utils.CamelToSnake(part[:idx])
					index := utils.CamelToSnake(part[:idx])
					parts[i] = base + index
				} else {
					parts[i] = utils.CamelToSnake(part)
				}
			}

			fieldPath := strings.Join(parts, ".")

			switch e.Tag() {
			case "gt":
				errors[fieldPath] = fmt.Sprintf("%s must be greater than %s", fieldPath, e.Param())
			case "lt":
				errors[fieldPath] = fmt.Sprintf("%s must be less than %s", fieldPath, e.Param())
			case "uuid":
				errors[fieldPath] = fmt.Sprintf("%s must be a UUID", fieldPath)
			case "slug":
				errors[fieldPath] = fmt.Sprintf("%s must be slug", fieldPath)
			case "min":
				errors[fieldPath] = fmt.Sprintf("%s must be greater than %s", fieldPath, e.Param())
			case "max":
				errors[fieldPath] = fmt.Sprintf("%s must be less than %s", fieldPath, e.Param())
			case "min_int":
				errors[fieldPath] = fmt.Sprintf("value of %s must be greater than %s", fieldPath, e.Param())
			case "max_int":
				errors[fieldPath] = fmt.Sprintf("value of %s must be less than %s", fieldPath, e.Param())
			case "oneof":
				allowedValues := strings.Join(strings.Split(e.Param(), " "), ",")
				errors[fieldPath] = fmt.Sprintf("%s must be one of: %s", fieldPath, allowedValues)
			case "required":
				errors[fieldPath] = fmt.Sprintf("%s is required", fieldPath)
			case "search":
				errors[fieldPath] = fmt.Sprintf("%s must be search", fieldPath)
			case "file_ext":
				allowedValues := strings.Join(strings.Split(e.Param(), " "), ",")
				errors[fieldPath] = fmt.Sprintf("%s extensions allowed: %s", fieldPath, allowedValues)
			case "email":
				errors[fieldPath] = fmt.Sprintf("%s invalid format", fieldPath)
			case "datetime":
				errors[fieldPath] = fmt.Sprintf("%s must be YYYY-MM-DD", fieldPath)
			case "email_advanced":
				errors[fieldPath] = fmt.Sprintf("%s in backlist", fieldPath)
			case "password_strong":
				errors[fieldPath] = fmt.Sprintf("%s must be at lest 8 characters (lowercase, uppercase, number and special character)", fieldPath)
			}
		}
		return gin.H{"error": errors}
	}
	return gin.H{
		"error":  "Invalid request",
		"detail": err.Error(),
	}
}
