package handlers

import (
	"net/http"
	"strconv"

	"provincial-eval-system/models"

	"github.com/gin-gonic/gin"
)

// 用户管理
func ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	orgID, _ := strconv.ParseUint(c.Query("org_id"), 10, 32)
	keyword := c.Query("keyword")

	var users []models.User
	var total int64
	query := models.DB.Model(&models.User{})
	if orgID > 0 {
		query = query.Where("org_id = ?", orgID)
	}
	if keyword != "" {
		query = query.Where("real_name LIKE ? OR username LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	query.Count(&total)
	query.Preload("Organization").Offset((page - 1) * pageSize).Limit(pageSize).Find(&users)
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{"list": users, "total": total, "page": page, "page_size": pageSize},
	})
}

type CreateUserRequest struct {
	Username      string `json:"username" binding:"required,min=3,max=50"`
	Password      string `json:"password" binding:"required,min=6"`
	RealName      string `json:"real_name" binding:"required"`
	OrgID         uint   `json:"org_id" binding:"required"`
	StudentNumber string `json:"student_number"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	RoleCode      string `json:"role_code"`
}

func CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请检查输入信息"})
		return
	}
	user := &models.User{
		Username:      req.Username,
		RealName:      req.RealName,
		OrgID:         req.OrgID,
		StudentNumber: req.StudentNumber,
		Phone:         req.Phone,
		Email:         req.Email,
		Status:        1,
	}
	user.SetPassword(req.Password)
	if err := models.DB.Create(user).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"code": 409, "message": "用户名已存在"})
		return
	}
	// 分配角色
	if req.RoleCode != "" {
		var role models.Role
		if err := models.DB.Where("code = ?", req.RoleCode).First(&role).Error; err == nil {
			models.DB.Create(&models.UserRole{
				UserID:   user.ID,
				RoleID:   role.ID,
				OrgScope: "school",
			})
		}
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": user, "message": "创建成功"})
}

type UpdateUserRequest struct {
	RealName string `json:"real_name"`
	OrgID    uint   `json:"org_id"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Status   *int   `json:"status"`
}

func UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	updates := map[string]interface{}{}
	if req.RealName != "" {
		updates["real_name"] = req.RealName
	}
	if req.OrgID > 0 {
		updates["org_id"] = req.OrgID
	}
	if req.Phone != "" {
		updates["phone"] = req.Phone
	}
	if req.Email != "" {
		updates["email"] = req.Email
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	models.DB.Model(&models.User{}).Where("id = ?", id).Updates(updates)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功"})
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	models.DB.Delete(&models.User{}, id)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功"})
}

func ImportUsers(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "导入任务已创建"})
}

func ExportUsers(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "导出任务已创建"})
}

// 组织管理
func ListOrganizations(c *gin.Context) {
	var orgs []models.Organization
	models.DB.Where("parent_id IS NULL").Preload("Children").Preload("Children.Children").Find(&orgs)
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": orgs})
}

type CreateOrganizationRequest struct {
	ParentID  *uint  `json:"parent_id"`
	OrgType   string `json:"org_type" binding:"required"`
	Name      string `json:"name" binding:"required"`
	Code      string `json:"code" binding:"required"`
	SortOrder int    `json:"sort_order"`
}

func CreateOrganization(c *gin.Context) {
	var req CreateOrganizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请检查输入信息"})
		return
	}
	org := &models.Organization{
		ParentID:  req.ParentID,
		OrgType:   req.OrgType,
		Name:      req.Name,
		Code:      req.Code,
		SortOrder: req.SortOrder,
	}
	models.DB.Create(org)
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": org, "message": "创建成功"})
}

func UpdateOrganization(c *gin.Context) {
	id := c.Param("id")
	var req CreateOrganizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	models.DB.Model(&models.Organization{}).Where("id = ?", id).Updates(map[string]interface{}{
		"name":       req.Name,
		"code":       req.Code,
		"sort_order": req.SortOrder,
	})
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功"})
}

