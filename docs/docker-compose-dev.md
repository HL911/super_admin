# Docker Compose 开发环境说明

## 目标

这份 `docker-compose.yml` 用于本地开发阶段快速启动认证模块需要的基础设施。

当前包含两个服务：

- `postgres`：认证与后台基础数据使用的 PostgreSQL
- `pgadmin`：本地查看库表和执行 SQL 的可视化管理工具

## 启动方式

1. 复制环境变量样例

```bash
cp .env.docker.example .env
```

2. 启动容器

```bash
docker compose up -d
```

3. 查看容器状态

```bash
docker compose ps
```

## 访问地址

- PostgreSQL
  - 地址：`127.0.0.1`
  - 端口：`${POSTGRES_PORT}`，默认 `5432`
- PgAdmin
  - 地址：[http://127.0.0.1:5050](http://127.0.0.1:5050)
  - 默认账号：`${PGADMIN_DEFAULT_EMAIL}`
  - 默认密码：`${PGADMIN_DEFAULT_PASSWORD}`

## Gin 服务建议配置

本地 `config.yaml` 可以参考下面这段：

```yaml
database:
  enabled: true
  driver: postgres
  dsn: postgres://postgres:postgres@127.0.0.1:5432/super_admin?sslmode=disable
  max_open_conns: 20
  max_idle_conns: 10
  conn_max_lifetime: 30m
  ping_on_start: true
  auto_migrate: true
```

## 对应当前产品设计

这份容器编排主要是为了支撑认证第一版的 4 张核心表：

- `admin_users`
- `admin_roles`
- `admin_sessions`
- `admin_verify_codes`

当前 Compose 只负责把数据库准备好，不负责建表。
具体表结构仍应由应用启动时的 GORM 迁移或后续 SQL 脚本负责。
