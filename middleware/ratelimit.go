package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"provincial-eval-system/models"

	"github.com/gin-gonic/gin"
)

type RateLimitConfig struct {
	MaxRequests int
	Window      time.Duration
	KeyFunc     func(c *gin.Context) string
}

func RateLimitMiddleware() gin.HandlerFunc {
	configs := map[string]RateLimitConfig{
		"login": {MaxRequests: 10, Window: time.Minute, KeyFunc: func(c *gin.Context) string {
			return fmt.Sprintf("ratelimit:login:%s", c.ClientIP())
		}},
		"submit": {MaxRequests: 3, Window: time.Minute, KeyFunc: func(c *gin.Context) string {
			userID, _ := c.Get("user_id")
			return fmt.Sprintf("ratelimit:submit:%v", userID)
		}},
		"export": {MaxRequests: 1, Window: time.Minute, KeyFunc: func(c *gin.Context) string {
			userID, _ := c.Get("user_id")
			return fmt.Sprintf("ratelimit:export:%v", userID)
		}},
	}

	return func(c *gin.Context) {
		if models.RDB == nil {
			c.Next()
			return
		}
		var config RateLimitConfig
		path := c.Request.URL.Path
		switch {
		case path == "/api/login":
			config = configs["login"]
		case path == "/api/student/evaluation" && c.Request.Method == "POST":
			config = configs["submit"]
		case path == "/api/export" || path == "/api/region/export":
			config = configs["export"]
		default:
			config = RateLimitConfig{MaxRequests: 60, Window: time.Minute, KeyFunc: func(c *gin.Context) string {
				return fmt.Sprintf("ratelimit:default:%s", c.ClientIP())
			}}
		}

		key := config.KeyFunc(c)
		ctx := context.Background()
		count, err := models.RDB.Incr(ctx, key).Result()
		if err != nil {
			c.Next()
			return
		}
		if count == 1 {
			models.RDB.Expire(ctx, key, config.Window)
		}
		if count > int64(config.MaxRequests) {
			c.JSON(http.StatusTooManyRequests, gin.H{"code": 429, "message": "请求过于频繁，请稍后再试"})
			c.Abort()
			return
		}
		c.Next()
	}
}
