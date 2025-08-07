package http

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/buzhiyun/go-utils/log"
	"github.com/buzhiyun/oss-download/internal/option"
)

// SaveFile 从指定URL下载内容并保存到目录中的文件
func SaveFile(url string, dir string, filename string) (err error) {
	// // 创建目录（如果不存在）, 已经在初始化任务时候做过了
	// err = os.MkdirAll(dir, os.ModePerm)
	// if err != nil {
	// 	log.Errorf("创建目录失败: %v", err)
	// 	return err
	// }

	// 构建完整文件路径
	filePath := filepath.Join(dir, filename)

	// 如果目标文件已经存在，则返回
	if _, err := os.Stat(filePath); !os.IsNotExist(err) {
		log.Debugf("文件已存在: %s", filePath)
		return nil
	}

	// 发起HTTP请求获取URL内容
	if option.Opt.Internal {
		url = strings.Replace(url, ".aliyuncs.com", "-internal.aliyuncs.com", 1)
	} else {
		url = strings.Replace(url, "-internal.aliyuncs.com", ".aliyuncs.com", 1)
	}

	// 创建带超时的HTTP客户端，超时时间为30秒
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("下载文件失败: %v", err)
	}
	defer resp.Body.Close()

	// 检查HTTP响应状态
	if resp.StatusCode != http.StatusOK {
		log.Errorf("下载失败，HTTP状态码: %d , url: %s", resp.StatusCode, url)
		return fmt.Errorf("下载失败，HTTP状态码: %d", resp.StatusCode)
	}

	// 创建目标文件
	file, err := os.Create(filePath)
	if err != nil {
		log.Errorf("创建文件失败: %v", err)
		return err
	}
	defer file.Close()

	// 将响应内容复制到文件
	_, err = io.Copy(file, resp.Body)
	if err != nil {
		log.Errorf("保存文件失败: %v", err)
		return err
	}

	return

}
