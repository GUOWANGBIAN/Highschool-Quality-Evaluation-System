package main

import (
	"fmt"
	"log"
	"os"

	"provincial-eval-system/config"
	"provincial-eval-system/handlers"
	"provincial-eval-system/middleware"
	"provincial-eval-system/models"
	"provincial-eval-system/services"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	gin.SetMode(cfg.App.Mode)
	models.InitDB(cfg)
	models.InitRedis(cfg)
	services.InitMQ(cfg)

	r := gin.Default()
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.RequestIDMiddleware())
	r.Use(middleware.AuditLogMiddleware())
	r.Use(middleware.RateLimitMiddleware())

	api := r.Group("/api")
	{
		api.POST("/login", handlers.Login)
		api.POST("/logout", handlers.Logout)
		api.POST("/refresh-token", handlers.RefreshToken)
		api.POST("/change-password", middleware.AuthMiddleware(), handlers.ChangePassword)

		auth := api.Group("/")
		auth.Use(middleware.AuthMiddleware())
		{
			// 省级管理员
			admin := auth.Group("/admin")
			admin.Use(middleware.RoleMiddleware("province_admin"))
			{
				admin.GET("/users", handlers.ListUsers)
				admin.POST("/users", handlers.CreateUser)
				admin.PUT("/users/:id", handlers.UpdateUser)
				admin.DELETE("/users/:id", handlers.DeleteUser)
				admin.POST("/users/import", handlers.ImportUsers)
				admin.GET("/users/export", handlers.ExportUsers)

				admin.GET("/organizations", handlers.ListOrganizations)
				admin.POST("/organizations", handlers.CreateOrganization)
				admin.PUT("/organizations/:id", handlers.UpdateOrganization)
				admin.DELETE("/organizations/:id", handlers.DeleteOrganization)

				admin.GET("/indicators", handlers.ListIndicators)
				admin.POST("/indicators", handlers.CreateIndicator)
				admin.PUT("/indicators/:id", handlers.UpdateIndicator)
				admin.DELETE("/indicators/:id", handlers.DeleteIndicator)

				admin.PUT("/audit/flow", handlers.UpdateAuditFlow)
				admin.GET("/stats/province", handlers.GetProvinceStats)
				admin.GET("/graduate/province-pending", handlers.GetProvincePendingGraduates)

				admin.GET("/system/configs", handlers.ListConfigs)
				admin.POST("/system/configs", handlers.UpdateConfig)
			}

			// 市级/区县级管理员
			region := auth.Group("/region")
			region.Use(middleware.RoleMiddleware("city_admin", "district_admin"))
			{
				region.GET("/stats", handlers.GetRegionStats)
				region.GET("/audit", handlers.GetRegionAuditList)
				region.PUT("/audit/:id", handlers.RegionAudit)
				region.GET("/export", handlers.ExportRegionData)
			}

			// 学校管理员
			school := auth.Group("/school")
			school.Use(middleware.RoleMiddleware("school_admin"))
			{
				school.GET("/classes", handlers.ListClasses)
				school.POST("/classes", handlers.CreateClass)
				school.PUT("/classes/:id", handlers.UpdateClass)
				school.GET("/audit", handlers.GetSchoolAuditList)
				school.PUT("/audit/:id", handlers.SchoolAudit)
				school.GET("/graduate/pending", handlers.GetSchoolPendingGraduates)
				school.PUT("/graduate/:id/audit", handlers.SchoolAuditGraduate)
				school.GET("/stats", handlers.GetSchoolStats)
			}

			// 班主任
			teacher := auth.Group("/teacher")
			teacher.Use(middleware.RoleMiddleware("class_teacher"))
			{
				teacher.GET("/students", handlers.GetClassStudents)
				teacher.PUT("/evaluation/:id/audit", handlers.TeacherAudit)
				teacher.POST("/comment", handlers.CreateComment)
				teacher.PUT("/comment/:id", handlers.UpdateComment)
				teacher.POST("/graduate/draft", handlers.GenerateGraduateDraft)
				teacher.POST("/graduate/submit", handlers.SubmitGraduate)
			}

			// 学生
			student := auth.Group("/student")
			student.Use(middleware.RoleMiddleware("student"))
			{
				student.POST("/evaluation", handlers.CreateEvaluation)
				student.GET("/evaluation", handlers.GetMyEvaluations)
				student.POST("/attachment", handlers.UploadAttachment)
				student.GET("/comment/my", handlers.GetMyComments)
				student.GET("/graduate/my", handlers.GetMyGraduateReview)
			}

			// 通用
			auth.GET("/semesters", handlers.ListSemesters)
			auth.GET("/notifications", handlers.ListNotifications)
			auth.GET("/dimensions", handlers.ListDimensions)
			auth.GET("/profile", handlers.GetProfile)
			auth.PUT("/profile", handlers.UpdateProfile)
		}
	}

	r.Static("/static", "./web/static")
	r.StaticFile("/", "./web/templates/index.html")
	r.StaticFile("/login", "./web/templates/index.html")
	r.StaticFile("/student", "./web/templates/student.html")
	r.StaticFile("/teacher", "./web/templates/teacher.html")
	r.StaticFile("/school-admin", "./web/templates/school_admin.html")
	r.StaticFile("/region-admin", "./web/templates/region_admin.html")
	r.StaticFile("/province-admin", "./web/templates/province_admin.html")

	port := cfg.App.Port
	if port == "" {
		port = "8080"
	}
	log.Printf("省级综合素质评价系统启动，端口: %s", port)
	r.Run(fmt.Sprintf(":%s", port))
}
