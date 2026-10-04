package core

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// ==================== 程序目录快速备份（tar） ====================
//
// 用户指定的程序目录用 tar 命令打包备份（无压缩，追求速度）：
//
//	源目录：   D:\application
//	备份目录： <exe-dir>\backup\application\
//	归档文件： <备份目录>\application_<时间戳>.tar
//
// Windows 10 1803+ 自带 tar.exe（libarchive 的 bsdtar）位于
// C:\Windows\System32\tar.exe，无需额外安装。

const (
	programsSubdirName = "application"
	defaultProgramsSrc  = `D:\application`

	// programsDirLeaf application 这一层的目录名（盘符之外的部分）。
	// 源目录 D:\application → 盘符无关的末段 "application"。
	programsDirLeaf = "application"
)

// programsBackupDir 返回 application 备份目录路径。
func programsBackupDir() string {
	return filepath.Join(BackupRoot, programsSubdirName)
}

// ==================== 还原目标盘符 ====================
//
// 可选盘限制：只允许「本地固定盘」（Win32_LogicalDisk DriveType=3）。
// 明确排除：
//   - C 盘：系统盘，不把程序目录塞进系统盘（也避免污染系统盘符空间）
//   - 可移动盘 / U 盘 / 移动硬盘（DriveType=2）：拔掉就没了，换机工具不该往那装
//   - 网络映射盘（4）、光驱（5）、内存盘（6）
//
// 这些盘不是"不存在"，而是**不提供选择**。列表里完全不出现，避免误选。

var (
	reDriveLetter = regexp.MustCompile(`^([A-Za-z]):[\\/]?(.*)$`)
	reEscapeTail  = regexp.MustCompile(`^__[^_]*_`)
)

// 盘类型（与 Win32_LogicalDisk.DriveType 的映射结果一致）
const (
	driveTypeFixed     = "固定"
	driveTypeRemovable = "可移动"
	driveTypeNetwork   = "网络"
	driveTypeCDROM     = "光驱"
	driveTypeRAM       = "内存盘"
)

// DriveInfo 一个可选盘符（供还原时选择解压目标）。
type DriveInfo struct {
	Letter     string `json:"letter"`     // 盘符，如 "E:"
	Root       string `json:"root"`       // 根路径，如 "E:\"
	Label      string `json:"label"`      // 卷标，空则显示为「本地磁盘」
	DriveType  string `json:"driveType"`  // 固定 / 可移动 / 网络 / 光驱 / 内存盘
	TotalBytes int64  `json:"totalBytes"` // 总容量
	FreeBytes  int64  `json:"freeBytes"`  // 剩余空间
	TargetDir  string `json:"targetDir"`  // 还原落点，如 "D:\application"
	Default    bool   `json:"default"`    // 是否为源目录所在盘（首选）
	Suggested  bool   `json:"suggested"`  // 源盘不可用时的推荐盘（有足够空间且同级目录存在）
	HasAppDir  bool   `json:"hasAppDir"`  // 该盘下 application 目录已存在
	Note       string `json:"note"`       // 附加说明（推荐理由 / 空间不足等）
}

// isUsableTargetDrive 判断某盘是否可作为程序目录还原的落点。
//
// 只接受本地固定盘，且盘符不能是 C（系统盘）。
// 移动硬盘 / U 盘（可移动）一律排除 —— 这类盘符可能随时消失。
func isUsableTargetDrive(letter, driveType string) bool {
	letter = normalizeDrive(letter)
	if letter == "" {
		return false
	}
	// C 盘排除（系统盘）
	if letter == "C:" {
		return false
	}
	// 只留固定盘
	return driveType == driveTypeFixed
}

