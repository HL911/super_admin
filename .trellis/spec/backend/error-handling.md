# 错误处理

> 说明本项目如何处理错误。

---

## 概览

- 项目统一使用 `internal/platform/apperror` 定义业务错误。
- Handler 与中间件只负责构造 `AppError`，最终由 `internal/platform/response` 序列化。
- API 响应体统一为 `code`、`message`、`data`、`timestamp` 四个字段。
- 所有失败响应的 `data` 必须返回 `null`，禁止再返回 `success`、`meta`、`error`、`details` 等旧结构。

---

## 错误类型

- `200`：通用成功。
- `40001`：参数校验失败。
- `40002`：通用业务失败。
- `401`：登录失效或未登录。
- `403`：权限不足或缺少二次校验。
- `500`：服务内部异常。

错误统一通过 `apperror.New` 或辅助函数构造，并可使用 `WithCause` 追加内部错误用于日志记录。

---

## 错误处理模式

- 优先在业务入口尽早返回明确错误，例如请求参数缺失时直接返回 `apperror.Validation(...)`。
- 中间件中的登录失效必须返回 `401`，文案固定为 `登录已过期，请重新登录`。
- 未知异常统一包装为 `apperror.Internal()`，对外文案固定为 `服务器内部错误，请稍后重试`。
- `response.Fail` 负责记录结构化日志，并根据 `HTTPStatus` 自动区分 `warn` 与 `error` 级别。

---

## API 错误响应

标准失败响应：

```json
{
  "code": 40001,
  "message": "参数校验失败：手机号格式错误",
  "data": null,
  "timestamp": 1775104225000
}
```

约定：

- `timestamp` 必须为 Unix 毫秒时间戳。
- 时间字符串字段统一使用 `yyyy-MM-dd HH:mm:ss`。
- 返回 JSON 字段命名统一使用小驼峰。

---

## 常见错误

- 在 handler 中手写 `c.JSON(...)` 导致响应协议不一致。
- 返回旧的 `success/meta/error` 结构，造成前后端联调混乱。
- 直接把底层异常文案透出给前端，泄露内部实现细节。
