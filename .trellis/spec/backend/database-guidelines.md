# 数据库规范

> 说明本项目如何处理数据库访问、迁移与数据建模。

---

## 概览

- 当前项目数据库使用 PostgreSQL。
- 数据访问统一基于 `GORM`，PostgreSQL 驱动使用 `gorm.io/driver/postgres`。
- 登录与会话相关表结构通过 `GORM AutoMigrate` 初始化。
- 业务层通过 `service + repository` 组织数据库访问，禁止在 handler 中直接写 SQL。

---

## ORM / 数据访问模式

- 统一使用 `GORM + Repository`。
- 复杂业务流程由 Service 编排，Repository 只负责单一查询、插入、更新和事务控制。
- 需要原子消费的场景必须显式使用 GORM 事务，例如登录验证码校验与消费。
- 数据库存储敏感值时优先存摘要，例如验证码、会话令牌和 step-up 令牌统一存 SHA-256 摘要。

---

## 迁移规范

- 结构体模型放在业务模块的 `model` 目录，例如认证模块放在 `internal/modules/auth/model`。
- 服务启动时由统一数据库迁移函数执行 `AutoMigrate`。
- 表达式索引或数据库特性索引可以在迁移阶段使用 `db.Exec(...)` 补充。
- 初始化种子数据必须保证幂等，推荐使用 `OnConflict` 或 `FirstOrCreate`。

---

## 查询模式

- 表命名统一使用复数下划线风格，例如 `operator_users`、`operator_sessions`。
- 外键字段统一使用 `{entity}_id`，时间字段统一使用 `created_at`、`updated_at`、`expires_at`、`revoked_at`。
- 邮箱类查询必须使用 `LOWER(email)` 做大小写无关匹配，并为其建立索引。
- 会话、验证码、step-up 等短期凭证必须建立唯一摘要字段索引，避免明文存储。

---

## 常见错误

- 在 handler 中直接拼 SQL，导致事务和错误处理散落。
- 将验证码或访问令牌明文写入数据库，增加泄露风险。
- 缺少过期时间、撤销时间和索引，导致会话校验与清理成本过高。
