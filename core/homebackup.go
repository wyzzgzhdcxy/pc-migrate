package core

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ==================== 主目录备份还原 ====================
//
// 备份目录结构与源主目录结构保持一致：
//
//	<磁盘根>\backup\home_<用户>\
//	├── .gitconfig                  ← 顶层点开头文件，直接平铺在根下
//	├── .gitignore
//	├── .ssh\                       ← .ssh 整个目录
//	│   ├── id_rsa
//	│   └── ...
//	├── .m2\                        ← Maven 全局配置
//	│   ├── settings.xml
//	│   └── toolchains.xml
//	├── .gradle\                    ← Gradle 全局配置
//	│   ├── gradle.properties
//	│   └── init.d\
//	│       └── my.gradle
//	├── _list.csv                   ← 清单（元信息）
//	└── _meta.txt                   ← 元信息
//
// 还原时，每个备份内文件的 dst = home + 该文件相对备份根的路径，
// 正好对应主目录的原始位置。无需"映射"逻辑。

const (
	homeBackupPrefix = "home_"

	// dotfilesMaxFileSize 顶层点开头单文件上限。
	dotfilesMaxFileSize int64 = 50 * 1024 * 1024 // 50 MB
	// sshMaxFileSize .ssh 内单文件上限（known_hosts 可能稍大）。
	sshMaxFileSize int64 = 100 * 1024 * 1024 // 100 MB
	// mavenMaxFileSize / gradleMaxFileSize 全局配置文件都很小。
	mavenMaxFileSize  int64 = 10 * 1024 * 1024
	gradleMaxFileSize int64 = 10 * 1024 * 1024

	// 元信息文件名（不参与还原）
	metaListFileName = "_list.csv"
	metaInfoFileName = "_meta.txt"

	// 分组标签（用于结果展示，不影响路径）
	groupDotfiles = "dotfiles"
	groupSSH      = "ssh"
	groupMaven    = "maven"
	groupGradle   = "gradle"
)

// homeBackupDir 返回当前用户主目录的备份目录路径。
func homeBackupDir(username string) string {
	return filepath.Join(BackupRoot, homeBackupPrefix+safeFileName(username))
}

// homeBackupUsername 从备份目录名中解析出用户名。
func homeBackupUsername(dirName string) string {
	return strings.TrimPrefix(dirName, homeBackupPrefix)
}

// isMetaPath 判断是否为元信息文件（不参与备份/还原）。
func isMetaPath(rel string) bool {
	rel = filepath.ToSlash(rel)
	return rel == metaListFileName || rel == metaInfoFileName
}

// legacyStagingDirs 旧版本（homebackup.go 重构前）使用过的中转子目录名。
// 新结构以点开头目录（.ssh/.m2/.gradle）放在备份根下，这些"裸名"目录只可能是
// 旧备份残留 —— 还原时跳过，避免把它们写到主目录。
var legacyStagingDirs = []string{"dotfiles", "ssh", "maven", "gradle"}

// isLegacyStagingRel 判断一个 slashed 相对路径是否在旧中转目录下。
func isLegacyStagingRel(rel string) bool {
	rel = filepath.ToSlash(rel)
	for _, d := range legacyStagingDirs {
		if rel == d || strings.HasPrefix(rel, d+"/") {
			return true
		}
	}
	return false
}

// scanHomeDotfiles 扫描主目录顶层点开头文件（不含目录、不含锁/临时文件）。
// 返回按文件名排序的文件名列表（如 ".gitconfig"）。
//
// 使用 os.Stat 二次校验过滤掉：
//   - reparse point（OneDrive 占位符等），打开读会报 "Incorrect function"
//   - 已损坏的符号链接
func scanHomeDotfiles(home string) []string {
	entries, err := os.ReadDir(home)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, ".") {
			continue
		}
		info, err := os.Stat(filepath.Join(home, name))
		if err != nil {
			continue
		}
		if !info.Mode().IsRegular() {
			continue
		}
		lower := strings.ToLower(name)
		if strings.HasSuffix(lower, ".lock") ||
			strings.HasSuffix(lower, ".swp") ||
			strings.HasSuffix(lower, ".tmp") ||
			strings.HasSuffix(lower, "~") {
			continue
		}
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// walkSSHDir 递归收集 .ssh 内的所有文件（不含目录项），返回相对 .ssh 的路径。
func walkSSHDir(sshDir string) []string {
	return walkExcludingMeta(sshDir, sshMaxFileSize)
}

