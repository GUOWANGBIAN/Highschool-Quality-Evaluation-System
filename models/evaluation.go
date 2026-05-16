package models

import (
	"time"

	"gorm.io/gorm"
)

type EvaluationDimension struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	Name      string `gorm:"size:50;not null" json:"name"`
	SortOrder int    `gorm:"default:0" json:"sort_order"`
	Weight    float64 `gorm:"default:1" json:"weight"`
	Status    int    `gorm:"default:1" json:"status"`
}

type EvaluationIndicator struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	DimensionID uint   `gorm:"index;not null" json:"dimension_id"`
	ParentID    *uint  `gorm:"index" json:"parent_id"`
	Name        string `gorm:"size:100;not null" json:"name"`
	ScoreMax    int    `gorm:"not null" json:"score_max"`
	Description string `gorm:"size:500" json:"description"`
	Status      int    `gorm:"default:1" json:"status"`
	Dimension   EvaluationDimension `gorm:"foreignKey:DimensionID" json:"dimension,omitempty"`
}

type EvaluationRecord struct {
	ID               uint           `gorm:"primaryKey" json:"id"`
	StudentID        uint           `gorm:"index;not null" json:"student_id"`
	IndicatorID      uint           `gorm:"index;not null" json:"indicator_id"`
	Content          string         `gorm:"type:text" json:"content"`
	EvidenceURL      string         `gorm:"size:500" json:"evidence_url"`
	Score            int            `json:"score"`
	Status           string         `gorm:"size:20;not null;default:draft;index" json:"status"`
	SemesterID       uint           `gorm:"index;not null" json:"semester_id"`
	SubmitTime       *time.Time     `json:"submit_time"`
	CurrentAuditLevel string       `gorm:"size:20;default:school" json:"current_audit_level"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
	Student          User               `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Indicator        EvaluationIndicator `gorm:"foreignKey:IndicatorID" json:"indicator,omitempty"`
	Semester         SemesterConfig      `gorm:"foreignKey:SemesterID" json:"semester,omitempty"`
	Attachments      []EvaluationAttachment `gorm:"foreignKey:RecordID" json:"attachments,omitempty"`
}

type EvaluationAttachment struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	RecordID   uint      `gorm:"index;not null" json:"record_id"`
	FileURL    string    `gorm:"size:500;not null" json:"file_url"`
	FileName   string    `gorm:"size:200;not null" json:"file_name"`
	FileSize   int64     `json:"file_size"`
	UploadType string    `gorm:"size:20" json:"upload_type"`
	CreatedAt  time.Time `json:"created_at"`
}

type EvaluationAuditLog struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	RecordID    uint      `gorm:"index;not null" json:"record_id"`
	FromLevel   string    `gorm:"size:20" json:"from_level"`
	ToLevel     string    `gorm:"size:20" json:"to_level"`
	AuditorID   uint      `gorm:"index;not null" json:"auditor_id"`
	AuditResult string    `gorm:"size:20;not null" json:"audit_result"`
	AuditComment string   `gorm:"type:text" json:"audit_comment"`
	CreatedAt   time.Time `json:"created_at"`
	Auditor     User      `gorm:"foreignKey:AuditorID" json:"auditor,omitempty"`
}
