package middleware

import (
	"mbs/config"
	"mbs/internal/database"
	"mbs/internal/utils/response"
	"net/http"
	"strings"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
)

// 白名单路径列表
var whiteList = []string{
	"/login",
	"/captcha",
	"/static",
}

// isInWhiteList 检查请求路径是否在白名单中
func isInWhiteList(requestPath string) bool {
	for _, path := range whiteList {
		if strings.HasPrefix(requestPath, path) {
			return true
		}
	}
	return false
}

// validateToken 验证token并返回claims
func validateToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.NewValidationError("无效的token签名", jwt.ValidationErrorSignatureInvalid)
		}
		// 从配置文件中读取JWT密钥
		cfg := config.GetConfig()
		return []byte(cfg.JWT.Secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, jwt.NewValidationError("无效的token", jwt.ValidationErrorClaimsInvalid)
}

// setUserContext 设置用户上下文信息
func setUserContext(c *gin.Context, claims jwt.MapClaims) {
	if userId, exists := claims["user_id"]; exists {
		c.Set("user_id", userId)
	}

	if username, exists := claims["username"]; exists {
		c.Set("username", username)
	}

	if tenantId, exists := claims["tenant_id"]; exists {
		c.Set("tenant_id", tenantId)
	}

	permission, err := database.GetPermission(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	c.Set("permission", permission)
}

// renderAuthExpiredPage 渲染认证过期页面
func renderAuthExpiredPage(c *gin.Context) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>按钮点击执行JS代码</title>
</head>
<body>
    <!-- 显示执行结果的区域 -->
    <p id="output"></p>

    <script>
        // 定义按钮点击时执行的函数
        function executeMyCode() {
            if (window.parent !== window) {
				// 如果在 iframe 中，使用 top 窗口通信
				window.top.postMessage({
					type: 'AUTH_EXPIRED',
					message: '登录已过期，请重新登录'
				}, '*');
			} else {
				// 否则自己跳转
				window.location.href = '/login';
			}
        }
		executeMyCode();
    </script>

</body>
</html>`)
}

// handleAuthFailure 处理认证失败的情况
func handleAuthFailure(c *gin.Context, message string) {
	// 检查请求是否期望HTML响应
	acceptHeader := c.GetHeader("Accept")
	if strings.Contains(acceptHeader, "text/html") || strings.Contains(acceptHeader, "application/xhtml+xml") {
		c.Redirect(http.StatusFound, "/login")
		c.Abort()
		return
	}
	response.ErrorWithCode(c, http.StatusUnauthorized, message)
	c.Abort()
}

// Auth JWT认证中间件
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if isInWhiteList(c.Request.URL.Path) {
			c.Next()
			return
		}
		var tokenString string
		// 首先尝试从请求头获取token
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) == 2 && parts[0] == "Bearer" {
				tokenString = parts[1]
			}
		}

		// 如果请求头中没有token，尝试从cookie中获取
		if tokenString == "" {
			var err error
			tokenString, err = c.Cookie("token")
			if err != nil {
				handleAuthFailure(c, "未提供认证信息")
				return
			}
		}

		claims, err := validateToken(tokenString)
		if err != nil {
			handleAuthFailure(c, "无效的token")
			return
		}

		setUserContext(c, claims)
		// if !cache.CheckUserPermission(claims["user_id"], c.Request.URL.Path) {
		// 	response.ErrorWithCode(c, http.StatusForbidden, "没有权限")
		// 	c.Abort()
		// 	return
		// }
		c.Next()
	}
}

// isIframeRequest 检查是否是iframe请求
func isIframeRequest(c *gin.Context) bool {
	// 检查X-Requested-With头
	if c.GetHeader("X-Requested-With") == "iframe" {
		return true
	}
	// 检查Referer头是否包含父页面
	referer := c.GetHeader("Referer")
	if referer != "" && strings.Contains(referer, "/admin") {
		return true
	}
	return false
}

// ViewAuth 视图认证中间件
func ViewAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if isInWhiteList(c.Request.URL.Path) {
			c.Next()
			return
		}

		tokenString, err := c.Cookie("token")
		if err != nil {
			// 如果是iframe请求，返回特殊的HTML页面来触发父页面跳转
			//if isIframeRequest(c) {
			//	renderAuthExpiredPage(c)
			//	c.Abort()
			//	return
			//}
			//c.Redirect(http.StatusFound, "/login")
			//c.Abort()
			//return
			renderAuthExpiredPage(c)
			c.Abort()
			return
		}

		claims, err := validateToken(tokenString)
		if err != nil {
			// 如果是iframe请求，返回特殊的HTML页面来触发父页面跳转
			if isIframeRequest(c) {
				renderAuthExpiredPage(c)
				c.Abort()
				return
			}
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		setUserContext(c, claims)
		c.Next()
	}
}
