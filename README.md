# pc-migrate —— 备份还原工具

Wails v3 + Vue3 + Element Plus 桌面应用。两个功能 Tab：

1. **计划任务** —— 把 Windows 任务计划程序某个分组下的全部任务备份到固定目录，或在新机器上还原回来
2. **主目录配置** —— 备份当前用户主目录的顶层点开头文件（如 `.gitconfig`、`.bashrc`）和 `.ssh` 整个目录，还原时合并到目标主目录

**备份目录：** exe 所在目录的 `backup\` 子目录（例如 `E:\share\backup\`）。
首次启动时若不存在会自动创建。
开发模式（`wails3 dev`）下回落到 `D:\backup`。

## 快速开始

### 环境要求

| 组件 | 版本 | 说明 |
|---|---|---|
| Go | 1.27.4+ | `go.mod` 要求 `go 1.27.4` |
| wails3 CLI | v3.1.0 | `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0` |
| Node.js | 20.19+ / 22.12+ | vite 8 的最低要求 |
| npm | 10+ | 前端依赖安装 |

> Wails v3 不再使用 `wails.json`，改为 **Taskfile.yml + build\config.yml**；
> 命令从 `wails` 变成 **`wails3`**。

### 打包（推荐）

#### `scripts\build-local.ps1`（打包 + 部署到 `D:\app_mgr\my`）

构建前会**先杀掉**正在运行的 `pc-migrate.exe`（避免文件被锁），然后构建并
把产物复制到部署目录。

```powershell
.\scripts\build-local.ps1                  # 标准打包 + 部署
.\scripts\build-local.ps1 -SkipFrontend    # 复用已有 frontend\dist，只编 Go
.\scripts\build-local.ps1 -Clean           # 先清理 bin\ 和 frontend\dist
.\scripts\build-local.ps1 -NoDeploy        # 只打包不部署
.\scripts\build-local.ps1 -DeployDir D:\xxx # 自定义部署目录
```

部署目录取值优先级：`-DeployDir` 参数 > 环境变量 `app_output_dir` > 兜底 `D:\app_mgr\my`。

#### `build.bat`（项目输出到 `E:\share`）

旧版入口，输出到 `E:\share\pc-migrate.exe`，不杀进程：

```bat
build.bat        :: 构建并复制到 E:\share，结束暂停
build.bat -y     :: 同上但不暂停，供其他脚本调用
```

### 手动构建

```bash
# 开发模式（带热重载）
wails3 dev

# 生产构建（输出到 bin\pc-migrate.exe）
wails3 build

