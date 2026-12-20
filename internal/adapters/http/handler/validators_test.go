package handler

// package handler

// import (
// 	"errors"

// 	"github.com/gin-gonic/gin"
// 	"github.com/go-playground/validator/v10"
// )

// type FormError struct {
// 	Field   string `json:"field"`
// 	Message string `json:"message"`
// }

// func parseValidationErrors(err error) []FormError {
// 	var validationErrors validator.ValidationErrors

// 	if !errors.As(err, &validationErrors) {
// 		return nil
// 	}

// 	result := make([]FormError, 0, len(validationErrors))

// 	for _, fieldErr := range validationErrors {
// 		message := "invalid value"

// 		switch fieldErr.Tag() {
// 		case "required":
// 			message = "field is required"
// 		case "min":
// 			message = "value is too short"
// 		case "max":
// 			message = "value is too long"
// 		}

// 		result = append(result, FormError{
// 			Field:   fieldErr.Field(),
// 			Message: message,
// 		})
// 	}

// 	return result
// }

// func getformErrors(err error) gin.H {
// 	formErrors := parseValidationErrors(err)
// 	if len(formErrors) > 0 {
// 		return gin.H{"errors": formErrors}
// 	}
// 	return gin.H{"error": InvalidRequestBodyMsg}
// }
