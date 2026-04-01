# Operator Portal Gin 架构设计

## 目标

当前仓库已经包含一版基于 Gin 的后端骨架，用于承接 `2026-03-30` 需求文档中描述的 Operator Portal 后台系统。

当前设计重点包括：

- 稳定的 `cmd` + `internal` 项目结构
- 统一挂载在 `/api/v1` 下的版本化 REST API
- 统一的成功/失败响应格式
- 集中的错误码注册机制
- 结构化请求日志
- 数据库初始化与健康检查能力
- 基于 `X-Request-ID` 的请求链路追踪
- 基于 PostgreSQL 的操作员认证、会话持久化与 step-up 二次校验
- 与需求文档模块划分一致的路由注册方式

## 目录结构

```text
cmd/server
internal/config
internal/http
internal/http/middleware
internal/modules
internal/platform
docs
```

## 路由设计

公开接口入口：

- `POST /api/v1/auth/send-code`
- `POST /api/v1/auth/login`

受保护接口入口：

- `/api/v1/auth`
- `/api/v1/overview`
- `/api/v1/iam`
- `/api/v1/tickets`
- `/api/v1/risk`
- `/api/v1/fleet`
- `/api/v1/lobster`
- `/api/v1/observability`
- `/api/v1/audit`
- `/api/v1/resilience`
- `/api/v1/privacy`
- `/api/v1/i18n`
- `/api/v1/platform`

高风险操作会显式挂载 `StepUpRequired()` 中间件，用于表达特权动作必须经过二次校验。

## 分层说明

`cmd/server`

- 负责应用启动、依赖装配与 HTTP 服务启动

`internal/config`

- 负责运行时配置加载与配置结构定义

`internal/http`

- 负责路由装配、HTTP 中间件和基础探针接口

`internal/modules`

- 负责按业务域组织接口注册与模块边界

`internal/platform`

- 负责错误模型、统一响应、日志、数据库连接等横切能力

## 下一步

1. 为邮箱验证码发送接入真实邮件服务，而不是只写库和打印日志。
2. 将当前模块级权限继续扩展到动作级 RBAC 与审批策略。
3. 为 tickets、IAM、risk、fleet、audit 等模块接入真实存储适配层。
4. 增加幂等键、乐观锁与更完整的基础平台能力。
5. 为认证、step-up 和模块权限补充集成测试。