# 只编译 Go，复用已有 frontend\dist
wails3 task build:nofrontend
```

`wails3 build` 走根目录 `Taskfile.yml`，依次执行：
`go mod tidy` → `npm install` → `wails3 generate bindings` → `vite build`
→ `wails3 generate syso` → `go build`。

> **还原功能需要管理员权限**，备份不需要。
> 请以「右键 → 以管理员身份运行」启动，程序会在界面底部显示当前权限状态。

## 单实例

程序内置**单实例**（Wails v3 的 `application.Options.SingleInstance`）：

- 同一台机器只允许一个 `pc-migrate.exe` 在运行，锁标识 `com.wangchaojun.pc-migrate`
  （Windows 下映射为命名互斥体 `wails-app-com.wangchaojun.pc-migrate-sim`）
- 再次启动时，第二个进程把启动参数转发给首个实例后**立即退出（exit 0）**
- 首个实例收到通知后会把窗口**还原并置前**，同时前端弹出「程序已在运行，已切换到当前窗口」


## 界面

顶部 `el-tabs` 切换两个功能 Tab：

### 计划任务（左右双栏）

- **备份**：下拉选分组（显示任务数）→ 点「开始备份」→ 导出到 `<exe-dir>\backup\<分组名>\`
- **还原**：下拉选已备份的分组 → 点「开始还原」→ 先弹预览，确认后才真正注册

还原预览会列出每个任务的账户改写情况和程序路径，写入前就能发现问题。

### 程序目录（左右双栏）

程序目录支持**多个源目录**，配置在 `core/programbackup.go` 的 `programSources`：

| Leaf | 源目录 | 内容 |
|---|---|---|
| `application` | `D:\application` | 各种工具与 SDK（约 15.9 GB） |
| `app_mgr` | `D:\app_mgr` | 自建小工具 + 安装包存档（约 5.9 GB） |

每个源目录**各打一个独立的 tar**，不合并：

```
<exe-dir>\backup\
├── application\application_20261004_143000.tar   ← D:\application 的内容
└── app_mgr\app_mgr_20261004_143000.tar           ← D:\app_mgr 的内容
```

归档里存的是**源目录的内容**（不是含源目录名的那一层），所以还原时
「解压到哪个目录」由目标根目录 + 归档所属的 Leaf 拼出来，与源目录在哪个盘无关。

- **左栏**
  - **详情（信息卡片）**：逐行列出各源目录（不存在的标红「不存在」）、备份根、归档命名规则
  - **打包**：点「开始打包」→ 先检测各源目录下运行中的进程（会弹窗确认）
    → 逐个用 `tar.exe` 无压缩打包，打包结果按目录分行显示
- **右栏**
  - **当前备份**：按源目录分组列出全部归档，**单选**其中一个用于还原
  - **还原**：**先选目标盘符** → 点「开始还原」→ 弹预览（覆盖 / 新建清单）→ 确认后才解压

#### 进程检测会排除 pc-migrate 自身

生产部署后 exe 就在 `D:\app_mgr\my\pc-migrate.exe`，而 `D:\app_mgr` 是备份源目录之一。
若不排除，点一次「关闭进程并备份」会**先把正在执行备份的 pc-migrate 自己杀掉**。
`core/programbackup.go` 的 `procWhereClausePS` 用两道保险排除自身：
按 PID（`os.Getpid()`）与按 exe 绝对路径（`os.Executable()`）。

#### 还原目标盘符（跨机必需）

源目录假定在 `D:\application` 与 `D:\app_mgr`。新机器上可能根本没有 D 盘，所以还原前必须选落点。

**只允许还原到「本地固定盘」，且不含 C 盘。** 明确排除：

| 不可选 | 原因 |
|---|---|
| **C 盘** | 系统盘，不把程序目录塞进系统盘 |
| **U 盘 / 移动硬盘**（可移动） | 盘符随时会消失，程序装上去等于没装 |
| 网络映射盘 | 断网即失效 |
| 光驱 / 内存盘 | 非常规存储 |

容量大也不例外 —— 一块 4TB 的移动硬盘照样不可选。

界面元素：

| 元素 | 说明 |
|---|---|
| 盘符列表 | 只列本地固定盘（`Win32_LogicalDisk.DriveType=3`），显示卷标、类型、可用容量 |
| 源盘标记 | 任一源目录所在盘在线时标「源盘」并默认选中 |
| 推荐标记 | 源盘不在线时，推荐「已有同名落点目录」的固定盘，否则任意有足够空间的固定盘 |
| 空间提示 | 剩余空间 < 归档大小 + 1GB 时整行标红并说明 |
| 已存在标记 | 该盘下已存在某个源目录的落点时，标「已有 application」/「已有 app_mgr」 |
| 目标根目录 | 自动填成 `<盘符>\`（**不含**末段目录名），可手改；下面实时显示选中归档的实际落点 |

盘符选择只决定**目标根目录**，各归档的末段目录名由它自己所属的 Leaf 决定，
所以一次还原只影响一个目录，还原 `application` 失败不影响 `app_mgr`。

两处都做校验：前端用 `ValidateProgramTarget` 做实时提示，后端在
`PreviewProgramRestore` / `RestorePrograms` 里**再校验一次**——
即使有人手输路径或直接调接口，也不会落到 C 盘或移动盘。

选中的盘符不在任何源目录所在盘上时，预览弹窗会提示：
还原系统配置时，环境变量里的路径兜底只会改写到 `D:` 盘，不会改写到所选的其它盘。

后端对应 `ListProgramDrives(archSize)` / `DefaultProgramRestoreDir()` / `ValidateProgramTarget(baseDir)`，
`PreviewProgramRestore` / `RestorePrograms` 都接受 `targetDir`（只传 `"D:"` 也会自动补成 `D:\`）。

### 系统配置（左右双栏）

- **左栏**
  - **详情（信息卡片）**：HKCU / HKLM 注册表位置、Hosts 路径、备份根
  - **导出**：导出用户/系统环境变量与 Hosts 到 `backup\system\`（HKLM 与 Hosts 需管理员）
- **右栏**
  - **还原**：点「开始还原」→ 弹预览（含**环境变量路径改写清单**）→ 确认后才导入

### 主目录配置（左右双栏）

- **左栏**
  - **详情（信息卡片）**：当前用户名、主目录绝对路径、对应备份根目录
  - **备份**：点「开始备份」→ 扫描顶层点开头文件 + 整个 `.ssh` 目录 → 导出到
    `D:\backup\home_<用户>\`
- **右栏**
  - **还原**：下拉选已备份快照 → 点「开始还原」→ 弹预览列出每个文件的目标位置与「覆盖 / 新建」
    标记 → 确认后才真正写入

不备份 `.vscode`、`.git`、`.npm` 等大型 IDE/缓存目录（仅顶层点开头文件，不递归子目录）。
`.ssh` 例外，按目录结构完整备份（含子目录如 `ssh/control/`）。

还原策略：
- 已存在的备份文件 → 覆盖
- 不存在的备份文件 → 新建
- **不删除**目标位置独有的文件（保留新机器的 `known_hosts` 等）
- `.ssh` 内文件尽量保留原始权限位（私有密钥通常是 600）

不需要管理员权限。

## 本机实测（my_task 分组，5 个任务，全部成功）

| 任务名 | 账户类型 | 程序路径 |
|---|---|---|
| github最新版本软件下载 | 本机用户 | `E:\application\w_cmd\gh-latest\gh-latest.exe` |
| git同步 | 本机用户，**存了密码** | `E:\application\我的工具箱\git_sync.exe --sync` |
| windows_exporter | SYSTEM (S-1-5-18) | `E:\application\windows_exporter\...exe` |
| wsl_keep_live | 本机用户，登录触发 | `E:\application\我的工具箱\WSL服务助手.exe systemd` |
| 更新员工数据 | 本机用户 | `D:\myData\badger\ddmc\update_data.bat` |

备份产物 `<exe-dir>\backup\my_task\`：

```
github最新版本软件下载.xml      ← 每个任务一个完整定义
git同步.xml
windows_exporter.xml
wsl_keep_live.xml
更新员工数据.xml
_list.csv                      ← 任务清单
_meta.txt                      ← 备份时间/来源/还原命令
```

## 跨机器迁移的三个坑（程序已处理或已提示）

### 1. XML 里写死了源机器的 SID — 已自动改写

`<UserId>S-1-5-21-3721376735-...-1001</UserId>` 在新机器上无效，直接导入会报
「用户名或密码不正确」。

`core/identity.go` 的 `RewriteSID` 在还原时自动处理：

| 原值 | 处理 |
|---|---|
| `S-1-5-18` / `19` / `20` | 保留（系统内置账户，跨机通用） |
| `S-1-5-21-*` | 替换为当前登录用户 |
| 其它（域账户等） | 保留并提示 |

### 2. 程序绝对路径 — 已按盘符规则自动兜底

```
E:\legacy\tool\run.exe
D:\application\w_cmd\make.bat
```

跨机器最常见的情况是：源机器的程序装在非 C/D 盘，新机器上压根没有那个盘符（或装在别处）。
任务照样能注册成功，但到点就是跑不起来。

规则很简单（`core/pathfix.go`）：

| 命令所在盘 | 处理 |
|---|---|
| C 盘 / D 盘 | **不处理**（系统盘与默认数据盘，跨机一般一致） |
| 其它盘（典型 E:） | 原路径存在 → 原样保留 |
| | 原路径不存在 → 查 **D 盘相同路径**：存在就改成 D 盘，不存在就报错提示 |

不做全盘搜索 —— 同名不同版本的程序匹配错了比不匹配更糟。
找不到时只在预览与结果里列出，交人工判断。

预览弹窗里：路径存在显示灰色，已改写显示橙色（`原路径 → 新路径`），
彻底找不到显示红色。备份时若发现命令在本机就不存在，也会在结果区提示。

**同一套规则也作用于系统配置里的环境变量**（见下方第 4 条）。

### 3. 环境变量里的程序路径 — 还原时自动兜底

环境变量里有大量指向程序目录的绝对路径，换机后若盘符不同会全部失效：

```
MAVEN_HOME  = D:\application\apache-maven-3.9.14
CARGO_HOME  = D:\application\rust\cargo
Path        = C:\Windows;D:\application\java\jdk-21.0.12.1\bin;...
```

还原系统配置时，程序会逐条检查 `.reg` 里的绝对路径，规则与计划任务完全一致：

| 情况 | 处理 |
|---|---|
| 路径在本机存在 | 原样保留 |
| 路径不存在，**D 盘同路径存在** | 改写为 D 盘路径 |
| 路径不存在，D 盘也没有 | 标记为「失效」，在预览与结果里红色列出，交人工处理 |

细节：

- 覆盖两类值：**单路径变量**（`GOROOT`）与 **分号分隔的列表**（`Path`、`PSModulePath`），
  列表逐段判断，空段原样保留
- 非路径的分号值（如 `PATHEXT=".COM;.EXE;..."`）与 `12:30` 这类冒号字符串不会被误判
- 改写结果写在**临时 .reg** 里导入，**备份原件保持不变**（备份是可复用的基线）
- C 盘 / D 盘路径不参与改写，与计划任务口径一致

预览弹窗会分别列出「已改写」与「仍失效」两张清单；还原结果里同样会回报。

### 4. 存储密码不导出 — 需手动补

`<LogonType>Password</LogonType>` 的任务（本例 `git同步`），凭据存在系统里不跟着 XML 走。
还原后任务存在但无法运行，程序会在预览弹窗里用黄色警告列出这些任务。

补密码：任务计划程序 GUI → 该任务 → 属性 → 常规 → 勾选「不管用户是否登录都要运行」→ 输入密码。

## 技术要点

### 为什么不用 schtasks 查询任务列表

任务列表通过 **Go 直接读注册表** 获取，不依赖任何外部命令：

```
HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Schedule\TaskCache\Tree\<分组>\<任务>\Id = {GUID}
```

优点：免管理员、无进程创建开销、不受命令可用性影响。

### 为什么导出 XML 要走 PowerShell

计划任务的 **XML 正文不存放在注册表**（TaskCache 里只有压缩二进制），
只能通过 COM 或 `Export-ScheduledTask` 取得。程序调用 PowerShell 完成这一步。

### schtasks /xml 的编码要求

`schtasks /create /xml` 只接受 **UTF-16** 文件，喂 UTF-8 会报「无法加载 XML」或中文乱码。
`core/identity.go` 的 `writeUTF16File` 负责转换（UTF-16LE + BOM，声明同步改为 UTF-16）。

### 编码踩坑记录（2026-09-18 实测，重要）

**现象**：导出 5 个任务，导入回来只剩 4 个，且中文全是乱码。

**根因**：三处编码不一致。

| 环节 | 实际值 |
|---|---|
| PowerShell 管道输出 | **GBK**（本地代码页 936） |
| Go 写入文件的字节 | GBK（原样透传） |
| XML 声明 `encoding=` | **UTF-16** |
| BOM | 无 |

于是 schtasks 按声明的 UTF-16 去解析 GBK 字节 → 乱码 + 注册失败。
唯一全 ASCII 的 `windows_exporter` 侥幸不受影响 —— 这也解释了为什么只坏一部分。

**修复**：

1. **导出改为让 PowerShell 自己写文件**（`Export-ScheduledTask | Out-File -Encoding utf8`），
   编码完全由 PowerShell 控制，不经过管道，从根上杜绝 GBK 污染。
2. **读回时做编码规范化**（`core/identity.go` 的 `ReadXML`）：
   自动识别 UTF-16LE BOM / UTF-8 BOM / 合法 UTF-8 / GBK，统一转 UTF-8，
   并把 XML 声明改成 `encoding="UTF-8"`，保证声明与字节一致。
   **顺带兼容了之前产生的乱码旧备份**，无需重新导出。
3. **还原的两条通道都必须用 UTF-16 声明**：
   - `schtasks /xml` → UTF-16LE + BOM 文件
   - `Register-ScheduledTask -Xml` → 必须用 `-Encoding Unicode` 读 UTF-16 文件，
     否则 COM 报「无法切换编码」（Task Scheduler COM 硬性要求 UTF-16）

**验证结果**：备份 5/5、还原 5/5，中文路径（如 `E:\application\我的工具箱\...`）完全正确。

### Wails 绑定

前端通过 v3 生成的 `frontend/bindings/pc-migrate/app.js` 调用（由
`wails3 generate bindings` 产出，**勿手改**），绑定目录已 gitignore。
**每次增删 Go 侧的导出方法后，构建时会自动重新生成绑定**，
也可手动执行 `wails3 task common:generate:bindings`。

绑定方法名与 Go 方法名一致（`GetGroups`、`Backup` …），调用返回 Promise。

## 目录结构

```
pc-migrate/
├── main.go                 # Wails v3 入口（application.New + 单实例）+ 暴露给前端的方法
├── core/
│   ├── registry.go         # 注册表读取、数据结构定义
│   ├── exec.go             # PowerShell / schtasks 调用、管理员检测
│   ├── backup.go           # 计划任务：备份 / 还原 / 预览 / 列备份
│   ├── identity.go         # SID 改写、UTF-16 编码
│   ├── pathfix.go          # 程序路径跨盘符兜底（计划任务与环境变量共用）
│   ├── programbackup.go    # 程序目录 tar 打包 / 还原 / 盘符枚举
│   ├── systembackup.go     # 系统配置：环境变量 + Hosts 导出 / 还原 / 路径兜底
│   ├── homebackup.go       # 主目录配置：备份 / 还原 / 预览 / 列备份
│   └── ...                 # 各功能模块
├── frontend/
│   ├── src/
│   │   ├── App.vue         # 主界面（含四个 Tab）
│   │   └── main.js
│   ├── bindings/           # wails3 generate bindings 产物（gitignore，勿手改）
│   └── dist/               # 构建产物（被 embed）
├── build/
│   ├── config.yml          # 产品信息（公司/产品名/版本/标识）
│   ├── Taskfile.yml        # 通用构建任务（前端 / 绑定 / 开发服务器）
│   ├── windows/            # Windows 打包任务 + icon.ico + info.json + manifest
│   └── appicon.png         # 图标源文件
├── Taskfile.yml            # 根任务：build / build:nofrontend / run / dev
├── scripts/
│   └── build-local.ps1     # 打包脚本：构建 + 部署到 D:\app_mgr\my
└── build.bat               # 旧的分发脚本：输出到 E:\share
```

## 后端方法

### 计划任务

| 方法 | 说明 |
|---|---|
| `GetGroups()` | 列出机器上所有任务分组及任务数 |
| `Backup(group)` | 备份分组到 `<exe-dir>\backup\<分组>` |
| `ListBackups()` | 列出 `<exe-dir>\backup` 下已有备份 |
| `PreviewRestore(group, dir)` | 预览还原改写，不实际注册 |
| `Restore(group, dir)` | 执行还原（需管理员） |
| `IsAdmin()` | 是否管理员权限 |
| `GetBackupDir()` | 返回固定备份根目录 |

### 系统配置

| 方法 | 说明 |
|---|---|
| `BackupSystem()` | 导出环境变量 + Hosts 到 `<exe-dir>\backup\system\` |
| `ListSystemBackups()` | 列出 system 备份（扁平结构，始终 0 或 1 份） |
| `PreviewSystemRestore(dir)` | 预览还原项，含环境变量路径改写 / 失效清单 |
| `RestoreSystem(dir)` | 还原（HKLM / Hosts 需管理员；导入前自动做路径兜底） |

### 程序目录

| 方法 | 说明 |
|---|---|
| `BackupPrograms()` | 打包 `D:\application` 为 `.tar` |
| `ListProgramBackups()` | 列出 `application/` 下所有 `.tar` |
| `ListProgramDrives(archSize)` | 枚举可选盘（**本地固定盘且非 C 盘**）+ 建议落点 |
| `DefaultProgramRestoreDir()` | 默认落点：源盘在线用源盘，否则推荐的固定盘 |
| `ValidateProgramTarget(dir)` | 校验目标目录（拒 C 盘 / 移动盘 / 不存在的盘） |
| `PreviewProgramRestore(arch, targetDir)` | 预览覆盖 / 新建清单 |
| `RestorePrograms(arch, targetDir)` | 解压到 targetDir（为空用默认落点） |
| `ListRunningAppProcesses()` | 列出 `D:\application` 下运行中的进程 |
| `KillAppProcesses()` | 杀这些进程，返回剩余 |

### 主目录配置

| 方法 | 说明 |
|---|---|
| `GetCurrentHome()` | 返回当前用户名 + 主目录绝对路径 |
| `BackupHome()` | 备份主目录顶层点开头文件 + `.ssh` 到 `<exe-dir>\backup\home_<用户>\` |
| `ListHomeBackups()` | 列出 `<exe-dir>\backup\home_*` 下已有备份 |
| `PreviewHomeRestore(dir)` | 预览还原时的覆盖 / 新建清单 |
| `RestoreHome(dir)` | 还原（不需管理员） |

### 主目录备份产物结构

**与源主目录结构同构**——点开头元素按原名直接平铺在备份根下，没有中转子目录：

```
<exe-dir>\backup\home_<用户>\
├── .gitconfig                  ← 顶层点开头文件
├── .gitignore
├── .ssh\                       ← .ssh 完整副本（含子目录）
│   ├── id_rsa
│   ├── id_rsa.pub
│   └── ...
├── .m2\                        ← Maven 全局配置
│   ├── settings.xml
│   └── toolchains.xml
├── .gradle\                    ← Gradle 全局配置
│   ├── gradle.properties
│   └── init.d\
│       └── my.gradle
├── _list.csv                   ← 文件清单（Group, RelativePath, SizeBytes）
└── _meta.txt                   ← 备份时间、源主目录、说明
```

还原策略天然简单：备份内每个文件 `dst = <home> + 该文件相对备份根的 slashed 路径`，
无需"路径映射"逻辑。备份内相对路径就是它在主目录下的对应位置。
