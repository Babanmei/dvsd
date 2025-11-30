package utils

import "github.com/gin-gonic/gin"

// Response 统一响应结构
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

// SuccessResponse 成功响应
func SuccessResponse(c *gin.Context, data interface{}) {
	c.JSON(200, Response{
		Success: true,
		Data:    data,
	})
}

// SuccessWithMessage 成功响应（带消息）
func SuccessWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(200, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// ErrorResponse 错误响应
func ErrorResponse(c *gin.Context, statusCode int, err error) {
	c.JSON(statusCode, Response{
		Success: false,
		Error:   err.Error(),
	})
}

// ErrorWithMessage 错误响应（带消息）
func ErrorWithMessage(c *gin.Context, statusCode int, message string, err error) {
	c.JSON(statusCode, Response{
		Success: false,
		Message: message,
		Error:   err.Error(),
	})
}

// BadRequest 400 错误
func BadRequest(c *gin.Context, err error) {
	ErrorResponse(c, 400, err)
}

// NotFound 404 错误
func NotFound(c *gin.Context, err error) {
	ErrorResponse(c, 404, err)
}

// InternalError 500 错误
func InternalError(c *gin.Context, err error) {
	ErrorResponse(c, 500, err)
}
