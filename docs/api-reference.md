# 运营后台接口文档

## 一、文档说明

- 本文档基于当前 Go + Gin 后端骨架生成。
- 当前接口大多返回 mock 数据，适合前后端联调、接口边界确认和管理台原型开发。
- 接口基础路径：`/api/v1`
- 健康检查接口：`/healthz`

## 二、统一请求头与响应头

### 1. 通用请求头

| 请求头 | 是否必填 | 说明 |
|------|------|------|
| `Authorization` | 受保护接口必填 | 登录态令牌，格式为 `Bearer <token>` |
| `X-Step-Up-Code` | 高风险接口必填 | 二次校验邮箱验证码 |
| `X-Request-ID` | 否 | 调用方自定义请求 ID，不传时系统自动生成 |

### 2. 统一响应头

| 响应头 | 固定值 |
|------|------|
| `X-Trace-Id` | `abc123456789def09876` |
| `X-Span-Id` | `gateway-span-001` |
| `X-Env` | `prod` |
| `X-Service-Name` | `gateway` |
| `X-Request-ID` | 系统生成或透传请求 ID |

## 三、统一响应协议

### 1. 成功响应：对象结果

```json
{
  "code": 200,
  "message": "请求成功",
  "data": {
    "id": 10001,
    "username": "admin",
    "phone": "13800138000",
    "createTime": "2026-03-31 15:30:25"
  },
  "timestamp": 1775104225000
}
```

### 2. 成功响应：分页列表

```json
{
  "code": 200,
  "message": "查询成功",
  "data": {
    "list": [
      {
        "id": 1,
        "name": "订单A",
        "status": 1
      },
      {
        "id": 2,
        "name": "订单B",
        "status": 2
      }
    ],
    "total": 128,
    "pageNum": 1,
    "pageSize": 10,
    "pages": 13
  },
  "timestamp": 1775104225000
}
```

### 3. 失败响应：参数校验失败

```json
{
  "code": 40001,
  "message": "参数校验失败：手机号格式错误",
  "data": null,
  "timestamp": 1775104225000
}
```

### 4. 失败响应：登录过期

```json
{
  "code": 401,
  "message": "登录已过期，请重新登录",
  "data": null,
  "timestamp": 1775104225000
}
```

### 5. 失败响应：权限不足或缺少二次校验

```json
{
  "code": 403,
  "message": "当前操作需要二次校验",
  "data": null,
  "timestamp": 1775104225000
}
```

### 6. 失败响应：服务器异常

```json
{
  "code": 500,
  "message": "服务器内部错误，请稍后重试",
  "data": null,
  "timestamp": 1775104225000
}
```

## 四、JSON 请求体常用格式

### 1. 普通 JSON 提交

```json
{
  "username": "zhangsan",
  "password": "123456",
  "age": 26,
  "gender": 1
}
```

### 2. 分页查询请求

```json
{
  "keyword": "交易记录",
  "status": 0,
  "pageNum": 1,
  "pageSize": 10
}
```

### 3. 批量操作请求

```json
{
  "ids": [101, 102, 103],
  "operateType": "delete"
}
```

## 五、字段规范

- `code`：`200` 表示成功，`4xx` 表示客户端错误，`5xx` 表示服务端错误，自定义业务错误码使用 `40001`、`40002` 等。
- `data`：无数据时统一返回 `null`，不允许省略字段。
- `timestamp`：统一返回 Unix 毫秒时间戳。
- 时间字符串字段：统一使用 `yyyy-MM-dd HH:mm:ss`。
- JSON 字段命名：统一使用小驼峰，例如 `pageNum`、`createTime`、`serviceName`。
- 列表接口：统一返回分页结构，当前 mock 服务默认返回第 1 页数据。

## 六、接口清单

### 1. 基础接口

| 接口 | 请求参数 | 成功响应结果 | 失败响应结果 |
|------|------|------|------|
| `GET /healthz` | 无 | 对象。`data.service`、`data.status`、`data.time`、`data.database` | `500` |
| `GET /api/v1/ping` | 无 | 对象。`data.message` | `500` |

### 2. 登录与会话

认证模块补充说明：

- 当前登录方式为“账号密码登录”，`account` 同时支持 `username` 或 `email`。
- 启用 PostgreSQL 并完成迁移后，系统会自动创建联调账号 `admin@example.com`，默认用户名为 `admin`。
- 默认联调密码为 `Admin@123456`。
- 找回密码与 step-up 都使用邮箱验证码，开发环境默认会把验证码打印到日志，便于本地联调。

