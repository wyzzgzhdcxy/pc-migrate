package core

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

// execPS 执行 PowerShell 表达式并返回 stdout。
// 优先 pwsh (PowerShell 7)，回落 powershell。
//
// 注意：通过管道捕获的 PowerShell 输出是本地代码页（中文系统 GBK），
// 直接当 UTF-8 用会导致中文乱码 —— 这是之前备份乱码的根因。
// 需要取回文本内容时请用 execPSUTF8 或让 PowerShell 直接写文件。
func execPS(script string) (string, error) {
	return execPSRaw(script)
}

func execPSRaw(script string) (string, error) {
	cmd := exec.Command(findPowerShell(),
		"-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

	var buf strings.Builder
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		return buf.String(), fmt.Errorf("%w: %s", err, strings.TrimSpace(buf.String()))
	}
	return buf.String(), nil
}

// execPSUTF8 执行 PowerShell，把输出编码强制设为 UTF-8 后再返回。
// 在脚本前注入 [Console]::OutputEncoding 设置，使管道输出为 UTF-8 字节。
func execPSUTF8(script string) (string, error) {
	wrapped := "[Console]::OutputEncoding=[System.Text.Encoding]::UTF8;" + script
	return execPSRaw(wrapped)
}

// exportTaskXML 让 PowerShell 把任务 XML 直接写到 UTF-8 文件。
//
// 这是最可靠的导出方式：编码完全由 PowerShell 的 Out-File -Encoding utf8 控制，
// 不经过管道，彻底避免 GBK/UTF-8 错乱。
//
// 返回错误时说明该任务导出失败（分组名或任务名不存在等）。
func exportTaskXML(taskName, taskPath, outFile string) error {
	// Out-File -Encoding utf8：PS5.1 带 BOM，PS7 无 BOM，读取时统一处理
	script := fmt.Sprintf(
		"$ErrorActionPreference='Stop';"+
			"Export-ScheduledTask -TaskName %s -TaskPath %s "+
			"| Out-File -FilePath %s -Encoding utf8",
		sq(taskName), sq(taskPath), sq(outFile))

	_, err := execPSRaw(script)
	if err != nil {
		return err
	}
	// 确认文件真的生成且非空
	fi, err := os.Stat(outFile)
	if err != nil {
		return fmt.Errorf("导出文件未生成: %w", err)
	}
	if fi.Size() == 0 {
		return fmt.Errorf("导出文件为空")
	}
	return nil
}

// registerViaPS 用 PowerShell 的 Register-ScheduledTask 注册任务。
// 作为 schtasks 的回退通道：不依赖 schtasks.exe，且能拿到详细错误。
//
// 注意：Task Scheduler 的 COM 接口要求 XML 声明为 encoding="UTF-16"，
// 否则报「无法切换编码」。因此这里必须用 -Encoding Unicode 读取
// UTF-16LE 文件（由 writeUTF16File 生成）。
func registerViaPS(taskName, taskPath, xmlFileUTF16 string, user string) error {
	userClause := ""
	if user != "" {
		userClause = fmt.Sprintf(" -User %s", sq(user))
	}
	script := fmt.Sprintf(
		"$ErrorActionPreference='Stop';"+
			"$x = Get-Content -LiteralPath %s -Raw -Encoding Unicode;"+
			"Register-ScheduledTask -Xml $x -TaskName %s -TaskPath %s%s -Force",
		sq(xmlFileUTF16), sq(taskName), sq(taskPath), userClause)

	out, err := execPSRaw(script)
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(out))
	}
	return nil
}

var psCache string

func findPowerShell() string {
	if psCache != "" {
		return psCache
	}
	candidates := []string{
		`C:\Program Files\PowerShell\7\pwsh.exe`,
		`C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`,
	}
	for _, c := range candidates {
		if exists(c) {
			psCache = c
			return c
		}
	}
	// 兜底：交给 PATH
	if p, err := exec.LookPath("pwsh.exe"); err == nil {
		psCache = p
		return p
	}
	psCache = "powershell.exe"
	return psCache
}

// sq 把字符串转成 PowerShell 单引号字面量。
func sq(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// schtasks 是否可用（被沙箱黑名单拦截时会失败）。
func schtasksAvailable() bool {
	cmd := exec.Command("schtasks", "/?")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run() == nil
}

// IsAdmin 判断当前进程是否具备管理员权限。
// 还原（注册到根任务库）必须有管理员权限，否则 schtasks 会静默失败。
func IsAdmin() bool {
	// 尝试打开只有管理员能写的注册表键
	k, err := registry.OpenKey(registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Windows\CurrentVersion\Run`,
		registry.ALL_ACCESS)
	if err != nil {
		return false
	}
	k.Close()
	return true
}

// runSchtasks 执行 schtasks 命令。
func runSchtasks(args ...string) (string, error) {
	cmd := exec.Command("schtasks", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

	var buf strings.Builder
	cmd.Stdout = &buf
	cmd.Stderr = &buf

	err := cmd.Run()
	out := strings.ReplaceAll(buf.String(), "\r\n", "\n")
	if err != nil {
		return out, fmt.Errorf("schtasks %s 失败: %w\n%s",
			strings.Join(args, " "), err, strings.TrimSpace(out))
	}
	return out, nil
}
