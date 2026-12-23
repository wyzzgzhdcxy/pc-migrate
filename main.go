package main

import (
	"context"
	"embed"
	"log"

	"pc-migrate/core"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

const (
	// singleInstanceID 单实例锁标识。Windows 下会映射成命名互斥体
	// （Local\wails-app-<ID>-sim），同一台机器只允许一个实例在跑。
	singleInstanceID = "com.wangchaojun.pc-migrate"

	// secondInstanceEvent 第二个实例启动时，由首个实例转发给前端的事件名。
	secondInstanceEvent = "app:second-instance"
)

func main() {
	// mainWindow 需要在单实例回调里被引用，因此先声明再赋值。
	var mainWindow *application.WebviewWindow

	// 共用 WebView2 用户数据目录（UDF）：和自研的其它 Wails 程序指向同一个
	// 目录，各程序共用同一个浏览器进程，登录态也能互通。
	udfPath, udfErr := EnsureSharedUserDataDir()
	if udfErr != nil {
		log.Printf("[ERROR] %v", udfErr)
	}

	app := application.New(application.Options{
		Name:        "一键换机工具",
		Description: "Windows 计划任务与主目录配置备份/还原工具",
		Services: []application.Service{
			application.NewService(NewApp()),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Windows: application.WindowsOptions{
			// 共用 UDF：%APPDATA%\MySuiteSharedWebView
			WebviewUserDataPath: udfPath,
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: singleInstanceID,
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				log.Printf("[single-instance] 检测到第二个实例启动: args=%v", data.Args)
				if mainWindow == nil {
					return
				}
				// 把已运行的窗口拉到前台，而不是再开一个窗口。
				mainWindow.Restore()
				mainWindow.Focus()
				mainWindow.EmitEvent(secondInstanceEvent, data.Args)
			},
		},
	})

	mainWindow = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "一键换机工具",
		Width:            1100,
		Height:           740,
		MinWidth:         760,
		MinHeight:        520,
		BackgroundColour: application.NewRGB(245, 247, 250),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

type App struct {
	ctx context.Context
}

func NewApp() *App {
	return &App{}
}

// ServiceStartup 是 Wails v3 的服务启动钩子，不会被暴露给前端。
func (a *App) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	a.ctx = ctx
	return nil
}

// ==================== 暴露给前端的方法 ====================

// GetGroups 返回当前机器上所有任务分组（含任务数），供界面下拉选择。
func (a *App) GetGroups() []core.GroupInfo {
	return core.ListGroups()
}

// Backup 备份指定分组到固定目录 <磁盘根>\backup\<分组名>\
// 返回结果摘要。
func (a *App) Backup(group string) core.BackupResult {
	return core.DoBackup(group)
}

// Restore 从备份目录还原指定分组。
// sourceDir 为空则用默认 <磁盘根>\backup\<分组名>。
func (a *App) Restore(group, sourceDir string) core.RestoreResult {
	return core.DoRestore(group, sourceDir)
}

// GetBackupDir 返回固定备份根目录。
func (a *App) GetBackupDir() string {
	return core.BackupRoot
}

// ListBackups 列出 <磁盘根>\backup 下已有的备份分组。
func (a *App) ListBackups() []core.BackupInfo {
	return core.ListBackups()
}

// IsAdmin 返回当前是否以管理员权限运行（还原功能需要）。
func (a *App) IsAdmin() bool {
	return core.IsAdmin()
}

// PreviewRestore 预览还原时的 SID / 路径改写情况，不实际注册。
func (a *App) PreviewRestore(group, sourceDir string) []core.PreviewItem {
	return core.PreviewRestore(group, sourceDir)
}

// ==================== 主目录（dotfiles + .ssh）相关方法 ====================

// GetCurrentHome 返回当前用户主目录信息（结构体形式便于 Wails 序列化）。
func (a *App) GetCurrentHome() core.HomeInfo {
	return core.GetCurrentHome()
}

// BackupHome 备份当前用户主目录的顶层点开头文件 + .ssh 整个目录。
func (a *App) BackupHome() core.HomeBackupResult {
	return core.BackupHome()
}

// RestoreHome 从备份目录还原到当前用户主目录。
// sourceDir 为空则用默认 <磁盘根>\backup\home_<用户名>。
func (a *App) RestoreHome(sourceDir string) core.HomeRestoreResult {
	return core.RestoreHome(sourceDir)
}

// PreviewHomeRestore 预览还原时将要覆盖 / 新建的文件清单，不实际写入。
func (a *App) PreviewHomeRestore(sourceDir string) core.HomePreviewResult {
	return core.PreviewHomeRestore(sourceDir)
}

// ListHomeBackups 列出 <磁盘根>\backup\home_* 下已有的备份。
func (a *App) ListHomeBackups() []core.HomeBackupInfo {
	return core.ListHomeBackups()
}

// ==================== 程序目录 tar 备份相关方法 ====================

// BackupPrograms 用 tar 命令把每个程序源目录各打一个包，
// 产物落在 exe 所在目录 backup\<Leaf>\ 下。
func (a *App) BackupPrograms() core.ProgramBackupResult {
	return core.BackupPrograms()
}

// ListProgramSources 列出参与备份的程序源目录及本机存在性（供前端渲染详情卡片）。
func (a *App) ListProgramSources() []core.ProgramSourceInfo {
	return core.ListProgramSources()
}

// ListProgramBackups 列出所有源目录备份子目录下的 .tar 快照（按源目录分组）。
func (a *App) ListProgramBackups() []core.ProgramBackupInfo {
	return core.ListProgramBackups()
}

// ListProgramDrives 列出可作为还原目标的盘符（本地固定盘且非 C 盘），
// 并给出建议落点。U 盘 / 移动硬盘 / 网络盘 / 光驱 / 内存盘 / C 盘都不会出现。
// archSize 传归档大小（字节），用于判断目标盘剩余空间是否够；0 表示不判断。
func (a *App) ListProgramDrives(archSize int64) []core.DriveInfo {
	return core.ListProgramDrives(archSize)
}

// DefaultProgramRestoreDir 返回程序目录还原的默认**根目录**（通常是源目录所在盘根）。
func (a *App) DefaultProgramRestoreDir() string {
	return core.DefaultProgramRestoreDir()
}

// ValidateProgramTarget 校验还原目标**根目录**是否允许（本地固定盘且非 C 盘）。
// 返回 (是否允许, 拒绝原因)；允许时原因为空串。
func (a *App) ValidateProgramTarget(target string) core.TargetCheck {
	ok, reason := core.ValidateProgramTarget(target)
	return core.TargetCheck{OK: ok, Reason: reason}
}

// PreviewProgramRestore 预览 tar 还原时的覆盖 / 新建情况。
// targetDir 是目标根目录：为空时用默认落点；只给盘符（"D:"）时自动补成 "D:\"。
// 归档实际解压到 <targetDir>\<归档所属 Leaf>。
func (a *App) PreviewProgramRestore(archivePath, targetDir string) core.ProgramPreviewResult {
	return core.PreviewProgramRestore(archivePath, targetDir)
}

// RestorePrograms 把 .tar 解压到 <targetDir>\<归档所属 Leaf>（targetDir 为空则用默认根目录）。
func (a *App) RestorePrograms(archivePath, targetDir string) core.ProgramRestoreResult {
	return core.RestorePrograms(archivePath, targetDir)
}

// ListRunningAppProcesses 列出所有程序源目录下正在运行的进程（不含本程序自身）。
func (a *App) ListRunningAppProcesses() core.AppProcessesResult {
	return core.ListRunningAppProcesses()
}

// KillAppProcesses 杀掉程序源目录下所有能杀的进程（不含本程序自身），返回剩余。
func (a *App) KillAppProcesses() core.AppProcessesResult {
	return core.KillAppProcesses()
}

// ==================== 系统配置（环境变量 + Hosts）相关方法 ====================

// BackupSystem 导出用户/系统环境变量与 Hosts 文件到时间戳目录。
func (a *App) BackupSystem() core.SystemBackupResult {
	return core.BackupSystem()
}

// ListSystemBackups 列出 system/<时间戳>/ 下所有快照。
func (a *App) ListSystemBackups() []core.SystemBackupInfo {
	return core.ListSystemBackups()
}

// PreviewSystemRestore 预览还原将改动的项。
func (a *App) PreviewSystemRestore(archiveDir string) core.SystemPreviewResult {
	return core.PreviewSystemRestore(archiveDir)
}

// RestoreSystem 还原环境变量与 Hosts 到系统（HKLM/Hosts 需管理员）。
func (a *App) RestoreSystem(archiveDir string) core.SystemRestoreResult {
	return core.RestoreSystem(archiveDir)
}
