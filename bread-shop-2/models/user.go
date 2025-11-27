
package models

import (
	"database/sql"
	"time"
)

// User represents a user in the system
type User struct {
	ID            int        `json:"id"`
	Username      string     `json:"username"`
	Email         string     `json:"email"`
	FirstName     string     `json:"first_name"`
	LastName      string     `json:"last_name"`
	Phone         string     `json:"phone"`
	Address       string     `json:"address"`
	Avatar        string     `json:"avatar"`
	IsActive      bool       `json:"is_active"`
	IsAdmin       bool       `json:"is_admin"`
	DefaultRoleID *int       `json:"default_role_id"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	LastLogin     *time.Time `json:"last_login"`
	PasswordHash  string     `json:"-"` // Excluded from JSON responses
	Roles         []Role     `json:"roles,omitempty"`
	Permissions   []Permission `json:"permissions,omitempty"`
}

// UserRepository handles user data operations
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository creates a new UserRepository
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create creates a new user
func (r *UserRepository) Create(user *User) error {
	query := `
		INSERT INTO users (username, email, first_name, last_name, phone, address, avatar, is_active, is_admin, default_role_id, password_hash)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	result, err := r.db.Exec(
		query,
		user.Username,
		user.Email,
		user.FirstName,
		user.LastName,
		user.Phone,
		user.Address,
		user.Avatar,
		user.IsActive,
		user.IsAdmin,
		user.DefaultRoleID,
		user.PasswordHash,
	)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	user.ID = int(id)
	return nil
}

