package template

import (
	"html/template"
	"net/url"
)

// FuncMap 返回所有可用的模板函数
func FuncMap() template.FuncMap {
	return template.FuncMap{
		"unUrl": func(escapedPath string) string {
			result, _ := url.PathUnescape(escapedPath)
			return result
		},
	}
}