// driveInfoScript 用 PowerShell 枚举本机可用盘符。
// 输出 UTF-8 JSON 数组，字段名固定，Go 侧直接解析。
//
// 注意：Get-PSDrive 会把用户挂载的目录（subst / 映射）也算进来，
// 这里只保留 root 形如 "X:\" 的整盘，并按盘符去重。
const driveInfoScript = `
$ErrorActionPreference = 'SilentlyContinue'
$typeMap = @{ 2 = '可移动'; 3 = '固定'; 4 = '网络'; 5 = '光驱'; 6 = '内存盘' }
$out = @()
foreach ($d in (Get-PSDrive -PSProvider FileSystem)) {
    $root = $d.Root
    if (-not $root) { continue }
    if ($root -notmatch '^[A-Za-z]:\\?$') { continue }
    $letter = $root.Substring(0, 2)
    $dt = -1
    $label = ''
    $total = [int64]0
    $free  = [int64]0
    try {
        $ld = Get-CimInstance -ClassName Win32_LogicalDisk -Filter "DeviceID='$letter'" -ErrorAction Stop
        if ($ld) {
            $dt    = [int]$ld.DriveType
            $label = [string]$ld.VolumeName
            $total = [int64]$ld.Size
            $free  = [int64]$ld.FreeSpace
        }
    } catch {}
    if ($total -eq 0) {
        try { $total = [int64]$d.Used + [int64]$d.Free } catch {}
        try { $free = [int64]$d.Free } catch {}
    }
    $out += @{
        letter    = $letter
        root      = $root
        label     = $label
        driveType = [string]$typeMap[$dt]
        total     = $total
        free      = $free
    }
}
@($out) | ConvertTo-Json -Compress
`

// splitDrive 拆出盘符与盘内相对路径。
// 返回 drive（"E:" 大写）、rest（"application" 或 "application\sub"）。
// 非绝对盘符路径返回 ok=false。
func splitDrive(p string) (drive, rest string, ok bool) {
	m := reDriveLetter.FindStringSubmatch(strings.TrimSpace(p))
	if m == nil {
		return "", "", false
	}
	return strings.ToUpper(m[1]) + ":", m[2], true
}

// sourceDirDrive 返回源目录（D:\application）所在盘符；解析失败时回退 C:。
func sourceDirDrive() string {
	d, _, ok := splitDrive(defaultProgramsSrc)
	if !ok {
		return "C:"
	}
	return d
}

