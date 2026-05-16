package models

import (
	"time"

	"gorm.io/gorm"
)

type TeacherComment struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	StudentID   uint           `gorm:"index;not null" json:"student_id"`
	CommentType string         `gorm:"size:20;not null" json:"comment_type"` // semester/graduate
	Content     string         `gorm:"type:text;not null" json:"content"`
	SemesterID  uint           `gorm:"index" json:"semester_id"`
	IsLocked    bool           `gorm:"default:false" json:"is_locked"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Student     User           `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Semester    SemesterConfig `gorm:"foreignKey:SemesterID" json:"semester,omitempty"`
}

type GraduateReview struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	StudentID  uint       `gorm:"uniqueIndex;not null" json:"student_id"`
	FinalText  string     `gorm:"type:text;not null" json:"final_text"`
	GeneratedAt time.Time `json:"generated_at"`
	Status     string     `gorm:"size:20;not null;default:draft" json:"status"` // draft/finalized
	ApprovedBy *uint      `gorm:"index" json:"approved_by"`
	ApprovedAt *time.Time `json:"approved_at"`
	Student    User       `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Approver   *User      `gorm:"foreignKey:ApprovedBy" json:"approver,omitempty"`
}
