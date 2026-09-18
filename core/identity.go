package core

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
)

var reUserID = regexp.MustCompile(`<UserId>([^<]*)</UserId>`)

// CurrentUser 返回当前登录用户名（DOMAIN\user 形式）。
func CurrentUser() string {
	domain := os.Getenv("USERDOMAIN")
	user := os.Getenv("USERNAME")
	if domain != "" {
		return domain + `\` + user
	}
	return user
}

// RewriteSID 按规则改写 XML 中的 <UserId>，让备份可跨机器还原。
//
//   - S-1-5-18 / S-1-5-19 / S-1-5-20  系统内置账户，跨机通用，保留
//   - S-1-5-21-*                      源机器用户 SID，替换为目标账户
//   - 其它（域账户等）                 保留，提示可能需补密码
func RewriteSID(xml, targetUser string) (string, []string) {
	var notes []string

	out := reUserID.ReplaceAllStringFunc(xml, func(m string) string {
		sub := reUserID.FindStringSubmatch(m)
		if len(sub) < 2 {
			return m
		}
		sid := strings.TrimSpace(sub[1])

		switch {
		case sid == "S-1-5-18" || sid == "S-1-5-19" || sid == "S-1-5-20":
			notes = append(notes, fmt.Sprintf("保留内置账户 %s", sid))
			return m

		case strings.HasPrefix(sid, "S-1-5-21-"):
			notes = append(notes, fmt.Sprintf("用户 SID %s → %s", sid, targetUser))
			return "<UserId>" + targetUser + "</UserId>"

		default:
			notes = append(notes, fmt.Sprintf("保留账户 %s（可能需补密码）", sid))
			return m
		}
	})
	return out, notes
}

// ReadXML 读取一个计划任务 XML 文件，返回规范化的 UTF-8 文本。
//
// 备份文件在历史上可能是以下几种编码（本机实测踩过坑）：
//   - UTF-8 带/不带 BOM          → 正常
//   - GBK（本地代码页）无 BOM     → PowerShell 管道输出直接落盘的产物，需转码
//   - UTF-16LE 带 BOM            → schtasks 导出的原始格式
//
// 这里统一检测并转成 UTF-8，同时把 XML 声明里的 encoding 改成 UTF-8，
// 保证「声明」与「实际字节」一致 —— 不一致正是之前导入乱码的根因。
func ReadXML(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	s, enc := decodeXMLBytes(raw)
	_ = enc

	// 声明与实际编码对齐
	s = normalizeDecl(s)
	return s, nil
}

// decodeXMLBytes 检测字节流编码并解码为 UTF-8 字符串。
func decodeXMLBytes(raw []byte) (string, string) {
	// 1. UTF-16LE BOM (FF FE)
	if len(raw) >= 2 && raw[0] == 0xFF && raw[1] == 0xFE {
		return decodeUTF16LE(raw[2:]), "utf-16le"
	}
	// 2. UTF-8 BOM (EF BB BF)
	if len(raw) >= 3 && raw[0] == 0xEF && raw[1] == 0xBB && raw[2] == 0xBF {
		return string(raw[3:]), "utf-8-bom"
	}
	// 3. 无 BOM：先看是否像 UTF-16LE（ASCII 字符后跟 0x00）
	if looksLikeUTF16LE(raw) {
		return decodeUTF16LE(raw), "utf-16le-nobom"
	}
	// 4. 合法 UTF-8？
	if utf8.Valid(raw) {
		return string(raw), "utf-8"
	}
	// 5. 剩下按 GBK 处理（PowerShell 管道直写的产物）
	s, err := simplifiedchinese.GBK.NewDecoder().Bytes(raw)
	if err == nil {
		return string(s), "gbk"
	}
	// 兜底：原样返回
	return string(raw), "unknown"
}

// looksLikeUTF16LE 粗略判断：前若干字节中奇数位大量为 0。
func looksLikeUTF16LE(raw []byte) bool {
	n := len(raw)
	if n < 20 {
		return false
	}
	limit := 100
	if n < limit {
		limit = n
	}
	zero := 0
	for i := 1; i < limit; i += 2 {
		if raw[i] == 0 {
			zero++
		}
	}
	return zero > limit/3
}

// decodeUTF16LE 把 UTF-16LE 字节流转成字符串。
func decodeUTF16LE(b []byte) string {
	if len(b)%2 == 1 {
		b = b[:len(b)-1]
	}
	u := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		u = append(u, uint16(b[i])|uint16(b[i+1])<<8)
	}
	return string(utf16.Decode(u))
}

// normalizeDecl 把 XML 声明的 encoding 统一改成 UTF-8（内容已是 UTF-8）。
func normalizeDecl(s string) string {
	return reDecl.ReplaceAllStringFunc(s, func(m string) string {
		return `<?xml version="1.0" encoding="UTF-8"?>`
	})
}

var reDecl = regexp.MustCompile(`<\?xml[^>]*\?>`)

// writeUTF16File 把 XML 以 UTF-16LE + BOM 写入。
// schtasks /xml 要求 Unicode 编码，喂 UTF-8 会报「无法加载 XML」或中文乱码。
// 注意：入参必须是已正确解码的 UTF-8 字符串。
func writeUTF16File(path, content string) error {
	// 声明里的 encoding 也要跟着改成 UTF-16，保持声明与字节一致
	if content != "" {
		content = reDecl.ReplaceAllStringFunc(content, func(m string) string {
			return `<?xml version="1.0" encoding="UTF-16"?>`
		})
	}
	codeUnits := utf16.Encode([]rune(content))
	buf := make([]byte, 0, len(codeUnits)*2+2)
	buf = append(buf, 0xFF, 0xFE) // BOM
	for _, cu := range codeUnits {
		buf = append(buf, byte(cu), byte(cu>>8))
	}
	return os.WriteFile(path, buf, 0o644)
}
