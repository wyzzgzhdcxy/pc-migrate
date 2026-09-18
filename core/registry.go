package core

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// ==================== 常量 ====================

// devExecutableHint Wails dev 模式下编译出的 exe 落在临时目录（%TEMP%\go-build*），
// 用此特征区分开发模式与生产模式：开发时强制使用 D:\backup，
// 避免污染仓库；生产时使用 exe 所在目录的 backup/。
const devExecutableHint = "go-build"

// BackupRoot 备份根目录：运行时由 init() 计算。
//
//   - 生产模式（exe 路径不含 go-build） → exe 所在目录 + "\backup"
//   - 开发模式（Wails dev，exe 在 %TEMP%\go-build*） → 兜底 D:\backup
//
// 启动时若目录不存在会自动创建。
var BackupRoot string

func init() {
	BackupRoot = resolveBackupRoot()
	_ = os.MkdirAll(BackupRoot, 0o755)
}

func resolveBackupRoot() string {
	exe, err := os.Executable()
	if err == nil && !strings.Contains(strings.ToLower(exe), devExecutableHint) {
		return filepath.Join(filepath.Dir(exe), "backup")
	}
	return `D:\backup`
}

const treeBase = `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Schedule\TaskCache\Tree`
const treeBaseSlash = treeBase + `\`
const tasksBase = `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Schedule\TaskCache\Tasks\`

// ==================== 数据结构 ====================

// GroupInfo 任务分组信息
type GroupInfo struct {
	Name      string `json:"name"`      // 分组名，如 my_task
	TaskCount int    `json:"taskCount"` // 分组下任务数
}

// TaskEntry 单个任务
type TaskEntry struct {
	Name string `json:"name"`
	GUID string `json:"guid"`
}

// BackupResult 备份结果
type BackupResult struct {
	OK        bool     `json:"ok"`
	Message   string   `json:"message"`
	Group     string   `json:"group"`
	OutDir    string   `json:"outDir"`
	Succeeded int      `json:"succeeded"`
	Total     int      `json:"total"`
	Files     []string `json:"files"`
	Errors    []string `json:"errors"`
	PathLost  []string `json:"pathLost"` // 备份时就已失效的程序路径（只提示，不改写）
}

// RestoreResult 还原结果
type RestoreResult struct {
	OK        bool     `json:"ok"`
	Message   string   `json:"message"`
	Group     string   `json:"group"`
	SourceDir string   `json:"sourceDir"`
	Succeeded int      `json:"succeeded"`
	Total     int      `json:"total"`
	NeedPwd   []string `json:"needPwd"` // 需要补密码的任务
	Errors    []string `json:"errors"`
	PathFixed []string `json:"pathFixed"` // 已跨盘符改写的可执行路径
	PathLost  []string `json:"pathLost"`  // 存在但本机找不到替代品的路径
}

// BackupInfo 已有备份信息
type BackupInfo struct {
	Group     string `json:"group"`
	Dir       string `json:"dir"`
	XmlCount  int    `json:"xmlCount"`
	ModTime   string `json:"modTime"`
	CanResume bool   `json:"canResume"`
}

// PreviewItem 还原预览项
type PreviewItem struct {
	TaskName  string    `json:"taskName"`
	TaskPath  string    `json:"taskPath"`
	Notes     []string  `json:"notes"`
	NeedPwd   bool      `json:"needPwd"`
	Command   string    `json:"command"`   // 可执行程序路径（原始值）
	CmdFix    string    `json:"cmdFix"`    // 改写后的程序路径，空表示未改写
	CmdExists bool      `json:"cmdExists"` // 原始路径在本机是否存在
	CmdNote   string    `json:"cmdNote"`   // 路径检查结论
	Paths     []PathFix `json:"paths"`     // Command / WorkingDirectory 的检查明细
}

// ==================== 主目录（dotfiles + .ssh）相关类型 ====================

// HomeBackupResult 主目录备份结果。
//   - Dotfiles: 顶层点开头文件清单（仅文件名，如 ".gitconfig"）
//   - SSHFiles: .ssh 目录下文件清单（相对 .ssh 根，如 "id_rsa"）
//   - MavenFiles: .m2 全局配置（settings.xml、toolchains.xml 等，相对备份内 maven/）
//   - GradleFiles: .gradle 全局配置（gradle.properties、init.gradle*、init.d/* 等）
type HomeBackupResult struct {
	OK              bool     `json:"ok"`
	Message         string   `json:"message"`
	OutDir          string   `json:"outDir"`   // 备份根目录 D:\backup\home_<user>
	HomePath        string   `json:"homePath"` // 当前用户主目录
	Username        string   `json:"username"`
	Succeeded       int      `json:"succeeded"` // 成功复制的文件数
	Total           int      `json:"total"`     // 参与备份的文件数
	Dotfiles        []string `json:"dotfiles"`
	SSHFiles        []string `json:"sshFiles"`
	SSHFileCount    int      `json:"sshFileCount"`
	MavenFiles      []string `json:"mavenFiles"`      // 相对备份内 maven/，如 "settings.xml"
	GradleFiles     []string `json:"gradleFiles"`     // 相对备份内 gradle/，如 "gradle.properties"
	MavenFileCount  int      `json:"mavenFileCount"`  // 同 len(MavenFiles)
	GradleFileCount int      `json:"gradleFileCount"` // 同 len(GradleFiles)
	TotalBytes      int64    `json:"totalBytes"`
	Errors          []string `json:"errors"`
	Skipped         []string `json:"skipped"` // 跳过的文件及原因
}

// HomeRestoreResult 主目录还原结果。
//   - 不删除目标位置独有的文件（保留新机器的 known_hosts 等）。
//   - 已存在的备份文件按"覆盖"处理，不存在的按"新建"。
type HomeRestoreResult struct {
	OK          bool     `json:"ok"`
	Message     string   `json:"message"`
	SourceDir   string   `json:"sourceDir"`
	HomePath    string   `json:"homePath"`
	Username    string   `json:"username"`
	Succeeded   int      `json:"succeeded"`
	Total       int      `json:"total"`
	Overwritten []string `json:"overwritten"` // 已覆盖（目标已存在）
	Created     []string `json:"created"`     // 新建（目标原本没有）
	Errors      []string `json:"errors"`
}

// HomeBackupInfo 已备份的主目录快照。
type HomeBackupInfo struct {
	Username        string `json:"username"`
	Dir             string `json:"dir"`
	ModTime         string `json:"modTime"`
	DotfileCount    int    `json:"dotfileCount"`
	SSHFileCount    int    `json:"sshFileCount"`
	MavenFileCount  int    `json:"mavenFileCount"`
	GradleFileCount int    `json:"gradleFileCount"`
	TotalBytes      int64  `json:"totalBytes"`
	HomePathHint    string `json:"homePathHint"`
}

// HomePreviewItem 单个文件的还原预览。
type HomePreviewItem struct {
	Group        string `json:"group"`        // "dotfiles" 或 "ssh"
	RelativePath string `json:"relativePath"` // 备份内相对路径（点开头文件保留前导 .）
	Size         int64  `json:"size"`
	TargetPath   string `json:"targetPath"`   // 还原到的绝对路径
	TargetExists bool   `json:"targetExists"`
	Action       string `json:"action"` // "覆盖" / "新建"
}

// HomePreviewResult 还原预览汇总。
type HomePreviewResult struct {
	HomePath    string            `json:"homePath"`
	Username    string            `json:"username"`
	SourceDir   string            `json:"sourceDir"`
	Items       []HomePreviewItem `json:"items"`
	OverwriteN  int               `json:"overwriteN"`
	CreateN     int               `json:"createN"`
	TotalBytes  int64             `json:"totalBytes"`
}

// ==================== 分组与任务读取（注册表，免管理员） ====================

// ListGroups 列出根下所有分组（只包含有子任务的分组）。
func ListGroups() []GroupInfo {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, treeBase, registry.READ)
	if err != nil {
		return nil
	}
	defer k.Close()

	names, err := k.ReadSubKeyNames(-1)
	if err != nil {
		return nil
	}

	var out []GroupInfo
	for _, name := range names {
		// 跳过单个任务（非分组）：看它有没有子键
		sk, err := registry.OpenKey(registry.LOCAL_MACHINE, treeBaseSlash+name, registry.READ)
		if err != nil {
			continue
		}
		subs, _ := sk.ReadSubKeyNames(-1)
		sk.Close()

		if len(subs) == 0 {
			continue // 这是单个任务，不是分组
		}
		out = append(out, GroupInfo{Name: name, TaskCount: len(subs)})
	}
	return out
}

// ListTasks 列出某分组下所有任务。
func ListTasks(group string) ([]TaskEntry, error) {
	path := treeBaseSlash + strings.Trim(group, `\`)
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.READ)
	if err != nil {
		return nil, fmt.Errorf("分组 %q 不存在: %w", group, err)
	}
	defer k.Close()

	subs, err := k.ReadSubKeyNames(-1)
	if err != nil {
		return nil, err
	}

	var out []TaskEntry
	for _, name := range subs {
		sk, err := registry.OpenKey(registry.LOCAL_MACHINE, path+`\`+name, registry.READ)
		if err != nil {
			continue
		}
		id := ""
		if v, _, err := sk.GetStringValue("Id"); err == nil {
			id = v
		}
		sk.Close()
		out = append(out, TaskEntry{Name: name, GUID: id})
	}
	return out, nil
}

// ==================== XML 解析工具 ====================

var (
	reURI      = regexp.MustCompile(`<URI>([^<]*)</URI>`)
	reCommand  = regexp.MustCompile(`<Command>([^<]*)</Command>`)
	reSafeName = regexp.MustCompile(`[\\/:*?"<>|]`)
)

// taskPathFromXML 从 XML 里取任务完整路径。
func taskPathFromXML(xml string) string {
	if m := reURI.FindStringSubmatch(xml); len(m) > 1 {
		return m[1]
	}
	return ""
}

// commandFromXML 取可执行程序路径。
func commandFromXML(xml string) string {
	if m := reCommand.FindStringSubmatch(xml); len(m) > 1 {
		return strings.Trim(m[1], `"`)
	}
	return ""
}

// safeFileName 把任务名转成安全文件名。
func safeFileName(s string) string {
	return reSafeName.ReplaceAllString(s, "_")
}

// countXML 统计目录下 XML 数量。
func countXML(dir string) int {
	files, _ := filepath.Glob(filepath.Join(dir, "*.xml"))
	return len(files)
}

// exists 判断路径是否存在
func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
