package models

import (
	"log"
	"time"

	"provincial-eval-system/config"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var (
	DB  *gorm.DB
	RDB *redis.Client
)

func InitDB(cfg *config.Config) {
	var err error
	DB, err = gorm.Open(postgres.Open(cfg.Database.Master), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}

	sqlDB, _ := DB.DB()
	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetConnMaxIdleTime(30 * time.Minute)

	DB.AutoMigrate(
		&Organization{}, &User{}, &UserRole{}, &Permission{}, &RolePermission{},
		&StudentProfile{}, &EvaluationDimension{}, &EvaluationIndicator{},
		&EvaluationRecord{}, &EvaluationAttachment{}, &EvaluationAuditLog{},
		&TeacherComment{}, &GraduateReview{}, &SemesterConfig{},
		&ImportExportTask{}, &Notification{}, &OperationLog{},
		&SystemConfig{}, &DataDictionary{},
	)
}

func InitRedis(cfg *config.Config) {
	if cfg.Redis.Cluster {
		RDB = redis.NewClusterClient(&redis.ClusterOptions{
			Addrs: cfg.Redis.Addrs,
		})
	} else {
		RDB = redis.NewClient(&redis.Options{
			Addr:     cfg.Redis.Addrs[0],
			Password: cfg.Redis.Password,
		})
	}
}
