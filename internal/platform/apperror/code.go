package apperror

const (
	// CodeSuccess 表示通用成功响应码。
	CodeSuccess = 200
	// CodeValidationFailed 表示请求参数校验失败。
	CodeValidationFailed = 40001
	// CodeBusinessFailed 表示通用业务处理失败。
	CodeBusinessFailed = 40002
	// CodeUnauthorized 表示当前请求未登录或登录态失效。
	CodeUnauthorized = 401
	// CodeForbidden 表示当前账号没有权限执行操作。
	CodeForbidden = 403
	// CodeInternalError 表示服务端出现未预期异常。
	CodeInternalError = 500
)
