package core

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"golang.org/x/sys/windows/registry"
)

// DoBackup 把分组下所有任务导出到 <磁盘根>\backup\<分组名>\
func DoBackup(group string) BackupResult {
	res := BackupResult{Group: group}
	if strings.TrimSpace(group) == "" {
		res.Message = "分组名不能为空"
		return res
	}

	// 1. 一键备份时本机可能没有该分组，先确认有任务再清理旧备份。
	tasks, err := ListTasks(group)
	if err != nil {
		// 分组不存在是正常情况（新机器尚未建立计划任务），只提示跳过，
		// 不算备份失败；同时保留已有备份，避免把旧备份清掉。
		if errors.Is(err, registry.ErrNotExist) {
			res.OK = true
			res.Message = fmt.Sprintf("分组 %s 不存在，已跳过", group)
			res.Skipped = []string{"本机没有该分组，保留原有备份"}
			return res
		}
		res.Message = err.Error()
		return res
	}
	if len(tasks) == 0 {
		res.Message = fmt.Sprintf("分组 %s 下没有任务", group)
		return res
	}

	// 2. 建立输出目录（固定 <磁盘根>\backup\<分组名>）
	outDir := filepath.Join(BackupRoot, safeFileName(strings.Trim(group, `\`)))
	if err := os.RemoveAll(outDir); err != nil {
		res.Message = "清理旧任务备份失败: " + err.Error()
		return res
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		res.Message = "创建备份目录失败: " + err.Error()
		return res
	}
	res.OutDir = outDir
	res.Total = len(tasks)

	// 3. 逐任务导出 XML（走 PowerShell，绕开 schtasks 黑名单）
	csvRows := [][]string{{"TaskName", "TaskPath", "XmlFile"}}
	g := strings.Trim(group, `\`)

	for _, t := range tasks {
		// 让 PowerShell 直接写 UTF-8 文件，避免管道编码（GBK）污染
		fileName := safeFileName(t.Name) + ".xml"
		filePath := filepath.Join(outDir, fileName)

		if err := exportTaskXML(t.Name, `\`+g+`\`, filePath); err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: %v", t.Name, err))
			continue
		}

		// 读回来做编码规范化：去掉 BOM、修正声明、必要时 GBK→UTF-8
		xmlText, err := ReadXML(filePath)
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: 读取失败 %v", t.Name, err))
			continue
		}
		if !strings.Contains(xmlText, "<Task") {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: 内容不是有效任务 XML", t.Name))
			continue
		}
		// 回写为规范 UTF-8（无 BOM）
		if err := os.WriteFile(filePath, []byte(xmlText), 0o644); err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: 写文件失败 %v", t.Name, err))
			continue
		}

		// 路径自检：源机器上命令不存在说明这个任务本来就是坏的，只提示不改写
		if _, fx := FixCommandPath(xmlText); fx != nil && fx.Missing {
			res.PathLost = append(res.PathLost, fmt.Sprintf("%s → %s", t.Name, fx.Origin))
		}

		res.Files = append(res.Files, fileName)
		res.Succeeded++
		csvRows = append(csvRows, []string{t.Name, `\` + g + `\` + t.Name, fileName})
	}

	// 4. 写清单
	writeCSV(filepath.Join(outDir, "_list.csv"), csvRows)

	// 5. 写元信息
	writeMeta(outDir, group, res.Succeeded)

	res.OK = res.Succeeded > 0
	if res.OK {
		res.Message = fmt.Sprintf("备份完成：%d/%d 个任务 -> %s", res.Succeeded, res.Total, outDir)
	} else {
		res.Message = "备份失败，所有任务均导出出错"
	}
	return res
}

// DoRestore 从备份目录还原分组。
// sourceDir 为空则用默认 <磁盘根>\backup\<分组名>。
func DoRestore(group, sourceDir string) RestoreResult {
	res := RestoreResult{Group: group}

	// 注册到根任务库需要管理员权限，提前拦下来，避免点了没反应
	if !IsAdmin() {
		res.Message = "还原需要管理员权限：请右键程序 → 以管理员身份运行"
		return res
	}

	dir := sourceDir
	if strings.TrimSpace(dir) == "" {
		dir = filepath.Join(BackupRoot, safeFileName(strings.Trim(group, `\`)))
	}
	res.SourceDir = dir

	files, _ := filepath.Glob(filepath.Join(dir, "*.xml"))
	if len(files) == 0 {
		res.Message = fmt.Sprintf("目录 %s 下没有找到 XML 备份文件", dir)
		return res
	}
	sort.Strings(files)
	res.Total = len(files)

	target := CurrentUser()
	g := strings.Trim(group, `\`)

	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".xml")
		// 文件名可能被 safeFileName 处理过，优先从 XML 的 URI 取原始任务名
		// 读取并规范化编码（兼容 UTF-8 / GBK / UTF-16 的旧备份）
		xmlText, err := ReadXML(f)
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: 读取失败 %v", name, err))
			continue
		}

		// 原始任务名以 XML 里的 URI 为准（文件名可能被 safeFileName 改过）
		realName := name
		if p := taskPathFromXML(xmlText); p != "" {
			if i := strings.LastIndex(p, `\`); i >= 0 && i < len(p)-1 {
				realName = p[i+1:]
			}
		}
		tn := `\` + g + `\` + realName

		// 改写 SID：源机器 SID → 本机账户
		fixed, _ := RewriteSID(xmlText, target)

		// 路径自检：E 盘等数据盘上的程序在新机器常常不存在，
		// 不存在时改查 D 盘相同路径，避免注册成功却跑不起来。
		fixed, fx := FixCommandPath(fixed)
		if fx != nil {
			switch {
			case fx.Fixed:
				res.PathFixed = append(res.PathFixed,
					fmt.Sprintf("%s → %s → %s", realName, fx.Origin, fx.Final))
			case fx.Missing:
				res.PathLost = append(res.PathLost, fmt.Sprintf("%s → %s", realName, fx.Origin))
			}
		}

		// 需要密码的任务记录下来
		if strings.Contains(xmlText, "<LogonType>Password</LogonType>") {
			res.NeedPwd = append(res.NeedPwd, realName)
		}

		// 统一生成 UTF-16LE 文件（声明也是 UTF-16）：
		// - schtasks /xml 要求 UTF-16
		// - Register-ScheduledTask 的 COM 接口也要求 UTF-16 声明
		tmp16 := filepath.Join(os.TempDir(), "tm_"+safeFileName(realName)+".u16.xml")
		if err := writeUTF16File(tmp16, fixed); err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: 写临时文件失败 %v", realName, err))
			continue
		}

		var lastErr string

		// 主路径：schtasks /create
		if _, err := runSchtasks("/create", "/tn", tn, "/xml", tmp16, "/f"); err == nil {
			os.Remove(tmp16)
			res.Succeeded++
			continue
		} else {
			lastErr = strings.TrimSpace(err.Error())
		}

		// 回退：PowerShell Register-ScheduledTask
		if err := registerViaPS(realName, `\`+g+`\`, tmp16, target); err == nil {
			os.Remove(tmp16)
			res.Succeeded++
			continue
		} else {
			psErr := strings.TrimSpace(err.Error())
			// 优先展示 PowerShell 的错误（通常更具体）
			if psErr != "" {
				lastErr = psErr
			}
		}

		os.Remove(tmp16)
		if len(lastErr) > 220 {
			lastErr = lastErr[:220] + "…"
		}
		res.Errors = append(res.Errors, fmt.Sprintf("%s: %s", realName, lastErr))
	}

	res.OK = res.Succeeded > 0
	if res.OK {
		res.Message = fmt.Sprintf("还原完成：%d/%d 个任务", res.Succeeded, res.Total)
	} else {
		res.Message = "还原失败，所有任务均注册出错"
	}
	return res
}

// PreviewRestore 预览还原改写情况，不实际注册。
func PreviewRestore(group, sourceDir string) []PreviewItem {
	dir := sourceDir
	if strings.TrimSpace(dir) == "" {
		dir = filepath.Join(BackupRoot, safeFileName(strings.Trim(group, `\`)))
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.xml"))
	sort.Strings(files)

	target := CurrentUser()
	g := strings.Trim(group, `\`)
	var out []PreviewItem

	for _, f := range files {
		xml, err := ReadXML(f)
		if err != nil {
			continue
		}

		name := strings.TrimSuffix(filepath.Base(f), ".xml")
		if p := taskPathFromXML(xml); p != "" {
			name = p[strings.LastIndex(p, `\`)+1:]
		}

		_, notes := RewriteSID(xml, target)

		// 路径自检（与还原走同一套逻辑，所见即所得）
		_, fx := FixCommandPath(xml)
		item := PreviewItem{
			TaskName: name,
			TaskPath: `\` + g + `\` + name,
			Notes:    notes,
			NeedPwd:  strings.Contains(xml, "<LogonType>Password</LogonType>"),
			Command:  commandFromXML(xml),
		}
		if fx != nil {
			item.Paths = []PathFix{*fx}
			item.CmdExists = fx.Exists
			item.CmdNote = fx.Note
			if fx.Fixed {
				item.CmdFix = fx.Final
			}
		}
		out = append(out, item)
	}
	return out
}

// ListBackups 列出 <磁盘根>\backup 下已有的备份分组。
func ListBackups() []BackupInfo {
	entries, err := os.ReadDir(BackupRoot)
	if err != nil {
		return nil
	}

	var out []BackupInfo
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(BackupRoot, e.Name())
		n := countXML(dir)
		if n == 0 {
			continue
		}
		info := BackupInfo{
			Group:     e.Name(),
			Dir:       dir,
			XmlCount:  n,
			CanResume: true,
		}
		if fi, err := e.Info(); err == nil {
			info.ModTime = fi.ModTime().Format("2006-01-02 15:04")
		}
		out = append(out, info)
	}
	return out
}

// ==================== 辅助 ====================

func writeCSV(path string, rows [][]string) {
	f, err := os.Create(path)
	if err != nil {
		return
	}
	defer f.Close()
	w := csv.NewWriter(f)
	_ = w.WriteAll(rows)
	w.Flush()
}

// writeMeta 写备份元信息，方便日后溯源。
func writeMeta(dir, group string, count int) {
	content := fmt.Sprintf(`备份时间: %s
源分组:   %s
任务数:   %d
备份工具: pc-migrate (Wails GUI)

说明:
  - 每个 .xml 是一个任务的完整定义（触发器/动作/设置）
  - _list.csv 是任务清单
  - 还原时请在本工具里选择该分组，或执行:
      pc-migrate-import.exe -in "%s" -group "%s"
  - 注意: XML 中的 SID 与程序绝对路径不会自动适配新机器
`,
		time.Now().Format("2006-01-02 15:04:05"), group, count, dir, group)
	_ = os.WriteFile(filepath.Join(dir, "_meta.txt"), []byte(content), 0o644)
}
