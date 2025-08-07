## oss-download

### 功能描述
- 快速，多线程
- 扫描目录中的文件信息中的oss地址，下载oss文件到本地
目前只支持txt文件，文件要求每行为一个oss文件的下载链接地址
- 下载的文件会自动创建到以列表文件名命名的目录下

### 使用方法
```bash
Usage of ./bin/build/oss-download:
  -debug
        debug 日志
  -d string
        扫描存放下载列表文件的目录 (default ".")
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

### todo
- [ ] 增加根据oss文件key直接下载的功能
- [ ] 增加其他列表文件格式的支持