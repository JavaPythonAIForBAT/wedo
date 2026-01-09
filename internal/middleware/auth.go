package middleware

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		fmt.Println("JWT Secret:", jwtSecret) // 调试输出
		fmt.Println("Received Token:", token) // 调试输出
		// JWT验证逻辑
		c.Next()
	}
}
