package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf16"
)

// ==================== 系统配置备份还原 ====================
//
// 备份目录（扁平，与 application 一致）：
//
//	<exe-dir>\backup\system\
//	  ├── HKCU_Environment.reg
//	  ├── HKLM_Environment.reg
//	  └── hosts
//
// 备份：
//   - 用户环境变量：reg export "HKCU\Environment"
//   - 系统环境变量：reg export "HKLM\...\Environment"     （需管理员）
//   - Hosts 文件：copy /Y "C:\Windows\System32\drivers\etc\hosts"   （需管理员）
//
// 还原：reg import + copy hosts（先备份原 Hosts 为 .backup_<时间戳>）

const (
	systemSubdirName = "system"
	hostsSrcPath     = `C:\Windows\System32\drivers\etc\hosts`
	hkcuEnvRegPath   = `HKCU\Environment`
	hklmEnvRegPath   = `HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Environment`
)

// systemBackupDir 返回 system 备份目录（顶层，扁平）。
func systemBackupDir() string {
	return filepath.Join(BackupRoot, systemSubdirName)
}

// backupSystemShell 备份脚本：reg export 两个注册表项 + copy Hosts 到 __DEST__。
var backupSystemShell = `
$ErrorActionPreference = 'SilentlyContinue'
$dst = '__DEST__'

# 用户环境变量（HKCU 不需管理员）
$null = reg export 'HKCU\Environment' (Join-Path $dst 'HKCU_Environment.reg') /y 2>&1
$hkcu = Test-Path (Join-Path $dst 'HKCU_Environment.reg')

# 系统环境变量（HKLM 需要管理员）
$null = reg export 'HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Environment' (Join-Path $dst 'HKLM_Environment.reg') /y 2>&1
$hklm = Test-Path (Join-Path $dst 'HKLM_Environment.reg')

# Hosts 文件（需要管理员）
try {
    Copy-Item -LiteralPath 'C:\Windows\System32\drivers\etc\hosts' -Destination (Join-Path $dst 'hosts') -Force -ErrorAction Stop
    $hostsOK = $true
} catch {
    $hostsOK = $false
}

@{
    'HKCU_OK'  = $hkcu
    'HKLM_OK'  = $hklm
    'Hosts_OK' = $hostsOK
} | ConvertTo-Json -Compress
`

// restoreSystemShell 还原脚本：reg import + copy Hosts（先备份当前 Hosts）。
var restoreSystemShell = `
$ErrorActionPreference = 'SilentlyContinue'
$src = '__SRC__'

$results = @()

$hkcuFile = Join-Path $src 'HKCU_Environment.reg'
if (Test-Path $hkcuFile) {
    $null = reg import $hkcuFile 2>&1
    $results += @{ name='HKCU_Environment'; ok=($LASTEXITCODE -eq 0) }
} else {
    $results += @{ name='HKCU_Environment'; ok=$false; missing=$true }
}

$hklmFile = Join-Path $src 'HKLM_Environment.reg'
if (Test-Path $hklmFile) {
    $null = reg import $hklmFile 2>&1
    $results += @{ name='HKLM_Environment'; ok=($LASTEXITCODE -eq 0) }
} else {
    $results += @{ name='HKLM_Environment'; ok=$false; missing=$true }
}

$hostsFile = Join-Path $src 'hosts'
if (Test-Path $hostsFile) {
    try {
        $ts = Get-Date -Format 'yyyyMMdd_HHmmss'
        $bk = "C:\Windows\System32\drivers\etc\hosts.backup_$ts"
        Copy-Item -LiteralPath 'C:\Windows\System32\drivers\etc\hosts' -Destination $bk -Force -ErrorAction Stop
    } catch { $bk = '' }
    try {
        Copy-Item -LiteralPath $hostsFile -Destination 'C:\Windows\System32\drivers\etc\hosts' -Force -ErrorAction Stop
        $results += @{ name='Hosts'; ok=$true; backupPath=$bk }
    } catch {
        $results += @{ name='Hosts'; ok=$false; backupPath=$bk }
    }
} else {
    $results += @{ name='Hosts'; ok=$false; missing=$true }
}

@($results) | ConvertTo-Json -Compress
`