// mavenGlobalFiles ~/.m2/ 下要备份的全局配置文件名（仅顶层）。
//   - settings.xml：Maven 全局配置（mirror、profile、proxy 等），最关键
//   - toolchains.xml：JDK 工具链配置
//
// 不备份 repository/（本地仓库，可达几百 MB）。
var mavenGlobalFiles = []string{"settings.xml", "toolchains.xml"}

// scanHomeMaven 扫描 ~/.m2/ 下要备份的全局配置文件，返回相对 .m2 的路径。
func scanHomeMaven(home string) []string {
	m2 := filepath.Join(home, ".m2")
	if !exists(m2) {
		return nil
	}
	var out []string
	for _, name := range mavenGlobalFiles {
		p := filepath.Join(m2, name)
		info, err := os.Stat(p)
		if err != nil {
			continue
		}
		if !info.Mode().IsRegular() {
			continue
		}
		out = append(out, name)
	}
	return out
}

// gradleTopFiles ~/.gradle/ 顶层要备份的文件。
var gradleTopFiles = []string{"gradle.properties", "init.gradle", "init.gradle.kts"}

// gradleInitDirSubdirName init.d 子目录名，里面放用户级 init 脚本。
const gradleInitDirSubdirName = "init.d"

// scanHomeGradle 扫描 ~/.gradle/ 下要备份的全局配置：
//   - 顶层 gradle.properties / init.gradle / init.gradle.kts
//   - init.d/*.gradle / init.d/*.gradle.kts
//
// 不备份 caches/、daemon/、wrapper/ 等缓存或临时目录。
func scanHomeGradle(home string) []string {
	gradle := filepath.Join(home, ".gradle")
	if !exists(gradle) {
		return nil
	}
	var out []string
	for _, name := range gradleTopFiles {
		p := filepath.Join(gradle, name)
		info, err := os.Stat(p)
		if err != nil {
			continue
		}
		if !info.Mode().IsRegular() {
			continue
		}
		out = append(out, name)
	}
	initDir := filepath.Join(gradle, gradleInitDirSubdirName)
	if exists(initDir) {
		entries, err := os.ReadDir(initDir)
		if err == nil {
			for _, e := range entries {
				if e.IsDir() {
					continue
				}
				name := e.Name()
				lower := strings.ToLower(name)
				if !strings.HasSuffix(lower, ".gradle") && !strings.HasSuffix(lower, ".gradle.kts") {
					continue
				}
				info, err := os.Stat(filepath.Join(initDir, name))
				if err != nil || !info.Mode().IsRegular() {
					continue
				}
				out = append(out, filepath.ToSlash(filepath.Join(gradleInitDirSubdirName, name)))
			}
		}
	}
	sort.Strings(out)
	return out
}

// ==================== 主目录 ====================

// HomeInfo 当前用户主目录信息。
type HomeInfo struct {
	HomePath string `json:"homePath"`
	Username string `json:"username"`
}

// GetCurrentHome 返回当前用户主目录信息。
func GetCurrentHome() HomeInfo {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = os.Getenv("USERPROFILE")
	}
	user := os.Getenv("USERNAME")
	if user == "" && home != "" {
		user = filepath.Base(home)
	}
	return HomeInfo{HomePath: home, Username: user}
}