// targetDirOnDrive 把源目录的「盘符 + 末段目录名」映射到指定盘符。
// D:\application + "E:" → E:\application
func targetDirOnDrive(letter string) string {
	letter = normalizeDrive(letter)
	return filepath.Join(letter+`\`, programsDirLeaf)
}

// normalizeDrive 把 "e" / "e:" / "e:\" 统一成 "E:"。
func normalizeDrive(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	c := strings.ToUpper(s[:1])
	if c[0] < 'A' || c[0] > 'Z' {
		return ""
	}
	return c + ":"
}

// normalizeRoot 把根路径规范成 "X:\" 形态。
func normalizeRoot(root, letter string) string {
	root = strings.TrimSpace(root)
	if root == "" {
		return letter + `\`
	}
	if !strings.HasSuffix(root, `\`) {
		root += `\`
	}
	return root
}

// driveRow PowerShell 返回的单条盘记录（原始字段）。
type driveRow struct {
	Letter    string `json:"letter"`
	Root      string `json:"root"`
	Label     string `json:"label"`
	DriveType string `json:"driveType"`
	Total     int64  `json:"total"`
	Free      int64  `json:"free"`
}

// readDriveRows 调 PowerShell 枚举盘符，解析成结构化记录。
// 失败时返回 nil（调用方走兜底逻辑）。
func readDriveRows() []driveRow {
	raw, err := psBytes(driveInfoScript)
	if err != nil || len(raw) == 0 {
		return nil
	}
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return nil
	}
	// PowerShell ConvertTo-Json 单元素输出是 {...}，多元素是 [{...}]
	if !strings.HasPrefix(s, "[") {
		s = "[" + s + "]"
	}
	var rows []driveRow
	if err := json.Unmarshal([]byte(s), &rows); err != nil {
		return nil
	}
	return rows
}

// ListProgramDrives 枚举可作为还原落点的盘符，并给出建议落点。
//
// 只返回**本地固定盘且非 C 盘**（见 isUsableTargetDrive）；
// U 盘 / 移动硬盘 / 网络盘 / 光驱 / 内存盘 / C 盘都不出现。
//
// 默认落点规则：
//   - 源目录盘（D:）在线 → 默认选它（与源机一致，环境变量里的 D: 路径无需改写）
//   - 源盘不在线 → 推荐「已有 application 目录」的固定盘，否则任意有足够空间的固定盘
//
// 容量判断：归档解压后至少需要 archSize，另留 1GB 余量。
func ListProgramDrives(archSize int64) []DriveInfo {
	rows := readDriveRows()
	if rows == nil {
		// PowerShell 不可用时退回最朴素的探测：只看源盘
		return fallbackDrives(archSize)
	}

	srcDrive := sourceDirDrive()
	need := archSize + 1024*1024*1024 // 归档大小 + 1GB 余量

	var out []DriveInfo
	var pickBest *DriveInfo
	seenLetter := map[string]bool{}
	for _, r := range rows {
		letter := normalizeDrive(r.Letter)
		if letter == "" || seenLetter[letter] {
			continue
		}
		// 只收本地固定盘且非 C 盘；无容量的设备也跳过
		if !isUsableTargetDrive(letter, r.DriveType) || r.Total == 0 {
			continue
		}
		seenLetter[letter] = true

		label := strings.TrimSpace(r.Label)
		if label == "" {
			label = "本地磁盘"
		}
		di := DriveInfo{
			Letter:     letter,
			Root:       normalizeRoot(r.Root, letter),
			Label:      label,
			DriveType:  r.DriveType,
			TotalBytes: r.Total,
			FreeBytes:  r.Free,
			TargetDir:  targetDirOnDrive(letter),
		}
		di.HasAppDir = exists(di.TargetDir)

		enough := di.FreeBytes >= need
		switch {
		case letter == srcDrive:
			di.Default = true
			di.Note = "源目录所在盘（与源机一致）"
		case !enough:
			if archSize > 0 {
				di.Note = fmt.Sprintf("剩余空间不足（需 ≥ %s）", humanSize(need))
			} else {
				di.Note = "剩余空间偏小"
			}
		case di.HasAppDir:
			// 已有 application 目录的盘优先，说明它本来就是程序盘
			if pickBest == nil {
				cand := di
				pickBest = &cand
			}
		default:
			// 退而求其次：任意有足够空间的固定盘
			if pickBest == nil {
				cand := di
				pickBest = &cand
			}
		}
		out = append(out, di)
	}

	if len(out) == 0 {
		return fallbackDrives(archSize)
	}

	// 无需推荐：源盘在线
	srcOnline := false
	for i := range out {
		if out[i].Default {
			srcOnline = true
			break
		}
	}
	if !srcOnline && pickBest != nil {
		for i := range out {
			if out[i].Letter == pickBest.Letter {
				out[i].Suggested = true
				out[i].Note = "推荐（源盘不可用）"
				break
			}
		}
	}

	// 排序：默认 → 推荐 → 盘符字母序
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Default != out[j].Default {
			return out[i].Default
		}
		if out[i].Suggested != out[j].Suggested {
			return out[i].Suggested
		}
		return out[i].Letter < out[j].Letter
	})
	return out
}

// fallbackDrives PowerShell 不可用时的兜底：只用源盘（本地盘且非 C 就采纳）。
func fallbackDrives(archSize int64) []DriveInfo {
	src := sourceDirDrive()
	if isUsableTargetDrive(src, driveTypeFixed) {
		di := DriveInfo{
			Letter:    src,
			Root:      src + `\`,
			DriveType: driveTypeFixed,
			TargetDir: targetDirOnDrive(src),
		}
		di.HasAppDir = exists(di.TargetDir)
		di.Default = true
		if di.HasAppDir {
			di.Note = "源目录所在盘"
		} else {
			di.Note = "源目录所在盘（未确认存在）"
		}
		if archSize == 0 {
			di.Note += " · 未检测容量"
		}
		return []DriveInfo{di}
	}
	return nil
}

// DefaultProgramRestoreDir 返回还原的默认落点：
// 源盘在线用源盘，否则用推荐的固定盘；都没有就返回空串。
//
// 注意：C 盘与可移动盘永远不会成为默认落点。
func DefaultProgramRestoreDir() string {
	for _, d := range ListProgramDrives(0) {
		if d.Default {
			return d.TargetDir
		}
	}
	for _, d := range ListProgramDrives(0) {
		if d.Suggested {
			return d.TargetDir
		}
	}
	return ""
}

// driveTypeOf 查询某盘符的类型（中文标签，如「固定」/「可移动」）。
// 查不到返回空串（调用方按"未知"处理）。
func driveTypeOf(letter string) string {
	letter = normalizeDrive(letter)
	if letter == "" {
		return ""
	}
	for _, r := range readDriveRows() {
		if normalizeDrive(r.Letter) == letter {
			return r.DriveType
		}
	}
	return ""
}

// TargetCheck 还原目标目录的校验结果（供前端做实时提示）。
type TargetCheck struct {
	OK     bool   `json:"ok"`     // 是否允许
	Reason string `json:"reason"` // 拒绝原因（允许时为空）
}

// ValidateProgramTarget 校验一个还原目标目录是否允许。
//
// 允许的输入：
//   - 本地固定盘所在目录（盘符非 C）
//
// 拒绝：
//   - 无法解析成「盘符 + 路径」的输入
//   - C 盘（系统盘）
//   - U 盘 / 移动硬盘 / 网络盘 / 光驱 / 内存盘
//   - 本机不存在的盘符
//
// 返回 (是否允许, 拒绝原因)。允许时 reason 为空。
func ValidateProgramTarget(target string) (bool, string) {
	target = strings.TrimSpace(target)
	if target == "" {
		return true, "" // 空值表示用默认落点，由调用方解析
	}
	letter, _, ok := splitDrive(target)
	if !ok {
		return false, "目标必须是带盘符的绝对路径，例如 D:\\application"
	}
	if letter == "C:" {
		return false, "不能还原到 C 盘（系统盘）"
	}
	dt := driveTypeOf(letter)
	if dt == "" {
		// 本机没有这个盘符（或枚举失败）—— 不放行，避免打到不存在的盘
		if !exists(letter + `\`) {
			return false, fmt.Sprintf("本机不存在 %s 盘", letter)
		}
		return true, "" // 盘在但类型查不到，放行（保守）
	}
	if dt != driveTypeFixed {
		return false, fmt.Sprintf("%s 是%s盘，只能选本地固定盘", letter, dt)
	}
	return true, ""
}

// resolveProgramTarget 校正用户传入的还原目标目录。
//
// 接受两种输入：
//   - 完整目录（"D:\application"）
//   - 只给盘符（"D:" / "d" / "D:\"）
//
// 空值 → 返回默认落点。只给盘符时按源目录末段拼出 "X:\application"。
func resolveProgramTarget(target string) string {
	target = strings.TrimSpace(target)
	if target == "" {
		return DefaultProgramRestoreDir()
	}
	if d, rest, ok := splitDrive(target); ok && strings.TrimRight(rest, `\/`) == "" {
		return targetDirOnDrive(d)
	}
	return filepath.Clean(target)
}

// FixProgramPathInText 对文本里的所有绝对路径做跨盘符兜底：
// 盘符不是 C/D 且本机不存在时，若兜底盘同路径存在则替换。
//
// 注意：整段文本替换只适合「一条值就是一个路径」的场景。
// 分号分隔的列表（PATH）请用逐段处理的方式，否则整段会被当成一个路径。
func FixProgramPathInText(text string) (string, []PathFix) {
	if text == "" {
		return text, nil
	}
	var fixes []PathFix
	out := reWinAbsPath.ReplaceAllStringFunc(text, func(p string) string {
		fx := checkCommand(strings.TrimRight(p, `"`))
		if !fx.Fixed {
			return p
		}
		fixes = append(fixes, fx)
		return fx.Final
	})
	return out, fixes
}

