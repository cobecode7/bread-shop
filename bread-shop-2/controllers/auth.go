
package controllers

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// AuthController handles authentication requests
type AuthController struct {
	db *sql.DB
}

// NewAuthController creates a new AuthController
func NewAuthController(db *sql.DB) *AuthController {
	return &AuthController{db: db}
}

// LoginRequest represents the login request payload
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// RegisterRequest represents the registration request payload
type RegisterRequest struct {
	Username  string `json:"username" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	Phone     string `json:"phone"`
	Address   string `json:"address"`
	Password  string `json:"password" binding:"required,min=6"`
}

// ChangePasswordRequest represents the change password request payload
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6"`
}

// ProfileUpdateRequest represents the profile update request payload
type ProfileUpdateRequest struct {
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	Phone     string `json:"phone"`
	Address   string `json:"address"`
}

// ResetPasswordRequest represents the reset password request payload
type ResetPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// ResetPasswordForm represents the reset password form payload
type ResetPasswordForm struct {
	Token    string `json:"token" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
}

// User represents a user in the system
type User struct {
	ID          int       `json:"id"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	FirstName   string    `json:"first_name"`
	LastName    string    `json:"last_name"`
	Phone       string    `json:"phone"`
	Address     string    `json:"address"`
	Avatar      string    `json:"avatar"`
	IsActive    bool      `json:"is_active"`
	IsAdmin     bool      `json:"is_admin"`
	CreatedAt   time.Time `json:"created_at"`
	LastLogin   *time.Time `json:"last_login"`
}

// Token represents a JWT token
type Token struct {
	Token      string    `json:"token"`
	Expiration time.Time `json:"expiration"`
}

// Login handles user login
func (c *AuthController) Login(ctx *gin.Context) {
	var request LoginRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Find user by username or email
	user, err := c.findUserByUsernameOrEmail(request.Username)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "بيانات الاعتماد غير صحيحة"})
		return
	}

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Password)); err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "بيانات الاعتماد غير صحيحة"})
		return
	}

	// Generate JWT token
	token, err := c.generateJWT(user.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في إنشاء التوكن"})
		return
	}

	// Update last login
	c.updateLastLogin(user.ID)

	ctx.JSON(http.StatusOK, gin.H{
		"token": token,
		"user":  user,
	})
}

// Register handles user registration
func (c *AuthController) Register(ctx *gin.Context) {
	var request RegisterRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if username exists
	if exists, _ := c.usernameExists(request.Username); exists {
		ctx.JSON(http.StatusConflict, gin.H{"error": "اسم المستخدم هذا مستخدم بالفعل"})
		return
	}

	// Check if email exists
	if exists, _ := c.emailExists(request.Email); exists {
		ctx.JSON(http.StatusConflict, gin.H{"error": "البريد الإلكتروني هذا مسجل بالفعل"})
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في معالجة كلمة المرور"})
		return
	}

	// Create user
	userID, err := c.createUser(
		request.Username,
		request.Email,
		request.FirstName,
		request.LastName,
		request.Phone,
		request.Address,
		string(hashedPassword),
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في إنشاء المستخدم"})
		return
	}

	// Get the created user
	user, err := c.findUserByID(userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في العثور على المستخدم"})
		return
	}

	// Generate JWT token
	token, err := c.generateJWT(user.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في إنشاء التوكن"})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"token": token,
		"user":  user,
	})
}

// Profile returns the current user's profile
func (c *AuthController) Profile(ctx *gin.Context) {
	userID := ctx.GetInt("userID")

	user, err := c.findUserByID(userID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "المستخدم غير موجود"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"user": user})
}

// UpdateProfile updates the current user's profile
func (c *AuthController) UpdateProfile(ctx *gin.Context) {
	userID := ctx.GetInt("userID")

	var request ProfileUpdateRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update user profile
	err := c.updateUserProfile(userID, request.FirstName, request.LastName, request.Phone, request.Address)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في تحديث الملف الشخصي"})
		return
	}

	// Get the updated user
	user, err := c.findUserByID(userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في العثور على المستخدم"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"user": user})
}

