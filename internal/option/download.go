package option

type option struct {
	Internal       bool // 是否使用阿里云内网
	UseIdxFileName bool // 是否替换文件名使用idx来代替
	ThreadNum      int  // 下载线程数
}

var Opt = NewOption()

func NewOption() *option {
	return &option{
		Internal:  true,
		ThreadNum: 5,
	}
}

func (o *option) SetInternal(internal bool) {
	o.Internal = internal
}

func (o *option) SetUseIdxFileName(useIdxFileName bool) {
	o.UseIdxFileName = useIdxFileName
}

func (o *option) SetThreadNum(threadNum int) {
	o.ThreadNum = threadNum
}