// reWinAbsPath 匹配文本中的 Windows 绝对路径（含盘符）：
// 要求盘符后紧跟分隔符（避免误伤 "12:30" 这类时间字符串），
// 且遇到引号 / 换行 / 分隔符即停（避免吞掉后续内容）。
var reWinAbsPath = regexp.MustCompile(`[A-Za-z]:[\\/][^"'<>|\r\n\t]*`)

// trimRegEscapes 去掉 .reg 文件里 __KEY__ 之类的占位尾缀（仅用于展示）。
func trimRegEscapes(p string) string {
	return reEscapeTail.ReplaceAllString(p, "")
}

// findTar 查找 tar.exe 路径（优先 Windows 内置）。
func findTar() string {
	candidates := []string{
		`C:\Windows\System32\tar.exe`,
	}
	for _, c := range candidates {
		if exists(c) {
			return c
		}
	}
	if p, _ := exec.LookPath("tar.exe"); p != "" {
		return p
	}
	if p, _ := exec.LookPath("tar"); p != "" {
		return p
	}
	return ""
}

// ==================== 数据类型 ====================

// ProgramBackupResult 备份结果。
type ProgramBackupResult struct {
	OK          bool   `json:"ok"`
	Message     string `json:"message"`
	SourceDir   string `json:"sourceDir"`   // 源目录
	ArchivePath string `json:"archivePath"` // 生成的 .tar 路径
	Size        int64  `json:"size"`        // 字节
	Duration    string `json:"duration"`    // 耗时
	TarPath     string `json:"tarPath"`     // 用到的 tar.exe 路径
	Errors      []string `json:"errors"`
}

