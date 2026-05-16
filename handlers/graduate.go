package handlers

import (
	"net/http"
	"strconv"

	"provincial-eval-system/models"
	"provincial-eval-system/services"

	"github.com/gin-gonic/gin"
)

var gradService = services.NewGraduateService()

func GetMyGraduateReview(c *gin.Context) {
	userID, _ := c.Get("user_id")
	review, err := gradService.GetGraduateReview(userID.(uint))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 200, "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": review})
}

type GenerateDraftRequest struct {
	StudentID uint `json:"student_id" binding:"required"`
}

func GenerateGraduateDraft(c *gin.Context) {
	var req GenerateDraftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请选择学生"})
		return
	}
	review, err := gradService.GenerateDraft(req.StudentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "生成失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": review, "message": "草稿生成成功"})
}

type SubmitGraduateRequest struct {
	ReviewID uint   `json:"review_id" binding:"required"`
	Content  string `json:"content"`
}

func SubmitGraduate(c *gin.Context) {
	var req SubmitGraduateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	// 更新内容
	if req.Content != "" {
		models.DB.Model(&models.GraduateReview{}).Where("id = ?", req.ReviewID).Update("final_text", req.Content)
	}
	teacherID, _ := c.Get("user_id")
	if err := gradService.SubmitForAudit(req.ReviewID, teacherID.(uint)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "提交失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "提交成功"})
}

func GetSchoolPendingGraduates(c *gin.Context) {
	orgID, _ := c.Get("org_id")
	var reviews []models.GraduateReview
	models.DB.Preload("Student").
		Joins("JOIN users ON users.id = graduate_reviews.student_id").
		Where("users.org_id = ? AND graduate_reviews.status = 'school_audit'", orgID).
		Find(&reviews)
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": reviews})
}

func SchoolAuditGraduate(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req AuditRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	approverID, _ := c.Get("user_id")
	if err := gradService.SchoolAudit(uint(id), req.Result == "approved", approverID.(uint)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "审核失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "审核成功"})
}

func GetProvincePendingGraduates(c *gin.Context) {
	var reviews []models.GraduateReview
	models.DB.Preload("Student").Where("status = 'province_audit'").Find(&reviews)
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": reviews})
}

// 获取班级学生
func GetClassStudents(c *gin.Context) {
	orgID, _ := c.Get("org_id")
	var students []models.User
	models.DB.Preload("Organization").Where("org_id = ?", orgID).Find(&students)
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": students})
}

// 创建评语
type CreateCommentRequest struct {
	StudentID   uint   `json:"student_id" binding:"required"`
	CommentType string `json:"comment_type" binding:"required,oneof=semester graduate"`
	Content     string `json:"content" binding:"required"`
	SemesterID  uint   `json:"semester_id"`
}

func CreateComment(c *gin.Context) {
	var req CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请检查输入信息"})
		return
	}
	comment := &models.TeacherComment{
		StudentID:   req.StudentID,
		CommentType: req.CommentType,
		Content:     req.Content,
		SemesterID:  req.SemesterID,
	}
	if err := models.DB.Create(comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": comment, "message": "评语创建成功"})
}

func UpdateComment(c *gin.Context) {
	id := c.Param("id")
	var req CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	models.DB.Model(&models.TeacherComment{}).Where("id = ?", id).Updates(map[string]interface{}{
		"content": req.Content,
	})
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功"})
}

func GetMyComments(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var comments []models.TeacherComment
	models.DB.Preload("Semester").Where("student_id = ?", userID).Order("created_at DESC").Find(&comments)
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": comments})
}
