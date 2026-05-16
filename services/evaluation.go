package services

import (
	"context"
	"fmt"
	"time"

	"provincial-eval-system/models"

	"gorm.io/gorm"
)

type EvaluationService struct{}

func NewEvaluationService() *EvaluationService {
	return &EvaluationService{}
}

// 创建评价记录
func (s *EvaluationService) CreateEvaluation(studentID, indicatorID, semesterID uint, content string, score int) (*models.EvaluationRecord, error) {
	record := &models.EvaluationRecord{
		StudentID:   studentID,
		IndicatorID: indicatorID,
		Content:     content,
		Score:       score,
		Status:      "draft",
		SemesterID:  semesterID,
	}
	if err := models.DB.Create(record).Error; err != nil {
		return nil, err
	}
	return record, nil
}

// 提交评价（异步落库）
func (s *EvaluationService) SubmitEvaluation(recordID, studentID uint) error {
	// 先更新Redis缓存
	ctx := context.Background()
	cacheKey := fmt.Sprintf("eval:submitting:%d", recordID)
	models.RDB.Set(ctx, cacheKey, "submitting", 5*time.Minute)

	// 异步写入DB
	return PublishMessage("evaluation_submit", map[string]interface{}{
		"record_id":  recordID,
		"student_id": studentID,
		"action":     "submit",
	})
}

// 审核评价
func (s *EvaluationService) AuditEvaluation(recordID, auditorID uint, result, comment, fromLevel, toLevel string) error {
	return models.DB.Transaction(func(tx *gorm.DB) error {
		// 更新记录状态
		statusMap := map[string]string{
			"school_audit":   "school_audit",
			"district_audit": "district_audit",
			"city_audit":     "city_audit",
			"province_audit": "province_audit",
			"approved":       "approved",
			"rejected":       "rejected",
		}
		newStatus := statusMap[toLevel]
		if newStatus == "" {
			newStatus = toLevel
		}
		if err := tx.Model(&models.EvaluationRecord{}).Where("id = ?", recordID).Updates(map[string]interface{}{
			"status":              newStatus,
			"current_audit_level": toLevel,
		}).Error; err != nil {
			return err
		}
		// 记录审核日志
		log := &models.EvaluationAuditLog{
			RecordID:     recordID,
			FromLevel:    fromLevel,
			ToLevel:      toLevel,
			AuditorID:    auditorID,
			AuditResult:  result,
			AuditComment: comment,
		}
		return tx.Create(log).Error
	})
}

// 获取评价列表（支持分表查询）
func (s *EvaluationService) GetEvaluations(studentID uint, semesterID uint, page, pageSize int) ([]models.EvaluationRecord, int64, error) {
	var records []models.EvaluationRecord
	var total int64
	query := models.DB.Model(&models.EvaluationRecord{})
	if studentID > 0 {
		query = query.Where("student_id = ?", studentID)
	}
	if semesterID > 0 {
		query = query.Where("semester_id = ?", semesterID)
	}
	query.Count(&total)
	err := query.Preload("Indicator").Preload("Semester").Preload("Attachments").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Order("created_at DESC").Find(&records).Error
	return records, total, err
}

// 获取待审核列表
func (s *EvaluationService) GetPendingAudits(orgID uint, auditLevel string, page, pageSize int) ([]models.EvaluationRecord, int64, error) {
	var records []models.EvaluationRecord
	var total int64
	query := models.DB.Model(&models.EvaluationRecord{}).
		Where("status = ? AND current_audit_level = ?", auditLevel+"_audit", auditLevel)
	// 根据组织范围过滤
	query.Joins("JOIN users ON users.id = evaluation_records.student_id").
		Where("users.org_id = ?", orgID)
	query.Count(&total)
	err := query.Preload("Student").Preload("Indicator").Preload("Semester").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Order("created_at DESC").Find(&records).Error
	return records, total, err
}

// 上传佐证材料
func (s *EvaluationService) AddAttachment(recordID uint, fileURL, fileName string, fileSize int64, uploadType string) error {
	attachment := &models.EvaluationAttachment{
		RecordID:   recordID,
		FileURL:    fileURL,
		FileName:   fileName,
		FileSize:   fileSize,
		UploadType: uploadType,
	}
	return models.DB.Create(attachment).Error
}