#### 2.1 `POST /api/v1/auth/login`

用途：账号密码登录，创建持久化会话。

请求头：

| 名称 | 是否必填 | 说明 |
|------|------|------|
| `Content-Type` | 是 | 固定为 `application/json` |

请求参数：

| 字段 | 类型 | 是否必填 | 说明 |
|------|------|------|------|
| `account` | string | 是 | 用户名或邮箱 |
| `password` | string | 是 | 登录密码 |

请求示例：

```json
{
  "account": "admin",
  "password": "Admin@123456"
}
```

成功响应：

```json
{
  "code": 200,
  "message": "请求成功",
  "data": {
    "accessToken": "plain-access-token",
    "tokenType": "Bearer",
    "expiresAt": "2026-03-31 23:30:25",
    "user": {
      "id": 1,
      "username": "admin",
      "email": "admin@example.com",
      "displayName": "超级管理员",
      "needChangePassword": false,
      "role": {
        "id": 1,
        "roleCode": "super_admin",
        "roleName": "超级管理员"
      },
      "modules": [
        "overview",
        "iam",
        "tickets",
        "risk",
        "fleet",
        "platform"
      ]
    }
  },
  "timestamp": 1775104225000
}
```

失败响应：

参数错误：

```json
{
  "code": 40001,
  "message": "参数校验失败：账号和密码不能为空",
  "data": null,
  "timestamp": 1775104225000
}
```

账号或密码错误：

```json
{
  "code": 40002,
  "message": "账号或密码错误",
  "data": null,
  "timestamp": 1775104225000
}
```

账号被锁定：

```json
{
  "code": 40002,
  "message": "账号已被临时锁定，请稍后重试",
  "data": null,
  "timestamp": 1775104225000
}
```

#### 2.2 `POST /api/v1/auth/password/reset-code`

用途：发送找回密码邮箱验证码。

请求头：

| 名称 | 是否必填 | 说明 |
|------|------|------|
| `Content-Type` | 是 | 固定为 `application/json` |

请求参数：

| 字段 | 类型 | 是否必填 | 说明 |
|------|------|------|------|
| `email` | string | 是 | 后台账号邮箱 |

请求示例：

```json
{
  "email": "admin@example.com"
}
```

成功响应：

```json
{
  "code": 200,
  "message": "请求成功",
  "data": {
    "email": "admin@example.com",
    "scene": "reset_password",
    "expiresIn": 300,
    "channel": "email"
  },
  "timestamp": 1775104225000
}
```

失败响应：

```json
{
  "code": 40001,
  "message": "参数校验失败：邮箱不能为空",
  "data": null,
  "timestamp": 1775104225000
}
```

```json
{
  "code": 40002,
  "message": "当前邮箱未开通后台权限",
  "data": null,
  "timestamp": 1775104225000
}
```

#### 2.3 `POST /api/v1/auth/password/reset`

用途：校验邮箱验证码并重置密码。

请求头：

| 名称 | 是否必填 | 说明 |
|------|------|------|
| `Content-Type` | 是 | 固定为 `application/json` |

请求参数：

| 字段 | 类型 | 是否必填 | 说明 |
|------|------|------|------|
| `email` | string | 是 | 后台账号邮箱 |
| `code` | string | 是 | 邮箱验证码 |
| `newPassword` | string | 是 | 新密码 |

请求示例：

```json
{
  "email": "admin@example.com",
  "code": "123456",
  "newPassword": "NewPass@123"
}
```

成功响应：

```json
{
  "code": 200,
  "message": "请求成功",
  "data": {
    "reset": true
  },
  "timestamp": 1775104225000
}
```

失败响应：

```json
{
  "code": 40001,
  "message": "参数校验失败：邮箱、验证码和新密码不能为空",
  "data": null,
  "timestamp": 1775104225000
}
```

```json
{
  "code": 40002,
  "message": "验证码错误或已过期",
  "data": null,
  "timestamp": 1775104225000
}
```

#### 2.4 `GET /api/v1/auth/me`

用途：获取当前登录用户信息、角色和模块权限。

请求头：

