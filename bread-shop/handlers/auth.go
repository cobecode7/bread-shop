package handlers

import (
	"bread-shop/db"
	"bread-shop/models"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// LoginPageHandler يعرض صفحة تسجيل الدخول
func LoginPageHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "auth/login.html", gin.H{
		"title": "تسجيل الدخول - متجر الخبز",
	})
}

// LoginHandler يعالج طلب تسجيل الدخول
func LoginHandler(c *gin.Context) {
	var req struct {
		Username  string `form:"username" binding:"required"`
		Password  string `form:"password" binding:"required"`
		RememberMe bool `form:"remember_me"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusBadRequest, "auth/login.html", gin.H{
			"title":  "تسجيل الدخول - متجر الخبز",
			"errors": map[string][]string{"form": {err.Error()}},
		})
		return
	}

	// البحث عن المستخدم
	user, err := findUserByUsernameOrEmail(req.Username)
	if err != nil {
		c.HTML(http.StatusUnauthorized, "auth/login.html", gin.H{
			"title":  "تسجيل الدخول - متجر الخبز",
			"flash":  gin.H{"type": "error", "message": "بيانات الاعتماد غير صحيحة"},
		})
		return
	}

	// التحقق من كلمة المرور
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.HTML(http.StatusUnauthorized, "auth/login.html", gin.H{
			"title":  "تسجيل الدخول - متجر الخبز",
			"flash":  gin.H{"type": "error", "message": "بيانات الاعتماد غير صحيحة"},
		})
		return
	}

	// إنشاء JWT
	token, err := generateJWT(user.ID)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "auth/login.html", gin.H{
			"title":  "تسجيل الدخول - متجر الخبز",
			"flash":  gin.H{"type": "error", "message": "فشل في إنشاء التوكن"},
		})
		return
	}

	// تعيين الـ cookie
	if req.RememberMe {
		c.SetCookie("token", token, 7*24*60*60, "/", "", false, true) // 7 أيام
	} else {
		c.SetCookie("token", token, 24*60*60, "/", "", false, true) // يوم واحد
	}

	// تحديث آخر تسجيل دخول
	updateLastLogin(user.ID)

	// إعادة التوجيه إلى الصفحة الرئيسية
	c.Redirect(http.StatusFound, "/")
}

// RegisterPageHandler يعرض صفحة التسجيل
func RegisterPageHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "auth/register.html", gin.H{
		"title": "إنشاء حساب جديد - متجر الخبز",
	})
}

// RegisterHandler يعالج طلب التسجيل
func RegisterHandler(c *gin.Context) {
	var req struct {
		Username  string `form:"username" binding:"required"`
		Email     string `form:"email" binding:"required,email"`
		FirstName string `form:"first_name" binding:"required"`
		LastName  string `form:"last_name" binding:"required"`
		Phone     string `form:"phone"`
		Address   string `form:"address"`
		Password  string `form:"password" binding:"required,min=6"`
		Password2 string `form:"password2" binding:"required"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusBadRequest, "auth/register.html", gin.H{
			"title":  "إنشاء حساب جديد - متجر الخبز",
			"errors": map[string][]string{"form": {err.Error()}},
		})
		return
	}

	// التحقق من تطابق كلمات المرور
	if req.Password != req.Password2 {
		c.HTML(http.StatusBadRequest, "auth/register.html", gin.H{
			"title":  "إنشاء حساب جديد - متجر الخبز",
			"errors": map[string][]string{"password2": {"كلمتا المرور غير متطابقتين"}},
		})
		return
	}

	// التحقق من وجود اسم المستخدم
	if exists, _ := usernameExists(req.Username); exists {
		c.HTML(http.StatusConflict, "auth/register.html", gin.H{
			"title":  "إنشاء حساب جديد - متجر الخبز",
			"errors": map[string][]string{"username": {"اسم المستخدم هذا مستخدم بالفعل"}},
		})
		return
	}

	// التحقق من وجود البريد الإلكتروني
	if exists, _ := emailExists(req.Email); exists {
		c.HTML(http.StatusConflict, "auth/register.html", gin.H{
			"title":  "إنشاء حساب جديد - متجر الخبز",
			"errors": map[string][]string{"email": {"البريد الإلكتروني هذا مسجل بالفعل"}},
		})
		return
	}

	// تشفير كلمة المرور
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "auth/register.html", gin.H{
			"title":  "إنشاء حساب جديد - متجر الخبز",
			"flash":  gin.H{"type": "error", "message": "فشل في معالجة كلمة المرور"},
		})
		return
	}

	// إنشاء المستخدم
	userID, err := createUser(
		req.Username,
		req.Email,
		req.FirstName,
		req.LastName,
		req.Phone,
		req.Address,
		string(hashedPassword),
	)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "auth/register.html", gin.H{
			"title":  "إنشاء حساب جديد - متجر الخبز",
			"flash":  gin.H{"type": "error", "message": "فشل في إنشاء المستخدم"},
		})
		return
	}

	// إنشاء JWT
	token, err := generateJWT(userID)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "auth/register.html", gin.H{
			"title":  "إنشاء حساب جديد - متجر الخبز",
			"flash":  gin.H{"type": "error", "message": "فشل في إنشاء التوكن"},
		})
		return
	}

	// تعيين الـ cookie
	c.SetCookie("token", token, 24*60*60, "/", "", false, true) // يوم واحد

	// إعادة التوجيه إلى الصفحة الرئيسية
	c.Redirect(http.StatusFound, "/")
}

