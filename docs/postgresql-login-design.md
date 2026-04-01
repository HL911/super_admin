# PostgreSQL 后台认证设计

## 目标

本设计用于支撑后台管理系统第一版认证能力，围绕 4 张核心表实现以下功能：

- `account + password` 登录
- `account` 同时支持 `username` 或 `email`
- 邮箱验证码找回密码
- 持久化登录会话
- `/me` 返回当前用户、角色和模块列表
- `logout` 撤销当前会话
- 登录失败累计并触发临时锁定
- 高风险操作前发送 step-up 邮箱验证码

## 设计原则

- 数据库使用 PostgreSQL。
- 数据访问使用 `GORM + Repository`。
- 第一版约束一个后台用户只绑定一个角色。
- 角色模块权限直接存入 `jsonb`，不拆独立模块关系表。
- 密码、会话令牌、验证码都只存摘要，不落库明文。
- step-up 第一版不持久化短期 token，高风险接口直接消费验证码。

## 核心表

### 1. `admin_users`

用途：存储后台账号、安全状态和基础资料。

关键字段：

- `id`
- `username`
- `email`
- `password_hash`
- `display_name`
- `role_id`
- `status`
- `failed_login_count`
- `lock_until`
- `last_login_at`
- `last_login_ip`
- `need_change_password`
- `password_changed_at`
- `created_at`
- `updated_at`
- `deleted_at`

规则：

- `username` 唯一，且不允许包含 `@`
- `email` 唯一
- `role_id` 外键指向 `admin_roles.id`
- `status` 当前使用 `active`、`disabled`
- 临时锁定以 `lock_until` 为准

### 2. `admin_roles`

用途：定义后台角色和模块权限。

关键字段：

- `id`
- `role_code`
- `role_name`
- `modules`
- `status`
- `created_at`
- `updated_at`

`modules` 使用 `jsonb` 保存模块编码列表，例如：

```json
[
  "overview",
  "iam",
  "tickets",
  "risk",
  "fleet",
  "platform"
]
```

### 3. `admin_sessions`

用途：保存登录成功后的持久化 Bearer 会话。

关键字段：

- `id`
- `user_id`
- `token_hash`
- `login_type`
- `expires_at`
- `last_seen_at`
- `revoked_at`
- `login_ip`
- `user_agent`
- `created_at`

规则：

- `token_hash` 唯一
- `user_id` 外键指向 `admin_users.id`
- 只存摘要，不存原始 token

### 4. `admin_verify_codes`

用途：统一存储找回密码和 step-up 的邮箱验证码。

关键字段：

- `id`
- `user_id`
- `email`
- `scene`
- `code_hash`
- `expires_at`
- `consumed_at`
- `request_ip`
- `created_at`

场景值：

- `reset_password`
- `step_up`

规则：

- 只存验证码摘要
- 校验成功后写入 `consumed_at`

## 索引设计

- `admin_users`
  - `LOWER(username)` 唯一索引
  - `LOWER(email)` 唯一索引
  - `role_id` 普通索引
  - `lock_until` 普通索引
- `admin_roles`
  - `role_code` 唯一索引
- `admin_sessions`
  - `token_hash` 唯一索引
  - `user_id` 普通索引
  - `expires_at` 普通索引
  - `revoked_at` 普通索引
- `admin_verify_codes`
  - `(user_id, scene, created_at DESC)` 组合索引
  - `(LOWER(email), scene, created_at DESC)` 组合索引
  - `expires_at` 普通索引

## 核心流程

### 登录

1. 前端调用 `POST /api/v1/auth/login`
2. 服务读取 `account`
3. 如果包含 `@`，按邮箱查；否则按用户名查
4. 检查账号是否禁用或仍处于锁定期
5. 校验 `password_hash`
6. 失败时累计 `failed_login_count`，达到阈值后写入 `lock_until`
7. 成功时清空失败计数和锁定状态，更新最近登录信息
8. 创建 `admin_sessions`
9. 返回用户、角色和模块信息

### 找回密码

1. 前端调用 `POST /api/v1/auth/password/reset-code`
2. 服务按邮箱查询后台账号
3. 生成 `reset_password` 场景验证码并写入 `admin_verify_codes`
4. 前端调用 `POST /api/v1/auth/password/reset`
5. 服务校验验证码是否匹配、未过期、未消费
6. 更新 `admin_users.password_hash`
7. 清空失败次数和锁定状态
8. 撤销该用户所有未撤销会话

### 当前用户信息

1. 前端携带 `Authorization: Bearer <token>`
2. 服务将 token 做 SHA-256 摘要
3. 从 `admin_sessions` 查询有效会话
4. 读取 `admin_users` 和 `admin_roles`
5. 返回用户、角色和模块列表

### 退出登录

1. 前端调用 `POST /api/v1/auth/logout`
2. 服务将当前 `admin_sessions.revoked_at` 置为当前时间

### Step-up

1. 前端调用 `POST /api/v1/auth/step-up/send-code`
2. 服务为当前登录用户生成 `step_up` 验证码并写入 `admin_verify_codes`
3. 高风险接口通过 `X-Step-Up-Code` 直接提交验证码
4. 中间件校验并消费验证码，通过后继续执行目标操作

## 默认种子数据

迁移会初始化一组联调数据：

- 用户名：`admin`
- 邮箱：`admin@example.com`
- 默认密码：`Admin@123456`
- 角色：`super_admin`
- 模块权限：默认绑定当前已注册的后台模块（不含 `auth`）

## 配置建议

`config.yaml` 建议包含：

- `database.enabled: true`
- `database.driver: postgres`
- `database.dsn: postgres://postgres:postgres@127.0.0.1:5432/super_admin?sslmode=disable`
- `database.auto_migrate: true`
- `auth.session_ttl: 12h`
- `auth.password_reset_code_ttl: 5m`
- `auth.step_up_code_ttl: 5m`
- `auth.verify_code_length: 6`
- `auth.login_failure_threshold: 5`
- `auth.login_lock_duration: 15m`

## 当前边界

- 当前仍是模块级权限，不支持动作级 RBAC。
- 当前不支持一个用户绑定多个角色。
- 当前验证码发送仍是“落库 + 开发日志输出”，尚未对接真实邮件服务。
- 当前 step-up 不持久化独立 token，而是由高风险接口直接消费验证码。
