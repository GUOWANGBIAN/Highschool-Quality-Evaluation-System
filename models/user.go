package models

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	Username      string         `gorm:"size:50;uniqueIndex;not null" json:"username"`
	Password      string         `gorm:"size:255;not null" json:"-"`
	RealName      string         `gorm:"size:50;not null" json:"real_name"`
	OrgID         uint           `gorm:"index;not null" json:"org_id"`
	StudentNumber string         `gorm:"size:30;index" json:"student_number"`
	IDCard        string         `gorm:"size:18" json:"id_card"`
	Phone         string         `gorm:"size:20" json:"phone"`
	Email         string         `gorm:"size:100" json:"email"`
	Status        int            `gorm:"default:1" json:"status"` // 1=正常 0=禁用
	LastLoginAt   *time.Time     `json:"last_login_at"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
	Organization  Organization   `gorm:"foreignKey:OrgID" json:"organization,omitempty"`
}

func (u *User) SetPassword(password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hash)
	return nil
}

func (u *User) CheckPassword(password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)) == nil
}

type UserRole struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	UserID   uint   `gorm:"index;not null" json:"user_id"`
	RoleID   uint   `gorm:"index;not null" json:"role_id"`
	OrgScope string `gorm:"size:20;not null" json:"org_scope"` // province/city/district/school/class
	User     User   `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Role     Role   `gorm:"foreignKey:RoleID" json:"role,omitempty"`
}

type Role struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `gorm:"size:50;not null" json:"name"`
	Code        string `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Description string `gorm:"size:200" json:"description"`
}

type Permission struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Name     string `gorm:"size:50;not null" json:"name"`
	Code     string `gorm:"size:100;uniqueIndex;not null" json:"code"`
	ParentID *uint  `gorm:"index" json:"parent_id"`
	Type     string `gorm:"size:20;not null" json:"type"` // menu/button/api
	Path     string `gorm:"size:200" json:"path"`
	SortOrder int   `gorm:"default:0" json:"sort_order"`
}

type RolePermission struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	RoleID       uint       `gorm:"index;not null" json:"role_id"`
	PermissionID uint       `gorm:"index;not null" json:"permission_id"`
	Role         Role       `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Permission   Permission `gorm:"foreignKey:PermissionID" json:"permission,omitempty"`
}

type StudentProfile struct {
	ID             uint   `gorm:"primaryKey" json:"id"`
	UserID         uint   `gorm:"uniqueIndex;not null" json:"user_id"`
	PoliticalStatus string `gorm:"size:20" json:"political_status"`
	Nationality    string `gorm:"size:20" json:"nationality"`
	NativePlace    string `gorm:"size:50" json:"native_place"`
	AdmissionDate  string `gorm:"size:10" json:"admission_date"`
	GraduateDate   string `gorm:"size:10" json:"graduate_date"`
	HomeAddress    string `gorm:"size:200" json:"home_address"`
	GuardianName   string `gorm:"size:50" json:"guardian_name"`
	GuardianPhone  string `gorm:"size:20" json:"guardian_phone"`
	User           User   `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