// BackupHome 备份主目录的 dotfiles / .ssh / .m2 / .gradle。
//
// 备份目录结构与源主目录结构保持一致：所有点开头元素（文件或目录）
// 以原始相对路径平铺在备份根下。例如 ~/.gitconfig → <outDir>/.gitconfig，
// ~/.ssh/id_rsa → <outDir>/.ssh/id_rsa。
func BackupHome() HomeBackupResult {
	info := GetCurrentHome()
	home, user := info.HomePath, info.Username
	res := HomeBackupResult{HomePath: home, Username: user}

	if strings.TrimSpace(home) == "" {
		res.Message = "无法确定用户主目录"
		return res
	}

	// 1. 扫描
	dotfiles := scanHomeDotfiles(home)
	sshSrc := filepath.Join(home, ".ssh")
	sshExists := exists(sshSrc)
	var sshFiles []string
	if sshExists {
		sshFiles = walkSSHDir(sshSrc)
	}
	mavenFiles := scanHomeMaven(home)
	gradleFiles := scanHomeGradle(home)

	if len(dotfiles) == 0 && len(sshFiles) == 0 && len(mavenFiles) == 0 && len(gradleFiles) == 0 {
		res.Message = fmt.Sprintf("主目录 %s 下未发现可备份内容", home)
		return res
	}

	res.Dotfiles = dotfiles
	res.SSHFiles = sshFiles
	res.SSHFileCount = len(sshFiles)
	res.MavenFiles = mavenFiles
	res.MavenFileCount = len(mavenFiles)
	res.GradleFiles = gradleFiles
	res.GradleFileCount = len(gradleFiles)
	res.Total = len(dotfiles) + len(sshFiles) + len(mavenFiles) + len(gradleFiles)

	outDir := homeBackupDir(user)

	// 0. 清理当前用户的主目录旧备份（只删自己的一份，保留其它用户的）
	if exists(outDir) {
		_ = os.RemoveAll(outDir)
	}

	// 2. 建备份根目录
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		res.Message = "创建备份目录失败: " + err.Error()
		return res
	}
	res.OutDir = outDir

	// 清理旧版本的中转子目录（dotfiles/, ssh/, maven/, gradle/），
	// 避免和新的点开头目录（.ssh/.m2/.gradle）共存污染备份结构。
	for _, d := range legacyStagingDirs {
		_ = os.RemoveAll(filepath.Join(outDir, d))
	}

	// 3. 复制 dotfiles → 备份根下的点开头文件
	for _, name := range dotfiles {
		src := filepath.Join(home, name)
		dst := filepath.Join(outDir, name)
		if !copyToBackup(src, dst, dotfilesMaxFileSize, name, &res) {
			continue
		}
		res.TotalBytes += fileSize(src)
		res.Succeeded++
	}

	// 4. 复制 .ssh（递归） → <outDir>/.ssh/**
	for _, rel := range sshFiles {
		src := filepath.Join(sshSrc, filepath.FromSlash(rel))
		dst := filepath.Join(outDir, ".ssh", filepath.FromSlash(rel))
		label := ".ssh/" + rel
		if !copyToBackup(src, dst, sshMaxFileSize, label, &res) {
			continue
		}
		res.TotalBytes += fileSize(src)
		res.Succeeded++
	}

	// 5. 复制 .m2 全局配置 → <outDir>/.m2/**
	for _, name := range mavenFiles {
		src := filepath.Join(home, ".m2", name)
		dst := filepath.Join(outDir, ".m2", name)
		label := ".m2/" + name
		if !copyToBackup(src, dst, mavenMaxFileSize, label, &res) {
			continue
		}
		res.TotalBytes += fileSize(src)
		res.Succeeded++
	}

	// 6. 复制 .gradle 全局配置（含 init.d/*） → <outDir>/.gradle/**
	for _, rel := range gradleFiles {
		src := filepath.Join(home, ".gradle", filepath.FromSlash(rel))
		dst := filepath.Join(outDir, ".gradle", filepath.FromSlash(rel))
		label := ".gradle/" + rel
		if !copyToBackup(src, dst, gradleMaxFileSize, label, &res) {
			continue
		}
		res.TotalBytes += fileSize(src)
		res.Succeeded++
	}

	// 7. 清单 + 元信息
	writeHomeList(outDir, res)
	writeHomeMeta(outDir, home, res)

	res.OK = res.Succeeded > 0
	if res.OK {
		res.Message = fmt.Sprintf("备份完成：dotfiles %d · ssh %d · maven %d · gradle %d -> %s",
			len(dotfiles), len(sshFiles), len(mavenFiles), len(gradleFiles), outDir)
		if len(res.Skipped) > 0 {
			res.Message += fmt.Sprintf("（跳过 %d 个）", len(res.Skipped))
		}
	} else {
		res.Message = "备份失败：所有文件均复制出错"
	}
	return res
}

