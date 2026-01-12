package utils

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

// InitValidator initializes the validator with custom validation rules
func InitValidator() *validator.Validate {
	validate = validator.New()

	// Register custom validators
	_ = validate.RegisterValidation("strongpassword", validateStrongPassword)
	_ = validate.RegisterValidation("currency", validateCurrency)
	_ = validate.RegisterValidation("positive", validatePositive)

	return validate
}

// GetValidator returns the global validator instance
func GetValidator() *validator.Validate {
	if validate == nil {
		return InitValidator()
	}
	return validate
}

// validateStrongPassword checks if password meets security requirements
// Minimum 12 characters, at least one uppercase, lowercase, number, and special char
func validateStrongPassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()

	if len(password) < 12 {
		return false
	}

	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasNumber := regexp.MustCompile(`[0-9]`).MatchString(password)
	hasSpecial := regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]`).MatchString(password)

	return hasUpper && hasLower && hasNumber && hasSpecial
}

// validateCurrency checks if currency is valid (USD or EUR)
func validateCurrency(fl validator.FieldLevel) bool {
	currency := strings.ToUpper(fl.Field().String())
	return currency == "USD" || currency == "EUR"
}

// validatePositive checks if a numeric value is positive
func validatePositive(fl validator.FieldLevel) bool {
	switch fl.Field().Kind() {
	case reflect.Float32, reflect.Float64:
		return fl.Field().Float() > 0
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return fl.Field().Int() > 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return fl.Field().Uint() > 0
	}
	return false
}

// ValidateStruct validates a struct and returns user-friendly error messages
func ValidateStruct(s interface{}) error {
	err := GetValidator().Struct(s)
	if err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			return FormatValidationError(validationErrors)
		}
		return err
	}
	return nil
}

// FormatValidationError formats validation errors into a readable string
func FormatValidationError(errs validator.ValidationErrors) error {
	var messages []string
	for _, err := range errs {
		var message string
		field := strings.ToLower(err.Field())

		switch err.Tag() {
		case "required":
			message = fmt.Sprintf("%s is required", field)
		case "email":
			message = fmt.Sprintf("%s must be a valid email address", field)
		case "min":
			message = fmt.Sprintf("%s must be at least %s characters long", field, err.Param())
		case "max":
			message = fmt.Sprintf("%s must be at most %s characters long", field, err.Param())
		case "strongpassword":
			message = "password must be at least 12 characters and include uppercase, lowercase, number, and special character"
		case "currency":
			message = fmt.Sprintf("%s must be either USD or EUR", field)
		case "positive":
			message = fmt.Sprintf("%s must be a positive number", field)
		case "gt":
			message = fmt.Sprintf("%s must be greater than %s", field, err.Param())
		case "gte":
			message = fmt.Sprintf("%s must be greater than or equal to %s", field, err.Param())
		case "lt":
			message = fmt.Sprintf("%s must be less than %s", field, err.Param())
		case "lte":
			message = fmt.Sprintf("%s must be less than or equal to %s", field, err.Param())
		default:
			message = fmt.Sprintf("%s is invalid", field)
		}
		messages = append(messages, message)
	}
	return fmt.Errorf("%s", strings.Join(messages, "; "))
}

// Validation structs for common requests

// RegisterRequest validation
type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,strongpassword"`
	Name     string `json:"name" validate:"required,min=2,max=100"`
}

// LoginRequest validation
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=1"`
}

// TransferRequest validation
type TransferRequest struct {
	FromAccountID int     `json:"from_account_id" validate:"required,gt=0"`
	ToAccountID   int     `json:"to_account_id" validate:"required,gt=0"`
	Amount        float64 `json:"amount" validate:"required,positive"`
	Description   string  `json:"description" validate:"max=500"`
}

// ExchangeRequest validation
type ExchangeRequest struct {
	FromAccountID int     `json:"from_account_id" validate:"required,gt=0"`
	ToAccountID   int     `json:"to_account_id" validate:"required,gt=0"`
	Amount        float64 `json:"amount" validate:"required,positive"`
	Description   string  `json:"description" validate:"max=500"`
}
