package services

import (
	"context"
	"encoding/json"
	"time"

	"provincial-eval-system/models"
)

type StatsService struct{}

func NewStatsService() *StatsService {
	return &StatsService{}
}

type ProvinceStats struct {
	TotalStudents    int64 `json:"total_students"`
	TotalSchools     int64 `json:"total_schools"`
	TotalEvaluations int64 `json:"total_evaluations"`
	PendingAudits    int64 `json:"pending_audits"`
	ApprovedCount    int64 `json:"approved_count"`
	RegionStats      []RegionStat `json:"region_stats"`
}

type RegionStat struct {
	RegionName   string `json:"region_name"`
	StudentCount int64  `json:"student_count"`
	SubmitRate   float64 `json:"submit_rate"`
	ApproveRate  float64 `json:"approve_rate"`
}

type SchoolStats struct {
	TotalStudents    int64   `json:"total_students"`
	TotalEvaluations int64   `json:"total_evaluations"`
	SubmitRate       float64 `json:"submit_rate"`
	AuditPending     int64   `json:"audit_pending"`
	AuditApproved    int64   `json:"audit_approved"`
	GraduatePending  int64   `json:"graduate_pending"`
	GraduateDone     int64   `json:"graduate_done"`
}

// 获取全省统计
func (s *StatsService) GetProvinceStats() (*ProvinceStats, error) {
	ctx := context.Background()
	cacheKey := "stats:province"
	if cached, err := models.RDB.Get(ctx, cacheKey).Result(); err == nil {
		var stats ProvinceStats
		json.Unmarshal([]byte(cached), &stats)
		return &stats, nil
	}

	stats := &ProvinceStats{}
	// 统计学生总数
	models.DB.Model(&models.User{}).Where("status = 1").Count(&stats.TotalStudents)
	// 统计学校数
	models.DB.Model(&models.Organization{}).Where("org_type = 'school'").Count(&stats.TotalSchools)
	// 统计评价总数
	models.DB.Model(&models.EvaluationRecord{}).Count(&stats.TotalEvaluations)
	// 统计待审核
	models.DB.Model(&models.EvaluationRecord{}).Where("status NOT IN ('draft', 'approved', 'rejected')").Count(&stats.PendingAudits)
	// 统计已通过
	models.DB.Model(&models.EvaluationRecord{}).Where("status = 'approved'").Count(&stats.ApprovedCount)

	// 缓存10分钟
	data, _ := json.Marshal(stats)
	models.RDB.Set(ctx, cacheKey, string(data), 10*time.Minute)
	return stats, nil
}

// 获取学校统计
func (s *StatsService) GetSchoolStats(schoolID uint) (*SchoolStats, error) {
	ctx := context.Background()
	cacheKey := "stats:school:" + string(rune(schoolID))
	if cached, err := models.RDB.Get(ctx, cacheKey).Result(); err == nil {
		var stats SchoolStats
		json.Unmarshal([]byte(cached), &stats)
		return &stats, nil
	}

	stats := &SchoolStats{}
	// 获取学校所有班级IDs
	var classIDs []uint
	models.DB.Model(&models.Organization{}).Where("parent_id = ? AND org_type = 'class'", schoolID).Pluck("id", &classIDs)

	// 统计学生数
	models.DB.Model(&models.User{}).Where("org_id IN ?", classIDs).Count(&stats.TotalStudents)
	// 统计评价数
	models.DB.Model(&models.EvaluationRecord{}).Joins("JOIN users ON users.id = evaluation_records.student_id").Where("users.org_id IN ?", classIDs).Count(&stats.TotalEvaluations)
	// 统计待审核
	models.DB.Model(&models.EvaluationRecord{}).Joins("JOIN users ON users.id = evaluation_records.student_id").Where("users.org_id IN ? AND status = 'school_audit'", classIDs).Count(&stats.AuditPending)
	// 统计已通过
	models.DB.Model(&models.EvaluationRecord{}).Joins("JOIN users ON users.id = evaluation_records.student_id").Where("users.org_id IN ? AND status = 'approved'", classIDs).Count(&stats.AuditApproved)

	// 缓存5分钟
	data, _ := json.Marshal(stats)
	models.RDB.Set(ctx, cacheKey, string(data), 5*time.Minute)
	return stats, nil
}

// 获取区域统计
func (s *StatsService) GetRegionStats(regionID uint) ([]RegionStat, error) {
	var stats []RegionStat
	// 获取下级区域
	var children []models.Organization
	models.DB.Where("parent_id = ?", regionID).Find(&children)

	for _, child := range children {
		stat := RegionStat{RegionName: child.Name}
		// 统计该区域学生数
		var schoolIDs []uint
		models.DB.Model(&models.Organization{}).Where("parent_id = ? AND org_type = 'school'", child.ID).Pluck("id", &schoolIDs)
		var classIDs []uint
		models.DB.Model(&models.Organization{}).Where("parent_id IN ? AND org_type = 'class'", schoolIDs).Pluck("id", &classIDs)
		models.DB.Model(&models.User{}).Where("org_id IN ?", classIDs).Count(&stat.StudentCount)
		stats = append(stats, stat)
	}
	return stats, nil
}
