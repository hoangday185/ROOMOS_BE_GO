package response

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/roomos/api/pkg/apperror"
	"github.com/roomos/api/pkg/validation"
)

const problemContentType = "application/problem+json; charset=utf-8"

// Problem is the RFC 9457 error body.
type Problem struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail"`
	Instance string `json:"instance"`
}

// problemWithErrors extends Problem with per-field validation errors (RFC 9457 extension).
type problemWithErrors struct {
	Problem
	Errors []validation.FieldError `json:"errors"`
}

// Response is the success envelope.
type Response struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
	Data       any    `json:"data"`
}

func OK(c *gin.Context, msg string, data any) {
	c.JSON(http.StatusOK, Response{
		StatusCode: http.StatusOK,
		Message:    msg,
		Data:       data,
	})
}

func Created(c *gin.Context, msg string, data any) {
	c.JSON(http.StatusCreated, Response{
		StatusCode: http.StatusCreated,
		Message:    msg,
		Data:       data,
	})
}

func Error(c *gin.Context, err error) {
	if appErr, ok := err.(apperror.AppError); ok {
		writeProblem(c, appErr.HTTPCode, Problem{
			Type:     appErr.Type,
			Title:    appErr.Title,
			Status:   appErr.HTTPCode,
			Detail:   appErr.Message,
			Instance: c.Request.URL.Path,
		})
		return
	}
	writeProblem(c, http.StatusInternalServerError, Problem{
		Type:     "/problems/internal-error",
		Title:    "Internal Server Error",
		Status:   http.StatusInternalServerError,
		Detail:   "Lỗi hệ thống, vui lòng thử lại sau",
		Instance: c.Request.URL.Path,
	})
}

// ValidationError handles errors from c.ShouldBindJSON.
// - validator.ValidationErrors  → 422 with per-field "errors" array
// - JSON syntax / type errors   → 400 with generic detail
func ValidationError(c *gin.Context, err error) {
	fieldErrors := validation.Parse(err)

	if validation.IsValidationError(err) {
		p := problemWithErrors{
			Problem: Problem{
				Type:     "/problems/validation-failed",
				Title:    "Validation Failed",
				Status:   http.StatusUnprocessableEntity,
				Detail:   "Dữ liệu đầu vào không hợp lệ",
				Instance: c.Request.URL.Path,
			},
			Errors: fieldErrors,
		}
		b, _ := json.Marshal(p)
		c.Data(http.StatusUnprocessableEntity, problemContentType, b)
		return
	}

	// malformed JSON — no field-level breakdown available
	writeProblem(c, http.StatusBadRequest, Problem{
		Type:     "/problems/bad-request",
		Title:    "Bad Request",
		Status:   http.StatusBadRequest,
		Detail:   fieldErrors[0].Message,
		Instance: c.Request.URL.Path,
	})
}

// writeProblem marshals p and sends it with application/problem+json.
// Using c.Data instead of c.JSON so Gin does not override the content-type.
func writeProblem(c *gin.Context, statusCode int, p Problem) {
	b, _ := json.Marshal(p)
	c.Data(statusCode, problemContentType, b)
}
