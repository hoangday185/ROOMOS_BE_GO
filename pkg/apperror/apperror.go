package apperror

import "fmt"

type AppError struct {
	HTTPCode int
	Key      string // machine-readable key, unchanged
	Type     string // URI reference per RFC 9457, e.g. "/problems/not-found"
	Title    string // stable English summary — same for every occurrence of this type
	Message  string // Vietnamese detail for this specific occurrence
}

func (e AppError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Key, e.Message)
}

var (
	ErrNotFound      = AppError{HTTPCode: 404, Key: "NOT_FOUND", Type: "/problems/not-found", Title: "Resource Not Found"}
	ErrUnauthorized  = AppError{HTTPCode: 401, Key: "UNAUTHORIZED", Type: "/problems/unauthorized", Title: "Unauthorized"}
	ErrForbidden     = AppError{HTTPCode: 403, Key: "FORBIDDEN", Type: "/problems/forbidden", Title: "Forbidden"}
	ErrConflict      = AppError{HTTPCode: 409, Key: "CONFLICT", Type: "/problems/conflict", Title: "Conflict"}
	ErrBadRequest    = AppError{HTTPCode: 400, Key: "BAD_REQUEST", Type: "/problems/bad-request", Title: "Bad Request"}
	ErrUnprocessable = AppError{HTTPCode: 422, Key: "VALIDATION_FAILED", Type: "/problems/validation-failed", Title: "Validation Failed"}
	ErrInternal      = AppError{HTTPCode: 500, Key: "INTERNAL_ERROR", Type: "/problems/internal-error", Title: "Internal Server Error"}
)

func New(base AppError, msg string) error {
	return AppError{
		HTTPCode: base.HTTPCode,
		Key:      base.Key,
		Type:     base.Type,
		Title:    base.Title,
		Message:  msg,
	}
}

func Is(err error, target AppError) bool {
	if e, ok := err.(AppError); ok {
		return e.Key == target.Key
	}
	return false
}