// ProgramRestoreResult 还原结果。
type ProgramRestoreResult struct {
	OK          bool   `json:"ok"`
	Message     string `json:"message"`
	ArchivePath string `json:"archivePath"`
	TargetDir   string `json:"targetDir"`
	FileCount   int    `json:"fileCount"` // 解压后目标目录的文件数（粗略）
	Errors      []string `json:"errors"`
}

// ProgramBackupInfo 已存在的 .tar 快照。
type ProgramBackupInfo struct {
	Filename  string `json:"filename"`
	Path      string `json:"path"`
	Size      int64  `json:"size"`
	ModTime   string `json:"modTime"`
}

// ProgramPreviewItem 还原预览项。
type ProgramPreviewItem struct {
	RelativePath string `json:"relativePath"`
	Size         int64  `json:"size"`
	TargetExists bool   `json:"targetExists"`
	Action       string `json:"action"` // "覆盖" / "新建"
}

// ProgramPreviewResult 还原预览汇总。
type ProgramPreviewResult struct {
	ArchivePath string               `json:"archivePath"`
	TargetDir   string               `json:"targetDir"`
	Items       []ProgramPreviewItem `json:"items"`
	TotalSize   int64                `json:"totalSize"`
	FileCount   int                  `json:"fileCount"`
	OverwriteN  int                  `json:"overwriteN"`
	CreateN     int                  `json:"createN"`
	Errors      []string             `json:"errors"` // 目标盘非法 / 归档缺失等
}

// AppProcessInfo 单个进程信息（从 application 目录下启动的）。
type AppProcessInfo struct {
	PID      int    `json:"pid"`
	Name     string `json:"name"`     // 进程名（不含路径），如 app.exe
	Path     string `json:"path"`     // 进程可执行文件全路径
	MemoryMB int    `json:"memoryMB"` // 工作集 / MB
}

// AppProcessesResult 进程检测 / 杀进程结果。
type AppProcessesResult struct {
	OK          bool   `json:"ok"`
	Message     string             `json:"message"`
	Processes   []AppProcessInfo   `json:"processes"`   // 当前 / 剩余进程
	KilledCount int                `json:"killedCount"` // 此次杀掉的数量（KillAppProcesses 返回）
}

// ==================== 进程检测 / 杀进程 ====================

// listAppProcessesPS PowerShell 脚本：按路径前缀列出进程，输出 JSON。
// - 应用目录里必须用 ESCAPE 转义掉 PowerShell 的特殊字符，
//   因为是单引号字符串，反斜杠 / 单引号 / $ 都安全。
const listAppProcessesPS = `
$ErrorActionPreference = 'SilentlyContinue'
Get-Process |
  Where-Object { $_.Path -and $_.Path -like '__SRC__*' } |
  Select-Object Id,
                @{N='Name';E={ $_.ProcessName }},
                @{N='Path';E={ $_.Path }},
                @{N='MemoryMB';E={ [int]($_.WorkingSet64 / 1MB) }} |
  ConvertTo-Json -Compress
`

