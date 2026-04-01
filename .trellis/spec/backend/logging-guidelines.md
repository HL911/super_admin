# 日志规范

> 说明本项目后端日志如何记录与管理。

---

## 概览

- 项目统一使用 `zap` 作为结构化日志库，文件滚动使用 `lumberjack`。
- 请求日志必须通过 `middleware.AccessLogger` 注入请求级 logger。
- 响应头中的 `traceId`、`spanId`、`env`、`serviceName` 需要同步进入访问日志字段。

---

## 日志级别

- `info`：正常访问日志、服务启动日志。
- `warn`：可预期的客户端错误，例如参数错误、未登录、权限不足。
- `error`：服务端异常、数据库故障、未预期 panic 或兜底错误。

---

## 结构化字段

- `request_id`：请求唯一标识，由 `RequestID` 中间件生成或透传。
- `trace_id`：统一响应头中的链路追踪标识。
- `span_id`：统一响应头中的链路分段标识。
- `env`：服务运行环境。
- `service_name`：服务名称。
- `method`、`request_path`、`route_path`、`status`、`latency_ms`、`client_ip`：访问日志基础字段。

---

## 禁止记录的内容

<!-- 密码、token、隐私字段等 -->

（由团队补充）

---

## 常见错误

<!-- 日志相关常见误用 -->

（由团队补充）
