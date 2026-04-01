# 开发工作流

> 参考自 [Effective Harnesses for Long-Running Agents](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)

---

## 目录

1. [快速开始（先做这些）](#快速开始先做这些)
2. [工作流概览](#工作流概览)
3. [会话启动流程](#会话启动流程)
4. [开发流程](#开发流程)
5. [会话结束](#会话结束)
6. [文件说明](#文件说明)
7. [最佳实践](#最佳实践)

---

## 快速开始（先做这些）

### 第 0 步：初始化开发者身份（仅首次需要）

> **支持多开发者协作**：每个开发者或 Agent 都需要先初始化自己的身份。

```bash
# 检查是否已经初始化
python3 ./.trellis/scripts/get_developer.py

# 如果没有初始化，执行：
python3 ./.trellis/scripts/init_developer.py <your-name>
# 示例：python3 ./.trellis/scripts/init_developer.py cursor-agent
```

这会创建：

- `.trellis/.developer`：你的身份文件（已 gitignore，不会提交）
- `.trellis/workspace/<your-name>/`：你的个人工作目录

**命名建议**：

- 人类开发者：使用你的名字，例如 `john-doe`
- Cursor AI：`cursor-agent` 或 `cursor-<task>`
- Claude Code：`claude-agent` 或 `claude-<task>`
- iFlow CLI：`iflow-agent` 或 `iflow-<task>`

### 第 1 步：了解当前上下文

```bash
# 一条命令获取完整上下文
python3 ./.trellis/scripts/get_context.py

# 或手动检查：
python3 ./.trellis/scripts/get_developer.py      # 当前身份
python3 ./.trellis/scripts/task.py list          # 活跃任务
git status && git log --oneline -10              # Git 状态
```

### 第 2 步：阅读项目规范 [必须]

**关键要求**：在写任何代码前，都要先读规范。

```bash
# 前端任务时先读前端索引
cat .trellis/spec/frontend/index.md

# 后端任务时先读后端索引
cat .trellis/spec/backend/index.md
```

**为什么建议前后端索引都看一遍？**

- 理解项目整体结构
- 了解全仓库的编码标准
- 明确前后端的交互方式
- 知道整体质量要求

### 第 3 步：开始编码前阅读具体规范 [必须]

根据任务类型，继续阅读对应的细化规范：

**前端任务**：

```bash
cat .trellis/spec/frontend/hook-guidelines.md
cat .trellis/spec/frontend/component-guidelines.md
cat .trellis/spec/frontend/type-safety.md
```

**后端任务**：

```bash
cat .trellis/spec/backend/database-guidelines.md
cat .trellis/spec/backend/error-handling.md
cat .trellis/spec/backend/logging-guidelines.md
cat .trellis/spec/backend/quality-guidelines.md
```

**跨层功能**：

```bash
cat .trellis/spec/guides/cross-layer-thinking-guide.md
```

---

## 工作流概览

### 核心原则

1. **先读再写**：开始前先理解上下文
2. **遵循规范**：编码前必须阅读 `.trellis/spec/` 中相关文档
3. **注释必须完整**：所有函数、结构体及结构体字段都必须有紧邻注释
4. **增量开发**：一次只完成一个任务
5. **及时记录**：完成后立即更新追踪文件
6. **控制文档大小**：单个 journal 文件最多 2000 行

### 文件系统

```text
.trellis/
|-- .developer           # 开发者身份（gitignored）
|-- scripts/
|   |-- __init__.py          # Python 包初始化
|   |-- common/              # 公共工具（Python）
|   |   |-- __init__.py
|   |   |-- paths.py         # 路径工具
|   |   |-- developer.py     # 开发者管理
|   |   +-- git_context.py   # Git 上下文实现
|   |-- multi_agent/         # 多 Agent 流程脚本
|   |   |-- __init__.py
|   |   |-- start.py         # 启动 worktree agent
|   |   |-- status.py        # 查看 agent 状态
|   |   |-- create_pr.py     # 创建 PR
|   |   +-- cleanup.py       # 清理 worktree
|   |-- init_developer.py    # 初始化开发者身份
|   |-- get_developer.py     # 获取当前开发者名称
|   |-- task.py              # 任务管理
|   |-- get_context.py       # 获取会话上下文
|   +-- add_session.py       # 一键记录会话
|-- workspace/           # 开发者工作区
|   |-- index.md         # 工作区总索引 + 模板
|   +-- {developer}/     # 每个开发者的专属目录
|       |-- index.md     # 个人索引（带 @@@auto 标记）
|       +-- journal-N.md # 工作日志文件（按序号递增）
|-- tasks/               # 任务追踪
|   +-- {MM}-{DD}-{name}/
|       +-- task.json
|-- spec/                # 编码前必须阅读的规范
|   |-- frontend/        # 前端规范
|   |   |-- index.md
|   |   +-- *.md
|   |-- backend/         # 后端规范
|   |   |-- index.md
|   |   +-- *.md
|   +-- guides/          # 思考指南
|       |-- index.md
|       |-- cross-layer-thinking-guide.md
|       +-- *.md
+-- workflow.md          # 本文档
```

---

## 会话启动流程

### 第 1 步：获取会话上下文

使用统一上下文脚本：

```bash
# 获取完整上下文
python3 ./.trellis/scripts/get_context.py

# 获取 JSON 格式
python3 ./.trellis/scripts/get_context.py --json
```

### 第 2 步：阅读开发规范 [必须]

**关键要求**：在写代码前，必须阅读与任务相关的规范。

**前端开发**：

```bash
cat .trellis/spec/frontend/index.md
```

**后端开发**：

```bash
cat .trellis/spec/backend/index.md
```

**跨层功能**：

```bash
cat .trellis/spec/guides/cross-layer-thinking-guide.md
```

### 第 3 步：选择要开发的任务

使用任务管理脚本：

```bash
# 查看活跃任务
python3 ./.trellis/scripts/task.py list

# 创建新任务
python3 ./.trellis/scripts/task.py create "<title>" --slug <task-name>
```

---

## 开发流程

### 任务开发流

```text
1. 创建或选择任务
   --> python3 ./.trellis/scripts/task.py create "<title>" --slug <name>
   --> 或 python3 ./.trellis/scripts/task.py list

2. 按规范开发
   --> 阅读 .trellis/spec/ 中相关文档
   --> 确保新增或修改的函数、结构体、结构体字段都有注释
   --> 如果是跨层功能，再读 .trellis/spec/guides/

3. 自测
   --> 运行项目中的 lint/test 命令
   --> 做必要的手工验证

4. 提交代码
   --> git add <files>
   --> git commit -m "type(scope): description"

5. 记录会话
   --> python3 ./.trellis/scripts/add_session.py --title "Title" --commit "hash"
```

### 代码质量检查清单

**提交前必须通过**：

- [OK] Lint 检查通过
- [OK] 类型检查通过（如果适用）
- [OK] 手工测试通过
- [OK] 所有函数都有紧邻注释
- [OK] 所有结构体与结构体字段都有清晰注释

**项目级质量要求**：

- 前端见 `.trellis/spec/frontend/quality-guidelines.md`
- 后端见 `.trellis/spec/backend/quality-guidelines.md`

---

## 会话结束

### 一键记录会话

开发完成并提交后，执行：

```bash
python3 ./.trellis/scripts/add_session.py \
  --title "Session Title" \
  --commit "abc1234" \
  --summary "Brief summary"
```

脚本会自动：

1. 检查当前 journal 文件
2. 如果超过 2000 行则创建新文件
3. 追加会话内容
4. 更新 `index.md` 中的统计和历史记录

### 结束前检查清单

使用 `/trellis:finish-work` 做收尾检查：

1. [OK] 所有代码已经提交，提交信息符合规范
2. [OK] 会话已通过 `add_session.py` 记录
3. [OK] 没有 lint/test 错误
4. [OK] 工作区是干净的，或者已明确记录 WIP
5. [OK] 如有必要，已更新相关规范文档

---

## 文件说明

### 1. `workspace/`：开发者工作区

**用途**：记录每个 AI Agent 或开发者的工作会话

**结构**：

```text
workspace/
|-- index.md              # 总索引
+-- {developer}/
    |-- index.md          # 个人索引
    +-- journal-N.md      # 日志文件
```

**什么时候更新**：

- 每次会话结束时
- 完成重要任务时
- 修复重要问题后

### 2. `spec/`：开发规范

**用途**：沉淀项目中的编码约定，保证后续开发保持一致

**结构**：

```text
spec/
|-- frontend/
|   |-- index.md
|   +-- *.md
|-- backend/
|   |-- index.md
|   +-- *.md
+-- guides/
    |-- index.md
    +-- *.md
```

**什么时候更新**：

- 发现新的通用模式时
- 修 bug 时暴露出规范缺失
- 团队建立了新的约定

### 3. `tasks/`：任务追踪

每个任务都是一个目录，目录里包含 `task.json`：

```text
tasks/
|-- 01-21-my-task/
|   +-- task.json
+-- archive/
    +-- 2026-01/
        +-- 01-15-old-task/
            +-- task.json
```

**常用命令**：

```bash
python3 ./.trellis/scripts/task.py create "<title>" [--slug <name>]
python3 ./.trellis/scripts/task.py archive <name>
python3 ./.trellis/scripts/task.py list
python3 ./.trellis/scripts/task.py list-archive
```

---

## 最佳实践

### [OK] 应该做

1. **会话开始前**
   - 运行 `python3 ./.trellis/scripts/get_context.py`
   - 阅读 `.trellis/spec/` 中相关规范

2. **开发过程中**
   - 严格遵循规范文档
   - 跨层功能使用 `/trellis:check-cross-layer`
   - 一次只做一个任务
   - 经常运行 lint 和测试

3. **开发完成后**
   - 使用 `/trellis:finish-work` 做收尾检查
   - 调试结束后可用 `/trellis:break-loop` 做复盘
   - 提交代码前确保测试通过
   - 使用 `add_session.py` 记录进展

### [X] 不应该做

1. 不要跳过规范阅读
2. 不要让单个 journal 文件超过 2000 行
3. 不要并行做多个无关任务
4. 不要在 lint/test 失败时提交代码
5. 不要忘记把新约定补进规范
6. AI 不应直接执行 `git commit`

---

## 快速参考

### 开发前必读

| 任务类型 | 必读文档 |
|----------|----------|
| 前端任务 | `frontend/index.md` 以及相关细则 |
| 后端任务 | `backend/index.md` 以及相关细则 |
| 跨层功能 | `guides/cross-layer-thinking-guide.md` |

### 提交信息规范

```bash
git commit -m "type(scope): description"
```

**type**：`feat`、`fix`、`docs`、`refactor`、`test`、`chore`

### 常用命令

```bash
# 会话管理
python3 ./.trellis/scripts/get_context.py
python3 ./.trellis/scripts/add_session.py

# 任务管理
python3 ./.trellis/scripts/task.py list
python3 ./.trellis/scripts/task.py create "<title>"

# Slash 命令
/trellis:finish-work
/trellis:break-loop
/trellis:check-cross-layer
```

---

## 总结

遵循这套工作流可以帮助团队：

- [OK] 保持多会话连续性
- [OK] 保持代码质量一致
- [OK] 清晰追踪开发进度
- [OK] 逐步沉淀团队规范
- [OK] 让人类和 AI 协作更透明

**核心理念**：先读再写，遵循规范，及时记录，持续沉淀。
