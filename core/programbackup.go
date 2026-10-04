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
// 多个程序源目录，每个各自打一个 tar 归档（无压缩，追求速度）：
//
//	源目录：   D:\application   D:\app_mgr
//	备份目录： <exe-dir>\backup\application\   <exe-dir>\backup\app_mgr\
//	归档文件： <备份目录>\<Leaf>_<时间戳>.tar
//
// Windows 10 1803+ 自带 tar.exe（libarchive 的 bsdtar）位于
// C:\Windows\System32\tar.exe，无需额外安装。

// programsSource 一个参与备份的程序源目录。
type programsSource struct {
	// Leaf 盘符之外的末段目录名，兼作备份子目录名与还原落点末段名。
	Leaf string
	// Dir 源目录绝对路径。
	Dir string
}

// programSources 参与备份的程序目录清单。
//
// 每个源目录独立成一个 tar。还原时按归档所在的备份子目录决定落点末段，
// 因此「源目录在哪个盘」与「还原到哪个盘」互不影响。
var programSources = []programsSource{
	{Leaf: "application", Dir: `D:\application`},
	{Leaf: "app_mgr", Dir: `D:\app_mgr`},
}

// programsBackupDir 返回某个源目录（按 Leaf）的备份目录路径。
func programsBackupDir(leaf string) string {
	return filepath.Join(BackupRoot, leaf)
}

