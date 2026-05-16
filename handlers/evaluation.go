package handlers

import (
	"net/http"
	"strconv"

	"provincial-eval-system/models"
	"provincial-eval-system/services"

	"github.com/gin-gonic/gin"
)

var evalService = services.NewEvaluationService()

type CreateEvaluationRequest struct {
	IndicatorID uint   `json:"indicator_id" binding:"required"`
	Content     string `json:"content"`
	Score       int    `json:"score" binding:"required,min=0"`
	SemesterID  uint   `json:"semester_id" binding:"required"`
}

func CreateEvaluation(c *gin.Context) {
	var req CreateEvaluationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请检查输入信息"})
		return
	}
	userID, _ := c.Get("user_id")
	record, err := evalService.CreateEvaluation(userID.(uint), req.IndicatorID, req.SemesterID, req.Content, req.Score)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": record, "message": "创建成功"})
}

func GetMyEvaluations(c *gin.Context) {
	userID, _ := c.Get("user_id")
	semesterID, _ := strconv.ParseUint(c.Query("semester_id"), 10, 32)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	records, total, err := evalService.GetEvaluations(userID.(uint), uint(semesterID), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"list":      records,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

type SubmitEvaluationRequest struct {
	RecordID uint `json:"record_id" binding:"required"`
}

func SubmitEvaluation(c *gin.Context) {
	var req SubmitEvaluationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	userID, _ := c.Get("user_id")
	if err := evalService.SubmitEvaluation(req.RecordID, userID.(uint)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "提交失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "提交成功"})
}

type UploadAttachmentRequest struct {
	RecordID   uint   `json:"record_id" binding:"required"`
	FileURL    string `json:"file_url" binding:"required"`
	FileName   string `json:"file_name" binding:"required"`
	FileSize   int64  `json:"file_size"`
	UploadType string `json:"upload_type"`
}

func UploadAttachment(c *gin.Context) {
	var req UploadAttachmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	if err := evalService.AddAttachment(req.RecordID, req.FileURL, req.FileName, req.FileSize, req.UploadType); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "上传失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "上传成功"})
}

func ListDimensions(c *gin.Context) {
	var dimensions []models.EvaluationDimension
	models.DB.Where("status = 1").Order("sort_order").Find(&dimensions)
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": dimensions})
}

func ListSemesters(c *gin.Context) {
	var semesters []models.SemesterConfig
	models.DB.Where("status = 1").Order("start_date DESC").Find(&semesters)
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": semesters})
}
