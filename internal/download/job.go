package download

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/buzhiyun/go-utils/log"
	"github.com/buzhiyun/oss-download/internal/http"
	"github.com/buzhiyun/oss-download/internal/option"
	"github.com/gosuri/uiprogress"
)

// 单个下载任务
type job struct {
	downloadUrl string
	downloadDir string
	fileName    string
}

var (
	downloadChan chan job
	wg           sync.WaitGroup
)

// 读取含有url 的文件内容
func readUrlfile(filepath string) (jobs []job, err error) {

	var downloadDir string
	_idx_filepath := strings.LastIndex(filepath, ".")
	if _idx_filepath > 0 {
		downloadDir = filepath[:strings.LastIndex(filepath, ".")]
	} else {
		downloadDir = filepath + "_download"
	}

	log.Debugf("downloadDir: %v", downloadDir)

	// 创建目录（如果不存在）
	err = os.MkdirAll(downloadDir, os.ModePerm)
	if err != nil {
		log.Errorf("创建目录失败: %v", err)
		return
	}

	file, err := os.Open(filepath)
	if err != nil {
		log.Errorf("打开文件失败: %v", err)
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var idx = 0
	for scanner.Scan() {
		url := scanner.Text()
		if strings.HasPrefix(url, "http") {
			// _filepath := strings.Split(filepath, ".")
			// ext := _filepath[len(_filepath)-1]
			// downloadDir := filepath[:len(filepath)-len(ext)-1]

			// 切去url参数部分
			_filename := url
			if strings.Index(url, "?") > 0 {
				_filename = url[:strings.Index(url, "?")]
			}

			// 切去url前部
			filename := _filename
			if strings.LastIndex(_filename, "/") > 0 {
				filename = _filename[strings.LastIndex(_filename, "/")+1:]
			}

			if option.Opt.UseIdxFileName && strings.LastIndex(filename, ".") > 0 {
				ext := filename[strings.LastIndex(filename, "."):]
				filename = strconv.Itoa(idx) + ext
			}

			jobs = append(jobs, job{
				downloadUrl: url,
				downloadDir: downloadDir,
				fileName:    filename,
				// fileName:    url[strings.LastIndex(url, "/")+1:],
			})
			idx++
		}
	}

	if err := scanner.Err(); err != nil {
		log.Errorf("读取文件失败: %v", err)
		return nil, err
	}

	return jobs, scanner.Err()
}

func StartDownload(dir string, ext string) {
	files, err := ListFile(dir, ext)
	if err != nil {
		log.Errorf("获取文件列表失败: %v", err)
		return
	}

	var jobs []job
	for _, file := range files {
		log.Debugf("开始读取文件: %v", file)
		// 逐行读取文件内容
		_jobs, err := readUrlfile(file)
		if err != nil {
			// log.Errorf("读取文件内容失败: %v", err)
			continue
		}
		jobs = append(jobs, _jobs...)
	}
	length := len(jobs)
	log.Infof("共 %v 个文件需要下载", length)

	bar := NewProgressBar(length, "下载进度")
	downloadChan = make(chan job, option.Opt.ThreadNum*2)

	// 启动下载协程
	for i := 0; i < option.Opt.ThreadNum; i++ {
		go download(bar, i)
	}

	// 启用进度条
	EnableProgressBar()

	for _, job := range jobs {
		downloadChan <- job
	}
	close(downloadChan)
	wg.Wait()
	log.Info("下载完成")

}

func download(bar *uiprogress.Bar, i int) {
	wg.Add(1)

	log.Debugf("[download] downloadThread-%v 启动下载任务", i)
	for {
		select {
		case job, ok := <-downloadChan:
			if !ok {
				wg.Done()
				log.Debugf("[download] downloadThread-%v 下载文件任务完成", i)
				return
			}

			err := http.SaveFile(job.downloadUrl, job.downloadDir, job.fileName)
			bar.Incr()
			if err != nil {
				continue
			}
		}
	}

}
