package runtime

import (
	"regexp"
	"strings"
)

var emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

type ValidationResult struct {
	State   string
	Message string
}

func ValidateRequired(value, fieldLabel string) ValidationResult {
	trimmedValue := strings.TrimSpace(value)
	if trimmedValue == "" {
		trimmedLabel := strings.TrimSpace(fieldLabel)
		if trimmedLabel == "" {
			trimmedLabel = "入力値"
		}
		return ValidationResult{State: "error", Message: trimmedLabel + "は必須です"}
	}
	return ValidationResult{State: "success", Message: "入力値は有効です"}
}

func ValidateEmail(value string) ValidationResult {
	required := ValidateRequired(value, "メールアドレス")
	if required.State == "error" {
		return required
	}

	trimmedValue := strings.TrimSpace(value)
	if !emailPattern.MatchString(trimmedValue) {
		return ValidationResult{State: "error", Message: "メールアドレスの形式が不正です"}
	}

	return ValidationResult{State: "success", Message: "メールアドレス形式は有効です"}
}