// psRunShell 跑 PS 脚本并去 BOM（沿用 programbackup.go 的实现）。
func psRunShell(script string) ([]byte, error) {
	return psBytes(script)
}

// ==================== 数据类型 ====================

// SystemBackupResult 备份结果。
type SystemBackupResult struct {
	OK         bool     `json:"ok"`
	Message    string   `json:"message"`
	OutDir     string   `json:"outDir"`    // <exe-dir>\backup\system\
	HKCU       bool     `json:"hkcu"`
	HKLM       bool     `json:"hklm"`
	Hosts      bool     `json:"hosts"`
	HKCUBytes  int      `json:"hkcuBytes"`
	HKLMBytes  int      `json:"hklmBytes"`
	HostsBytes int      `json:"hostsBytes"`
	TotalBytes int64    `json:"totalBytes"`
	Errors     []string `json:"errors"`
}

// SystemRestoreResult 还原结果。
type SystemRestoreResult struct {
	OK            bool     `json:"ok"`
	Message       string   `json:"message"`
	HKCU          bool     `json:"hkcu"`
	HKLM          bool     `json:"hklm"`
	Hosts         bool     `json:"hosts"`
	HostsBackedUp string   `json:"hostsBackedUp"`
	Errors        []string `json:"errors"`

	FixedCount   int      `json:"fixedCount"`   // 改写的环境变量路径数
	MissingCount int      `json:"missingCount"` // 找不到替代的路径数
	FixedLines   []string `json:"fixedLines"`   // 改写明细
	MissingLines []string `json:"missingLines"` // 失效明细
}

// SystemBackupInfo 当前 system 备份快照（始终只有 0 或 1 份）。
type SystemBackupInfo struct {
	Name       string `json:"name"`       // "system"
	Path       string `json:"path"`       // 备份目录绝对路径
	ModTime    string `json:"modTime"`    // 三个文件里最新的修改时间
	HKCU       bool   `json:"hkcu"`
	HKLM       bool   `json:"hklm"`
	Hosts      bool   `json:"hosts"`
	TotalBytes int64  `json:"totalBytes"`
}

// SystemPreviewResult 还原预览。
type SystemPreviewResult struct {
	ArchiveDir   string          `json:"archiveDir"`
	Items        []string        `json:"items"`
	PathItems    []EnvPathItem   `json:"pathItems"`    // 逐个环境变量路径的检查结果
	FixedCount   int             `json:"fixedCount"`   // 需要改写的条数
	MissingCount int             `json:"missingCount"` // 找不到替代、需人工处理的条数
	FixedLines   []string        `json:"fixedLines"`   // 改写明细「KEY: 原 → 新」
	MissingLines []string        `json:"missingLines"` // 失效明细「KEY: 原路径」
}

// EnvPathItem 环境变量里单个绝对路径的检查结果。
//
// 还原后如果目标机器没有源机器那种盘符，环境变量里的路径会全部失效
// （典型是 E 盘上的 GOROOT / MAVEN_HOME / CARGO_HOME）。
// 这里逐条判断：盘符不是 C/D 且本机不存在时，看 D 盘同路径在不在，在就改写。
type EnvPathItem struct {
	Scope   string `json:"scope"`   // HKCU / HKLM
	Key     string `json:"key"`     // 环境变量名（PATH 会带序号）
	Origin  string `json:"origin"`  // 原始路径
	Final   string `json:"final"`   // 最终路径（未改写时等于 Origin）
	Exists  bool   `json:"exists"`  // 本机存在
	Fixed   bool   `json:"fixed"`   // 已改写为其它盘符
	Missing bool   `json:"missing"` // 本机与兜底盘都没有
	Note    string `json:"note"`
}

