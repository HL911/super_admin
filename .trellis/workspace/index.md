# 工作区索引

> 记录所有开发者与 AI Agent 的工作会话

---

## 概览

这个目录用于追踪项目中所有开发者与 AI Agent 的工作记录。

### 文件结构

```text
workspace/
|-- index.md              # 本文件，总索引
+-- {developer}/          # 每个开发者的目录
    |-- index.md          # 个人索引与会话历史
    |-- tasks/            # 任务文件
    |   |-- *.json        # 活跃任务
    |   +-- archive/      # 按月份归档的任务
    +-- journal-N.md      # 工作日志文件（1, 2, 3...）
```

---

## 活跃开发者

| 开发者 | 最近活跃 | 会话数 | 当前文件 |
|--------|----------|--------|----------|
| （暂无） | - | - | - |

---

## 快速开始

### 新开发者

运行初始化脚本：

```bash
python3 ./.trellis/scripts/init_developer.py <your-name>
```

它会完成：

1. 创建你的身份文件（gitignored）
2. 创建你的进度目录
3. 创建你的个人索引
4. 创建初始 journal 文件

### 回到项目的开发者

1. 获取自己的开发者名称：

```bash
python3 ./.trellis/scripts/get_developer.py
```

2. 查看自己的个人索引：

```bash
cat .trellis/workspace/$(python3 ./.trellis/scripts/get_developer.py)/index.md
```

---

## 规范

### Journal 文件规则

- 每个 journal 文件最多 **2000 行**
- 达到上限后创建 `journal-{N+1}.md`
- 创建新文件后同步更新个人 `index.md`

### 会话记录格式

每次会话至少应包含：

- 概要：一句话总结
- 主要变更：本次修改了什么
- Git 提交：提交哈希与说明
- 下一步：接下来做什么

---

## 会话模板

记录会话时可使用以下模板：

```markdown
## 第 {N} 次会话：{标题}

**日期**：YYYY-MM-DD
**任务**：{task-name}

### 概要

{一句话总结}

### 主要变更

- {变更 1}
- {变更 2}

### Git 提交

| 哈希 | 说明 |
|------|------|
| `abc1234` | {commit message} |

### 测试

- [OK] {测试结果}

### 状态

[OK] **已完成** / # **进行中** / [P] **阻塞**

### 下一步

- {下一步 1}
- {下一步 2}
```

---

**语言要求**：本目录中的文档统一使用 **中文**。
