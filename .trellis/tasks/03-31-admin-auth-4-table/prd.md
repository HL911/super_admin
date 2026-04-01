# Refactor admin auth to 4-table password login

## Goal

将当前基于邮箱验证码登录、7 张认证表、持久化 step-up token 的实现，重构为后台管理系统第一版的极简认证模型。新模型以 4 张 PostgreSQL 表为核心，支持账号密码登录、邮箱验证码找回密码、持久化登录会话、`/me` 用户上下文查询、登出，以及基于邮箱验证码的高风险操作二次确认。

## What I already know

* 当前仓库已存在 `internal/modules/auth` 模块，使用 `service + repository + model + handler` 结构。
* 当前数据库迁移定义了 `operator_users`、`operator_roles`、`operator_user_roles`、`operator_role_modules`、`operator_login_codes`、`operator_sessions`、`operator_step_up_tokens` 共 7 张表。
* 当前公开接口是 `POST /api/v1/auth/send-code` 和 `POST /api/v1/auth/login`，登录方式为邮箱验证码登录。
* 当前 `/api/v1/auth/step-up` 会直接创建持久化 step-up token，与本次“严格 4 张表”的设计不一致。
* 用户已经明确给出目标表结构、主要字段、索引建议、核心流程、锁定策略和 step-up 简化方式。

## Requirements

* 数据库认证模型调整为 4 张表：`admin_users`、`admin_roles`、`admin_sessions`、`admin_verify_codes`。
* 一个后台用户只绑定一个角色，`admin_users.role_id` 直接关联 `admin_roles.id`。
* `admin_roles.modules` 使用 `jsonb` 保存模块权限列表，`/me` 直接返回该模块列表。
* 登录方式改为 `account + password`，其中 `account` 同时支持 `username` 或 `email`。
* `username` 与 `email` 必须唯一，且用户名不允许包含 `@`。
* 密码只存 `password_hash`，会话令牌只存 `token_hash`，验证码只存 `code_hash`。
* 登录失败需要累计失败次数，达到阈值后写入 `lock_until`，登录成功后清零。
* 增加找回密码流程：
  - `POST /api/v1/auth/password/reset-code`
  - `POST /api/v1/auth/password/reset`
* `/api/v1/auth/me` 返回当前用户基础资料、角色信息和模块列表。
* `POST /api/v1/auth/logout` 仅撤销当前会话。
* step-up 第一版采用“验证码校验后立即完成当前高风险动作”的简化方案，不新增持久化 step-up token 表。
* 认证相关错误响应仍需遵守当前项目统一 `AppError + response` 协议。
* 代码需遵守当前项目后端约束：`GORM + Repository`、函数/结构体/字段紧邻注释、统一响应协议。

## Acceptance Criteria

* [ ] 数据库迁移仅维护 4 张认证核心表，并补齐必要索引与初始化数据。
* [ ] 登录接口按 `account + password` 工作，成功时创建持久化会话，失败时正确累计失败次数和锁定状态。
* [ ] `Authorization: Bearer <token>` 能通过 `admin_sessions` 校验并为 `/me` 提供用户、角色、模块信息。
* [ ] 找回密码验证码可以发送、校验、消费，并在重置密码后撤销该用户现有有效会话。
* [ ] 登出只撤销当前会话。
* [ ] 代码中不再依赖持久化 step-up token 表，step-up 逻辑改为验证码确认型流程或为后续高风险动作预留统一校验入口。
* [ ] `go test ./...` 通过。

## Definition of Done

* Tests added/updated when behavior changes materially.
* `gofmt` and `go test ./...` pass.
* API references and design docs are updated to match new auth behavior.
* Risky assumptions are documented explicitly.

## Technical Approach

沿用现有 `Gin + GORM + service/repository` 架构，直接在认证模块内完成模型、仓储、服务、路由和中间件调整。迁移层改为 4 表结构并用种子数据初始化一个默认超级管理员和角色；HTTP 层切换到密码登录与密码找回接口；中间件继续基于 Bearer Token 读取数据库会话；step-up 改成验证码场景化存储与即时校验。

## Decision (ADR-lite)

**Context**：当前实现偏向邮箱验证码登录和多表 RBAC，不适合“单角色、快速落地”的第一版后台认证需求。  
**Decision**：采用 4 表极简模型，把角色模块权限压缩到 `admin_roles.modules`，并取消持久化 step-up token 表。  
**Consequences**：实现更简单、更易维护，但暂不支持多角色用户和跨重启持久化的 step-up token；未来若要扩展细粒度权限或独立二次认证凭证，需要继续扩表。

## Out of Scope

* 多角色绑定与动作级 RBAC。
* 真正邮件通道集成。
* 完整的后台用户 CRUD 管理接口。
* 独立持久化的 step-up token 表。

## Technical Notes

* 现有受影响文件主要集中在：
  - `internal/modules/auth/model/model.go`
  - `internal/modules/auth/service/*.go`
  - `internal/modules/auth/handler.go`
  - `internal/http/middleware/auth.go`
  - `internal/platform/database/migrate.go`
  - `docs/api-reference.md`
  - `docs/postgresql-login-design.md`
* 需同步评估 `internal/modules/iam` 等依赖当前 `Actor` 字段结构的调用点。
* 认证迁移涉及表名变更、接口契约变更、登录流程变更，属于跨模型和跨接口的重构任务。