// killAppProcessesPS 杀掉 application 目录下的所有进程。
// - 先按路径找进程，逐个 Stop-Process -Force（捕获单个失败，不中断）
// - 再查剩余，输出剩余进程 JSON
const killAppProcessesPS = `
$ErrorActionPreference = 'SilentlyContinue'
$killed = 0
foreach ($p in (Get-Process | Where-Object { $_.Path -and $_.Path -like '__SRC__*' })) {
    try { Stop-Process -Id $p.Id -Force -ErrorAction Stop; $killed++ } catch {}
}
Start-Sleep -Milliseconds 200
Get-Process |
  Where-Object { $_.Path -and $_.Path -like '__SRC__*' } |
  Select-Object Id,
                @{N='Name';E={ $_.ProcessName }},
                @{N='Path';E={ $_.Path }},
                @{N='MemoryMB';E={ [int]($_.WorkingSet64 / 1MB) }} |
  ConvertTo-Json -Compress
`

// psBytes 跑 PS 脚本，返回 stdout（已转 UTF-8 并去 BOM）。
//
// 关键：[Console]::OutputEncoding = UTF8 让 PowerShell 的 stdout 走 UTF-8，
// 否则中文 Windows 上是本地代码页（GBK/936），中文路径 / 进程名会变 ? 乱码。
// PS 5.1 的 ConvertTo-Json 还会带 BOM，统一切掉。
func psBytes(script string) ([]byte, error) {
	wrapped := "[Console]::OutputEncoding=[System.Text.Encoding]::UTF8;" + script
	cmd := exec.Command(findPowerShell(), "-NoProfile", "-NonInteractive", "-Command", wrapped)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return out, err
	}
	// 去 UTF-8 BOM（EF BB BF）
	if len(out) >= 3 && out[0] == 0xEF && out[1] == 0xBB && out[2] == 0xBF {
		out = out[3:]
	}
	return out, nil
}

// ListRunningAppProcesses 列出当前 application 目录下正在运行的进程。
//
// 使用 PowerShell Get-Process 按路径前缀过滤（比 taskkill /IM 按文件名稳，
// 避免 application 里多个同名 exe 误杀）。
func ListRunningAppProcesses() AppProcessesResult {
	res := AppProcessesResult{OK: true}
	script := strings.ReplaceAll(listAppProcessesPS, "__SRC__", defaultProgramsSrc)
	out, err := psBytes(script)
	if err != nil {
		// PowerShell 调用失败（极少）—— 返回空列表，不报错
		res.Message = "进程检测失败: " + err.Error()
		return res
	}
	parseProcesses(out, &res)
	return res
}

// KillAppProcesses 杀掉 application 目录下所有能杀的进程，返回剩余的。
//
// 只杀本用户启动的进程；其它用户启动的会因权限失败，留在 Remaining 里。
func KillAppProcesses() AppProcessesResult {
	res := AppProcessesResult{}
	script := strings.ReplaceAll(killAppProcessesPS, "__SRC__", defaultProgramsSrc)
	out, err := psBytes(script)
	if err != nil {
		res.Message = "杀进程失败: " + err.Error()
		return res
	}

	// PowerShell 输出末尾会带 `Killed: N` 信息——用退出 stderr 不可靠，
	// 我们用更可靠的方法：先 list 一次得 killed 数量 = before - after。
	// 这里简化：parse Processes 列表本身（剩余），KilledCount 从第二次调用 ListRunningAppProcesses 获取。
	parseProcesses(out, &res)
	if len(res.Processes) == 0 {
		res.OK = true
		res.KilledCount = -1 // 表示"全部已清"
	} else {
		res.OK = false
	}
	return res
}

