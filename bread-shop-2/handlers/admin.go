package handlers

import (
	"bread-shop/db"
	"bread-shop/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// UsersListHandler يعرض قائمة المستخدمين
func UsersListHandler(c *gin.Context) {
	userRepo := models.NewUserRepository(db.DB)

	users, err := userRepo.FindAll()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"message": "حدث خطأ في جلب المستخدمين",
			"error":   err.Error(),
		})
		return
	}

	c.HTML(http.StatusOK, "admin/users.html", gin.H{
		"title":  "المستخدمون",
		"users":  users,
	})
}

// UserDetailsHandler يعرض تفاصيل مستخدم محدد
func UserDetailsHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"message": "معرف المستخدم غير صالح",
		})
		return
	}

	userRepo := models.NewUserRepository(db.DB)
	user, err := userRepo.FindByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"message": "المستخدم غير موجود",
		})
		return
	}

	// جلب جميع الأدوار المتاحة
	roleRepo := models.NewRoleRepository(db.DB)
	roles, err := roleRepo.GetAll()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"message": "حدث خطأ في جلب الأدوار",
			"error":   err.Error(),
		})
		return
	}

	c.HTML(http.StatusOK, "admin/user_details.html", gin.H{
		"title":  "تفاصيل المستخدم",
		"user":   user,
		"roles":  roles,
	})
}