| 名称 | 是否必填 | 说明 |
|------|------|------|
| `Authorization` | 是 | 格式：`Bearer <accessToken>` |

请求参数：

无

成功响应：

```json
{
  "code": 200,
  "message": "请求成功",
  "data": {
    "id": 1,
    "username": "admin",
    "email": "admin@example.com",
    "displayName": "超级管理员",
    "needChangePassword": false,
    "role": {
      "id": 1,
      "roleCode": "super_admin",
      "roleName": "超级管理员"
    },
    "modules": [
      "overview",
      "iam",
      "tickets",
      "risk",
      "fleet",
      "platform"
    ]
  },
  "timestamp": 1775104225000
}
```

失败响应：

```json
{
  "code": 401,
  "message": "登录已过期，请重新登录",
  "data": null,
  "timestamp": 1775104225000
}
```

#### 2.5 `POST /api/v1/auth/logout`

用途：撤销当前 Bearer 会话。

请求头：

| 名称 | 是否必填 | 说明 |
|------|------|------|
| `Authorization` | 是 | 格式：`Bearer <accessToken>` |

请求参数：

无

成功响应：

```json
{
  "code": 200,
  "message": "请求成功",
  "data": {
    "loggedOut": true
  },
  "timestamp": 1775104225000
}
```

失败响应：

```json
{
  "code": 401,
  "message": "登录已过期，请重新登录",
  "data": null,
  "timestamp": 1775104225000
}
```

#### 2.6 `POST /api/v1/auth/step-up/send-code`

用途：给当前登录用户发送高风险操作验证码。

请求头：

| 名称 | 是否必填 | 说明 |
|------|------|------|
| `Authorization` | 是 | 格式：`Bearer <accessToken>` |

请求参数：

无

成功响应：

```json
{
  "code": 200,
  "message": "请求成功",
  "data": {
    "email": "admin@example.com",
    "scene": "step_up",
    "expiresIn": 300,
    "channel": "email"
  },
  "timestamp": 1775104225000
}
```

失败响应：

```json
{
  "code": 401,
  "message": "登录已过期，请重新登录",
  "data": null,
  "timestamp": 1775104225000
}
```

#### 2.7 `POST /api/v1/auth/step-up/verify`

用途：校验当前登录用户提交的 step-up 验证码。

请求头：

| 名称 | 是否必填 | 说明 |
|------|------|------|
| `Authorization` | 是 | 格式：`Bearer <accessToken>` |
| `Content-Type` | 是 | 固定为 `application/json` |

请求参数：

| 字段 | 类型 | 是否必填 | 说明 |
|------|------|------|------|
| `code` | string | 是 | 二次校验邮箱验证码 |

请求示例：

```json
{
  "code": "123456"
}
```

成功响应：

```json
{
  "code": 200,
  "message": "请求成功",
  "data": {
    "verified": true,
    "verifiedAt": "2026-03-31 15:30:25"
  },
  "timestamp": 1775104225000
}
```

失败响应：

```json
{
  "code": 40001,
  "message": "参数校验失败：验证码不能为空",
  "data": null,
  "timestamp": 1775104225000
}
```

```json
{
  "code": 403,
  "message": "二次校验验证码错误或已过期",
  "data": null,
  "timestamp": 1775104225000
}
```

### 3. 总览模块

| 接口 | 请求参数 | 成功响应结果 | 失败响应结果 |
|------|------|------|------|
| `GET /api/v1/overview/health` | Header：`Authorization` | 对象。`data.status`、`data.checks[]` | `401`、`500` |
| `GET /api/v1/overview/dashboard` | Header：`Authorization` | 对象。`data.activeIncidents`、`data.pendingApprovals`、`data.openTickets`、`data.generatedAt` | `401`、`500` |
| `GET /api/v1/overview/events` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `type`、`traceId`、`at` | `401`、`500` |
| `GET /api/v1/overview/tasks` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`title`、`priority` | `401`、`500` |
| `GET /api/v1/overview/shortcuts` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `module`、`path` | `401`、`500` |

### 4. IAM 模块

