## oss-download

### 功能描述
快速，多线程扫描目录中的文件信息中的oss地址，下载oss文件到本地

### 使用方法
```bash
Usage of ./bin/build/oss-download:
  -debug
        debug 日志
  -dir string
        下载文件存放的目录 (default ".")
  -ext string
        下载的文件后缀 (default "txt")
  -i    使用索引号来命名下载文件
  -internal
        使用VPC内网地址下载
  -t int
        下载线程数 (default 10)
  -version
        显示版本信息
```