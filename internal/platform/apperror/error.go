package apperror

import "net/http"

// AppError 是统一错误模型，负责把业务错误映射成 HTTP 响应。
type AppError struct {
	// HTTPStatus 表示返回给客户端的 HTTP 状态码。
	HTTPStatus int
	// Code 表示稳定的业务错误码。
	Code int
	// Message 表示返回给客户端的可读错误信息。
	Message string
	// Cause 表示内部链路中的原始错误，通常只用于日志记录。
	Cause error
}

// Error 返回错误消息，满足标准 error 接口。
func (e *AppError) Error() string {
	return e.Message
}

// New 构造一个可直接返回给 API 调用方的应用错误。
func New(status int, code int, message string) *AppError {
	return &AppError{
		HTTPStatus: status,
		Code:       code,
		Message:    message,
	}
}

// WithCause 为应用错误附带内部原因，便于日志记录。
func (e *AppError) WithCause(err error) *AppError {
	e.Cause = err
	return e
}

// Validation 表示请求参数非法或缺失。
func Validation(message string) *AppError {
	return New(http.StatusBadRequest, CodeValidationFailed, message)
}

// Business 表示业务规则校验不通过。
func Business(message string) *AppError {
	return New(http.StatusBadRequest, CodeBusinessFailed, message)
}

// Unauthorized 表示未完成登录认证或登录态已经失效。
func Unauthorized() *AppError {
	return New(http.StatusUnauthorized, CodeUnauthorized, "登录已过期，请重新登录")
}

// Forbidden 表示已登录但没有权限或缺少 step-up 校验。
func Forbidden(message string) *AppError {
	if message == "" {
		message = "暂无权限执行该操作"
	}

	return New(http.StatusForbidden, CodeForbidden, message)
}

// Internal 兜底处理未知异常，避免直接泄露内部错误细节。
func Internal() *AppError {
	return New(http.StatusInternalServerError, CodeInternalError, "服务器内部错误，请稍后重试")
}