| 接口 | 请求参数 | 成功响应结果 | 失败响应结果 |
|------|------|------|------|
| `GET /api/v1/iam/roles` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`name` | `401`、`500` |
| `GET /api/v1/iam/users` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`email`、`roles` | `401`、`500` |
| `POST /api/v1/iam/users/{id}/roles` | Header：`Authorization`；Path：`id` | 对象。`data.userId`、`data.status` | `401`、`500` |
| `GET /api/v1/iam/action-policies` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `action`、`effect`、`requiresStepUp` | `401`、`500` |
| `POST /api/v1/iam/approval-requests` | Header：`Authorization` | 对象。`data.approvalRequestId`、`data.status` | `401`、`500` |
| `POST /api/v1/iam/approval-requests/{id}/decisions` | Header：`Authorization`、`X-Step-Up-Code`；Path：`id` | 对象。`data.approvalRequestId`、`data.status`、`data.decidedAt` | `401`、`403`、`500` |
| `POST /api/v1/iam/break-glass` | Header：`Authorization`、`X-Step-Up-Code` | 对象。`data.grantId`、`data.status`、`data.expiresIn`、`data.grantedFor` | `401`、`403`、`500` |

### 5. 工单模块

| 接口 | 请求参数 | 成功响应结果 | 失败响应结果 |
|------|------|------|------|
| `POST /api/v1/tickets` | Header：`Authorization` | 对象。`data.ticketId`、`data.status` | `401`、`500` |
| `GET /api/v1/tickets` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`status`、`priority`、`userId` | `401`、`500` |
| `GET /api/v1/tickets/{id}` | Header：`Authorization`；Path：`id` | 对象。`data.id`、`data.status`、`data.priority`、`data.description` | `401`、`500` |
| `POST /api/v1/tickets/{id}/transitions` | Header：`Authorization`；Path：`id` | 对象。`data.id`、`data.newStatus` | `401`、`500` |
| `GET /api/v1/tickets/{id}/timeline` | Header：`Authorization`；Path：`id` | 分页列表。`data.list[]` 包含 `event`、`at` | `401`、`500` |

### 6. 风控模块

| 接口 | 请求参数 | 成功响应结果 | 失败响应结果 |
|------|------|------|------|
| `GET /api/v1/risk/cases` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`severity`、`status` | `401`、`500` |
| `GET /api/v1/risk/actions` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`type`、`status` | `401`、`500` |
| `GET /api/v1/risk/rules` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`name`、`version` | `401`、`500` |
| `GET /api/v1/risk/rules/{id}/versions` | Header：`Authorization`；Path：`id` | 分页列表。`data.list[]` 包含 `ruleId`、`version`、`status` | `401`、`500` |
| `GET /api/v1/risk/shadow-reports` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`ruleId`、`generatedAt` | `401`、`500` |
| `GET /api/v1/risk/alerts` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`severity`、`status` | `401`、`500` |
| `POST /api/v1/risk/action-approvals` | Header：`Authorization`、`X-Step-Up-Code` | 对象。`data.approvalId`、`data.status` | `401`、`403`、`500` |

### 7. 机队管理模块

| 接口 | 请求参数 | 成功响应结果 | 失败响应结果 |
|------|------|------|------|
| `GET /api/v1/fleet/nodes` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`status`、`region` | `401`、`500` |
| `GET /api/v1/fleet/nodes/{id}/status` | Header：`Authorization`；Path：`id` | 对象。`data.id`、`data.status`、`data.cpuLoad`、`data.lastSeen` | `401`、`500` |
| `POST /api/v1/fleet/nodes/{id}/commands` | Header：`Authorization`、`X-Step-Up-Code`；Path：`id` | 对象。`data.commandId`、`data.nodeId`、`data.status` | `401`、`403`、`500` |
| `GET /api/v1/fleet/commands/{id}` | Header：`Authorization`；Path：`id` | 对象。`data.commandId`、`data.status` | `401`、`500` |
| `GET /api/v1/fleet/batch-actions` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`type`、`status` | `401`、`500` |
| `GET /api/v1/fleet/reconciliation-tasks` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`status` | `401`、`500` |

### 8. Lobster 运营模块