// LogoutHandler يعالج طلب تسجيل الخروج
func LogoutHandler(c *gin.Context) {
	// حذف الـ cookie
	c.SetCookie("token", "", -1, "/", "", false, true)

	// إعادة التوجيه إلى الصفحة الرئيسية
	c.Redirect(http.StatusFound, "/")
}

// ProfileHandler يعرض صفحة الملف الشخصي
func ProfileHandler(c *gin.Context) {
	// التحقق من تسجيل الدخول
	user, err := getCurrentUser(c)
	if err != nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	c.HTML(http.StatusOK, "auth/profile.html", gin.H{
		"title": "الملف الشخصي - متجر الخبز",
		"user":  user,
	})
}

// EditProfilePageHandler يعرض صفحة تعديل الملف الشخصي
func EditProfilePageHandler(c *gin.Context) {
	// التحقق من تسجيل الدخول
	user, err := getCurrentUser(c)
	if err != nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	c.HTML(http.StatusOK, "auth/edit_profile.html", gin.H{
		"title": "تعديل الملف الشخصي - متجر الخبز",
		"user":  user,
	})
}

// EditProfileHandler يعالج طلب تعديل الملف الشخصي
func EditProfileHandler(c *gin.Context) {
	// التحقق من تسجيل الدخول
	user, err := getCurrentUser(c)
	if err != nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	var req struct {
		FirstName string `form:"first_name" binding:"required"`
		LastName  string `form:"last_name" binding:"required"`
		Phone     string `form:"phone"`
		Address   string `form:"address"`
		Avatar    string `form:"avatar"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusBadRequest, "auth/edit_profile.html", gin.H{
			"title":  "تعديل الملف الشخصي - متجر الخبز",
			"user":   user,
			"errors": map[string][]string{"form": {err.Error()}},
		})
		return
	}

	// تحديث الملف الشخصي
	err = updateUserProfile(user.ID, req.FirstName, req.LastName, req.Phone, req.Address)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "auth/edit_profile.html", gin.H{
			"title": "تعديل الملف الشخصي - متجر الخبز",
			"user":  user,
			"flash": gin.H{"type": "error", "message": "فشل في تحديث الملف الشخصي"},
		})
		return
	}

	// إذا تم تحديث الصورة الشخصية
	if req.Avatar != "" {
		err = updateUserAvatar(user.ID, req.Avatar)
		if err != nil {
			c.HTML(http.StatusInternalServerError, "auth/edit_profile.html", gin.H{
				"title": "تعديل الملف الشخصي - متجر الخبز",
				"user":  user,
				"flash": gin.H{"type": "error", "message": "فشل في تحديث الصورة الشخصية"},
			})
			return
		}
	}

	// إعادة التوجيه إلى صفحة الملف الشخصي
	c.Redirect(http.StatusFound, "/profile")
}

// ChangePasswordPageHandler يعرض صفحة تغيير كلمة المرور
func ChangePasswordPageHandler(c *gin.Context) {
	// التحقق من تسجيل الدخول
	_, err := getCurrentUser(c)
	if err != nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	c.HTML(http.StatusOK, "auth/change_password.html", gin.H{
		"title": "تغيير كلمة المرور - متجر الخبز",
	})
}

// ChangePasswordHandler يعالج طلب تغيير كلمة المرور
func ChangePasswordHandler(c *gin.Context) {
	// التحقق من تسجيل الدخول
	user, err := getCurrentUser(c)
	if err != nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	var req struct {
		CurrentPassword string `form:"current_password" binding:"required"`
		NewPassword     string `form:"new_password" binding:"required,min=6"`
		ConfirmPassword string `form:"confirm_password" binding:"required"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusBadRequest, "auth/change_password.html", gin.H{
			"title":  "تغيير كلمة المرور - متجر الخبز",
			"errors": map[string][]string{"form": {err.Error()}},
		})
		return
	}

	// التحقق من تطابق كلمات المرور الجديدة
	if req.NewPassword != req.ConfirmPassword {
		c.HTML(http.StatusBadRequest, "auth/change_password.html", gin.H{
			"title":  "تغيير كلمة المرور - متجر الخبز",
			"errors": map[string][]string{"confirm_password": {"كلمتا المرور غير متطابقتين"}},
		})
		return
	}

	// التحقق من كلمة المرور الحالية
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		c.HTML(http.StatusUnauthorized, "auth/change_password.html", gin.H{
			"title":  "تغيير كلمة المرور - متجر الخبز",
			"errors": map[string][]string{"current_password": {"كلمة المرور الحالية غير صحيحة"}},
		})
		return
	}

	// تشفير كلمة المرور الجديدة
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "auth/change_password.html", gin.H{
			"title": "تغيير كلمة المرور - متجر الخبز",
			"flash": gin.H{"type": "error", "message": "فشل في معالجة كلمة المرور"},
		})
		return
	}

	// تحديث كلمة المرور
	err = updateUserPassword(user.ID, string(hashedPassword))
	if err != nil {
		c.HTML(http.StatusInternalServerError, "auth/change_password.html", gin.H{
			"title": "تغيير كلمة المرور - متجر الخبز",
			"flash": gin.H{"type": "error", "message": "فشل في تحديث كلمة المرور"},
		})
		return
	}

	// إعادة التوجيه إلى صفحة الملف الشخصي
	c.Redirect(http.StatusFound, "/profile")
}