// FindByID finds a user by ID
func (r *UserRepository) FindByID(id int) (*User, error) {
	var user User

	query := `
		SELECT id, username, email, first_name, last_name, phone, address, avatar, is_active, is_admin, default_role_id, created_at, updated_at, last_login, password_hash
		FROM users
		WHERE id = $1
	`

	err := r.db.QueryRow(query, id).Scan(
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
		&user.DefaultRoleID,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.LastLogin,
		&user.PasswordHash,
	)

	if err != nil {
		return nil, err
	}

	// جلب أدوار المستخدم
	roleRepo := NewRoleRepository(r.db)
	user.Roles, err = roleRepo.GetUserRoles(id)
	if err != nil {
		return nil, err
	}

	// جلب صلاحيات المستخدم
	permissionRepo := NewPermissionRepository(r.db)
	user.Permissions, err = permissionRepo.GetUserPermissions(id)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// FindByUsername finds a user by username
func (r *UserRepository) FindByUsername(username string) (*User, error) {
	var user User

	query := `
		SELECT id, username, email, first_name, last_name, phone, address, avatar, is_active, is_admin, default_role_id, created_at, updated_at, last_login, password_hash
		FROM users
		WHERE username = $1
	`

	err := r.db.QueryRow(query, username).Scan(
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
		&user.DefaultRoleID,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.LastLogin,
		&user.PasswordHash,
	)

	if err != nil {
		return nil, err
	}

	// جلب أدوار المستخدم
	roleRepo := NewRoleRepository(r.db)
	user.Roles, err = roleRepo.GetUserRoles(user.ID)
	if err != nil {
		return nil, err
	}

	// جلب صلاحيات المستخدم
	permissionRepo := NewPermissionRepository(r.db)
	user.Permissions, err = permissionRepo.GetUserPermissions(user.ID)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// FindByEmail finds a user by email
func (r *UserRepository) FindByEmail(email string) (*User, error) {
	var user User

	query := `
		SELECT id, username, email, first_name, last_name, phone, address, avatar, is_active, is_admin, default_role_id, created_at, updated_at, last_login, password_hash
		FROM users
		WHERE email = $1
	`

	err := r.db.QueryRow(query, email).Scan(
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
		&user.DefaultRoleID,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.LastLogin,
		&user.PasswordHash,
	)

	if err != nil {
		return nil, err
	}

	// جلب أدوار المستخدم
	roleRepo := NewRoleRepository(r.db)
	user.Roles, err = roleRepo.GetUserRoles(user.ID)
	if err != nil {
		return nil, err
	}

	// جلب صلاحيات المستخدم
	permissionRepo := NewPermissionRepository(r.db)
	user.Permissions, err = permissionRepo.GetUserPermissions(user.ID)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// FindByUsernameOrEmail finds a user by username or email
func (r *UserRepository) FindByUsernameOrEmail(usernameOrEmail string) (*User, error) {
	var user User

	query := `
		SELECT id, username, email, first_name, last_name, phone, address, avatar, is_active, is_admin, default_role_id, created_at, updated_at, last_login, password_hash
		FROM users
		WHERE username = $1 OR email = $2
	`

	err := r.db.QueryRow(query, usernameOrEmail, usernameOrEmail).Scan(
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
		&user.DefaultRoleID,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.LastLogin,
		&user.PasswordHash,
	)

	if err != nil {
		return nil, err
	}

	// جلب أدوار المستخدم
	roleRepo := NewRoleRepository(r.db)
	user.Roles, err = roleRepo.GetUserRoles(user.ID)
	if err != nil {
		return nil, err
	}

	// جلب صلاحيات المستخدم
	permissionRepo := NewPermissionRepository(r.db)
	user.Permissions, err = permissionRepo.GetUserPermissions(user.ID)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// Update updates a user
func (r *UserRepository) Update(user *User) error {
	query := `
		UPDATE users
		SET username = $1, email = $2, first_name = $3, last_name = $4, phone = $5, address = $6, avatar = $7, is_active = $8, is_admin = $9, default_role_id = $10, updated_at = CURRENT_TIMESTAMP
		WHERE id = $11
	`

	_, err := r.db.Exec(
		query,
		user.Username,
		user.Email,
		user.FirstName,
		user.LastName,
		user.Phone,
		user.Address,
		user.Avatar,
		user.IsActive,
		user.IsAdmin,
		user.DefaultRoleID,
		user.ID,
	)

	return err
}

// UpdatePassword updates a user's password
func (r *UserRepository) UpdatePassword(id int, passwordHash string) error {
	query := `
		UPDATE users
		SET password_hash = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`

	_, err := r.db.Exec(query, passwordHash, id)
	return err
}

// UpdateLastLogin updates a user's last login time
func (r *UserRepository) UpdateLastLogin(id int) error {
	query := `
		UPDATE users
		SET last_login = $1
		WHERE id = $2
	`

	_, err := r.db.Exec(query, time.Now(), id)
	return err
}

// ExistsByUsername checks if a user exists by username
func (r *UserRepository) ExistsByUsername(username string) (bool, error) {
	var exists bool

	query := `
		SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)
	`

	err := r.db.QueryRow(query, username).Scan(&exists)
	return exists, err
}

// ExistsByEmail checks if a user exists by email
func (r *UserRepository) ExistsByEmail(email string) (bool, error) {
	var exists bool

	query := `
		SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)
	`

	err := r.db.QueryRow(query, email).Scan(&exists)
	return exists, err
}

// GetFullName returns the user's full name
func (u *User) GetFullName() string {
	if u.FirstName != "" && u.LastName != "" {
		return u.FirstName + " " + u.LastName
	}
	return u.Username
}

// HasRole checks if the user has a specific role
func (u *User) HasRole(roleName string) bool {
	for _, role := range u.Roles {
		if role.Name == roleName {
			return true
		}
	}
	return false
}

// HasAnyRole checks if the user has any of the specified roles
func (u *User) HasAnyRole(roleNames ...string) bool {
	for _, role := range u.Roles {
		for _, roleName := range roleNames {
			if role.Name == roleName {
				return true
			}
		}
	}
	return false
}

// HasAllRoles checks if the user has all of the specified roles
func (u *User) HasAllRoles(roleNames ...string) bool {
	roleMap := make(map[string]bool)
	for _, role := range u.Roles {
		roleMap[role.Name] = true
	}

	for _, roleName := range roleNames {
		if !roleMap[roleName] {
			return false
		}
	}
	return true
}

// HasPermission checks if the user has a specific permission
func (u *User) HasPermission(permissionName string) bool {
	for _, permission := range u.Permissions {
		if permission.Name == permissionName {
			return true
		}
	}
	return false
}

// HasAnyPermission checks if the user has any of the specified permissions
func (u *User) HasAnyPermission(permissionNames ...string) bool {
	for _, permission := range u.Permissions {
		for _, permissionName := range permissionNames {
			if permission.Name == permissionName {
				return true
			}
		}
	}
	return false
}

// HasAllPermissions checks if the user has all of the specified permissions
func (u *User) HasAllPermissions(permissionNames ...string) bool {
	permissionMap := make(map[string]bool)
	for _, permission := range u.Permissions {
		permissionMap[permission.Name] = true
	}

	for _, permissionName := range permissionNames {
		if !permissionMap[permissionName] {
			return false
		}
	}
	return true
}

// AssignRole assigns a role to a user
func (r *UserRepository) AssignRole(userID, roleID int) error {
	roleRepo := NewRoleRepository(r.db)
	return roleRepo.AssignRole(userID, roleID)
}

// RemoveRole removes a role from a user
func (r *UserRepository) RemoveRole(userID, roleID int) error {
	roleRepo := NewRoleRepository(r.db)
	return roleRepo.RemoveRole(userID, roleID)
}

// GetUserRoles retrieves all roles for a user
func (r *UserRepository) GetUserRoles(userID int) ([]Role, error) {
	roleRepo := NewRoleRepository(r.db)
	return roleRepo.GetUserRoles(userID)
}

// GetUserPermissions retrieves all permissions for a user
func (r *UserRepository) GetUserPermissions(userID int) ([]Permission, error) {
	permissionRepo := NewPermissionRepository(r.db)
	return permissionRepo.GetUserPermissions(userID)
}

// FindAll retrieves all users
func (r *UserRepository) FindAll() ([]User, error) {
	var users []User

	query := `
		SELECT id, username, email, first_name, last_name, phone, address, avatar, is_active, is_admin, default_role_id, created_at, updated_at, last_login
		FROM users
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var user User
		err := rows.Scan(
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
			&user.DefaultRoleID,
			&user.CreatedAt,
			&user.UpdatedAt,
			&user.LastLogin,
		)
		if err != nil {
			return nil, err
		}

		// جلب أدوار المستخدم
		roleRepo := NewRoleRepository(r.db)
		user.Roles, err = roleRepo.GetUserRoles(user.ID)
		if err != nil {
			return nil, err
		}

		// جلب صلاحيات المستخدم
		permissionRepo := NewPermissionRepository(r.db)
		user.Permissions, err = permissionRepo.GetUserPermissions(user.ID)
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	err = rows.Err()
	return users, err
}