// maxPathFixReport 预览里最多列出的明细条数（避免长 PATH 把弹窗刷爆）。
const maxPathFixReport = 60

// ==================== 环境变量路径兜底 ====================

// FixRegPaths 解析 .reg 文件内容，把所有带盘符的绝对路径按
// 计划任务同款规则改写（见 pathfix.go）：
//
//	C 盘 / D 盘        → 不处理
//	其它盘（典型 E:）  → 本机存在则保留；不存在则查 D 盘同路径，存在就改写
//	                     D 盘也没有 → 标记 Missing，交人工处理
//
// 同时覆盖 PATH 这类分号分隔的多段值。
// 返回改写后的 .reg 文本（仍是双反斜杠的 .reg 形态）与逐条明细。
func FixRegPaths(content string, scope string) (string, []EnvPathItem) {
	if content == "" {
		return content, nil
	}
	raw := denormalizeReg(content)

	lines := strings.Split(raw, "\n")
	var items []EnvPathItem
	changed := false

	for i, line := range lines {
		trimmed := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		key, val, ok := splitRegDataLine(trimmed)
		if !ok {
			continue
		}

		newVal, lineItems := fixRegValue(scope, key, val)
		if len(lineItems) == 0 {
			continue
		}
		items = append(items, lineItems...)
		if newVal != val {
			lines[i] = strings.Replace(line, `"`+val+`"`, `"`+newVal+`"`, 1)
			changed = true
		}
	}

	if !changed {
		return content, dedupeEnvPathItems(items)
	}
	return normalizeReg(strings.Join(lines, "\n")), dedupeEnvPathItems(items)
}

// fixRegValue 处理单个环境变量的值：可能是单路径，也可能是分号分隔的列表。
//
// 只回报「确实需要处理」的项：已改写（Fixed）或找不到替代（Missing）。
// 正常存在的路径不回传，避免把整条 PATH 的几十段全塞进预览。
func fixRegValue(scope, key, val string) (string, []EnvPathItem) {
	// PATH 类：含分号 → 逐段处理，保留空段（PATH 里空段代表当前目录）
	if strings.Contains(val, ";") {
		segs := strings.Split(val, ";")
		var items []EnvPathItem
		for j, seg := range segs {
			s := strings.TrimSpace(seg)
			if s == "" || !reAbsDrive.MatchString(s) {
				continue
			}
			fx := checkCommand(s)
			if !fx.Fixed && !fx.Missing {
				continue // 正常存在，不回报
			}
			items = append(items, envItemFrom(scope, fmt.Sprintf("%s[%d]", key, j+1), fx))
			if fx.Fixed {
				segs[j] = strings.Replace(seg, s, fx.Final, 1)
			}
		}
		return strings.Join(segs, ";"), items
	}

	// 单路径值
	if !reAbsDrive.MatchString(val) {
		return val, nil
	}
	fx := checkCommand(val)
	if !fx.Fixed && !fx.Missing {
		return val, nil // 正常存在，不回报
	}
	item := envItemFrom(scope, key, fx)
	if fx.Fixed {
		return fx.Final, []EnvPathItem{item}
	}
	return val, []EnvPathItem{item}
}

// envItemFrom 把底层 PathFix 转成环境变量维度的明细项。
func envItemFrom(scope, key string, fx PathFix) EnvPathItem {
	return EnvPathItem{
		Scope:   scope,
		Key:     key,
		Origin:  fx.Origin,
		Final:   fx.Final,
		Exists:  fx.Exists,
		Fixed:   fx.Fixed,
		Missing: fx.Missing,
		Note:    fx.Note,
	}
}

