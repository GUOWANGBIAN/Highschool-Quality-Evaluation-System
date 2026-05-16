package handlers

import (
	"net/http"
	"time"

	"provincial-eval-system/middleware"
	"provincial-eval-system/models"

	"github.com/gin-gonic/gin"
)

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请输入用户名和密码"})
		return
	}
	var user models.User
	if err := models.DB.Preload("Organization").Where("username = ?", req.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "用户名或密码错误"})
		return
	}
	if !user.CheckPassword(req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "用户名或密码错误"})
		return
	}
	if user.Status == 0 {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "账号已被禁用"})
		return
	}
	// 获取用户角色
	var userRole models.UserRole
	models.DB.Where("user_id = ?", user.ID).First(&userRole)
	roleCode := "student"
	orgScope := "class"
	if userRole.ID > 0 {
		var role models.Role
		models.DB.First(&role, userRole.RoleID)
		roleCode = role.Code
		orgScope = userRole.OrgScope
	}
	token, err := middleware.GenerateToken(user.ID, user.Username, user.RealName, user.OrgID, roleCode, orgScope)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "生成令牌失败"})
		return
	}
	// 更新最后登录时间
	now := time.Now()
	models.DB.Model(&user).Update("last_login_at", &now)
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"token": token,
			"user": gin.H{
				"id":         user.ID,
				"username":   user.Username,
				"real_name":  user.RealName,
				"org_id":     user.OrgID,
				"org_name":   user.Organization.Name,
				"role_code":  roleCode,
				"org_scope":  orgScope,
			},
		},
	})
}

func Logout(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "已退出登录"})
}

func RefreshToken(c *gin.Context) {
	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")
	realName, _ := c.Get("real_name")
	orgID, _ := c.Get("org_id")
	roleCode, _ := c.Get("role_code")
	orgScope, _ := c.Get("org_scope")
	token, err := middleware.GenerateToken(userID.(uint), username.(string), realName.(string), orgID.(uint), roleCode.(string), orgScope.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "刷新令牌失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": gin.H{"token": token}})
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

func ChangePassword(c *gin.Context) {
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请输入旧密码和新密码"})
		return
	}
	userID, _ := c.Get("user_id")
	var user models.User
	models.DB.First(&user, userID)
	if !user.CheckPassword(req.OldPassword) {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "旧密码错误"})
		return
	}
	user.SetPassword(req.NewPassword)
	models.DB.Model(&user).Update("password", user.Password)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "密码修改成功"})
}

func GetProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var user models.User
	models.DB.Preload("Organization").First(&user, userID)
	var profile models.StudentProfile
	models.DB.Where("user_id = ?", userID).First(&profile)
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"user":    user,
			"profile": profile,
		},
	})
}

type UpdateProfileRequest struct {
	Phone string `json:"phone"`
	Email string `json:"email"`
}

func UpdateProfile(c *gin.Context) {
	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	userID, _ := c.Get("user_id")
	models.DB.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"phone": req.Phone,
		"email": req.Email,
	})
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功"})
}
