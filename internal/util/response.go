package util

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type ErrorResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Error   string `json:"error,omitempty"`
}

func SuccessResponse(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func ErrorResponseFunc(c *gin.Context, statusCode int, message string, err error) {
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}
	c.JSON(statusCode, ErrorResponse{
		Success: false,
		Message: message,
		Error:   errMsg,
	})
}

func BadRequestError(c *gin.Context, message string, err error) {
	ErrorResponseFunc(c, http.StatusBadRequest, message, err)
}

func UnauthorizedError(c *gin.Context, message string) {
	ErrorResponseFunc(c, http.StatusUnauthorized, message, nil)
}

func ForbiddenError(c *gin.Context, message string) {
	ErrorResponseFunc(c, http.StatusForbidden, message, nil)
}

func NotFoundError(c *gin.Context, message string) {
	ErrorResponseFunc(c, http.StatusNotFound, message, nil)
}

func InternalServerError(c *gin.Context, message string, err error) {
	ErrorResponseFunc(c, http.StatusInternalServerError, message, err)
}

func ConflictError(c *gin.Context, message string, err error) {
	ErrorResponseFunc(c, http.StatusConflict, message, err)
}