// splitRegDataLine 拆解 .reg 数据行： "Key"="Value"
// 返回 key / value（已去掉引号，\\\\ 未反转义，保持与文件一致的比较形态）。
func splitRegDataLine(line string) (key, val string, ok bool) {
	if line == "" || strings.HasPrefix(line, "[") || strings.HasPrefix(line, ";") ||
		strings.HasPrefix(line, "Windows Registry") {
		return "", "", false
	}
	eq := strings.Index(line, `"=`)
	if eq <= 0 {
		return "", "", false
	}
	k := strings.Trim(line[:eq], `"`)
	v := strings.TrimSpace(line[eq+2:])
	if !strings.HasPrefix(v, `"`) {
		return "", "", false // dword / hex 等非字符串值不处理
	}
	v = strings.Trim(v, `"`)
	if !strings.Contains(v, ":\\") && !strings.Contains(v, ":/") {
		return "", "", false
	}
	return k, v, true
}

// dedupeEnvPathItems 按 Scope+Key+Origin 去重，并限制明细条数。
func dedupeEnvPathItems(items []EnvPathItem) []EnvPathItem {
	seen := map[string]bool{}
	var out []EnvPathItem
	for _, it := range items {
		k := it.Scope + "|" + it.Key + "|" + it.Origin
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, it)
		if len(out) >= maxPathFixReport {
			break
		}
	}
	return out
}

// regPathReport 把明细汇总成预览用的报告文本。
func regPathReport(items []EnvPathItem) (fixed, missing []string, nFix, nMiss int) {
	for _, it := range items {
		switch {
		case it.Fixed:
			nFix++
			fixed = append(fixed, fmt.Sprintf("%s · %s: %s → %s", it.Scope, it.Key, it.Origin, it.Final))
		case it.Missing:
			nMiss++
			missing = append(missing, fmt.Sprintf("%s · %s: %s", it.Scope, it.Key, it.Origin))
		}
	}
	return
}

// ==================== .reg 文本编解码 ====================
//
// reg.exe 导出的文件是 UTF-16LE（带 BOM），路径里的分隔符被规范成双反斜杠。
// 要按 Windows 路径判断存在性，必须先把 \\ 还原成 \。

