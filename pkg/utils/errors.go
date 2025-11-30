package utils

import "fmt"

// AppError 应用错误
type AppError struct {
	Code    int
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError 创建应用错误
func NewAppError(code int, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// 预定义错误码
const (
	ErrCodeInvalidInput     = 1001
	ErrCodeNotFound         = 1002
	ErrCodeAlreadyExists    = 1003
	ErrCodeHardwareError    = 2001
	ErrCodeDataError        = 2002
	ErrCodePluginError      = 3001
	ErrCodePluginLoadFailed = 3002
	ErrCodePluginExecFailed = 3003
	ErrCodeInternalError    = 9999
)

// 预定义错误
var (
	ErrInvalidInput     = NewAppError(ErrCodeInvalidInput, "无效的输入参数", nil)
	ErrNotFound         = NewAppError(ErrCodeNotFound, "资源不存在", nil)
	ErrAlreadyExists    = NewAppError(ErrCodeAlreadyExists, "资源已存在", nil)
	ErrHardwareError    = NewAppError(ErrCodeHardwareError, "硬件错误", nil)
	ErrDataError        = NewAppError(ErrCodeDataError, "数据错误", nil)
	ErrPluginError      = NewAppError(ErrCodePluginError, "插件错误", nil)
	ErrPluginLoadFailed = NewAppError(ErrCodePluginLoadFailed, "插件加载失败", nil)
	ErrPluginExecFailed = NewAppError(ErrCodePluginExecFailed, "插件执行失败", nil)
	ErrInternalError    = NewAppError(ErrCodeInternalError, "内部错误", nil)
)
