package utils

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

const (
	B  = 1
	KB = 1024 * B
	MB = 1024 * KB
	GB = 1024 * MB
)

// 将字符串写入文件
func StringToFile(path, content string) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("os.Create create file %s error: %w", path, err)
	}
	if _, err = io.WriteString(f, content); err != nil {
		_ = f.Close()
		return fmt.Errorf("io.WriteString to %s error: %w", path, err)
	}
	if err = f.Close(); err != nil {
		return fmt.Errorf("close file %s error: %w", path, err)
	}
	return nil
}

// 文件复制
func CopyFile(src, dst string) (int64, error) {
	sourceFileStat, err := os.Stat(src)
	if err != nil {
		return 0, err
	}
	if !sourceFileStat.Mode().IsRegular() {
		return 0, fmt.Errorf("%s is not a regular file", src)
	}

	source, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer source.Close()

	destination, err := os.Create(dst)
	if err != nil {
		return 0, err
	}

	nBytes, err := io.Copy(destination, source)
	if err != nil {
		_ = destination.Close()
		return nBytes, err
	}
	if err = destination.Close(); err != nil {
		return nBytes, err
	}
	return nBytes, nil
}

func FileSize(fp string) string {
	fileInfo, err := os.Stat(fp)
	if err != nil {
		return "0 B"
	}
	bytes := fileInfo.Size()

	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

// matchAny 判断文件名是否匹配任意一个模式
func matchAny(name string, patterns []string) bool {
	for _, pattern := range patterns {
		if ok, err := filepath.Match(pattern, name); err == nil && ok {
			return true
		}
	}
	return false
}

// FileTreeByFilterWalk 基于 filepath.WalkDir 的内部遍历实现（Go 推荐的目录遍历方式）
func fileTreeWalk(rootDir string, s []string, patterns []string, include bool) ([]string, error) {
	err := filepath.WalkDir(rootDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		matched := matchAny(d.Name(), patterns)
		// include=true 表示收集匹配的文件，false 表示收集未被过滤的文件
		if matched == include {
			s = append(s, p)
		}
		return nil
	})
	return s, err
}

// 递归遍历文件夹
// rootDir: 文件夹根目录
// s: 存储文件名的切片
// filter: 过滤条件：".git", ".idea", ".vscode", ".gitignore", ".gitea", ".github", ".golangci.yml", "*.pyc"
func FileTreeByFilter(rootDir string, s []string, filter []string) ([]string, error) {
	return fileTreeWalk(rootDir, s, filter, false)
}

// 递归遍历文件夹
// rootDir: 文件夹根目录
// s: 存储文件名的切片
// allow: 允许条件：".zip", ".check"
func FileTreeBySelect(rootDir string, s []string, allow []string) ([]string, error) {
	return fileTreeWalk(rootDir, s, allow, true)
}
