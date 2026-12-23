package vars

type ContentType int32

const (
	CONTENT_TYPE_TEXT     ContentType = iota + 1 // 1.文本
	CONTENT_TYPE_IMAGE                           // 2.图片
	CONTENT_TYPE_VIDEO                           // 3.视频
	CONTENT_TYPE_AUDIO                           // 4.音频
	CONTENT_TYPE_LINK                            // 5.连接
	CONTENT_TYPE_LOCATION                        // 6.定位
)
