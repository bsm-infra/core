package utils

import (
	"os"
)

func PathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// 创建文件夹
func CreateDir(dirName string) bool {
	err := os.Mkdir(dirName, 0755)
	if err != nil {
		return false
	}
	return true
}

func GetRunPath() string {
	path, err := os.Executable()
	if err != nil {
		return ""
	}
	return path
}

func GetCurrentPath() string {
	path, err := os.Getwd()
	if err != nil {
		return ""
	}
	return path
}
