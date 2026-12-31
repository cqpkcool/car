package service

import (
	"github.com/mojocn/base64Captcha"
)

// 定义验证码存储
var store = base64Captcha.DefaultMemStore

// CaptchaResponse 验证码响应结构
type CaptchaResponse struct {
	CaptchaId  string `json:"captchaId"`
	CaptchaImg string `json:"captchaImg"`
}

// GenerateCaptcha 生成验证码
func GenerateCaptcha() (*CaptchaResponse, error) {
	// 配置验证码参数
	driver := base64Captcha.NewDriverDigit(
		40,  // 高度
		120, // 宽度
		4,   // 验证码长度
		0.7, // 干扰强度
		20,  // 行数
	)

	// 创建验证码
	c := base64Captcha.NewCaptcha(driver, store)
	id, b64s, err := c.Generate()
	if err != nil {
		return nil, err
	}

	return &CaptchaResponse{
		CaptchaId:  id,
		CaptchaImg: b64s,
	}, nil
}

// VerifyCaptcha 验证验证码
func VerifyCaptcha(captchaId, captchaCode string) bool {
	return store.Verify(captchaId, captchaCode, true)
} 