// ResetPasswordRequestPageHandler يعرض صفحة طلب إعادة تعيين كلمة المرور
func ResetPasswordRequestPageHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "auth/reset_password_request.html", gin.H{
		"title": "إعادة تعيين كلمة المرور - متجر الخبز",
	})
}

// ResetPasswordRequestHandler يعالج طلب إعادة تعيين كلمة المرور
func ResetPasswordRequestHandler(c *gin.Context) {
	var req struct {
		Email string `form:"email" binding:"required,email"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusBadRequest, "auth/reset_password_request.html", gin.H{
			"title":  "إعادة تعيين كلمة المرور - متجر الخبز",
			"errors": map[string][]string{"form": {err.Error()}},
		})
		return
	}

	// البحث عن المستخدم بالبريد الإلكتروني
	user, err := findUserByEmail(req.Email)
	if err != nil {
		// دائماً أعرض رسالة نجاح لتجنب كشف إذا كان البريد الإلكتروني موجودًا أم لا
		c.HTML(http.StatusOK, "auth/reset_password_request.html", gin.H{
			"title": "إعادة تعيين كلمة المرور - متجر الخبز",
			"flash": gin.H{"type": "success", "message": "تم إرسال تعليمات إعادة تعيين كلمة المرور إلى بريدك الإلكتروني"},
		})
		return
	}

	// إنشاء توكن إعادة التعيين
	resetToken, err := generateResetToken(user.ID)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "auth/reset_password_request.html", gin.H{
			"title": "إعادة تعيين كلمة المرور - متجر الخبز",
			"flash": gin.H{"type": "error", "message": "فشل في إنشاء توكن إعادة التعيين"},
		})
		return
	}

	// إرسال بريد إلكتروني لإعادة تعيين كلمة المرور
	err = sendPasswordResetEmail(user.Email, resetToken)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "auth/reset_password_request.html", gin.H{
			"title": "إعادة تعيين كلمة المرور - متجر الخبز",
			"flash": gin.H{"type": "error", "message": "فشل في إرسال البريد الإلكتروني"},
		})
		return
	}

	// عرض رسالة النجاح
	c.HTML(http.StatusOK, "auth/reset_password_request.html", gin.H{
		"title": "إعادة تعيين كلمة المرور - متجر الخبز",
		"flash": gin.H{"type": "success", "message": "تم إرسال تعليمات إعادة تعيين كلمة المرور إلى بريدك الإلكتروني"},
	})
}

// ResetPasswordPageHandler يعرض صفحة إعادة تعيين كلمة المرور
func ResetPasswordPageHandler(c *gin.Context) {
	token := c.Param("token")

	c.HTML(http.StatusOK, "auth/reset_password.html", gin.H{
		"title": "إعادة تعيين كلمة المرور - متجر الخبز",
		"token": token,
	})
}

// ResetPasswordHandler يعالج طلب إعادة تعيين كلمة المرور
func ResetPasswordHandler(c *gin.Context) {
	var req struct {
		Token    string `form:"token" binding:"required"`
		Password string `form:"password" binding:"required,min=6"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusBadRequest, "auth/reset_password.html", gin.H{
			"title":  "إعادة تعيين كلمة المرور - متجر الخبز",
			"token":  req.Token,
			"errors": map[string][]string{"form": {err.Error()}},
		})
		return
	}

	// التحقق من توكن إعادة التعيين
	userID, err := verifyResetToken(req.Token)
	if err != nil {
		c.HTML(http.StatusBadRequest, "auth/reset_password.html", gin.H{
			"title": "إعادة تعيين كلمة المرور - متجر الخبز",
			"token": req.Token,
			"flash": gin.H{"type": "error", "message": "رابط إعادة تعيين كلمة المرور غير صالح أو منتهي الصلاحية"},
		})
		return
	}

	// تشفير كلمة المرور الجديدة
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "auth/reset_password.html", gin.H{
			"title": "إعادة تعيين كلمة المرور - متجر الخبز",
			"token": req.Token,
			"flash": gin.H{"type": "error", "message": "فشل في معالجة كلمة المرور"},
		})
		return
	}

	// تحديث كلمة المرور
	err = updateUserPassword(userID, string(hashedPassword))
	if err != nil {
		c.HTML(http.StatusInternalServerError, "auth/reset_password.html", gin.H{
			"title": "إعادة تعيين كلمة المرور - متجر الخبز",
			"token": req.Token,
			"flash": gin.H{"type": "error", "message": "فشل في تحديث كلمة المرور"},
		})
		return
	}

	// حذف توكن إعادة التعيين
	deleteResetToken(req.Token)

	// إعادة التوجيه إلى صفحة تسجيل الدخول
	c.Redirect(http.StatusFound, "/login")
}