// AssignRoleHandler يعين دورًا لمستخدم
func AssignRoleHandler(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "معرف المستخدم غير صالح"})
		return
	}

	var req struct {
		RoleID int `json:"role_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userRepo := models.NewUserRepository(db.DB)
	err = userRepo.AssignRole(userID, req.RoleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في تعيين الدور"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "تم تعيين الدور بنجاح"})
}

// RemoveRoleHandler يزيل دورًا من مستخدم
func RemoveRoleHandler(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "معرف المستخدم غير صالح"})
		return
	}

	roleIDStr := c.Param("roleId")
	roleID, err := strconv.Atoi(roleIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "معرف الدور غير صالح"})
		return
	}

	userRepo := models.NewUserRepository(db.DB)
	err = userRepo.RemoveRole(userID, roleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في إزالة الدور"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "تم إزالة الدور بنجاح"})
}

// RolesListHandler يعرض قائمة الأدوار
func RolesListHandler(c *gin.Context) {
	roleRepo := models.NewRoleRepository(db.DB)

	roles, err := roleRepo.GetAll()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"message": "حدث خطأ في جلب الأدوار",
			"error":   err.Error(),
		})
		return
	}

	c.HTML(http.StatusOK, "admin/roles.html", gin.H{
		"title": "الأدوار",
		"roles": roles,
	})
}

// CreateRoleHandler ينشئ دورًا جديدًا
func CreateRoleHandler(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	roleRepo := models.NewRoleRepository(db.DB)
	role := &models.Role{
		Name:        req.Name,
		Description: req.Description,
	}

	err := roleRepo.Create(role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في إنشاء الدور"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "تم إنشاء الدور بنجاح",
		"role":    role,
	})
}

// RoleDetailsHandler يعرض تفاصيل دور محدد
func RoleDetailsHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"message": "معرف الدور غير صالح",
		})
		return
	}

	roleRepo := models.NewRoleRepository(db.DB)
	role, err := roleRepo.FindByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"message": "الدور غير موجود",
		})
		return
	}

	// جلب صلاحيات الدور
	permissionRepo := models.NewPermissionRepository(db.DB)
	permissions, err := permissionRepo.GetRolePermissions(id)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"message": "حدث خطأ في جلب صلاحيات الدور",
			"error":   err.Error(),
		})
		return
	}

	// جلب جميع الصلاحيات المتاحة
	allPermissions, err := permissionRepo.GetAll()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"message": "حدث خطأ في جلب الصلاحيات",
			"error":   err.Error(),
		})
		return
	}

	c.HTML(http.StatusOK, "admin/role_details.html", gin.H{
		"title":          "تفاصيل الدور",
		"role":           role,
		"permissions":    permissions,
		"allPermissions": allPermissions,
	})
}

// UpdateRoleHandler يحدث دورًا محددًا
func UpdateRoleHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "معرف الدور غير صالح"})
		return
	}

	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	roleRepo := models.NewRoleRepository(db.DB)
	role, err := roleRepo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "الدور غير موجود"})
		return
	}

	role.Name = req.Name
	role.Description = req.Description

	err = roleRepo.Update(role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في تحديث الدور"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "تم تحديث الدور بنجاح",
		"role":    role,
	})
}

// DeleteRoleHandler يحذف دورًا محددًا
func DeleteRoleHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "معرف الدور غير صالح"})
		return
	}

	roleRepo := models.NewRoleRepository(db.DB)
	err = roleRepo.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في حذف الدور"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "تم حذف الدور بنجاح"})
}

// PermissionsListHandler يعرض قائمة الصلاحيات
func PermissionsListHandler(c *gin.Context) {
	permissionRepo := models.NewPermissionRepository(db.DB)

	permissions, err := permissionRepo.GetAll()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"message": "حدث خطأ في جلب الصلاحيات",
			"error":   err.Error(),
		})
		return
	}

	c.HTML(http.StatusOK, "admin/permissions.html", gin.H{
		"title":       "الصلاحيات",
		"permissions": permissions,
	})
}

// CreatePermissionHandler ينشئ صلاحية جديدة
func CreatePermissionHandler(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	permissionRepo := models.NewPermissionRepository(db.DB)
	permission := &models.Permission{
		Name:        req.Name,
		Description: req.Description,
	}

	err := permissionRepo.Create(permission)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في إنشاء الصلاحية"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":     "تم إنشاء الصلاحية بنجاح",
		"permission":  permission,
	})
}

// PermissionDetailsHandler يعرض تفاصيل صلاحية محددة
func PermissionDetailsHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"message": "معرف الصلاحية غير صالح",
		})
		return
	}

	permissionRepo := models.NewPermissionRepository(db.DB)
	permission, err := permissionRepo.FindByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"message": "الصلاحية غير موجودة",
		})
		return
	}

	c.HTML(http.StatusOK, "admin/permission_details.html", gin.H{
		"title":      "تفاصيل الصلاحية",
		"permission": permission,
	})
}

// UpdatePermissionHandler يحدث صلاحية محددة
func UpdatePermissionHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "معرف الصلاحية غير صالح"})
		return
	}

	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	permissionRepo := models.NewPermissionRepository(db.DB)
	permission, err := permissionRepo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "الصلاحية غير موجودة"})
		return
	}

	permission.Name = req.Name
	permission.Description = req.Description

	err = permissionRepo.Update(permission)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في تحديث الصلاحية"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "تم تحديث الصلاحية بنجاح",
		"permission": permission,
	})
}

// DeletePermissionHandler يحذف صلاحية محددة
func DeletePermissionHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "معرف الصلاحية غير صالح"})
		return
	}

	permissionRepo := models.NewPermissionRepository(db.DB)
	err = permissionRepo.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في حذف الصلاحية"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "تم حذف الصلاحية بنجاح"})
}

// AssignPermissionHandler يعين صلاحية لدور
func AssignPermissionHandler(c *gin.Context) {
	roleIDStr := c.Param("roleId")
	roleID, err := strconv.Atoi(roleIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "معرف الدور غير صالح"})
		return
	}

	permissionIDStr := c.Param("permissionId")
	permissionID, err := strconv.Atoi(permissionIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "معرف الصلاحية غير صالح"})
		return
	}

	permissionRepo := models.NewPermissionRepository(db.DB)
	err = permissionRepo.AssignPermission(roleID, permissionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في تعيين الصلاحية"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "تم تعيين الصلاحية بنجاح"})
}

// RemovePermissionHandler يزيل صلاحية من دور
func RemovePermissionHandler(c *gin.Context) {
	roleIDStr := c.Param("roleId")
	roleID, err := strconv.Atoi(roleIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "معرف الدور غير صالح"})
		return
	}

	permissionIDStr := c.Param("permissionId")
	permissionID, err := strconv.Atoi(permissionIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "معرف الصلاحية غير صالح"})
		return
	}

	permissionRepo := models.NewPermissionRepository(db.DB)
	err = permissionRepo.RemovePermission(roleID, permissionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في إزالة الصلاحية"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "تم إزالة الصلاحية بنجاح"})
}