// parseProcesses 解析 PowerShell ConvertTo-Json 输出（可能是单对象或数组）。
func parseProcesses(raw []byte, res *AppProcessesResult) {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return
	}
	// PowerShell ConvertTo-Json 单元素输出是 {...}，多元素是 [{...},{...}]
	if !strings.HasPrefix(s, "[") {
		s = "[" + s + "]"
	}
	var rows []struct {
		ID       int    `json:"Id"`
		Name     string `json:"Name"`
		Path     string `json:"Path"`
		MemoryMB int    `json:"MemoryMB"`
	}
	if err := json.Unmarshal([]byte(s), &rows); err != nil {
		// 解析失败不报错 —— 这种情况下让用户看到空列表
		return
	}
	for _, r := range rows {
		res.Processes = append(res.Processes, AppProcessInfo{
			PID:      r.ID,
			Name:     r.Name,
			Path:     r.Path,
			MemoryMB: r.MemoryMB,
		})
	}
}

// BackupPrograms 把 D:\application 打包成 tar 归档。
//
// 每次备份前先清空 application/ 下所有旧 tar，保证只有一份最新。
func BackupPrograms() ProgramBackupResult {
	res := ProgramBackupResult{SourceDir: defaultProgramsSrc}

	tarPath := findTar()
	if tarPath == "" {
		res.Message = "未找到 tar.exe（Win10 1803+ 自带，请确认 C:\\Windows\\System32\\tar.exe 存在）"
		return res
	}
	res.TarPath = tarPath

	if !exists(defaultProgramsSrc) {
		res.Message = fmt.Sprintf("源目录 %s 不存在", defaultProgramsSrc)
		return res
	}

	dir := programsBackupDir()

	// 0. 清空 application/ 下所有旧 tar，保证只保留一份最新
	if exists(dir) {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".tar") {
				_ = os.RemoveAll(filepath.Join(dir, e.Name()))
			}
		}
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		res.Message = "创建备份目录失败: " + err.Error()
		return res
	}

	timestamp := time.Now().Format("20060102_150405")
	archiveName := "application_" + timestamp + ".tar"
	archivePath := filepath.Join(dir, archiveName)
	res.ArchivePath = archivePath

	start := time.Now()
	// tar -cf <archive> -C <source> .
	cmd := exec.Command(tarPath, "-cf", archivePath, "-C", defaultProgramsSrc, ".")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	var out strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		res.Errors = append(res.Errors, strings.TrimSpace(out.String()))
		res.Message = "tar 打包失败: " + err.Error()
		os.Remove(archivePath) // 清理可能的部分文件
		return res
	}
	res.Duration = time.Since(start).String()

	fi, err := os.Stat(archivePath)
	if err != nil || fi.Size() == 0 {
		res.Message = "归档生成失败或为空"
		if err != nil {
			res.Errors = append(res.Errors, err.Error())
		}
		if exists(archivePath) {
			os.Remove(archivePath)
		}
		return res
	}
	res.Size = fi.Size()
	res.OK = true
	res.Message = fmt.Sprintf("打包完成：%s（%s，耗时 %s）",
		archiveName, humanSize(res.Size), res.Duration)
	return res
}

// ==================== 列出已有备份 ====================

// ListProgramBackups 列出 application/ 下所有 .tar 快照（按时间倒序）。
func ListProgramBackups() []ProgramBackupInfo {
	dir := programsBackupDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []ProgramBackupInfo
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(strings.ToLower(name), ".tar") {
			continue
		}
		info := ProgramBackupInfo{
			Filename: name,
			Path:     filepath.Join(dir, name),
		}
		if fi, err := e.Info(); err == nil {
			info.Size = fi.Size()
			info.ModTime = fi.ModTime().Format("2006-01-02 15:04:05")
		}
		out = append(out, info)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ModTime > out[j].ModTime
	})
	return out
}

// ==================== 预览 ====================

// reTarListLine 解析 tar -tvf 单行输出。
//
// bsdtar -tvf 输出格式：
//
//	-rw-r--r--  0 0      0        2097152 Sep 18 11:30 file.exe
//	-rwxr-xr-x  0 0      0            1234 Jan  1  1980 binary
//	drwxr-xr-x  0 0      0               0 Sep 18 11:30 dir/
//
// 字段：perm(0) uid(1) gid(2) size(3) month(4) day(5) HH:MM|YYYY(6) name(7+)
var reTarListLine = regexp.MustCompile(
	`^[-\w]{10}\s+\S+\s+\S+\s+(\d+)\s+(\w+)\s+(\d+)\s+(\d+:\d+|\d{4})\s+(.+?)\s*$`)