func DeleteOrganization(c *gin.Context) {
	id := c.Param("id")
	models.DB.Delete(&models.Organization{}, id)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功"})
}

// 指标管理
func ListIndicators(c *gin.Context) {
	var indicators []models.EvaluationIndicator
	models.DB.Preload("Dimension").Where("status = 1").Find(&indicators)
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": indicators})
}

type CreateIndicatorRequest struct {
	DimensionID uint   `json:"dimension_id" binding:"required"`
	ParentID    *uint  `json:"parent_id"`
	Name        string `json:"name" binding:"required"`
	ScoreMax    int    `json:"score_max" binding:"required"`
	Description string `json:"description"`
}

func CreateIndicator(c *gin.Context) {
	var req CreateIndicatorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请检查输入信息"})
		return
	}
	indicator := &models.EvaluationIndicator{
		DimensionID: req.DimensionID,
		ParentID:    req.ParentID,
		Name:        req.Name,
		ScoreMax:    req.ScoreMax,
		Description: req.Description,
		Status:      1,
	}
	models.DB.Create(indicator)
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": indicator, "message": "创建成功"})
}

func UpdateIndicator(c *gin.Context) {
	id := c.Param("id")
	var req CreateIndicatorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	models.DB.Model(&models.EvaluationIndicator{}).Where("id = ?", id).Updates(map[string]interface{}{
		"name":        req.Name,
		"score_max":   req.ScoreMax,
		"description": req.Description,
	})
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功"})
}

func DeleteIndicator(c *gin.Context) {
	id := c.Param("id")
	models.DB.Model(&models.EvaluationIndicator{}).Where("id = ?", id).Update("status", 0)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功"})
}

// 系统配置
func ListConfigs(c *gin.Context) {
	var configs []models.SystemConfig
	models.DB.Find(&configs)
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": configs})
}

func UpdateConfig(c *gin.Context) {
	var req models.SystemConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	models.DB.Where("config_key = ?", req.ConfigKey).Assign(map[string]interface{}{
		"config_value": req.ConfigValue,
		"description":  req.Description,
	}).FirstOrCreate(&req)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "配置已更新"})
}

// 统计
func GetProvinceStats(c *gin.Context) {
	stats, err := statsService.GetProvinceStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": stats})
}

func GetRegionStats(c *gin.Context) {
	orgID, _ := c.Get("org_id")
	stats, err := statsService.GetRegionStats(orgID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": stats})
}

func GetSchoolStats(c *gin.Context) {
	orgID, _ := c.Get("org_id")
	stats, err := statsService.GetSchoolStats(orgID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": stats})
}

// 通知
func ListNotifications(c *gin.Context) {
	var notifications []models.Notification
	models.DB.Order("send_at DESC").Limit(20).Find(&notifications)
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": notifications})
}

// 班级管理
func ListClasses(c *gin.Context) {
	orgID, _ := c.Get("org_id")
	var classes []models.Organization
	models.DB.Where("parent_id = ? AND org_type = 'class'", orgID).Find(&classes)
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": classes})
}

type CreateClassRequest struct {
	Name string `json:"name" binding:"required"`
	Code string `json:"code" binding:"required"`
}

func CreateClass(c *gin.Context) {
	var req CreateClassRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	orgID, _ := c.Get("org_id")
	class := &models.Organization{
		ParentID: orgID.(*uint),
		OrgType:  "class",
		Name:     req.Name,
		Code:     req.Code,
	}
	models.DB.Create(class)
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": class, "message": "创建成功"})
}

func UpdateClass(c *gin.Context) {
	id := c.Param("id")
	var req CreateClassRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	models.DB.Model(&models.Organization{}).Where("id = ?", id).Updates(map[string]interface{}{
		"name": req.Name,
		"code": req.Code,
	})
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功"})
}

// 导出
func ExportRegionData(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "导出任务已创建"})
}
