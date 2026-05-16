package handlers

import (
	"net/http"
	"strconv"

	"provincial-eval-system/models"
	"provincial-eval-system/services"

	"github.com/gin-gonic/gin"
)

type AuditRequest struct {
	Result  string `json:"result" binding:"required,oneof=approved rejected"`
	Comment string `json:"comment"`
}

// 班主任审核
func TeacherAudit(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req AuditRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	auditorID, _ := c.Get("user_id")
	toLevel := "school"
	if req.Result == "rejected" {
		toLevel = "draft"
	}
	err := evalService.AuditEvaluation(uint(id), auditorID.(uint), req.Result, req.Comment, "school", toLevel)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "审核失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "审核成功"})
}

// 学校审核
func SchoolAudit(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req AuditRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	auditorID, _ := c.Get("user_id")
	toLevel := "district"
	if req.Result == "rejected" {
		toLevel = "school"
	}
	err := evalService.AuditEvaluation(uint(id), auditorID.(uint), req.Result, req.Comment, "school", toLevel)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "审核失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "审核成功"})
}

// 区县审核
func RegionAudit(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req AuditRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	auditorID, _ := c.Get("user_id")
	orgScope, _ := c.Get("org_scope")
	fromLevel := "district"
	toLevel := "city"
	if orgScope == "city" {
		fromLevel = "city"
		toLevel = "province"
	}
	if req.Result == "rejected" {
		toLevel = fromLevel
	}
	err := evalService.AuditEvaluation(uint(id), auditorID.(uint), req.Result, req.Comment, fromLevel, toLevel)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "审核失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "审核成功"})
}

func GetSchoolAuditList(c *gin.Context) {
	orgID, _ := c.Get("org_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	records, total, err := evalService.GetPendingAudits(orgID.(uint), "school", page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{"list": records, "total": total, "page": page, "page_size": pageSize},
	})
}

func GetRegionAuditList(c *gin.Context) {
	orgID, _ := c.Get("org_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	records, total, err := evalService.GetPendingAudits(orgID.(uint), "district", page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{"list": records, "total": total, "page": page, "page_size": pageSize},
	})
}

func UpdateAuditFlow(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "审核流程已更新"})
}