// PreviewProgramRestore 用 tar -tvf 列出归档内容，对比目标位置给出覆盖/新建清单。
//
// targetDir 为空时用 DefaultProgramRestoreDir()；只给盘符（"D:"）时按源目录末段推导。
// 目标盘必须通过 ValidateProgramTarget（本地固定盘且非 C 盘），否则返回 Err 提示。
func PreviewProgramRestore(archivePath, targetDir string) ProgramPreviewResult {
	target := resolveProgramTarget(targetDir)
	out := ProgramPreviewResult{ArchivePath: archivePath, TargetDir: target}
	if ok, reason := ValidateProgramTarget(target); !ok {
		out.Errors = append(out.Errors, reason)
		return out
	}
	if !exists(archivePath) {
		out.Errors = append(out.Errors, "归档文件不存在")
		return out
	}
	tarPath := findTar()
	if tarPath == "" {
		out.Errors = append(out.Errors, "未找到 tar.exe")
		return out
	}

	cmd := exec.Command(tarPath, "-tvf", archivePath)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	output, err := cmd.Output()
	if err != nil {
		return out
	}

	for _, rawLine := range strings.Split(string(output), "\n") {
		line := strings.TrimRight(rawLine, "\r")
		if line == "" {
			continue
		}
		m := reTarListLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		size, _ := strconv.ParseInt(m[1], 10, 64)
		name := m[5]
		// 跳过目录项（结尾 /）
		if strings.HasSuffix(name, "/") {
			continue
		}
		targetPath := filepath.Join(target, filepath.FromSlash(name))
		ex := exists(targetPath)

		action := "新建"
		if ex {
			action = "覆盖"
		}
		out.Items = append(out.Items, ProgramPreviewItem{
			RelativePath: name,
			Size:         size,
			TargetExists: ex,
			Action:       action,
		})
		out.TotalSize += size
		if ex {
			out.OverwriteN++
		} else {
			out.CreateN++
		}
	}
	out.FileCount = len(out.Items)
	return out
}

// ==================== 还原 ====================

// RestorePrograms 把 .tar 解压到目标目录，覆盖现有文件。
//
// targetDir 为空时用 DefaultProgramRestoreDir()；只给盘符（"D:"）时按源目录末段推导。
// 目标盘必须通过 ValidateProgramTarget（本地固定盘且非 C 盘），否则直接拒绝。
func RestorePrograms(archivePath, targetDir string) ProgramRestoreResult {
	target := resolveProgramTarget(targetDir)
	res := ProgramRestoreResult{ArchivePath: archivePath, TargetDir: target}

	// 后端硬校验：即使前端被绕过（手输路径 / 直接调接口）也不能落到 C 盘或移动盘
	if ok, reason := ValidateProgramTarget(target); !ok {
		res.Message = "目标盘不允许：" + reason
		res.Errors = append(res.Errors, reason)
		return res
	}
	if target == "" {
		res.Message = "没有可用的还原目标盘（需要至少一个本地固定盘，且不能是 C 盘）"
		return res
	}

	if !exists(archivePath) {
		res.Message = "归档文件不存在"
		return res
	}
	tarPath := findTar()
	if tarPath == "" {
		res.Message = "未找到 tar.exe"
		return res
	}

	// 确保目标目录存在
	if err := os.MkdirAll(target, 0o755); err != nil {
		res.Message = "目标目录创建失败: " + err.Error()
		return res
	}

	cmd := exec.Command(tarPath, "-xf", archivePath, "-C", target)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	var out strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		res.Errors = append(res.Errors, strings.TrimSpace(out.String()))
		res.Message = "tar 解压失败: " + err.Error()
		return res
	}

	// 统计解压后文件数（粗略）
	res.FileCount = 0
	_ = filepath.WalkDir(target, func(_ string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			res.FileCount++
		}
		return nil
	})

	res.OK = true
	res.Message = fmt.Sprintf("还原完成：%s -> %s（共 %d 个文件）",
		filepath.Base(archivePath), target, res.FileCount)
	return res
}