// Helper functions

// getCurrentUser يحصل على المستخدم الحالي من التوكن
func getCurrentUser(c *gin.Context) (*models.User, error) {
	// الحصول على التوكن من الكوكيز
	tokenString, err := c.Cookie("token")
	if err != nil {
		return nil, err
	}

	// تحليل التوكن
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte("secret"), nil // يجب استبدال هذا بمفتاح حقيقي
	})
	if err != nil || !token.Valid {
		return nil, err
	}

	// الحصول على معرّف المستخدم
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, err
	}
	userID, ok := claims["user_id"].(float64)
	if !ok {
		return nil, err
	}

	// البحث عن المستخدم
	return findUserByID(int(userID))
}

// findUserByID يبحث عن مستخدم بالمعرف
func findUserByID(id int) (*models.User, error) {
	userRepo := models.NewUserRepository(db.DB)
	return userRepo.FindByID(id)
}

// findUserByUsernameOrEmail يبحث عن مستخدم باسم المستخدم أو البريد الإلكتروني
func findUserByUsernameOrEmail(usernameOrEmail string) (*models.User, error) {
	userRepo := models.NewUserRepository(db.DB)
	return userRepo.FindByUsernameOrEmail(usernameOrEmail)
}

// findUserByEmail يبحث عن مستخدم بالبريد الإلكتروني
func findUserByEmail(email string) (*models.User, error) {
	userRepo := models.NewUserRepository(db.DB)
	return userRepo.FindByEmail(email)
}

// generateJWT ينشئ توكن JWT
func generateJWT(userID int) (string, error) {
	// إنشاء توكن جديد مع تاريخ انتهاء
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(), // التوكن ينتهي خلال 24 ساعة
	})

	// توقيع التوكن بالمفتاح السري
	tokenString, err := token.SignedString([]byte("secret"))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// generateResetToken ينشئ توكن إعادة تعيين كلمة المرور