// ChangePassword changes the current user's password
func (c *AuthController) ChangePassword(ctx *gin.Context) {
	userID := ctx.GetInt("userID")

	var request ChangePasswordRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get current user
	user, err := c.findUserByID(userID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "المستخدم غير موجود"})
		return
	}

	// Check current password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.CurrentPassword)); err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "كلمة المرور الحالية غير صحيحة"})
		return
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في معالجة كلمة المرور"})
		return
	}

	// Update password
	err = c.updateUserPassword(userID, string(hashedPassword))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في تحديث كلمة المرور"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "تم تغيير كلمة المرور بنجاح"})
}

// RequestPasswordReset handles password reset requests
func (c *AuthController) RequestPasswordReset(ctx *gin.Context) {
	var request ResetPasswordRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Find user by email
	user, err := c.findUserByEmail(request.Email)
	if err != nil {
		// Always return success to avoid revealing if email exists
		ctx.JSON(http.StatusOK, gin.H{"message": "تم إرسال تعليمات إعادة تعيين كلمة المرور إلى بريدك الإلكتروني"})
		return
	}

	// Generate reset token
	resetToken, err := c.generateResetToken(user.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في إنشاء توكن إعادة التعيين"})
		return
	}

	// Send reset email
	err = c.sendPasswordResetEmail(user.Email, resetToken)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في إرسال البريد الإلكتروني"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "تم إرسال تعليمات إعادة تعيين كلمة المرور إلى بريدك الإلكتروني"})
}

// ResetPassword handles password reset
func (c *AuthController) ResetPassword(ctx *gin.Context) {
	var request ResetPasswordForm
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify reset token
	userID, err := c.verifyResetToken(request.Token)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "رابط إعادة تعيين كلمة المرور غير صالح أو منتهي الصلاحية"})
		return
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في معالجة كلمة المرور"})
		return
	}

	// Update password
	err = c.updateUserPassword(userID, string(hashedPassword))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "فشل في تحديث كلمة المرور"})
		return
	}

	// Delete reset token
	c.deleteResetToken(request.Token)

	ctx.JSON(http.StatusOK, gin.H{"message": "تم إعادة تعيين كلمة المرور بنجاح"})
}

// Helper methods

func (c *AuthController) findUserByUsernameOrEmail(usernameOrEmail string) (*User, error) {
	var user User
	var passwordHash string

	query := `
		SELECT id, username, email, first_name, last_name, phone, address, avatar, is_active, is_admin, created_at, last_login, password_hash
		FROM users
		WHERE username = ? OR email = ?
	`

	err := c.db.QueryRow(query, usernameOrEmail, usernameOrEmail).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.FirstName,
		&user.LastName,
		&user.Phone,
		&user.Address,
		&user.Avatar,
		&user.IsActive,
		&user.IsAdmin,
		&user.CreatedAt,
		&user.LastLogin,
		&passwordHash,
	)

	if err != nil {
		return nil, err
	}

	// Add password hash to user struct (excluded from JSON)
	user.PasswordHash = passwordHash

	return &user, nil
}

func (c *AuthController) findUserByID(id int) (*User, error) {
	var user User
	var passwordHash string

	query := `
		SELECT id, username, email, first_name, last_name, phone, address, avatar, is_active, is_admin, created_at, last_login, password_hash
		FROM users
		WHERE id = ?
	`

	err := c.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.FirstName,
		&user.LastName,
		&user.Phone,
		&user.Address,
		&user.Avatar,
		&user.IsActive,
		&user.IsAdmin,
		&user.CreatedAt,
		&user.LastLogin,
		&passwordHash,
	)

	if err != nil {
		return nil, err
	}

	// Add password hash to user struct (excluded from JSON)
	user.PasswordHash = passwordHash

	return &user, nil
}