// copyToBackup 把 src 拷贝到 dst。先建子目录，写临时文件再 rename。
//   - 失败 → 把错误写入 res.Errors 并返回 false
//   - 超过 maxSize → 写入 res.Skipped 并返回 false
//   - 成功 → 返回 true（由调用方累计 TotalBytes / Succeeded）
func copyToBackup(src, dst string, maxSize int64, label string, res *HomeBackupResult) bool {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		res.Errors = append(res.Errors, fmt.Sprintf("%s: 建目录失败 %v", label, err))
		return false
	}
	fi, err := os.Stat(src)
	if err != nil {
		res.Errors = append(res.Errors, fmt.Sprintf("%s: 源文件不存在 %v", label, err))
		return false
	}
	if fi.Size() > maxSize {
		res.Skipped = append(res.Skipped, fmt.Sprintf("%s: 跳过（%s 超过 %d MB 限制）",
			label, humanSize(fi.Size()), maxSize/(1024*1024)))
		return false
	}
	if err := copyFileAtomic(src, dst, fi.Mode().Perm()); err != nil {
		res.Errors = append(res.Errors, fmt.Sprintf("%s: 复制失败 %v", label, err))
		return false
	}
	return true
}

// RestoreHome 从备份目录还原到当前用户主目录。
//
// 备份目录结构与源主目录结构一致，所以策略很简单：
// 遍历备份根下的所有文件（含点开头目录内的），dst = home + 文件相对备份根的路径。
//   - 已存在的文件 → 覆盖
//   - 不存在的文件 → 新建
//   - 不删除目标位置独有的文件（保留新机器的 known_hosts 等）
//   - .ssh / .m2 / .gradle 内文件尽量保留原权限
func RestoreHome(sourceDir string) HomeRestoreResult {
	info := GetCurrentHome()
	home, user := info.HomePath, info.Username
	res := HomeRestoreResult{HomePath: home, Username: user, SourceDir: sourceDir}

	if strings.TrimSpace(home) == "" {
		res.Message = "无法确定用户主目录"
		return res
	}
	if strings.TrimSpace(sourceDir) == "" {
		sourceDir = homeBackupDir(user)
		res.SourceDir = sourceDir
	}
	if !exists(sourceDir) {
		res.Message = fmt.Sprintf("备份目录不存在: %s", sourceDir)
		return res
	}

	tasks, err := walkBackupFiles(sourceDir)
	if err != nil {
		res.Message = "扫描备份目录失败: " + err.Error()
		return res
	}

	res.Total = len(tasks)
	for _, t := range tasks {
		// 目标路径 = home + 相对备份根的 slashed 路径
		dst := filepath.Join(home, filepath.FromSlash(t.RelSlashed))

		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: 建目录失败 %v", t.RelSlashed, err))
			continue
		}

		srcInfo, err := os.Stat(t.SrcPath)
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: 读取源失败 %v", t.RelSlashed, err))
			continue
		}

		overwrite := exists(dst)
		if err := copyFileAtomic(t.SrcPath, dst, srcInfo.Mode().Perm()); err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: 写入失败 %v", t.RelSlashed, err))
			continue
		}

		if overwrite {
			res.Overwritten = append(res.Overwritten, t.RelSlashed)
		} else {
			res.Created = append(res.Created, t.RelSlashed)
		}
		res.Succeeded++
	}

	res.OK = res.Succeeded > 0
	if res.OK {
		res.Message = fmt.Sprintf("还原完成：%d/%d 个文件（覆盖 %d / 新建 %d）",
			res.Succeeded, res.Total, len(res.Overwritten), len(res.Created))
	} else if len(tasks) == 0 {
		res.Message = fmt.Sprintf("备份目录 %s 内未发现可还原文件", sourceDir)
	} else {
		res.Message = "还原失败：所有文件均写入出错"
	}
	return res
}

// backupFileEntry 备份目录里的单个文件条目（用于还原/预览）。
type backupFileEntry struct {
	RelSlashed string // 相对备份根，斜杠分隔（如 ".ssh/id_rsa"）
	SrcPath    string // 绝对源路径
}

