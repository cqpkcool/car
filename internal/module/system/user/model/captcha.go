package model

// CaptchaResponse 验证码响应
type CaptchaResponse struct {
	CaptchaId string `json:"captcha_id"` // 验证码ID
	ImageUrl  string `json:"image_url"`  // 验证码图片URL
}

// LoginRequest 登录请求参数
type LoginRequest struct {
	Username string `json:"username" binding:"required" example:"admin"`     // 用户名
	Password string `json:"password" binding:"required" example:"123456"`    // 密码
	Captcha  string `json:"captcha" binding:"required" example:"1234"`      // 验证码
} 