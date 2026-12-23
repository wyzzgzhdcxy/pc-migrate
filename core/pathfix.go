package core

import (
	"fmt"
	"regexp"
	"strings"
)

// ==================== 命令路径自检 ====================
//
// 跨机器还原时，XML 里写死的程序路径经常失效——源机器的 E 盘在新机器上可能
// 根本不存在，或者程序装到了别的地方。任务能注册成功，但到点就是跑不起来。
//
// 规则刻意保持简单（不做全盘搜索、不猜目录）：
//
//	命令在 C 盘 / D 盘  → 不处理（系统盘与默认数据盘，跨机一般一致）
//	命令在其它盘（典型 E:）
//	    原路径存在     → 原样保留
//	    原路径不存在   → 看 D 盘相同路径：
//	                      存在   → 换成 D 盘
//	                      不存在 → 报错提示，交人工处理

var reAbsDrive = regexp.MustCompile(`^[A-Za-z]:[\\/]`)

// FallbackDrive 兜底盘符：其它盘上的路径失效时，改查这个盘。
const FallbackDrive = "D:"

// PathFix 一条命令路径的检查/改写结果
type PathFix struct {
	Kind    string `json:"kind"`    // 恒为 Command
	Origin  string `json:"origin"`  // 原始路径
	Final   string `json:"final"`   // 最终路径（未改写时等于 Origin）
	Exists  bool   `json:"exists"`  // 原始路径在本机是否存在
	Fixed   bool   `json:"fixed"`   // 是否已改写为 D 盘路径
	Missing bool   `json:"missing"` // 本机与 D 盘都没有，需人工处理
	Note    string `json:"note"`    // 说明
}

// FixCommandPath 检查并按需改写 XML 里的 <Command>。
// 返回改写后的 XML 与检查结果（XML 中没有可执行路径时结果为 nil）。
func FixCommandPath(xml string) (string, *PathFix) {
	m := reCommand.FindStringSubmatch(xml)
	if len(m) < 2 {
		return xml, nil
	}

	raw := m[1]
	cmd := strings.Trim(raw, `"`)
	if cmd == "" {
		return xml, nil
	}

	fx := checkCommand(cmd)
	if !fx.Fixed {
		return xml, &fx
	}

	// 改写：只替换 <Command> 内部文本，保留原有引号包裹
	newRaw := strings.Replace(raw, cmd, fx.Final, 1)
	out := reCommand.ReplaceAllStringFunc(xml, func(string) string {
		return "<Command>" + newRaw + "</Command>"
	})
	return out, &fx
}

// checkCommand 按上面的规则检查单个命令路径。
func checkCommand(cmd string) PathFix {
	fx := PathFix{Kind: "Command", Origin: cmd, Final: cmd}

	// 非绝对路径：系统命令（schtasks.exe）、含环境变量（%windir%）等，无法判断
	if !reAbsDrive.MatchString(cmd) {
		fx.Exists = true
		fx.Note = "非绝对路径（系统命令或含环境变量），跳过检查"
		return fx
	}

	drive := strings.ToUpper(cmd[:1])

	// C / D 盘不做改写
	if drive == "C" || drive == strings.ToUpper(FallbackDrive[:1]) {
		if exists(cmd) {
			fx.Exists = true
			fx.Note = "路径存在"
		} else {
			fx.Note = fmt.Sprintf("路径不存在（%s 盘不做自动改写）", drive)
		}
		return fx
	}

	if exists(cmd) {
		fx.Exists = true
		fx.Note = "路径存在"
		return fx
	}

	// 原盘符上没有 → 看 D 盘相同路径
	alt := FallbackDrive + cmd[2:]
	if exists(alt) {
		fx.Fixed = true
		fx.Final = alt
		fx.Note = fmt.Sprintf("原路径不存在，已改用 %s", alt)
		return fx
	}

	fx.Missing = true
	fx.Note = fmt.Sprintf("路径不存在，%s 盘也没有 %s", FallbackDrive, cmd[2:])
	return fx
}