// walkBackupFiles 递归遍历备份根下的所有文件，跳过元信息文件。
func walkBackupFiles(root string) ([]backupFileEntry, error) {
	var out []backupFileEntry
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // 单个错误不阻断
		}
		if d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return nil
		}
		relSlashed := filepath.ToSlash(rel)
		if isMetaPath(relSlashed) {
			return nil
		}
		if isLegacyStagingRel(relSlashed) {
			return nil // 旧版本的中转子目录残留，跳过
		}
		out = append(out, backupFileEntry{RelSlashed: relSlashed, SrcPath: p})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RelSlashed < out[j].RelSlashed })
	return out, nil
}

// classifyRel 根据相对备份根的 slashed 路径，返回它属于哪个分组（用于结果展示/预览配色）。
func classifyRel(rel string) string {
	switch {
	case rel == ".ssh" || strings.HasPrefix(rel, ".ssh/"):
		return groupSSH
	case rel == ".m2" || strings.HasPrefix(rel, ".m2/"):
		return groupMaven
	case rel == ".gradle" || strings.HasPrefix(rel, ".gradle/"):
		return groupGradle
	default:
		// 顶层点开头文件
		return groupDotfiles
	}
}

// PreviewHomeRestore 预览还原时将要覆盖 / 新建的文件清单。
func PreviewHomeRestore(sourceDir string) HomePreviewResult {
	info := GetCurrentHome()
	home, user := info.HomePath, info.Username
	out := HomePreviewResult{HomePath: home, Username: user, SourceDir: sourceDir}

	if strings.TrimSpace(sourceDir) == "" {
		sourceDir = homeBackupDir(user)
		out.SourceDir = sourceDir
	}
	if !exists(sourceDir) {
		return out
	}

	files, _ := walkBackupFiles(sourceDir)
	for _, f := range files {
		dst := filepath.Join(home, filepath.FromSlash(f.RelSlashed))
		size := fileSize(f.SrcPath)
		ex := exists(dst)
		out.Items = append(out.Items, HomePreviewItem{
			Group:        classifyRel(f.RelSlashed),
			RelativePath: f.RelSlashed,
			Size:         size,
			TargetPath:   dst,
			TargetExists: ex,
			Action:       actionOf(ex),
		})
	}

	for _, it := range out.Items {
		out.TotalBytes += it.Size
		if it.TargetExists {
			out.OverwriteN++
		} else {
			out.CreateN++
		}
	}
	return out
}

// ListHomeBackups 列出 <磁盘根>\backup\home_* 下已有的备份。
func ListHomeBackups() []HomeBackupInfo {
	entries, err := os.ReadDir(BackupRoot)
	if err != nil {
		return nil
	}
	var out []HomeBackupInfo
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasPrefix(name, homeBackupPrefix) {
			continue
		}
		dir := filepath.Join(BackupRoot, name)

		// 按分组计数
		var info HomeBackupInfo
		info.Username = homeBackupUsername(name)
		info.Dir = dir
		if fi, err := e.Info(); err == nil {
			info.ModTime = fi.ModTime().Format("2006-01-02 15:04")
		}
		info.HomePathHint = readHomePathHint(filepath.Join(dir, metaInfoFileName))

		_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			rel, rerr := filepath.Rel(dir, p)
			if rerr != nil {
				return nil
			}
			relSlashed := filepath.ToSlash(rel)
			if isMetaPath(relSlashed) {
				return nil
			}
			grp := classifyRel(relSlashed)
			switch grp {
			case groupSSH:
				info.SSHFileCount++
			case groupMaven:
				info.MavenFileCount++
			case groupGradle:
				info.GradleFileCount++
			default:
				info.DotfileCount++
			}
			if fi, err := d.Info(); err == nil {
				info.TotalBytes += fi.Size()
			}
			return nil
		})

		out = append(out, info)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ModTime > out[j].ModTime
	})
	return out
}

// ==================== 辅助 ====================

// copyFileAtomic 把 src 内容拷贝到 dst（覆盖写），保留权限位。
func copyFileAtomic(src, dst string, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".tm_home_*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		_ = os.Remove(tmpName)
	}()
	if _, err := io.Copy(tmp, in); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, perm); err != nil {
		return err
	}
	if exists(dst) {
		_ = os.Remove(dst)
	}
	return os.Rename(tmpName, dst)
}

