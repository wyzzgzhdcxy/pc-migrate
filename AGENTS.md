# AGENTS.md

> pc-migrate 仓库的 AI 协作约定。会话开始时读取，优先级高于通用习惯。
> 改完代码准备结束对话时，必须走完末尾「收尾」一节；只口头说"已完成"不算完成。

## 项目概况

- 桌面应用「数据迁移还原工具」，Wails **v2**（不是 wails3）+ Vue3 + Element Plus，仅 Windows。
- Go 业务逻辑在 `core/`，Wails 入口 `main.go`，前端在 `frontend/`，模块名 `pc-migrate`。
- 备份产物写 `backup\`（`wails dev` 模式下为 `D:\backup`）。
- 已有测试经验（探测期踩过的坑，改这块时别再踩）：
  - 前端构建产物与 `wails generate module` 生成的 `frontend/src/wailsjs/` 不要手改。
  - `npm run build` 会被 wrapper 转成 `wsl.exe`，在 Program Blacklist 下失败；用 `./node_modules/.bin/vite build`。
  - 计划任务 XML 必须 **UTF-16LE + BOM** 写盘（`schtasks /xml` + COM），否则中文乱码。
  - 探测性临时文件（`probe_*.go`、`*_test.go.bak`）已 gitignore，不要提交。

## 构建：三个入口，别搞混

| 命令 | 产物落地 | 用途 |
| --- | --- | --- |
| `script\build.bat -y` | `E:\application\我的工具箱\pc-migrate.exe` | 日常发布主脚本，先结束正在运行的 pc-migrate.exe 再原子替换 |
| `scripts\build-local.ps1` | `D:\app_mgr\my\`（`-DeployDir` 或环境变量 `app_output_dir` 覆盖） | 本地部署，支持 `-DryRun` / `-NoDeploy` / `-SkipFrontend` |
| `build.bat -y`（根目录） | `E:\share\pc-migrate.exe` | 旧的分发目录脚本 |

- 本仓库**没有** `script\build.ps1`，也不使用 wails3，不要调用它们。
- `script\build.bat` 不带 `-y` 会 `pause`，非交互环境必须带 `-y`。
- 只有改了 `*.go`、`frontend/`、`wails.json` 才需要构建；纯文档、`.minimax/`、`.gitignore` 改动跳过构建。
- 改 `core/` 后跑一次 `go vet ./...` 和 `go test ./...`。真实磁盘搬移/注册表类用例默认 skip，测试里不要真搬文件或改用户 PATH。

## 收尾：每次对话结束前必做

1. `git status --short` 先看清单，确认没有临时文件、构建产物（`build/bin/`、`frontend/dist/`、`*.exe`）或凭据（`.env`、token）混进来。
2. 改了 Go / 前端代码 → 先构建 + 测试。**构建或测试失败就如实报告，不要提交半成品**。
3. 提交（详细流程见 `.minimax/skills/auto-commit/SKILL.md`，也可直接 `/auto-commit` 手动调用）：

   ```powershell
   git add -A
   git commit -m "用一句中文概括本次改动"
   ```

   commit message 一行中文、动词开头、≤50 字，写"这次改了什么"，不要写"更新代码""修复 bug"这种无信息量的话。
4. **默认不 push、不建分支、不改 git config、不 amend 历史**，用户明确要求才做。
5. 回报里给出 commit hash、一句话说明改了什么，以及跳过了什么。
