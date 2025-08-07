package main

import (
	"flag"
	"fmt"

	"github.com/buzhiyun/go-utils/log"
	"github.com/buzhiyun/oss-download/internal"
	"github.com/buzhiyun/oss-download/internal/download"
	"github.com/buzhiyun/oss-download/internal/option"
)

func main() {
	debug := flag.Bool("debug", false, "debug 日志")
	dir := flag.String("d", ".", "扫描存放下载列表文件的目录")
	ext := flag.String("ext", "txt", "下载的文件后缀")
	version := flag.Bool("version", false, "显示版本信息")

	useIdx := flag.Bool("i", false, "使用索引号来命名下载文件")
	threadNum := flag.Int("t", 10, "下载线程数")
	internalAddress := flag.Bool("internal", false, "使用VPC内网地址下载")

	flag.Parse()

	if *debug {
		log.SetLevel("debug")
	}

	if *version {
		fmt.Printf("版本: %v\n", internal.Version)
		return
	}

	option.Opt.SetThreadNum(*threadNum)
	if *useIdx {
		option.Opt.SetUseIdxFileName(true)
	}
	if *internalAddress {
		option.Opt.SetInternal(true)
	}

	download.StartDownload(*dir, *ext)
}