| 接口 | 请求参数 | 成功响应结果 | 失败响应结果 |
|------|------|------|------|
| `GET /api/v1/lobster/users` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`status` | `401`、`500` |
| `GET /api/v1/lobster/keys` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`status` | `401`、`500` |
| `GET /api/v1/lobster/node-key-bindings` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `nodeId`、`keyId`、`status` | `401`、`500` |
| `GET /api/v1/lobster/user-node-bindings` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `userId`、`nodeId`、`status` | `401`、`500` |
| `POST /api/v1/lobster/binding-approvals` | Header：`Authorization`、`X-Step-Up-Code` | 对象。`data.approvalId`、`data.status` | `401`、`403`、`500` |
| `POST /api/v1/lobster/withdrawal-reviews` | Header：`Authorization`、`X-Step-Up-Code` | 对象。`data.reviewId`、`data.status` | `401`、`403`、`500` |
| `POST /api/v1/lobster/adjustments` | Header：`Authorization`、`X-Step-Up-Code` | 对象。`data.adjustmentId`、`data.status` | `401`、`403`、`500` |
| `POST /api/v1/lobster/notifications/replay` | Header：`Authorization` | 对象。`data.replayed` | `401`、`500` |
| `GET /api/v1/lobster/orders` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`status` | `401`、`500` |
| `GET /api/v1/lobster/settlement-events` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`status` | `401`、`500` |
| `GET /api/v1/lobster/settlement-items` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`amount` | `401`、`500` |

### 9. 可观测性模块

| 接口 | 请求参数 | 成功响应结果 | 失败响应结果 |
|------|------|------|------|
| `GET /api/v1/observability/subsystems` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `name`、`owner` | `401`、`500` |
| `GET /api/v1/observability/health-snapshots` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `subsystem`、`status` | `401`、`500` |
| `GET /api/v1/observability/business-events` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `eventType`、`partition` | `401`、`500` |
| `GET /api/v1/observability/databases` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `name`、`engine` | `401`、`500` |
| `GET /api/v1/observability/runtime-status` | Header：`Authorization` | 对象。`data.goroutines`、`data.uptime` | `401`、`500` |

### 10. 审计模块

| 接口 | 请求参数 | 成功响应结果 | 失败响应结果 |
|------|------|------|------|
| `GET /api/v1/audit/events` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`eventType`、`actor` | `401`、`500` |
| `GET /api/v1/audit/traces` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `traceId`、`eventCount` | `401`、`500` |
| `GET /api/v1/audit/export` | Header：`Authorization` | 对象。`data.jobId`、`data.status` | `401`、`500` |

### 11. 韧性治理模块

| 接口 | 请求参数 | 成功响应结果 | 失败响应结果 |
|------|------|------|------|
| `GET /api/v1/resilience/locks` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `resource`、`holder`、`version` | `401`、`500` |
| `GET /api/v1/resilience/conflicts` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `resource`、`reason` | `401`、`500` |
| `POST /api/v1/resilience/locks/release` | Header：`Authorization`、`X-Step-Up-Code` | 对象。`data.released` | `401`、`403`、`500` |

### 12. 隐私治理模块

| 接口 | 请求参数 | 成功响应结果 | 失败响应结果 |
|------|------|------|------|
| `GET /api/v1/privacy/erasure-requests` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`status` | `401`、`500` |
| `GET /api/v1/privacy/subject-keys` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `subjectId`、`key` | `401`、`500` |
| `GET /api/v1/privacy/masking-policies` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `id`、`field`、`strategy` | `401`、`500` |
| `GET /api/v1/privacy/config` | Header：`Authorization` | 对象。`data.defaultRetentionDays` | `401`、`500` |

### 13. 国际化模块

| 接口 | 请求参数 | 成功响应结果 | 失败响应结果 |
|------|------|------|------|
| `GET /api/v1/i18n/locales` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `code`、`status` | `401`、`500` |
| `GET /api/v1/i18n/messages` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `key`、`locale` | `401`、`500` |
| `GET /api/v1/i18n/enum-translations` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `enum`、`value`、`locale`、`label` | `401`、`500` |
| `GET /api/v1/i18n/error-mappings` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `code`、`locale`、`message` | `401`、`500` |
| `GET /api/v1/i18n/coverage-report` | Header：`Authorization` | 对象。`data.localeCount`、`data.messageCoverage`、`data.enumCoverage`、`data.errorMapCoverage` | `401`、`500` |

### 14. 平台能力模块

| 接口 | 请求参数 | 成功响应结果 | 失败响应结果 |
|------|------|------|------|
| `GET /api/v1/platform/capabilities` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `name`、`status` | `401`、`500` |
| `GET /api/v1/platform/modules` | Header：`Authorization` | 分页列表。`data.list[]` 包含 `key`、`name`、`goal`、`basePath`、`features` | `401`、`500` |