// walkExcludingMeta 递归遍历 dir 下的文件，跳过元信息，过滤锁/临时。
func walkExcludingMeta(dir string, _ int64) []string {
	var out []string
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		base := filepath.Base(rel)
		lower := strings.ToLower(base)
		if strings.HasSuffix(lower, ".lock") ||
			strings.HasSuffix(lower, ".swp") ||
			strings.HasSuffix(lower, ".tmp") ||
			strings.HasSuffix(lower, "~") {
			return nil
		}
		out = append(out, rel)
		return nil
	})
	sort.Strings(out)
	return out
}

// fileSize 读取文件大小，失败返回 0。
func fileSize(p string) int64 {
	fi, err := os.Stat(p)
	if err != nil {
		return 0
	}
	return fi.Size()
}

// actionOf 根据目标是否存在返回动作标签。
func actionOf(targetExists bool) string {
	if targetExists {
		return "覆盖"
	}
	return "新建"
}

// humanSize 把字节数转成易读形式。
func humanSize(n int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)
	switch {
	case n >= GB:
		return fmt.Sprintf("%.2f GB", float64(n)/GB)
	case n >= MB:
		return fmt.Sprintf("%.2f MB", float64(n)/MB)
	case n >= KB:
		return fmt.Sprintf("%.1f KB", float64(n)/KB)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

// writeHomeList 写 _list.csv（Group / RelativePath / SizeBytes）。
func writeHomeList(dir string, res HomeBackupResult) {
	f, err := os.Create(filepath.Join(dir, metaListFileName))
	if err != nil {
		return
	}
	defer f.Close()
	w := csv.NewWriter(f)
	_ = w.Write([]string{"Group", "RelativePath", "SizeBytes"})
	for _, n := range res.Dotfiles {
		_ = w.Write([]string{groupDotfiles, n, fmt.Sprintf("%d",
			fileSize(filepath.Join(dir, n)))})
	}
	for _, n := range res.SSHFiles {
		_ = w.Write([]string{groupSSH, ".ssh/" + n, fmt.Sprintf("%d",
			fileSize(filepath.Join(dir, ".ssh", filepath.FromSlash(n))))})
	}
	for _, n := range res.MavenFiles {
		_ = w.Write([]string{groupMaven, ".m2/" + n, fmt.Sprintf("%d",
			fileSize(filepath.Join(dir, ".m2", n)))})
	}
	for _, n := range res.GradleFiles {
		_ = w.Write([]string{groupGradle, ".gradle/" + n, fmt.Sprintf("%d",
			fileSize(filepath.Join(dir, ".gradle", filepath.FromSlash(n))))})
	}
	w.Flush()
}

// writeHomeMeta 写 _meta.txt。
func writeHomeMeta(dir, home string, res HomeBackupResult) {
	content := fmt.Sprintf(`备份时间: %s
源主目录: %s
用户名:   %s
dotfiles: %d 个
ssh:      %d 个
maven:    %d 个
gradle:   %d 个
总大小:   %s

目录结构（与源主目录同构）:
  <备份根>\.gitconfig       ← 主目录顶层点开头文件
  <备份根>\.ssh\            ← .ssh 完整副本
  <备份根>\.m2\             ← Maven 全局配置
  <备份根>\.gradle\         ← Gradle 全局配置
  <备份根>\_list.csv         ← 清单（Group, RelativePath, SizeBytes）
  <备份根>\_meta.txt         ← 本文件

说明:
  - 仅备份主目录顶层点开头文件，不递归到子目录
  - 点开头目录 (.vscode、.git 等) 默认排除；.ssh/.m2/.gradle 例外
  - .m2 不备份 repository（本地仓库过大）
  - .gradle 不备份 caches/、daemon/、wrapper/（缓存或临时）
  - 还原时不删除目标位置独有的文件（保留新机器的 known_hosts 等）
`,
		time.Now().Format("2006-01-02 15:04:05"),
		home, res.Username,
		len(res.Dotfiles), len(res.SSHFiles), len(res.MavenFiles), len(res.GradleFiles),
		humanSize(res.TotalBytes))
	_ = os.WriteFile(filepath.Join(dir, metaInfoFileName), []byte(content), 0o644)
}

// readHomePathHint 从 _meta.txt 中提取 "源主目录:" 行。
func readHomePathHint(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "源主目录:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "源主目录:"))
		}
	}
	return ""
}