package models

import "time"

type SemesterConfig struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:50;not null" json:"name"`
	StartDate string    `gorm:"size:10;not null" json:"start_date"`
	EndDate   string    `gorm:"size:10;not null" json:"end_date"`
	IsCurrent bool      `gorm:"default:false" json:"is_current"`
	Status    int       `gorm:"default:1" json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type ImportExportTask struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	TaskType     string    `gorm:"size:20;not null" json:"task_type"`
	TargetType   string    `gorm:"size:20;not null" json:"target_type"`
	FileURL      string    `gorm:"size:500" json:"file_url"`
	Status       string    `gorm:"size:20;not null;default:pending" json:"status"`
	TotalCount   int       `json:"total_count"`
	SuccessCount int       `json:"success_count"`
	FailCount    int       `json:"fail_count"`
	ErrorLog     string    `gorm:"type:text" json:"error_log"`
	CreatedBy    uint      `gorm:"index" json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
}

type Notification struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Title      string    `gorm:"size:200;not null" json:"title"`
	Content    string    `gorm:"type:text;not null" json:"content"`
	TargetType string    `gorm:"size:20;not null" json:"target_type"`
	TargetIDs  string    `gorm:"type:json" json:"target_ids"`
	SenderID   uint      `gorm:"index" json:"sender_id"`
	SendAt     time.Time `json:"send_at"`
	Status     int       `gorm:"default:1" json:"status"`
	Sender     User      `gorm:"foreignKey:SenderID" json:"sender,omitempty"`
}

type OperationLog struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	UserID        uint      `gorm:"index" json:"user_id"`
	OperationType string    `gorm:"size:50;not null" json:"operation_type"`
	TargetID      uint      `json:"target_id"`
	IP            string    `gorm:"size:50" json:"ip"`
	UserAgent     string    `gorm:"size:500" json:"user_agent"`
	RequestParams string    `gorm:"type:text" json:"request_params"`
	Result        string    `gorm:"size:20" json:"result"`
	DurationMs    int       `json:"duration_ms"`
	CreatedAt     time.Time `gorm:"index" json:"created_at"`
}

type SystemConfig struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ConfigKey   string    `gorm:"size:100;uniqueIndex;not null" json:"config_key"`
	ConfigValue string    `gorm:"type:text;not null" json:"config_value"`
	Description string    `gorm:"size:200" json:"description"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type DataDictionary struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	DictType  string `gorm:"size:50;not null;index" json:"dict_type"`
	DictKey   string `gorm:"size:50;not null" json:"dict_key"`
	DictValue string `gorm:"size:200;not null" json:"dict_value"`
	SortOrder int    `gorm:"default:0" json:"sort_order"`
	Status    int    `gorm:"default:1" json:"status"`
}
