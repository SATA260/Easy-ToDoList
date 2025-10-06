package middleware

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
	"todolist/config"
	"todolist/pkg/jwtUtil"
)

// JWT 认证中间件
func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从 Authorization 头部获取 token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": http.StatusUnauthorized,
				"msg":  "请求未携带token，无权限访问，应在Authorization头部添加token",
			})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": http.StatusUnauthorized,
				"msg":  "Token格式不正确, 应为 Bearer [token]",
			})
			c.Abort()
			return
		}

		// parts[1] 是获取到的 tokenString
		userId, err := jwtUtil.ParseToken(parts[1], config.Get().Jwt.SecretKey)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": http.StatusUnauthorized,
				"msg":  "无效的Token",
			})
			c.Abort()
			return
		}

		c.Set("user_id", userId)
		c.Next()
	}
}
