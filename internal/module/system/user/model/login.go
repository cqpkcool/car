package model

// LoginResponse 登录响应参数
type LoginResponse struct {
	Token     string `json:"token"`       // JWT token
	Username  string `json:"username"`    // 用户名
	RealName  string `json:"real_name"`   // 真实姓名
	Email     string `json:"email"`       // 邮箱
	Mobile    string `json:"mobile"`      // 手机号
	TenantID  uint   `json:"tenant_id"`   // 租户ID
	Status    int    `json:"status"`      // 状态
} 