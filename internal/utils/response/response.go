package response

import (
	"net/http"

	customjson "mbs/internal/utils/json"

	"github.com/gin-gonic/gin"
)

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Success 成功响应
// func Success(c *gin.Context, data interface{}) {
// 	c.JSON(http.StatusOK, Response{
// 		Code:    0,
// 		Message: "success",
// 		Data:    data,
// 	})
// }

func Success(c *gin.Context, data interface{}) {
	// 使用自定义编码器处理时间格式
	jsonBytes, err := customjson.ConfiguredJSON.Marshal(Response{
		Code:    0,
		Message: "success",
		Data:    data,
	})

	if err != nil {
		Error(c, "JSON序列化失败: "+err.Error())
		return
	}

	c.Header("Content-Type", "application/json")
	c.Status(http.StatusOK)
	c.Writer.Write(jsonBytes)
}

// Error 错误响应
func Error(c *gin.Context, message string) {
	// 使用自定义编码器处理时间格式
	ErrorCode(c, http.StatusOK, message)
}

func ErrorCode(c *gin.Context, code int, message string) {
	// 使用自定义编码器处理时间格式
	jsonBytes, err := customjson.ConfiguredJSON.Marshal(Response{
		Code:    1,
		Message: message,
	})

	if err != nil {
		// 直接使用gin的JSON方法作为后备方案
		c.JSON(code, Response{
			Code:    1,
			Message: "JSON序列化失败: " + err.Error(),
		})
		return
	}

	c.Header("Content-Type", "application/json")
	c.Status(code)
	c.Writer.Write(jsonBytes)
}

// ErrorWithCode 带错误码的错误响应
func ErrorWithCode(c *gin.Context, code int, message string) {
	// 使用自定义编码器处理时间格式
	jsonBytes, err := customjson.ConfiguredJSON.Marshal(Response{
		Code:    code,
		Message: message,
	})

	if err != nil {
		// 直接使用gin的JSON方法作为后备方案
		c.JSON(http.StatusOK, Response{
			Code:    1,
			Message: "JSON序列化失败: " + err.Error(),
		})
		return
	}

	c.Header("Content-Type", "application/json")
	c.Status(http.StatusOK)
	c.Writer.Write(jsonBytes)
}
