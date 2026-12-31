package controller

import (
	"mbs/config"
	"mbs/internal/database"
	service2 "mbs/internal/module/system/user/service"
	"mbs/internal/utils/response"
	"net/http"

	"mbs/internal/middleware"

	"github.com/gin-gonic/gin"
)

// AuthController 认证控制器
type AuthController struct {
	userService *service2.UserService
}

// NewAuthController 创建认证控制器并初始化路由
func NewAuthController(r *gin.RouterGroup) *AuthController {
	ctrl := &AuthController{
		userService: service2.NewUserService(database.GetDB(), config.GetConfig()),
	}
	// 注册认证相关路由
	r.GET("/login", ctrl.Index)
	r.POST("/login", ctrl.Login)
	r.GET("/captcha", ctrl.GetCaptcha)
	// 需要视图认证的路由
	viewAuth := r.Group("", middleware.ViewAuth())
	{
		viewAuth.GET("/admin", ctrl.Admin) // 添加管理页面路由
	}
	// 需要API认证的路由
	auth := r.Group("", middleware.Auth())
	{
		auth.POST("/logout", ctrl.Logout)
	}
	return ctrl
}

// Index 登录页面
func (ac *AuthController) Index(c *gin.Context) {
	c.HTML(200, "login.html", gin.H{
		"title": "登录页面",
	})
}

// Login 用户登录
func (ac *AuthController) Login(ctx *gin.Context) {
	var loginReq service2.LoginRequest
	if err := ctx.ShouldBindJSON(&loginReq); err != nil {
		response.ErrorWithCode(ctx, http.StatusBadRequest, "无效的请求参数")
		return
	}
	resp, err := ac.userService.Login(&loginReq)
	if err != nil {
		response.ErrorWithCode(ctx, http.StatusUnauthorized, err.Error())
		return
	}
	// 从配置中获取JWT过期时间（秒）
	cfg := config.GetConfig()
	expireTime := cfg.JWT.Expire
	// 设置cookie，过期时间使用配置的值
	ctx.SetCookie(
		"token",    // cookie名称
		resp.Token, // cookie值
		expireTime, // 过期时间(秒)
		"/",        // 路径
		"",         // 域名
		false,      // 是否只能通过HTTPS访问
		true,       // 是否禁止JS访问
	)
	response.Success(ctx, resp)
}

// Logout 用户登出
func (ac *AuthController) Logout(ctx *gin.Context) {
	// 清除cookie中的token
	ctx.SetCookie(
		"token", // cookie名称
		"",      // 清空cookie值
		-1,      // 立即过期
		"/",     // 路径
		"",      // 域名
		false,   // 是否只能通过HTTPS访问
		true,    // 是否禁止JS访问
	)
	response.Success(ctx, gin.H{
		"redirectUrl": "/login",
	})
}

// GetCaptcha 获取验证码
func (ac *AuthController) GetCaptcha(ctx *gin.Context) {
	captcha, err := service2.GenerateCaptcha()
	if err != nil {
		response.ErrorWithCode(ctx, http.StatusInternalServerError, "生成验证码失败")
		return
	}

	response.Success(ctx, captcha)
}

// Admin 管理页面
func (ac *AuthController) Admin(c *gin.Context) {
	c.HTML(200, "admin.html", gin.H{
		"title": "管理页面",
	})
}
