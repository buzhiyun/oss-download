package main

import (
	"flag"

	"github.com/buzhiyun/go-utils/log"
	"github.com/buzhiyun/oss-download/internal"
	"github.com/buzhiyun/oss-download/internal/download"
)

func main() {
	debug := flag.Bool("debug", false, "debug 日志")
	dir := flag.String("dir", ".", "下载文件存放的目录")
	ext := flag.String("ext", "txt", "下载的文件后缀")
	version := flag.Bool("version", false, "显示版本信息")

	flag.Parse()

	if *debug {
		log.SetLevel("debug")
	}

	if *version {
		log.Infof("版本: %v", internal.Version)
		return
	}

	download.StartDownload(*dir, *ext)
}
