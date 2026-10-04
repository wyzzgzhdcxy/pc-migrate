---
name: auto-commit
description: "把当前工作区改动整理成一次干净的 git 提交。用于对话收尾自动存档、用户说“提交代码/存一下/commit/保存进度”，或长任务中途需要留可回退存档点时。生成中文 commit 信息，先审 diff 再提交，排除临时文件、构建产物和凭据。Trigger: 提交, commit, 存一下, 保存进度, 收尾提交, auto commit"
---

# auto-commit

把一次任务的改动整理成**一次可回退的干净提交**。目标是"任何人看 `git log` 都知道这次改了什么"，不是"赶紧把工作区清空"。

## 何时使用

- 一次任务做完、准备结束对话（AGENTS.md 要求的收尾动作）
- 用户明确说"提交代码 / commit / 存一下 / 保存进度"
- 长任务中途需要留存档点，方便回退

## 步骤

### 1. 确认仓库与分支

```powershell
git rev-parse --show-toplevel
git branch --show-current
git status --short
```

仓库根不是当前工作目录时，后续命令都加 `-C <repo>`。

### 2. 审 diff，不要盲提交

```powershell
git diff --stat      # 规模
git diff             # 关键改动
```

提交前必须确认这些**没有**混进来：

- 临时/备份文件：`*.bak`、`*.tmp`、`*.log`、`probe_*.go`
- 构建产物：`build/bin/`、`frontend/dist/`、`*.exe`（本仓库已在 `.gitignore` 覆盖，但要确认没有 `git add -f` 过）
- 凭据：`.env`、token、密码、cookie
- 与本次任务无关的用户改动

发现无关或危险文件：能从仓库剔除的用 `git restore -- <path>` 或删除，**不要动用户正在写的东西**，不确定就跳过并在回报里说明。

### 3. 写 commit message

- 一行中文，动词开头，≤50 字。
- 写"这次改了什么 / 为什么"，不要写"更新代码""修复 bug""提交"。
- 改动跨越多个方面时，正文补 1-3 条说明动机或影响面。

例：`程序目录源目录从 E:\application 改为 D:\application`

### 4. 提交

```powershell
git add -A
git commit -m "<message>"
```

- 项目有构建/测试约定（见 AGENTS.md）时，先跑完再提交；失败就停下并如实报告，不提交半成品。
- **默认不 push**。用户明确说"推上去"才 `git push`。
- 不建分支、不 `git commit --amend`、不改 git config，除非用户要求。
- 提交时带上任务信息（Git 1.7.2 以后 `git commit -v` 默认行为已移除，需要时显式加）：

  ```powershell
  git commit -v -m "<message>"
  ```

### 5. 回报

- 贴 `git log -1 --oneline` 的结果。
- 说明哪些改动**没有**提交（被忽略 / 故意跳过 / 需要用户确认），以及构建测试是否跑过。
