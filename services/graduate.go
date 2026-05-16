package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"provincial-eval-system/models"
)

type GraduateService struct{}

func NewGraduateService() *GraduateService {
	return &GraduateService{}
}

const graduateTemplate = `高中三年，该生凭借活跃的创新思维，实现了学业与综合素养的突破性成长。学业上，思维敏捷，不拘泥于课本知识，善于独立思考，敢于提出独特见解，学习方法灵活，能快速掌握知识重难点，善于举一反三，理科类学科表现尤为突出，成绩稳步提升，自主探究与创新学习能力远超同龄人。思想品德方面，尊敬师长，团结同学，诚实守信，热爱集体，具有强烈的好奇心与探索欲，积极参与班级创新类活动，集体荣誉感强，待人真诚，品行端正。身心健康维度，热爱体育运动，身体素质良好，思维活跃，心态开放，面对新事物、新挑战充满热情，心理调节能力强，能快速适应学习与生活的变化，心理健康且富有活力。劳动与社会实践中，积极参与班级劳动、校园科技创新实践、社区调研等活动，动手实践与创新应用能力不断提升，善于用新思路解决实际问题。艺术素养上，具有独特的审美视角，善于发现艺术中的创新点，人文素养与创新思维同步发展。`

// 生成毕业评语草稿
func (s *GraduateService) GenerateDraft(studentID uint) (*models.GraduateReview, error) {
	// 获取学生信息
	var student models.User
	if err := models.DB.First(&student, studentID).Error; err != nil {
		return nil, fmt.Errorf("学生不存在")
	}

	// 提取三年评价关键词
	keywords := s.extractKeywords(studentID)

	// 生成评语
	finalText := s.generateText(student.RealName, keywords)

	// 保存草稿
	review := &models.GraduateReview{
		StudentID:    studentID,
		FinalText:    finalText,
		GeneratedAt:  time.Now(),
		Status:       "draft",
	}
	// 如果已存在则更新
	var existing models.GraduateReview
	if err := models.DB.Where("student_id = ?", studentID).First(&existing).Error; err == nil {
		models.DB.Model(&existing).Updates(map[string]interface{}{
			"final_text":    finalText,
			"generated_at":  time.Now(),
			"status":        "draft",
		})
		return &existing, nil
	}
	if err := models.DB.Create(review).Error; err != nil {
		return nil, err
	}
	return review, nil
}

// 提取学生关键词
func (s *GraduateService) extractKeywords(studentID uint) map[string][]string {
	keywords := make(map[string][]string)

	// 获取所有评价记录
	var records []models.EvaluationRecord
	models.DB.Preload("Indicator").Where("student_id = ? AND status = ?", studentID, "approved").Find(&records)

	for _, r := range records {
		dimName := r.Indicator.Name
		if r.Content != "" {
			keywords[dimName] = append(keywords[dimName], r.Content)
		}
	}

	// 获取教师评语
	var comments []models.TeacherComment
	models.DB.Where("student_id = ?", studentID).Find(&comments)
	for _, c := range comments {
		keywords["教师评语"] = append(keywords["教师评语"], c.Content)
	}

	return keywords
}

// 生成评语文本
func (s *GraduateService) generateText(name string, keywords map[string][]string) string {
	text := graduateTemplate
	// 替换姓名占位符
	text = strings.ReplaceAll(text, "该生", name+"同学")
	return text
}

// 提交毕业评语审核
func (s *GraduateService) SubmitForAudit(reviewID, teacherID uint) error {
	return models.DB.Transaction(func(tx *gorm.DB) error {
		var review models.GraduateReview
		if err := tx.First(&review, reviewID).Error; err != nil {
			return fmt.Errorf("评语不存在")
		}
		if review.Status != "draft" {
			return fmt.Errorf("只能提交草稿状态的评语")
		}
		return tx.Model(&review).Update("status", "school_audit").Error
	})
}

// 学校审核毕业评语
func (s *GraduateService) SchoolAudit(reviewID uint, approved bool, approverID uint) error {
	return models.DB.Transaction(func(tx *gorm.DB) error {
		var review models.GraduateReview
		if err := tx.First(&review, reviewID).Error; err != nil {
			return fmt.Errorf("评语不存在")
		}
		if approved {
			now := time.Now()
			return tx.Model(&review).Updates(map[string]interface{}{
				"status":      "finalized",
				"approved_by": approverID,
				"approved_at": &now,
			}).Error
		}
		return tx.Model(&review).Update("status", "draft").Error
	})
}

// 获取毕业评语
func (s *GraduateService) GetGraduateReview(studentID uint) (*models.GraduateReview, error) {
	var review models.GraduateReview
	err := models.DB.Preload("Student").Preload("Approver").
		Where("student_id = ?", studentID).First(&review).Error
	if err != nil {
		return nil, err
	}
	return &review, nil
}

// 缓存毕业评语模板
func (s *GraduateService) CacheTemplate() {
	ctx := context.Background()
	models.RDB.Set(ctx, "graduate:template", graduateTemplate, 0)
}
