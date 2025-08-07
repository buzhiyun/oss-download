package download

import (
	"os"
	"path/filepath"
	"strings"
)

// 遍历path目录 获取文件列表
func ListFile(path string, suffix string) (file []string, err error) {
	err = filepath.Walk(path, func(path string, info os.FileInfo, err error) error {
		if !info.IsDir() {
			if strings.HasSuffix(info.Name(), suffix) {
				file = append(file, path)
			}
		}
		return nil
	})
	return
}