func generateResetToken(userID int) (string, error) {
	// إنشاء توكن عشوائي
	token := fmt.Sprintf("%d-%d", userID, time.Now().Unix())

	// حفظ التوكن في قاعدة البيانات مع تاريخ انتهاء
	query := `
		INSERT INTO reset_tokens (user_id, token, expiration)
		VALUES (?, ?, ?)
	`

	_, err := db.DB.Exec(query, userID, token, time.Now().Add(time.Hour))
	if err != nil {
		return "", err
	}

	return token, nil
}

// verifyResetToken يتحقق من توكن إعادة تعيين كلمة المرور
func verifyResetToken(token string) (int, error) {
	var userID int
	var expiration time.Time

	query := `
		SELECT user_id, expiration
		FROM reset_tokens
		WHERE token = ?
	`

	err := db.DB.QueryRow(query, token).Scan(&userID, &expiration)
	if err != nil {
		return 0, err
	}

	// التحقق من انتهاء صلاحية التوكن
	if time.Now().After(expiration) {
		deleteResetToken(token)
		return 0, fmt.Errorf("token expired")
	}

	return userID, nil
}

// deleteResetToken يحذف توكن إعادة تعيين كلمة المرور
func deleteResetToken(token string) error {
	query := "DELETE FROM reset_tokens WHERE token = ?"
	_, err := db.DB.Exec(query, token)
	return err
}

// sendPasswordResetEmail يرسل بريدًا إلكترونيًا لإعادة تعيين كلمة المرور
func sendPasswordResetEmail(email, token string) error {
	// هذه الوظيفة ستتكامل مع خدمة بريد إلكتروني
	// حاليًا، سنقوم فقط بتسجيلها
	fmt.Printf("إرسال بريد إلكتروني لإعادة تعيين كلمة المرور إلى %s مع التوكن %s\n", email, token)

	return nil
}

// createUser ينشئ مستخدم جديد
func createUser(username, email, firstName, lastName, phone, address, passwordHash string) (int, error) {
	var id int

	// الحصول على دور المستخدم العادي
	roleRepo := models.NewRoleRepository(db.DB)
	userRole, err := roleRepo.FindByName("user")
	if err != nil {
		return 0, err
	}

	query := `
		INSERT INTO users (username, email, first_name, last_name, phone, address, password_hash, is_active, is_admin, default_role_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, true, false, ?, NOW())
		RETURNING id
	`

	err = db.DB.QueryRow(query, username, email, firstName, lastName, phone, address, passwordHash, userRole.ID).Scan(&id)
	if err != nil {
		return 0, err
	}

	// تعيين الدور الافتراضي للمستخدم
	err = roleRepo.AssignRole(id, userRole.ID)
	if err != nil {
		return 0, err
	}

	return id, nil
}

// updateUserProfile يحدث الملف الشخصي للمستخدم
func updateUserProfile(id int, firstName, lastName, phone, address string) error {
	query := `
		UPDATE users
		SET first_name = ?, last_name = ?, phone = ?, address = ?
		WHERE id = ?
	`

	_, err := db.DB.Exec(query, firstName, lastName, phone, address, id)
	return err
}

// updateUserPassword يحدث كلمة مرور المستخدم
func updateUserPassword(id int, passwordHash string) error {
	query := `
		UPDATE users
		SET password_hash = ?
		WHERE id = ?
	`

	_, err := db.DB.Exec(query, passwordHash, id)
	return err
}

// updateUserAvatar يحدث صورة المستخدم
func updateUserAvatar(id int, avatar string) error {
	query := `
		UPDATE users
		SET avatar = ?
		WHERE id = ?
	`

	_, err := db.DB.Exec(query, avatar, id)
	return err
}

// updateLastLogin يحدث آخر تسجيل دخول للمستخدم
func updateLastLogin(id int) error {
	query := `
		UPDATE users
		SET last_login = NOW()
		WHERE id = ?
	`

	_, err := db.DB.Exec(query, id)
	return err
}

// usernameExists يتحقق من وجود اسم المستخدم
func usernameExists(username string) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM users WHERE username = ?)"
	err := db.DB.QueryRow(query, username).Scan(&exists)
	return exists, err
}

// emailExists يتحقق من وجود البريد الإلكتروني
func emailExists(email string) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)"
	err := db.DB.QueryRow(query, email).Scan(&exists)
	return exists, err
}