// programSourceByLeaf 按 Leaf 找源目录定义。
func programSourceByLeaf(leaf string) (programsSource, bool) {
	for _, s := range programSources {
		if strings.EqualFold(s.Leaf, leaf) {
			return s, true
		}
	}
	return programsSource{}, false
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

// ProgramTarget 某个源目录在目标盘上的落点。
type ProgramTarget struct {
	Leaf      string `json:"leaf"`      // 末段目录名，如 "application"
	TargetDir string `json:"targetDir"` // 该盘上的完整落点，如 "D:\application"
	Exists    bool   `json:"exists"`    // 落点目录是否已存在
}

// DriveInfo 一个可选盘符（供还原时选择解压目标）。
type DriveInfo struct {
	Letter     string          `json:"letter"`     // 盘符，如 "D:"
	Root       string          `json:"root"`       // 根路径，如 "D:\"
	Label      string          `json:"label"`      // 卷标，空则显示为「本地磁盘」
	DriveType  string          `json:"driveType"`  // 固定 / 可移动 / 网络 / 光驱 / 内存盘
	TotalBytes int64           `json:"totalBytes"` // 总容量
	FreeBytes  int64           `json:"freeBytes"`  // 剩余空间
	Targets    []ProgramTarget `json:"targets"`    // 各源目录在该盘上的落点
	Default    bool            `json:"default"`    // 是否为某个源目录所在盘（首选）
	Suggested  bool            `json:"suggested"`  // 源盘不可用时的推荐盘（落点已存在）
	Note       string          `json:"note"`       // 附加说明（推荐理由 / 空间不足等）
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

// sourceDrives 返回所有源目录所在的盘符集合（大写 "D:" 形式）。
func sourceDrives() map[string]bool {
	out := map[string]bool{}
	for _, s := range programSources {
		if d, _, ok := splitDrive(s.Dir); ok {
			out[d] = true
		}
	}
	return out
}

// targetDirOnDrive 把源目录末段名（leaf）映射到指定盘符。
// leaf="application" + "D:" → D:\application
func targetDirOnDrive(letter, leaf string) string {
	letter = normalizeDrive(letter)
	return filepath.Join(letter+`\`, leaf)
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

	srcDrives := sourceDrives()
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
		}
		anyExists := false
		for _, s := range programSources {
			t := ProgramTarget{Leaf: s.Leaf, TargetDir: targetDirOnDrive(letter, s.Leaf)}
			t.Exists = exists(t.TargetDir)
			anyExists = anyExists || t.Exists
			di.Targets = append(di.Targets, t)
		}

		enough := di.FreeBytes >= need
		switch {
		case srcDrives[letter]:
			di.Default = true
			di.Note = "源目录所在盘（与源机一致）"
		case !enough:
			if archSize > 0 {
				di.Note = fmt.Sprintf("剩余空间不足（需 ≥ %s）", humanSize(need))
			} else {
				di.Note = "剩余空间偏小"
			}
		case anyExists:
			// 已有同名落点目录的盘优先，说明它本来就是程序盘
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

// fallbackDrives PowerShell 不可用时的兜底：只用源目录所在盘（本地盘且非 C 就采纳）。
func fallbackDrives(archSize int64) []DriveInfo {
	var out []DriveInfo
	for src := range sourceDrives() {
		if !isUsableTargetDrive(src, driveTypeFixed) {
			continue
		}
		di := DriveInfo{
			Letter:    src,
			Root:      src + `\`,
			DriveType: driveTypeFixed,
			Default:   true,
		}
		anyExists := false
		for _, s := range programSources {
			t := ProgramTarget{Leaf: s.Leaf, TargetDir: targetDirOnDrive(src, s.Leaf)}
			t.Exists = exists(t.TargetDir)
			anyExists = anyExists || t.Exists
			di.Targets = append(di.Targets, t)
		}
		if anyExists {
			di.Note = "源目录所在盘"
		} else {
			di.Note = "源目录所在盘（未确认存在）"
		}
		if archSize == 0 {
			di.Note += " · 未检测容量"
		}
		out = append(out, di)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Letter < out[j].Letter })
	return out
}

// DefaultProgramRestoreDir 返回还原的默认**根目录**（通常就是盘根，如 `D:\`）。
//
// 各源目录的最终落点由 PreviewProgramRestore / RestorePrograms
// 拼上「归档所属的 Leaf」得到（`D:\` + `application` → `D:\application`）。
//
// 注意：C 盘与可移动盘永远不会成为默认落点。
func DefaultProgramRestoreDir() string {
	for _, d := range ListProgramDrives(0) {
		if d.Default {
			return d.Root
		}
	}
	for _, d := range ListProgramDrives(0) {
		if d.Suggested {
			return d.Root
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

// ValidateProgramTarget 校验一个还原目标**根目录**是否允许。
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
		return false, "目标必须是带盘符的绝对路径，例如 D:\\"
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

// resolveProgramBase 校正用户传入的还原目标**根目录**。
//
// 接受两种输入：
//   - 完整根目录（"D:\" / "D:\tools"）
//   - 只给盘符（"D:" / "d" / "D:\"）
//
// 空值 → 返回默认根目录（通常是源目录所在盘根）。只给盘符时补成 "X:\"。
//
// 各源目录的最终落点由 restoreDirFor 再拼上 Leaf 得到，
// 所以这里返回的根目录不含 application / app_mgr 这类末段。
func resolveProgramBase(target string) string {
	target = strings.TrimSpace(target)
	if target == "" {
		return DefaultProgramRestoreDir()
	}
	if d, rest, ok := splitDrive(target); ok && strings.TrimRight(rest, `\/`) == "" {
		return normalizeDrive(d) + `\`
	}
	return filepath.Clean(target)
}

// restoreDirFor 把目标根目录与归档所属的 Leaf 拼成最终落点。
// base="D:\" + "app_mgr" → D:\app_mgr
func restoreDirFor(base, leaf string) string {
	base = strings.TrimSpace(base)
	if base == "" {
		return ""
	}
	return filepath.Join(base, leaf)
}

// leafOfArchive 从归档路径反推它属于哪个源目录（Leaf）。
//
// 约定：归档放在 <BackupRoot>\<Leaf>\<Leaf>_<时间戳>.tar，
// 因此父目录名就是 Leaf。父目录不在已知清单里时返回空串，
// 调用方据此拒绝（避免把归档解压到错误位置）。
func leafOfArchive(archivePath string) string {
	leaf := filepath.Base(filepath.Dir(archivePath))
	if _, ok := programSourceByLeaf(leaf); !ok {
		return ""
	}
	return leaf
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

// ProgramSourceBackupResult 单个源目录的打包结果。
type ProgramSourceBackupResult struct {
	Leaf        string   `json:"leaf"`        // 末段目录名，如 "application"
	SourceDir   string   `json:"sourceDir"`   // 源目录
	OK          bool     `json:"ok"`
	Message     string   `json:"message"`
	ArchivePath string   `json:"archivePath"` // 生成的 .tar 路径
	Size        int64    `json:"size"`        // 字节
	Duration    string   `json:"duration"`    // 耗时
	Errors      []string `json:"errors"`
}

// ProgramBackupResult 备份结果（每个源目录一条）。
type ProgramBackupResult struct {
	OK      bool                        `json:"ok"`      // 全部成功才为 true
	Message string                      `json:"message"` // 汇总
	TarPath string                      `json:"tarPath"` // 用到的 tar.exe 路径
	Results []ProgramSourceBackupResult `json:"results"` // 每个源目录一条
	Errors  []string                    `json:"errors"`  // 汇总各源的错误
}

// ProgramRestoreResult 还原结果。
type ProgramRestoreResult struct {
	OK          bool   `json:"ok"`
	Message     string `json:"message"`
	ArchivePath string `json:"archivePath"`
	BaseDir     string `json:"baseDir"`     // 目标根目录，如 "D:\"
	Leaf        string `json:"leaf"`        // 归档所属源目录末段名
	TargetDir   string `json:"targetDir"`   // 最终落点，如 "D:\app_mgr"
	FileCount   int    `json:"fileCount"`   // 解压后目标目录的文件数（粗略）
	Errors      []string `json:"errors"`
}

// ProgramBackupInfo 已存在的 .tar 快照。
type ProgramBackupInfo struct {
	Filename  string `json:"filename"`
	Leaf      string `json:"leaf"`      // 末段目录名，如 "application"
	SourceDir string `json:"sourceDir"` // 对应的源目录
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
	BaseDir     string               `json:"baseDir"`   // 目标根目录
	Leaf        string               `json:"leaf"`      // 归档所属源目录末段名
	TargetDir   string               `json:"targetDir"` // 最终落点
	Items       []ProgramPreviewItem `json:"items"`
	TotalSize   int64                `json:"totalSize"`
	FileCount   int                  `json:"fileCount"`
	OverwriteN  int                  `json:"overwriteN"`
	CreateN     int                  `json:"createN"`
	Errors      []string             `json:"errors"` // 目标盘非法 / 归档缺失等
}

// AppProcessInfo 单个进程信息（从某个程序源目录下启动的）。
type AppProcessInfo struct {
	PID      int    `json:"pid"`
	Name     string `json:"name"`     // 进程名（不含路径），如 app.exe
	Path     string `json:"path"`     // 进程可执行文件全路径
	MemoryMB int    `json:"memoryMB"` // 工作集 / MB
	Source   string `json:"source"`   // 所属源目录末段名，如 "app_mgr"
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
// __SRC__ 不是一个字面目录，而是由 procWhereClausePS 生成的条件体。
const listAppProcessesPS = `
$ErrorActionPreference = 'SilentlyContinue'
Get-Process |
  Where-Object { $_.Path -and (__SRC__) } |
  Select-Object Id,
                @{N='Name';E={ $_.ProcessName }},
                @{N='Path';E={ $_.Path }},
                @{N='MemoryMB';E={ [int]($_.WorkingSet64 / 1MB) }} |
  ConvertTo-Json -Compress
`

// killAppProcessesPS 杀掉程序源目录下的所有进程。
// - 先按路径找进程，逐个 Stop-Process -Force（捕获单个失败，不中断）
// - 再查剩余，输出剩余进程 JSON
const killAppProcessesPS = `
$ErrorActionPreference = 'SilentlyContinue'
$where = { $_.Path -and (__SRC__) }
$killed = 0
foreach ($p in (Get-Process | Where-Object $where)) {
    try { Stop-Process -Id $p.Id -Force -ErrorAction Stop; $killed++ } catch {}
}
Start-Sleep -Milliseconds 200
Get-Process |
  Where-Object $where |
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

// psQuote 把字符串安全地包成 PowerShell 单引号字面量（内部单引号需加倍）。
// PowerShell 反斜杠不是转义符，路径里的 \ 原样保留即可。
func psQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// procWhereClausePS 生成进程过滤的条件体：路径命中任一程序源目录，且不是本程序自身。
//
// **自身排除是必须的**：生产部署后 exe 就跑在 D:\app_mgr\my\pc-migrate.exe，
// 而 D:\app_mgr 是备份源目录之一。不排除的话点一次「关闭进程并备份」，
// 会先把正在执行备份的 pc-migrate 自己杀掉。两道保险：
//   - 按 PID：__SELF_PID__ 是 Go 进程自身的 PID
//     （PowerShell 是子进程，脚本里的 $PID 拿不到父进程）
//   - 按路径：__SELF_EXE__ 是本 exe 的绝对路径
func procWhereClausePS() string {
	var hit []string
	for _, s := range programSources {
		hit = append(hit, "$_.Path -like "+psQuote(s.Dir+`\*`))
	}
	if len(hit) == 0 {
		return "$false"
	}
	return fmt.Sprintf("(%s) -and ($_.Id -ne __SELF_PID__) -and ($_.Path -ne __SELF_EXE__)",
		strings.Join(hit, " -or "))
}

// fillProcScript 把条件体、自身 PID、自身 exe 路径填进 PowerShell 模板。
func fillProcScript(tpl string) string {
	selfExe := ""
	if p, err := os.Executable(); err == nil {
		selfExe = p
	}
	script := strings.ReplaceAll(tpl, "__SRC__", procWhereClausePS())
	script = strings.ReplaceAll(script, "__SELF_PID__", strconv.Itoa(os.Getpid()))
	script = strings.ReplaceAll(script, "__SELF_EXE__", psQuote(selfExe))
	return script
}

// sourceOfPath 判断某个可执行文件路径属于哪个源目录（按最长前缀匹配）。
// 不属于任何源目录时返回空串。
func sourceOfPath(p string) string {
	lp := strings.ToLower(strings.TrimSpace(p))
	best, bestLeaf := "", ""
	for _, s := range programSources {
		ld := strings.ToLower(strings.TrimRight(s.Dir, `\/`))
		if ld == "" {
			continue
		}
		if strings.HasPrefix(lp, ld+`\`) && len(ld) > len(best) {
			best, bestLeaf = ld, s.Leaf
		}
	}
	return bestLeaf
}

// ListRunningAppProcesses 列出所有程序源目录下正在运行的进程（不含本程序自身）。
//
// 使用 PowerShell Get-Process 按路径前缀过滤（比 taskkill /IM 按文件名稳，
// 避免多个同名 exe 误杀）。
func ListRunningAppProcesses() AppProcessesResult {
	res := AppProcessesResult{OK: true}
	out, err := psBytes(fillProcScript(listAppProcessesPS))
	if err != nil {
		// PowerShell 调用失败（极少）—— 返回空列表，不报错
		res.Message = "进程检测失败: " + err.Error()
		return res
	}
	parseProcesses(out, &res)
	return res
}

// KillAppProcesses 杀掉所有程序源目录下能杀的进程（不含本程序自身），返回剩余的。
//
// 只杀本用户启动的进程；其它用户启动的会因权限失败，留在 Remaining 里。
func KillAppProcesses() AppProcessesResult {
	res := AppProcessesResult{}
	out, err := psBytes(fillProcScript(killAppProcessesPS))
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
			Source:   sourceOfPath(r.Path),
		})
	}
}

// BackupPrograms 把所有程序源目录各打一个 tar 归档。
//
// 每个源目录在打包前先清空自己备份子目录下的旧 tar，保证只保留一份最新；
// 某个源失败（如目录不存在）不影响其余源继续。
func BackupPrograms() ProgramBackupResult {
	res := ProgramBackupResult{}

	tarPath := findTar()
	if tarPath == "" {
		res.Message = "未找到 tar.exe（Win10 1803+ 自带，请确认 C:\\Windows\\System32\\tar.exe 存在）"
		return res
	}
	res.TarPath = tarPath

	timestamp := time.Now().Format("20060102_150405")
	var totalSize int64
	okN := 0
	for _, s := range programSources {
		r := backupOneSource(tarPath, s, timestamp)
		res.Results = append(res.Results, r)
		res.Errors = append(res.Errors, r.Errors...)
		if r.OK {
			okN++
			totalSize += r.Size
		}
	}

	if len(programSources) > 0 && okN == len(programSources) {
		res.OK = true
		res.Message = fmt.Sprintf("打包完成：%d 个目录，共 %s", okN, humanSize(totalSize))
	} else {
		res.Message = fmt.Sprintf("打包部分失败：%d/%d 个目录成功", okN, len(programSources))
	}
	return res
}

// backupOneSource 把单个源目录打成 tar。
func backupOneSource(tarPath string, s programsSource, timestamp string) ProgramSourceBackupResult {
	res := ProgramSourceBackupResult{Leaf: s.Leaf, SourceDir: s.Dir}

	if !exists(s.Dir) {
		res.Message = fmt.Sprintf("源目录 %s 不存在", s.Dir)
		res.Errors = append(res.Errors, res.Message)
		return res
	}

	dir := programsBackupDir(s.Leaf)

	// 清空该源目录下所有旧 tar，保证只保留一份最新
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
		res.Errors = append(res.Errors, res.Message)
		return res
	}

	archiveName := s.Leaf + "_" + timestamp + ".tar"
	archivePath := filepath.Join(dir, archiveName)
	res.ArchivePath = archivePath

	start := time.Now()
	// tar -cf <archive> -C <source> .
	cmd := exec.Command(tarPath, "-cf", archivePath, "-C", s.Dir, ".")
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
	res.Message = fmt.Sprintf("%s → %s（%s，耗时 %s）",
		s.Dir, archiveName, humanSize(res.Size), res.Duration)
	return res
}

// ==================== 列出已有备份 ====================

// ListProgramBackups 列出所有源目录备份子目录下的 .tar 快照。
//
// 按 programSources 的顺序分组，组内按时间倒序，方便前端按源目录分组展示。
func ListProgramBackups() []ProgramBackupInfo {
	var out []ProgramBackupInfo
	for _, s := range programSources {
		dir := programsBackupDir(s.Leaf)
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		var group []ProgramBackupInfo
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			if !strings.HasSuffix(strings.ToLower(name), ".tar") {
				continue
			}
			info := ProgramBackupInfo{
				Filename:  name,
				Leaf:      s.Leaf,
				SourceDir: s.Dir,
				Path:      filepath.Join(dir, name),
			}
			if fi, err := e.Info(); err == nil {
				info.Size = fi.Size()
				info.ModTime = fi.ModTime().Format("2006-01-02 15:04:05")
			}
			group = append(group, info)
		}
		sort.SliceStable(group, func(i, j int) bool {
			return group[i].ModTime > group[j].ModTime
		})
		out = append(out, group...)
	}
	return out
}

// ListProgramSources 返回配置中的程序源目录清单（供前端渲染详情卡片）。
type ProgramSourceInfo struct {
	Leaf    string `json:"leaf"`    // 末段目录名
	Dir     string `json:"dir"`     // 源目录绝对路径
	Exists  bool   `json:"exists"`  // 本机是否存在
	TarPath string `json:"tarPath"` // 用到的 tar.exe 路径（空表示找不到）
}

// ListProgramSources 列出参与备份的程序源目录及其本机存在性。
func ListProgramSources() []ProgramSourceInfo {
	tarPath := findTar()
	out := make([]ProgramSourceInfo, 0, len(programSources))
	for _, s := range programSources {
		out = append(out, ProgramSourceInfo{
			Leaf:    s.Leaf,
			Dir:     s.Dir,
			Exists:  exists(s.Dir),
			TarPath: tarPath,
		})
	}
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
// targetDir 是**目标根目录**：为空时用 DefaultProgramRestoreDir()，只给盘符（"D:"）
// 时补成 "D:\"。归档最终解压到 <根目录>\<归档所属 Leaf>，如 D:\app_mgr。
// 目标盘必须通过 ValidateProgramTarget（本地固定盘且非 C 盘），否则返回 Err 提示。
func PreviewProgramRestore(archivePath, targetDir string) ProgramPreviewResult {
	base := resolveProgramBase(targetDir)
	out := ProgramPreviewResult{ArchivePath: archivePath, BaseDir: base}

	leaf := leafOfArchive(archivePath)
	if leaf == "" {
		out.Errors = append(out.Errors, "无法识别归档所属的源目录（归档应放在 备份根\\<源目录名>\\ 下）")
		return out
	}
	out.Leaf = leaf
	out.TargetDir = restoreDirFor(base, leaf)

	if ok, reason := ValidateProgramTarget(base); !ok {
		out.Errors = append(out.Errors, reason)
		return out
	}
	if out.TargetDir == "" {
		out.Errors = append(out.Errors, "没有可用的还原目标盘（需要至少一个本地固定盘，且不能是 C 盘）")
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
		targetPath := filepath.Join(out.TargetDir, filepath.FromSlash(name))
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

// RestorePrograms 把 .tar 解压到 <目标根目录>\<归档所属 Leaf>，覆盖现有文件。
//
// targetDir 是**目标根目录**：为空时用 DefaultProgramRestoreDir()，只给盘符（"D:"）
// 时补成 "D:\"。目标盘必须通过 ValidateProgramTarget（本地固定盘且非 C 盘），否则直接拒绝。
func RestorePrograms(archivePath, targetDir string) ProgramRestoreResult {
	base := resolveProgramBase(targetDir)
	res := ProgramRestoreResult{ArchivePath: archivePath, BaseDir: base}

	leaf := leafOfArchive(archivePath)
	if leaf == "" {
		res.Message = "无法识别归档所属的源目录（归档应放在 备份根\\<源目录名>\\ 下）"
		res.Errors = append(res.Errors, res.Message)
		return res
	}
	res.Leaf = leaf
	res.TargetDir = restoreDirFor(base, leaf)

	// 后端硬校验：即使前端被绕过（手输路径 / 直接调接口）也不能落到 C 盘或移动盘
	if ok, reason := ValidateProgramTarget(base); !ok {
		res.Message = "目标盘不允许：" + reason
		res.Errors = append(res.Errors, reason)
		return res
	}
	if res.TargetDir == "" {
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
	if err := os.MkdirAll(res.TargetDir, 0o755); err != nil {
		res.Message = "目标目录创建失败: " + err.Error()
		return res
	}

	cmd := exec.Command(tarPath, "-xf", archivePath, "-C", res.TargetDir)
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
	_ = filepath.WalkDir(res.TargetDir, func(_ string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			res.FileCount++
		}
		return nil
	})

	res.OK = true
	res.Message = fmt.Sprintf("还原完成：%s -> %s（共 %d 个文件）",
		filepath.Base(archivePath), res.TargetDir, res.FileCount)
	return res
}