package middleware

import (
	"bread-shop/db"
	"bread-shop/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AuthRequired middleware checks if the user is authenticated
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the token from the cookie
		tokenString, err := c.Cookie("token")
		if err != nil {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		// Parse the token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte("secret"), nil // يجب استبدال هذا بمفتاح حقيقي
		})

		if err != nil || !token.Valid {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		// Get the user ID from the token
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		userID, ok := claims["user_id"].(float64)
		if !ok {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		// Get the user from the database
		userRepo := models.NewUserRepository(db.DB)
		user, err := userRepo.FindByID(int(userID))
		if err != nil || !user.IsActive {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		// Set the user in the context
		c.Set("userID", user.ID)
		c.Set("user", user)
		c.Next()
	}
}

// RoleRequired middleware checks if the user has a specific role
func RoleRequired(roleName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the user from the context
		user, exists := c.Get("user")
		if !exists {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		// Check if the user has the required role
		u, ok := user.(*models.User)
		if !ok || !u.HasRole(roleName) {
			c.HTML(http.StatusForbidden, "error.html", gin.H{
				"message": "ليس لديك صلاحية الوصول لهذه الصفحة",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// AnyRoleRequired middleware checks if the user has any of the specified roles
func AnyRoleRequired(roleNames ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the user from the context
		user, exists := c.Get("user")
		if !exists {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		// Check if the user has any of the required roles
		u, ok := user.(*models.User)
		if !ok || !u.HasAnyRole(roleNames...) {
			c.HTML(http.StatusForbidden, "error.html", gin.H{
				"message": "ليس لديك صلاحية الوصول لهذه الصفحة",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// AllRolesRequired middleware checks if the user has all of the specified roles
func AllRolesRequired(roleNames ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the user from the context
		user, exists := c.Get("user")
		if !exists {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		// Check if the user has all of the required roles
		u, ok := user.(*models.User)
		if !ok || !u.HasAllRoles(roleNames...) {
			c.HTML(http.StatusForbidden, "error.html", gin.H{
				"message": "ليس لديك صلاحية الوصول لهذه الصفحة",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// PermissionRequired middleware checks if the user has a specific permission
func PermissionRequired(permissionName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the user from the context
		user, exists := c.Get("user")
		if !exists {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		// Check if the user has the required permission
		u, ok := user.(*models.User)
		if !ok || !u.HasPermission(permissionName) {
			c.HTML(http.StatusForbidden, "error.html", gin.H{
				"message": "ليس لديك صلاحية الوصول لهذه الصفحة",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// AnyPermissionRequired middleware checks if the user has any of the specified permissions
func AnyPermissionRequired(permissionNames ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the user from the context
		user, exists := c.Get("user")
		if !exists {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		// Check if the user has any of the required permissions
		u, ok := user.(*models.User)
		if !ok || !u.HasAnyPermission(permissionNames...) {
			c.HTML(http.StatusForbidden, "error.html", gin.H{
				"message": "ليس لديك صلاحية الوصول لهذه الصفحة",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// AllPermissionsRequired middleware checks if the user has all of the specified permissions
func AllPermissionsRequired(permissionNames ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the user from the context
		user, exists := c.Get("user")
		if !exists {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		// Check if the user has all of the required permissions
		u, ok := user.(*models.User)
		if !ok || !u.HasAllPermissions(permissionNames...) {
			c.HTML(http.StatusForbidden, "error.html", gin.H{
				"message": "ليس لديك صلاحية الوصول لهذه الصفحة",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// AdminRequired middleware checks if the user is an admin
func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the user from the context
		user, exists := c.Get("user")
		if !exists {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		// Check if the user is an admin
		u, ok := user.(*models.User)
		if !ok || !u.IsAdmin {
			c.HTML(http.StatusForbidden, "error.html", gin.H{
				"message": "ليس لديك صلاحية الوصول لهذه الصفحة",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// SelfOrAdminRequired middleware checks if the user is accessing their own data or is an admin
func SelfOrAdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the user from the context
		user, exists := c.Get("user")
		if !exists {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		// Get the user ID from the URL parameters
		idStr := c.Param("id")
		if idStr == "" {
			c.HTML(http.StatusBadRequest, "error.html", gin.H{
				"message": "معرف المستخدم مطلوب",
			})
			c.Abort()
			return
		}

		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.HTML(http.StatusBadRequest, "error.html", gin.H{
				"message": "معرف المستخدم غير صالح",
			})
			c.Abort()
			return
		}

		// Check if the user is accessing their own data or is an admin
		u, ok := user.(*models.User)
		if !ok || (u.ID != id && !u.IsAdmin) {
			c.HTML(http.StatusForbidden, "error.html", gin.H{
				"message": "ليس لديك صلاحية الوصول لهذه الصفحة",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
