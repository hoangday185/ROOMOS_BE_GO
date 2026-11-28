package validation

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

// FieldError is a single validation failure, used as RFC 9457 extension field.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Parse converts a validator.ValidationErrors into []FieldError with Vietnamese messages.
// If err is not a ValidationErrors (e.g. JSON syntax error), returns a single generic entry.
func Parse(err error) []FieldError {
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		return []FieldError{{Field: "_", Message: "JSON không hợp lệ hoặc sai kiểu dữ liệu"}}
	}

	out := make([]FieldError, len(ve))
	for i, fe := range ve {
		out[i] = FieldError{
			Field:   fieldName(fe),
			Message: message(fe),
		}
	}
	return out
}

// IsValidationError reports whether err came from validator (binding tag failure),
// as opposed to a JSON parse/type error.
func IsValidationError(err error) bool {
	var ve validator.ValidationErrors
	return errors.As(err, &ve)
}

// fieldName converts the Go struct field name to camelCase for the JSON consumer,
// e.g. "RoomNumber" → "roomNumber", "PropertyID" → "propertyID".
func fieldName(fe validator.FieldError) string {
	name := fe.Field()
	if len(name) == 0 {
		return name
	}
	return strings.ToLower(name[:1]) + name[1:]
}

func message(fe validator.FieldError) string {
	param := fe.Param()
	kind := fe.Type().Kind()

	switch fe.Tag() {
	case "required":
		return "không được để trống"
	case "min":
		if kind == reflect.String {
			return fmt.Sprintf("phải có ít nhất %s ký tự", param)
		}
		return fmt.Sprintf("phải lớn hơn hoặc bằng %s", param)
	case "max":
		if kind == reflect.String {
			return fmt.Sprintf("không được vượt quá %s ký tự", param)
		}
		return fmt.Sprintf("phải nhỏ hơn hoặc bằng %s", param)
	case "gte":
		return fmt.Sprintf("phải lớn hơn hoặc bằng %s", param)
	case "lte":
		return fmt.Sprintf("phải nhỏ hơn hoặc bằng %s", param)
	case "gt":
		return fmt.Sprintf("phải lớn hơn %s", param)
	case "lt":
		return fmt.Sprintf("phải nhỏ hơn %s", param)
	case "len":
		return fmt.Sprintf("phải có đúng %s ký tự", param)
	case "email":
		return "không đúng định dạng email"
	case "uuid", "uuid3", "uuid4", "uuid5":
		return "không đúng định dạng UUID"
	case "url", "uri":
		return "không đúng định dạng URL"
	case "numeric":
		return "phải là số"
	case "alpha":
		return "chỉ được chứa chữ cái"
	case "alphanum":
		return "chỉ được chứa chữ cái và số"
	case "oneof":
		opts := strings.ReplaceAll(param, " ", ", ")
		return fmt.Sprintf("phải là một trong: %s", opts)
	case "unique":
		return "không được có giá trị trùng lặp"
	case "datetime":
		return fmt.Sprintf("phải đúng định dạng %s", param)
	default:
		return fmt.Sprintf("không hợp lệ (%s)", fe.Tag())
	}
}
