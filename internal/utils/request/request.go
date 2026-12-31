package request

import (
	"encoding/json"
	"io"
	"mime/multipart"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// BindJSON 绑定JSON请求体到结构体
func BindJSON(c *gin.Context, obj interface{}) error {
	if err := c.ShouldBindJSON(obj); err != nil {
		return err
	}
	return nil
}

// BindQuery 绑定URL查询参数到结构体
func BindQuery(c *gin.Context, obj interface{}) error {
	if err := c.ShouldBindQuery(obj); err != nil {
		return err
	}
	return nil
}

// BindForm 绑定表单数据到结构体
func BindForm(c *gin.Context, obj interface{}) error {
	if err := c.ShouldBindWith(obj, binding.Form); err != nil {
		return err
	}
	return nil
}

// GetHeader 获取请求头
func GetHeader(c *gin.Context, key string) string {
	return c.GetHeader(key)
}

// GetClientIP 获取客户端IP
func GetClientIP(c *gin.Context) string {
	// 尝试从X-Forwarded-For获取
	ip := c.GetHeader("X-Forwarded-For")
	if ip != "" {
		ips := strings.Split(ip, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	// 尝试从X-Real-IP获取
	ip = c.GetHeader("X-Real-IP")
	if ip != "" {
		return ip
	}

	// 获取RemoteAddr
	return c.ClientIP()
}

// SaveUploadedFile 保存上传的文件
func SaveUploadedFile(c *gin.Context, fileKey string, dst string) error {
	file, err := c.FormFile(fileKey)
	if err != nil {
		return err
	}
	return c.SaveUploadedFile(file, dst)
}

// GetUploadedFile 获取上传的文件信息
func GetUploadedFile(c *gin.Context, fileKey string) (*multipart.FileHeader, error) {
	return c.FormFile(fileKey)
}

// ValidateFileType 验证文件类型
func ValidateFileType(filename string, allowedTypes []string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	for _, allowedType := range allowedTypes {
		if ext == allowedType {
			return true
		}
	}
	return false
}

// GetRequestScheme 获取请求协议
func GetRequestScheme(c *gin.Context) string {
	if c.Request.TLS != nil {
		return "https"
	}
	return "http"
}

// GetFullURL 获取完整URL
func GetFullURL(c *gin.Context) string {
	scheme := GetRequestScheme(c)
	return scheme + "://" + c.Request.Host + c.Request.RequestURI
}

// IsAjaxRequest 判断是否为Ajax请求
func IsAjaxRequest(c *gin.Context) bool {
	return c.GetHeader("X-Requested-With") == "XMLHttpRequest"
}

// GetUserAgent 获取用户代理
func GetUserAgent(c *gin.Context) string {
	return c.GetHeader("User-Agent")
}

// GetAcceptLanguage 获取接受的语言
func GetAcceptLanguage(c *gin.Context) string {
	return c.GetHeader("Accept-Language")
}

// ConvertQueryToMap URL查询参数转换为Map
// 将url.Values类型的查询参数转换为map[string]interface{}类型
// 参数说明:
//   - query: url.Values类型的查询参数，通常从c.Request.URL.Query()获取
//
// 返回值:
//   - map[string]interface{}: 转换后的Map，key为参数名，value为参数值
//   - 注意：如果同一个参数名有多个值，只会保留第一个值
//
// 使用示例:
//
//	queryMap := ConvertQueryToMap(c.Request.URL.Query())
func ConvertQueryToMap(query url.Values) map[string]interface{} {
	result := make(map[string]interface{})
	for key, values := range query {
		// 如果参数有多个值，只取第一个值
		if len(values) > 0 {
			result[key] = values[0]
		}
	}
	return result
}

// ConvertFormToMap 表单数据转换为Map
// 将表单提交的数据转换为map[string]interface{}类型
// 参数说明:
//   - c: gin的Context对象
//
// 返回值:
//   - map[string]interface{}: 转换后的Map，key为表单字段名，value为字段值
//   - error: 错误信息
//
// 使用示例:
//
//	formMap, err := ConvertFormToMap(c)
func ConvertFormToMap(c *gin.Context) (map[string]interface{}, error) {
	result := make(map[string]interface{})
	if err := c.Request.ParseForm(); err != nil {
		return nil, err
	}
	for key, values := range c.Request.PostForm {
		if len(values) > 0 {
			result[key] = values[0]
		}
	}
	return result, nil
}

// ConvertMultipartFormToMap 多部分表单数据转换为Map
// 将multipart/form-data提交的数据转换为map[string]interface{}类型
// 参数说明:
//   - c: gin的Context对象
//   - maxMemory: 文件最大内存限制，单位为字节
//
// 返回值:
//   - map[string]interface{}: 转换后的Map，key为表单字段名，value为字段值
//   - error: 错误信息
//
// 使用示例:
//
//	formMap, err := ConvertMultipartFormToMap(c, 8 << 20) // 8MB限制
func ConvertMultipartFormToMap(c *gin.Context, maxMemory int64) (map[string]interface{}, error) {
	result := make(map[string]interface{})
	if err := c.Request.ParseMultipartForm(maxMemory); err != nil {
		return nil, err
	}

	// 处理普通表单字段
	for key, values := range c.Request.MultipartForm.Value {
		if len(values) > 0 {
			result[key] = values[0]
		}
	}

	// 处理文件字段
	for key, files := range c.Request.MultipartForm.File {
		if len(files) > 0 {
			// 打开文件
			file, err := files[0].Open()
			if err != nil {
				continue
			}
			defer file.Close()

			// 读取文件内容
			fileContent, err := io.ReadAll(file)
			if err != nil {
				continue
			}

			// 存储文件内容而不是文件头
			result[key] = fileContent
		}
	}
	return result, nil
}

// ConvertJSONBodyToMap JSON数据转换为Map
// 将JSON格式的请求体转换为map[string]interface{}类型
// 参数说明:
//   - c: gin的Context对象
//
// 返回值:
//   - map[string]interface{}: 转换后的Map
//   - error: 错误信息
//
// 使用示例:
//
//	jsonMap, err := ConvertJSONBodyToMap(c)
func ConvertJSONBodyToMap(c *gin.Context) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := c.ShouldBindJSON(&result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetRequestParams 获取所有请求参数
// 整合Query参数、Form表单数据和JSON数据
// 参数说明:
//   - c: gin的Context对象
//
// 返回值:
//   - map[string]interface{}: 包含所有参数的Map
//   - error: 错误信息
//
// 使用示例:
//
//	params, err := GetRequestParams(c)
func GetRequestParams(c *gin.Context) (map[string]interface{}, error) {
	result := make(map[string]interface{})

	// 获取URL查询参数
	queryMap := ConvertQueryToMap(c.Request.URL.Query())
	for k, v := range queryMap {
		result[k] = v
	}

	// 根据Content-Type处理不同类型的请求体
	contentType := c.GetHeader("Content-Type")

	if strings.Contains(contentType, "application/json") {
		// 处理JSON数据
		jsonMap, err := ConvertJSONBodyToMap(c)
		if err == nil {
			for k, v := range jsonMap {
				result[k] = v
			}
		}
	} else if strings.Contains(contentType, "multipart/form-data") {
		// 处理multipart/form-data数据
		formMap, err := ConvertMultipartFormToMap(c, 8<<20) // 8MB限制
		if err == nil {
			for k, v := range formMap {
				result[k] = v
			}
		}
	} else if strings.Contains(contentType, "application/x-www-form-urlencoded") {
		// 处理普通表单数据
		formMap, err := ConvertFormToMap(c)
		if err == nil {
			for k, v := range formMap {
				result[k] = v
			}
		}
	}

	return result, nil
}

// ConvertMapToJSON 将map转换为JSON字符串
// 将map[string]interface{}类型的数据转换为JSON格式的字符串
// 参数说明:
//   - data: 需要转换的map数据
//
// 返回值:
//   - string: JSON格式的字符串
//   - error: 错误信息
//
// 使用示例:
//
//	data := map[string]interface{}{
//	    "name": "张三",
//	    "age": 18,
//	}
//	jsonStr, err := ConvertMapToJSON(data)
func ConvertMapToJSON(data map[string]interface{}) (string, error) {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	return string(jsonBytes), nil
}

// ConvertMapToStruct 将map转换为指定的结构体
// 将map[string]interface{}类型的数据转换为指定的结构体类型
// 参数说明:
//   - data: 需要转换的map数据
//   - result: 指向目标结构体的指针
//
// 返回值:
//   - error: 错误信息
//
// 使用示例:
//
//	type User struct {
//	    Name string `json:"name"`
//	    Age  int    `json:"age"`
//	}
//
//	data := map[string]interface{}{
//	    "name": "张三",
//	    "age": 18,
//	}
//	var user User
//	err := ConvertMapToStruct(data, &user)
// func ConvertMapToStruct(data map[string]interface{}, result interface{}) error {
// 	// 先将map转换为JSON
// 	jsonBytes, err := json.Marshal(data)
// 	if err != nil {
// 		return err
// 	}

// 	// 再将JSON解析为目标结构体
// 	return json.Unmarshal(jsonBytes, result)
// }

// GetRequestParamsAsJSON 获取所有请求参数并返回JSON字符串
// 整合Query参数、Form表单数据和JSON数据，并转换为JSON字符串
// 参数说明:
//   - c: gin的Context对象
//
// 返回值:
//   - string: JSON格式的字符串，包含所有请求参数
//   - error: 错误信息
//
// 使用示例:
//
//	jsonStr, err := GetRequestParamsAsJSON(c)
//	// 返回示例: {"name":"张三","age":18,"type":"user"}
func GetRequestParamsAsJSON(c *gin.Context) (string, error) {
	// 获取所有请求参数
	params, err := GetRequestParams(c)
	if err != nil {
		return "", err
	}

	// 将参数转换为JSON字符串
	return ConvertMapToJSON(params)
}
