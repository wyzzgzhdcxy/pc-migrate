# AGENTS.md

> pc-migrate 仓库的 AI 协作约定。会话开始时读取，优先级高于通用习惯。
> 改完代码准备结束对话时，必须走完末尾「收尾」一节；只口头说"已完成"不算完成。

## 项目概况

- 桌面应用「数据迁移还原工具」，Wails **v3**（`github.com/wailsapp/wails/v3`，当前 v3.1.0）+ Vue3 + Element Plus，仅 Windows。
- Go 业务逻辑在 `core/`，Wails 入口 `main.go`，前端在 `frontend/`，模块名 `pc-migrate`。
- 备份产物写 exe 所在磁盘根目录的 `backup\`（`wails3 dev` 模式下为 `C:\backup`）。
- 已启用**单实例**：同一台机器只允许一个实例，第二个实例把参数转发给首个实例后退出（exit 0），首个实例把窗口拉到前台。
- 已有测试经验（探测期踩过的坑，改这块时别再踩）：
  - 前端绑定由 `wails3 generate bindings` 生成到 `frontend/bindings/`，**不要手改**（已 gitignore）。
  - v3 没有 `wails.json`，配置在 `build\config.yml` + 根 `Taskfile.yml`；改产品信息后跑 `wails3 task common:update:build-assets` 同步图标/版本信息。
  - 计划任务 XML 必须 **UTF-16LE + BOM** 写盘（`schtasks /xml` + COM），否则中文乱码。
  - 探测性临时文件（`probe_*.go`、`*_test.go.bak`）已 gitignore，不要提交。

## 构建：三个入口，别搞混

| 命令 | 产物落地 | 用途 |
| --- | --- | --- |
| `scripts\build-local.ps1` | `D:\app_mgr\my\`（`-DeployDir` 或环境变量 `app_output_dir` 覆盖） | 本地部署主脚本，支持 `-DryRun` / `-NoDeploy` / `-SkipFrontend` / `-Clean` |
| `build.bat -y`（根目录） | `E:\share\pc-migrate.exe` | 旧的分发目录脚本，不杀进程 |
| `wails3 build` | `bin\pc-migrate.exe` | 裸构建（走 Taskfile），不带 `-y` 语义 |

- CLI 是 **`wails3`**（不是 `wails`）：`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`。
- `wails3 build` 的实际流程在根 `Taskfile.yml`：`go mod tidy` → `npm install` → `wails3 generate bindings` → `vite build` → `wails3 generate syso` → `go build`。
- 只编 Go、复用已有 `frontend\dist`：`wails3 task build:nofrontend`。
- 开发模式：`wails3 dev`（前端热重载 + Go 自动重编译）。
- `build.bat` 不带 `-y` 会 `pause`，非交互环境必须带 `-y`。
- 只有改了 `*.go`、`frontend/`、`build/`、`Taskfile.yml` 才需要构建；纯文档、`.gitignore` 改动跳过构建。
- 改 `core/` 后跑一次 `go vet ./...` 和 `go test ./...`。真实磁盘搬移/注册表类用例默认 skip，测试里不要真搬文件或改用户 PATH。

## 收尾：每次对话结束前必做

1. `git status --short` 先看清单，确认没有临时文件、构建产物（`bin/`、`frontend/dist/`、`frontend/bindings/`、`*.exe`、`*.syso`）或凭据（`.env`、token）混进来。
2. 改了 Go / 前端代码 → 先构建 + 测试。**构建或测试失败就如实报告，不要提交半成品**。
3. 回报里给出 commit hash、一句话说明改了什么，以及跳过了什么。
