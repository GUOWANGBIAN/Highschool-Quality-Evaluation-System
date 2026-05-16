package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"provincial-eval-system/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("provincial-eval-jwt-secret-2024")

type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	RealName string `json:"real_name"`
	OrgID    uint   `json:"org_id"`
	RoleCode string `json:"role_code"`
	OrgScope string `json:"org_scope"`
	jwt.RegisteredClaims
}

func GenerateToken(userID uint, username, realName string, orgID uint, roleCode, orgScope string) (string, error) {
	claims := Claims{
		UserID:   userID,
		Username: username,
		RealName: realName,
		OrgID:    orgID,
		RoleCode: roleCode,
		OrgScope: orgScope,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未提供认证令牌"})
			c.Abort()
			return
		}
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "无效的认证令牌"})
			c.Abort()
			return
		}
		// 检查用户是否被禁用
		var user models.User
		if err := models.DB.First(&user, claims.UserID).Error; err != nil || user.Status == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "账号已被禁用"})
			c.Abort()
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("real_name", claims.RealName)
		c.Set("org_id", claims.OrgID)
		c.Set("role_code", claims.RoleCode)
		c.Set("org_scope", claims.OrgScope)
		c.Next()
	}
}

func RoleMiddleware(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleCode, _ := c.Get("role_code")
		roleStr, ok := roleCode.(string)
		if !ok {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "无权限"})
			c.Abort()
			return
		}
		for _, r := range roles {
			if r == roleStr {
				c.Next()
				return
			}
		}
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "权限不足"})
		c.Abort()
	}
}

// 缓存用户信息到Redis
func CacheUserInfo(userID uint) {
	ctx := context.Background()
	var user models.User
	models.DB.Preload("Organization").First(&user, userID)
	models.RDB.Set(ctx, "user:"+string(rune(userID)), user, 30*time.Minute)
}
