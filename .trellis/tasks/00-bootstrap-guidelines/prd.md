# 启动任务：补全项目开发规范

## 目的

欢迎使用 Trellis，这是初始化后的第一个任务。

AI Agent 会通过 `.trellis/spec/` 目录理解你们项目的真实编码约定。
如果这些文档保持空模板状态，AI 往往只能输出通用代码，难以贴合你们的项目风格。

把这些规范补完整，是一次性的投入，但会持续提升后续每一轮 AI 协作的质量。

---

## 任务内容

基于你们**已有代码库的真实模式**，补全以下规范文件。

### 后端规范

| 文件 | 要记录的内容 |
|------|--------------|
| `.trellis/spec/backend/directory-structure.md` | 各类后端文件放在哪里，例如路由、服务、工具 |
| `.trellis/spec/backend/database-guidelines.md` | ORM、迁移、查询模式、命名规则 |
| `.trellis/spec/backend/error-handling.md` | 错误如何捕获、记录、返回 |
| `.trellis/spec/backend/logging-guidelines.md` | 日志级别、格式、应记录哪些字段 |
| `.trellis/spec/backend/quality-guidelines.md` | 评审标准、测试要求、禁止模式 |

### 前端规范

| 文件 | 要记录的内容 |
|------|--------------|
| `.trellis/spec/frontend/directory-structure.md` | 页面、组件、hook 的组织方式 |
| `.trellis/spec/frontend/component-guidelines.md` | 组件模式、props 约定 |
| `.trellis/spec/frontend/hook-guidelines.md` | 自定义 hook 的命名与组织方式 |
| `.trellis/spec/frontend/state-management.md` | 状态管理方案与边界 |
| `.trellis/spec/frontend/type-safety.md` | TypeScript 约定、类型组织方式 |
| `.trellis/spec/frontend/quality-guidelines.md` | lint、测试、可访问性要求 |

### 思考指南（可选）

`.trellis/spec/guides/` 目录中的思考指南已经带有通用内容。
如果你们项目有自己常见的坑，也可以继续补充进去。

---

## 如何填写这些规范

### 第 0 步：优先导入已有约定（推荐）

很多项目本来就已经有一部分规范分散在其他配置文件中，优先从这些地方提炼会更高效：

| 文件 / 目录 | 用途 |
|-------------|------|
| `CLAUDE.md` / `CLAUDE.local.md` | Claude Code |
| `AGENTS.md` | Claude Code |
| `.cursorrules` | Cursor |
| `.cursor/rules/*.mdc` | Cursor 规则目录 |
| `.windsurfrules` | Windsurf |
| `.clinerules` | Cline |
| `.roomodes` | Roo Code |
| `.github/copilot-instructions.md` | GitHub Copilot |
| `.vscode/settings.json` 中的 `github.copilot.chat.codeGeneration.instructions` | VS Code Copilot |
| `CONVENTIONS.md` / `.aider.conf.yml` | aider |
| `CONTRIBUTING.md` | 通用开发约定 |
| `.editorconfig` | 编辑器与格式约定 |

如果这些文件存在，先阅读并提炼其中的开发约定，再写入对应的 `.trellis/spec/` 文件。

### 第 1 步：分析代码库

让 AI 帮你从真实代码里找模式，例如：

- “读取现有配置文件并提取开发约定，写入 `.trellis/spec/`”
- “分析代码库中的错误处理模式并补到规范里”
- “找出现有组件、API、数据库访问模式并形成文档”

### 第 2 步：记录现实，不要写理想

文档里要描述的是**项目现在真实采用的方式**，而不是你希望未来采用的方式。

- 看真实代码
- 找 2 到 3 个可参考的例子
- 写清楚文件路径
- 记录团队明确避免的反模式

---

## 完成检查清单

- [ ] 已按项目类型补全规范
- [ ] 每份规范都至少有 2 到 3 个真实示例
- [ ] 已记录团队明确避免的反模式

完成后执行：

```bash
python3 ./.trellis/scripts/task.py finish
python3 ./.trellis/scripts/task.py archive 00-bootstrap-guidelines
```

---

## 为什么这件事重要

完成这些规范后：

1. AI 会更贴近你们项目风格地写代码
2. `/trellis:before-*-dev` 一类命令会注入更准确的上下文
3. `/trellis:check-*` 命令会按你们真实标准做校验
4. 后续新成员或 AI 上手项目会更快
