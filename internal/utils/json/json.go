package json

import (
	"fmt"
	"strings"
	"time"
	"unsafe"

	jsoniter "github.com/json-iterator/go"
)

// 默认时间格式
const (
	DefaultTimeFormat = "2006-01-02 15:04:05"
)

// ConfiguredJSON 配置了自定义编码器的JSON实例
var ConfiguredJSON = jsoniter.ConfigCompatibleWithStandardLibrary

func removeTimeSuffix(s string) string {
	suffix := "00:00:00"
	if strings.HasSuffix(s, suffix) {
		return strings.TrimSuffix(s, suffix)
	}
	return s
}

func init() {
	// 注册time.Time类型的编码器
	jsoniter.RegisterTypeEncoderFunc("time.Time",
		// 编码器函数
		func(ptr unsafe.Pointer, stream *jsoniter.Stream) {
			t := *((*time.Time)(ptr))
			if t.IsZero() {
				stream.WriteNil()
				return
			}
			// 使用WriteRaw写入带引号的时间字符串，确保正确的JSON格式
			formatted := t.Format(DefaultTimeFormat)
			formatted = removeTimeSuffix(formatted)
			formatted = strings.TrimSpace(formatted)
			formatted = fmt.Sprintf("\"%s\"", formatted)
			//formatted = strings.ReplaceAll(formatted, " 00:00:00", "")
			stream.WriteRaw(formatted)
		},
		// 判断是否为空的函数
		func(ptr unsafe.Pointer) bool {
			t := *((*time.Time)(ptr))
			return t.IsZero()
		},
	)

	// 注册time.Time类型的解码器
	jsoniter.RegisterTypeDecoderFunc("time.Time", func(ptr unsafe.Pointer, iter *jsoniter.Iterator) {
		str := iter.ReadString()
		if str == "" {
			*((*time.Time)(ptr)) = time.Time{}
			return
		}

		t, err := time.Parse(DefaultTimeFormat, str)
		if err != nil {
			iter.ReportError("时间解析错误", err.Error())
			return
		}

		*((*time.Time)(ptr)) = t
	})
}
