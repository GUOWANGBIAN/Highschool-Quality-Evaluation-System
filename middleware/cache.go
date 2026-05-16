package middleware

import (
	"context"
	"crypto/md5"
	"fmt"
	"time"

	"provincial-eval-system/models"

	"github.com/gin-gonic/gin"
)

func CacheMiddleware(duration time.Duration, keyPrefix string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if models.RDB == nil || c.Request.Method != "GET" {
			c.Next()
			return
		}
		key := fmt.Sprintf("%s:%x", keyPrefix, md5.Sum([]byte(c.Request.URL.String())))
		ctx := context.Background()
		cached, err := models.RDB.Get(ctx, key).Result()
		if err == nil {
			c.Header("X-Cache", "HIT")
			c.Data(200, "application/json; charset=utf-8", []byte(cached))
			c.Abort()
			return
		}
		w := &bodyWriter{body: newBuffer(), ResponseWriter: c.Writer}
		c.Writer = w
		c.Next()
		if c.Writer.Status() == 200 {
			models.RDB.Set(ctx, key, w.body.String(), duration)
		}
	}
}

func newBuffer() *bodyBuffer {
	return &bodyBuffer{}
}

type bodyBuffer struct {
	data []byte
}

func (b *bodyBuffer) Write(p []byte) (int, error) {
	b.data = append(b.data, p...)
	return len(p), nil
}

func (b *bodyBuffer) String() string {
	return string(b.data)
}
