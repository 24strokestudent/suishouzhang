package middleware

import (
	"net/http"
	"strings"
	"suishouzhang/store"

	"github.com/gin-gonic/gin"
)

func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {

		req := strings.TrimSpace(c.GetHeader("Authorization"))

		if req == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "未登录或登录已过期"})
			return

		}
		if strings.HasPrefix(req, "Bearer ") == false {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "未登录或登录已过期"})
			return

		}
		token := strings.TrimPrefix(req, "Bearer ")
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "未登录或登录已过期"})
			return
		}
		username, errs := store.GetUsername(token)
		if errs != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "未登录或登录已过期"})
			return
		}
		user, errs := store.GetUserByName(username)
		if errs != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "未登录或登录已过期"})
			return
		}
		c.Set("user_id", user.Userid)
		c.Set("user", user)
		c.Set("username", username)
		c.Set("token", token)
		c.Next()

	}

}
