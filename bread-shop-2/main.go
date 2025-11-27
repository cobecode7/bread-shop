package main

import (
	"bread-shop/db"
	"bread-shop/handlers"
	"bread-shop/middleware"
	"fmt"
	"html/template"
	"strings"

	"github.com/gin-gonic/gin"
)

func main() {
	// تهيئة قاعدة البيانات
	if err := db.InitDB(); err != nil {
		fmt.Printf("Failed to initialize database: %v", err)
		return
	}
	defer db.CloseDB()

	// إنشاء جهاز التوجيه Gin
	router := gin.Default()

	// إضافة دالة contains إلى القوالب
	router.SetFuncMap(template.FuncMap{
		"contains": strings.Contains,
	})

	// تحميل القوالب
	router.LoadHTMLGlob("templates/**/*.html")

	// تحقق من وجود القوالب الأساسية
	fmt.Println("Templates loaded successfully")

	// توفير الملفات الثابتة
	router.Static("/static", "./static")
	
	// تعريف المسارات
	router.GET("/", handlers.HomeHandler)
	router.GET("/products", handlers.ProductsHandler)
	router.GET("/product/:id", handlers.ProductHandler)

	// مسارات المصادقة
	auth := router.Group("/auth")
	{
		auth.GET("/login", handlers.LoginPageHandler)
		auth.POST("/login", handlers.LoginHandler)
		auth.GET("/register", handlers.RegisterPageHandler)
		auth.POST("/register", handlers.RegisterHandler)
		auth.GET("/logout", handlers.LogoutHandler)

		// مسارات الملف الشخصي (تتطلب تسجيل الدخول)
		auth.GET("/profile", middleware.AuthRequired(), handlers.ProfileHandler)
		auth.GET("/profile/edit", middleware.AuthRequired(), handlers.EditProfilePageHandler)
		auth.POST("/profile/edit", middleware.AuthRequired(), handlers.EditProfileHandler)
		auth.GET("/change-password", middleware.AuthRequired(), handlers.ChangePasswordPageHandler)
		auth.POST("/change-password", middleware.AuthRequired(), handlers.ChangePasswordHandler)

		// مسارات إعادة تعيين كلمة المرور
		auth.GET("/reset-password-request", handlers.ResetPasswordRequestPageHandler)
		auth.POST("/reset-password-request", handlers.ResetPasswordRequestHandler)
		auth.GET("/reset-password/:token", handlers.ResetPasswordPageHandler)
		auth.POST("/reset-password", handlers.ResetPasswordHandler)
	}



	// مسارات إدارة الأدوار والصلاحيات (تتطلب صلاحيات المدير)
	admin := router.Group("/admin")
	admin.Use(middleware.AuthRequired())
	admin.Use(middleware.AdminRequired())
	{
		// مسارات إدارة المستخدمين
		admin.GET("/users", handlers.UsersListHandler)
		admin.GET("/users/:id", handlers.UserDetailsHandler)
		admin.POST("/users/:id/roles", handlers.AssignRoleHandler)
		admin.DELETE("/users/:id/roles/:roleId", handlers.RemoveRoleHandler)

		// مسارات إدارة الأدوار
		admin.GET("/roles", handlers.RolesListHandler)
		admin.POST("/roles", handlers.CreateRoleHandler)
		admin.GET("/roles/:id", handlers.RoleDetailsHandler)
		admin.PUT("/roles/:id", handlers.UpdateRoleHandler)
		admin.DELETE("/roles/:id", handlers.DeleteRoleHandler)

		// مسارات إدارة الصلاحيات
		admin.GET("/permissions", handlers.PermissionsListHandler)
		admin.POST("/permissions", handlers.CreatePermissionHandler)
		admin.GET("/permissions/:id", handlers.PermissionDetailsHandler)
		admin.PUT("/permissions/:id", handlers.UpdatePermissionHandler)
		admin.DELETE("/permissions/:id", handlers.DeletePermissionHandler)

		// مسارات ربط الأدوار بالصلاحيات
		admin.POST("/role-permissions/:roleId/:permissionId", handlers.AssignPermissionHandler)
		admin.DELETE("/role-permissions/:roleId/:permissionId", handlers.RemovePermissionHandler)
	}

	// تشغيل الخادم
	fmt.Println("Server running on http://localhost:8080")
	router.Run(":8080")
}
