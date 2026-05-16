package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"time"

	"provincial-eval-system/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID")
		c.Header("Access-Control-Expose-Headers", "X-Request-ID")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

type bodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *bodyWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func AuditLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "GET" {
			c.Next()
			return
		}
		start := time.Now()
		var reqBody []byte
		if c.Request.Body != nil {
			reqBody, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(reqBody))
		}
		w := &bodyWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = w
		c.Next()
		duration := time.Since(start).Milliseconds()
		userID, _ := c.Get("user_id")
		go func() {
			log := models.OperationLog{
				UserID:        toUint(userID),
				OperationType: c.Request.Method + " " + c.Request.URL.Path,
				IP:            c.ClientIP(),
				UserAgent:     c.Request.UserAgent(),
				RequestParams: string(reqBody),
				Result:        "success",
				DurationMs:    int(duration),
				CreatedAt:     time.Now(),
			}
			if c.Writer.Status() >= 400 {
				log.Result = "fail"
			}
			models.DB.Create(&log)
		}()
	}
}

func toUint(v interface{}) uint {
	if v == nil {
		return 0
	}
	if id, ok := v.(uint); ok {
		return id
	}
	return 0
}

func AuditParams(params interface{}) string {
	data, _ := json.Marshal(params)
	return string(data)
}