// denormalizeReg 把 .reg 文本里的 UNC 前缀占位与双反斜杠还原成普通 Windows 路径形式。
//
//	\\\\server\\share  →  \\server\share   （UNC 前缀，保序还原）
//	C:\\Windows         →  C:\Windows
func denormalizeReg(s string) string {
	const u = "\x00"
	r := strings.ReplaceAll(s, `\\?\`, u)
	r = strings.ReplaceAll(r, `\\`, `\`)
	r = strings.ReplaceAll(r, u, `\\?\`)
	return r
}

// normalizeReg 反向操作：把路径还原成 .reg 需要的双反斜杠形式。
func normalizeReg(s string) string {
	const u = "\x00"
	r := strings.ReplaceAll(s, `\\?\`, u)
	r = strings.ReplaceAll(r, `\`, `\\`)
	r = strings.ReplaceAll(r, u, `\\?\`)
	return r
}

// readRegFile 读取 .reg 文件并统一转成 UTF-8 文本。
// 复用 identity.go 的编码探测（UTF-16LE BOM / UTF-8 BOM / 合法 UTF-8 / GBK 兜底）。
func readRegFile(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	s, _ := decodeXMLBytes(raw)
	return s, nil
}

// writeRegFile 把 UTF-8 文本以 UTF-16LE + BOM 写回 .reg（reg.exe 要求的格式）。
func writeRegFile(path, content string) error {
	return os.WriteFile(path, encodeUTF16LE(content), 0o644)
}

// encodeUTF16LE 把 UTF-8 字符串编码为 UTF-16LE（带 BOM）。
func encodeUTF16LE(s string) []byte {
	units := utf16.Encode([]rune(s))
	out := make([]byte, 0, len(units)*2+2)
	out = append(out, 0xFF, 0xFE) // BOM
	for _, u := range units {
		out = append(out, byte(u), byte(u>>8))
	}
	return out
}

// ==================== 备份 ====================

// BackupSystem 导出环境变量与 Hosts 到 <exe-dir>\backup\system\（扁平覆盖）。
//
// HKLM / Hosts 需要管理员权限；非管理员会得到对应的 false，但不会失败。
// 同类型旧备份始终只保留一份（每次直接覆盖）。
func BackupSystem() SystemBackupResult {
	res := SystemBackupResult{}
	outDir := systemBackupDir()

	// 0. 清掉旧版残留的时间戳子目录（如 20260918_120000/），保持目录结构干净
	if exists(outDir) {
		entries, _ := os.ReadDir(outDir)
		for _, e := range entries {
			if e.IsDir() {
				_ = os.RemoveAll(filepath.Join(outDir, e.Name()))
			}
		}
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		res.Message = "创建 system 备份目录失败: " + err.Error()
		return res
	}
	res.OutDir = outDir

	script := strings.ReplaceAll(backupSystemShell, "__DEST__", outDir)
	raw, err := psRunShell(script)
	if err != nil {
		res.Errors = append(res.Errors, "PowerShell 失败: "+err.Error())
		res.Message = "备份脚本执行失败"
		return res
	}

	var info struct {
		HKCU_OK  bool `json:"HKCU_OK"`
		HKLM_OK  bool `json:"HKLM_OK"`
		Hosts_OK bool `json:"Hosts_OK"`
	}
	if jerr := json.Unmarshal(raw, &info); jerr != nil {
		res.Errors = append(res.Errors, "解析 PowerShell 输出失败: "+jerr.Error())
	}

	res.HKCU = info.HKCU_OK
	res.HKLM = info.HKLM_OK
	res.Hosts = info.Hosts_OK
	res.HKCUBytes = fileSizeInt(filepath.Join(outDir, "HKCU_Environment.reg"))
	res.HKLMBytes = fileSizeInt(filepath.Join(outDir, "HKLM_Environment.reg"))
	res.HostsBytes = fileSizeInt(filepath.Join(outDir, "hosts"))
	res.TotalBytes = int64(res.HKCUBytes + res.HKLMBytes + res.HostsBytes)

	if !res.HKCU && !res.HKLM && !res.Hosts {
		res.Message = "三项全失败 —— 请检查 PowerShell 权限"
		return res
	}
	res.OK = true

	parts := []string{}
	if res.HKCU {
		parts = append(parts, "HKCU 环境变量")
	}
	if res.HKLM {
		parts = append(parts, "HKLM 环境变量")
	} else if !IsAdmin() {
		parts = append(parts, "HKLM ⚠无管理员权限")
	}
	if res.Hosts {
		parts = append(parts, "Hosts")
	} else if !IsAdmin() {
		parts = append(parts, "Hosts ⚠无管理员权限")
	}
	res.Message = fmt.Sprintf("备份完成：%s -> %s", strings.Join(parts, " / "), outDir)
	return res
}

// fileSizeInt 返回 int 字节数（结果字段友好）。
func fileSizeInt(p string) int {
	return int(fileSize(p))
}

// ==================== 列出当前备份 ====================

// ListSystemBackups 始终返回 0 或 1 份（扁平结构，无多版本）。
// 保留数组形式只是为了与前端生成的 bindings models 兼容。
func ListSystemBackups() []SystemBackupInfo {
	dir := systemBackupDir()
	if !exists(dir) {
		return nil
	}
	hkcu := exists(filepath.Join(dir, "HKCU_Environment.reg"))
	hklm := exists(filepath.Join(dir, "HKLM_Environment.reg"))
	hosts := exists(filepath.Join(dir, "hosts"))
	if !hkcu && !hklm && !hosts {
		return nil
	}

	info := SystemBackupInfo{
		Name:  "system",
		Path:  dir,
		HKCU:  hkcu,
		HKLM:  hklm,
		Hosts: hosts,
	}
	// 三个文件的最新修改时间 + 总字节
	var latestMod time.Time
	if hkcu {
		if fi, err := os.Stat(filepath.Join(dir, "HKCU_Environment.reg")); err == nil {
			if fi.ModTime().After(latestMod) {
				latestMod = fi.ModTime()
			}
			info.TotalBytes += fi.Size()
		}
	}
	if hklm {
		if fi, err := os.Stat(filepath.Join(dir, "HKLM_Environment.reg")); err == nil {
			if fi.ModTime().After(latestMod) {
				latestMod = fi.ModTime()
			}
			info.TotalBytes += fi.Size()
		}
	}
	if hosts {
		if fi, err := os.Stat(filepath.Join(dir, "hosts")); err == nil {
			if fi.ModTime().After(latestMod) {
				latestMod = fi.ModTime()
			}
			info.TotalBytes += fi.Size()
		}
	}
	if !latestMod.IsZero() {
		info.ModTime = latestMod.Format("2006-01-02 15:04:05")
	}
	return []SystemBackupInfo{info}
}

// ==================== 预览 ====================

// PreviewSystemRestore 预览还原将改动的项，含环境变量路径的跨盘符兜底结果。
// archiveDir 为空时默认 <exe-dir>\backup\system\。
func PreviewSystemRestore(archiveDir string) SystemPreviewResult {
	if archiveDir == "" {
		archiveDir = systemBackupDir()
	}
	out := SystemPreviewResult{ArchiveDir: archiveDir}
	if !exists(archiveDir) {
		return out
	}
	if exists(filepath.Join(archiveDir, "HKCU_Environment.reg")) {
		out.Items = append(out.Items, "HKCU 用户环境变量（reg import，无需管理员）")
	}
	if exists(filepath.Join(archiveDir, "HKLM_Environment.reg")) {
		out.Items = append(out.Items, "HKLM 系统环境变量（reg import，需管理员）")
	}
	if exists(filepath.Join(archiveDir, "hosts")) {
		out.Items = append(out.Items, "Hosts 文件（覆盖前会备份当前 Hosts 为 .backup_<时间戳>）")
	}

	items := collectEnvPathItems(archiveDir)
	out.PathItems = items
	out.FixedLines, out.MissingLines, out.FixedCount, out.MissingCount = regPathReport(items)
	return out
}

// collectEnvPathItems 读备份里的两份 .reg，汇总需要改写 / 找不到替代的路径。
func collectEnvPathItems(archiveDir string) []EnvPathItem {
	var all []EnvPathItem
	if p := filepath.Join(archiveDir, "HKCU_Environment.reg"); exists(p) {
		if s, err := readRegFile(p); err == nil {
			_, items := FixRegPaths(s, "HKCU")
			all = append(all, items...)
		}
	}
	if p := filepath.Join(archiveDir, "HKLM_Environment.reg"); exists(p) {
		if s, err := readRegFile(p); err == nil {
			_, items := FixRegPaths(s, "HKLM")
			all = append(all, items...)
		}
	}
	return all
}

// patchedRegDir 把备份里需要改写的 .reg 落到临时目录，返回目录路径。
//
// 不改动备份原件（备份是可复用的基线），改写结果写临时文件后再导入。
// 若没有任何改写，返回空串，调用方直接用原备份目录。
func patchedRegDir(archiveDir string) (string, []EnvPathItem, error) {
	items := collectEnvPathItems(archiveDir)
	needFix := false
	for _, it := range items {
		if it.Fixed {
			needFix = true
			break
		}
	}
	if !needFix {
		return "", items, nil
	}

	tmp := filepath.Join(os.TempDir(), "pc-migrate_envfix")
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return "", items, err
	}

	for _, name := range []string{"HKCU_Environment.reg", "HKLM_Environment.reg"} {
		src := filepath.Join(archiveDir, name)
		dst := filepath.Join(tmp, name)
		if !exists(src) {
			_ = os.Remove(dst)
			continue
		}
		content, err := readRegFile(src)
		if err != nil {
			return "", items, err
		}
		scope := "HKCU"
		if strings.HasPrefix(name, "HKLM") {
			scope = "HKLM"
		}
		patched, _ := FixRegPaths(content, scope)
		if err := writeRegFile(dst, patched); err != nil {
			return "", items, err
		}
	}
	return tmp, items, nil
}

// ==================== 还原 ====================

// RestoreSystem 还原环境变量与 Hosts 到系统。
//
// archiveDir 为空时默认 <exe-dir>\backup\system\。
// HKLM / Hosts 需要管理员权限；HKCU 不需要。
// 还原 Hosts 前会自动备份当前 Hosts 到 .backup_<时间戳>。
//
// 导入前会先把环境变量里失效的绝对路径做跨盘符兜底（E: → D:，规则同计划任务），
// 改写结果写在临时 .reg 里导入，备份原件保持不动。
func RestoreSystem(archiveDir string) SystemRestoreResult {
	res := SystemRestoreResult{}
	if archiveDir == "" {
		archiveDir = systemBackupDir()
	}
	if !exists(archiveDir) {
		res.Message = "备份目录不存在"
		return res
	}

	// 0. 环境变量路径兜底：有改写就生成临时 .reg 用于导入
	importDir := archiveDir
	patchedDir, pathItems, perr := patchedRegDir(archiveDir)
	if perr != nil {
		res.Errors = append(res.Errors, "环境变量路径预处理失败: "+perr.Error())
	}
	if patchedDir != "" {
		importDir = patchedDir
	}
	res.FixedLines, res.MissingLines, res.FixedCount, res.MissingCount = regPathReport(pathItems)

	script := strings.ReplaceAll(restoreSystemShell, "__SRC__", importDir)
	raw, err := psRunShell(script)
	if err != nil {
		res.Errors = append(res.Errors, "PowerShell 失败: "+err.Error())
		res.Message = "还原脚本执行失败"
		return res
	}

	var rows []struct {
		Name       string `json:"name"`
		OK         bool   `json:"ok"`
		Missing    bool   `json:"missing"`
		BackupPath string `json:"backupPath"`
	}
	if jerr := json.Unmarshal(raw, &rows); jerr != nil {
		res.Errors = append(res.Errors, "解析 PowerShell 输出失败: "+jerr.Error())
	}

	parts := []string{}
	for _, r := range rows {
		switch r.Name {
		case "HKCU_Environment":
			res.HKCU = r.OK
			if r.OK {
				parts = append(parts, "HKCU ✓")
			} else if r.Missing {
				parts = append(parts, "HKCU（备份中无）")
			} else {
				parts = append(parts, "HKCU ✗")
				res.Errors = append(res.Errors, "HKCU 环境变量还原失败")
			}
		case "HKLM_Environment":
			res.HKLM = r.OK
			if r.OK {
				parts = append(parts, "HKLM ✓")
			} else if r.Missing {
				parts = append(parts, "HKLM（备份中无）")
			} else {
				parts = append(parts, "HKLM ✗（需管理员）")
				res.Errors = append(res.Errors, "HKLM 环境变量还原失败（需以管理员身份运行）")
			}
		case "Hosts":
			res.Hosts = r.OK
			res.HostsBackedUp = r.BackupPath
			if r.OK {
				parts = append(parts, "Hosts ✓")
			} else if r.Missing {
				parts = append(parts, "Hosts（备份中无）")
			} else {
				parts = append(parts, "Hosts ✗（需管理员）")
				res.Errors = append(res.Errors, "Hosts 还原失败（需以管理员身份运行）")
			}
		}
	}

	if res.FixedCount > 0 {
		parts = append(parts, fmt.Sprintf("路径已改写 %d 条", res.FixedCount))
	}
	if res.MissingCount > 0 {
		parts = append(parts, fmt.Sprintf("⚠ 路径失效 %d 条", res.MissingCount))
	}

	res.OK = res.HKCU || res.HKLM || res.Hosts
	res.Message = "还原完成：" + strings.Join(parts, " / ")
	return res
}