package models

import "time"

type Organization struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ParentID  *uint     `gorm:"index" json:"parent_id"`
	OrgType   string    `gorm:"size:20;not null;index" json:"org_type"` // province/city/district/school/grade/class
	Name      string    `gorm:"size:100;not null" json:"name"`
	Code      string    `gorm:"size:50;uniqueIndex" json:"code"`
	SortOrder int       `gorm:"default:0" json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	Children  []Organization `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}