func (c *AuthController) findUserByEmail(email string) (*User, error) {
	var user User
	var passwordHash string

	query := `
		SELECT id, username, email, first_name, last_name, phone, address, avatar, is_active, is_admin, created_at, last_login, password_hash
		FROM users
		WHERE email = ?
	`

	err := c.db.QueryRow(query, email).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.FirstName,
		&user.LastName,
		&user.Phone,
		&user.Address,
		&user.Avatar,
		&user.IsActive,
		&user.IsAdmin,
		&user.CreatedAt,
		&user.LastLogin,
		&passwordHash,
	)

	if err != nil {
		return nil, err
	}

	// Add password hash to user struct (excluded from JSON)
	user.PasswordHash = passwordHash

	return &user, nil
}

func (c *AuthController) usernameExists(username string) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM users WHERE username = ?)"
	err := c.db.QueryRow(query, username).Scan(&exists)
	return exists, err
}

func (c *AuthController) emailExists(email string) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)"
	err := c.db.QueryRow(query, email).Scan(&exists)
	return exists, err
}

func (c *AuthController) createUser(username, email, firstName, lastName, phone, address, passwordHash string) (int, error) {
	var id int
	query := `
		INSERT INTO users (username, email, first_name, last_name, phone, address, password_hash, is_active, is_admin, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, true, false, NOW())
		RETURNING id
	`

	err := c.db.QueryRow(query, username, email, firstName, lastName, phone, address, passwordHash).Scan(&id)
	return id, err
}

func (c *AuthController) updateUserProfile(id int, firstName, lastName, phone, address string) error {
	query := `
		UPDATE users
		SET first_name = ?, last_name = ?, phone = ?, address = ?
		WHERE id = ?
	`

	_, err := c.db.Exec(query, firstName, lastName, phone, address, id)
	return err
}

func (c *AuthController) updateUserPassword(id int, passwordHash string) error {
	query := `
		UPDATE users
		SET password_hash = ?
		WHERE id = ?
	`

	_, err := c.db.Exec(query, passwordHash, id)
	return err
}

func (c *AuthController) updateLastLogin(id int) error {
	query := `
		UPDATE users
		SET last_login = NOW()
		WHERE id = ?
	`

	_, err := c.db.Exec(query, id)
	return err
}

func (c *AuthController) generateJWT(userID int) (string, error) {
	// Create a new token with a specific signing method
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userID": userID,
		"exp":    time.Now().Add(time.Hour * 24).Unix(), // Token expires in 24 hours
	})

	// Sign the token with the secret key
	tokenString, err := token.SignedString([]byte("your-secret-key"))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (c *AuthController) generateResetToken(userID int) (string, error) {
	// Generate a random token
	token := fmt.Sprintf("%d-%d", userID, time.Now().Unix())

	// Save token to database with expiration time
	query := `
		INSERT INTO reset_tokens (user_id, token, expiration)
		VALUES (?, ?, ?)
	`

	_, err := c.db.Exec(query, userID, token, time.Now().Add(time.Hour))
	if err != nil {
		return "", err
	}

	return token, nil
}

func (c *AuthController) verifyResetToken(token string) (int, error) {
	var userID int
	var expiration time.Time

	query := `
		SELECT user_id, expiration
		FROM reset_tokens
		WHERE token = ?
	`

	err := c.db.QueryRow(query, token).Scan(&userID, &expiration)
	if err != nil {
		return 0, err
	}

	// Check if token is expired
	if time.Now().After(expiration) {
		c.deleteResetToken(token)
		return 0, fmt.Errorf("token expired")
	}

	return userID, nil
}

func (c *AuthController) deleteResetToken(token string) error {
	query := "DELETE FROM reset_tokens WHERE token = ?"
	_, err := c.db.Exec(query, token)
	return err
}

func (c *AuthController) sendPasswordResetEmail(email, token string) error {
	// This would typically integrate with an email service
	// For now, we'll just log it
	fmt.Printf("Sending password reset email to %s with token %s
", email, token)
	return nil
}
