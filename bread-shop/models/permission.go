
package models

import (
	"database/sql"
)

// Role represents a role in the system
type Role struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Permission represents a permission in the system
type Permission struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// RoleRepository handles role data operations
type RoleRepository struct {
	db *sql.DB
}

// NewRoleRepository creates a new RoleRepository
func NewRoleRepository(db *sql.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

// Create creates a new role
func (r *RoleRepository) Create(role *Role) error {
	query := `
		INSERT INTO roles (name, description)
		VALUES ($1, $2)
	`

	result, err := r.db.Exec(
		query,
		role.Name,
		role.Description,
	)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	role.ID = int(id)
	return nil
}

// FindByID finds a role by ID
func (r *RoleRepository) FindByID(id int) (*Role, error) {
	var role Role

	query := `
		SELECT id, name, description
		FROM roles
		WHERE id = $1
	`

	err := r.db.QueryRow(query, id).Scan(
		&role.ID,
		&role.Name,
		&role.Description,
	)

	if err != nil {
		return nil, err
	}

	return &role, nil
}

// FindByName finds a role by name
func (r *RoleRepository) FindByName(name string) (*Role, error) {
	var role Role

	query := `
		SELECT id, name, description
		FROM roles
		WHERE name = $1
	`

	err := r.db.QueryRow(query, name).Scan(
		&role.ID,
		&role.Name,
		&role.Description,
	)

	if err != nil {
		return nil, err
	}

	return &role, nil
}

// GetAll retrieves all roles
func (r *RoleRepository) GetAll() ([]Role, error) {
	var roles []Role

	query := `
		SELECT id, name, description
		FROM roles
		ORDER BY name
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var role Role
		err := rows.Scan(
			&role.ID,
			&role.Name,
			&role.Description,
		)
		if err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}

	err = rows.Err()
	return roles, err
}

// Update updates a role
func (r *RoleRepository) Update(role *Role) error {
	query := `
		UPDATE roles
		SET name = $1, description = $2
		WHERE id = $3
	`

	_, err := r.db.Exec(query, role.Name, role.Description, role.ID)
	return err
}

// Delete deletes a role
func (r *RoleRepository) Delete(id int) error {
	query := "DELETE FROM roles WHERE id = $1"
	_, err := r.db.Exec(query, id)
	return err
}

// AssignRole assigns a role to a user
func (r *RoleRepository) AssignRole(userID, roleID int) error {
	query := `
		INSERT INTO user_roles (user_id, role_id)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`

	_, err := r.db.Exec(query, userID, roleID)
	return err
}

// RemoveRole removes a role from a user
func (r *RoleRepository) RemoveRole(userID, roleID int) error {
	query := `
		DELETE FROM user_roles
		WHERE user_id = $1 AND role_id = $2
	`

	_, err := r.db.Exec(query, userID, roleID)
	return err
}

// GetUserRoles retrieves all roles for a user
func (r *RoleRepository) GetUserRoles(userID int) ([]Role, error) {
	var roles []Role

	query := `
		SELECT r.id, r.name, r.description
		FROM roles r
		JOIN user_roles ur ON r.id = ur.role_id
		WHERE ur.user_id = $1
		ORDER BY r.name
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var role Role
		err := rows.Scan(
			&role.ID,
			&role.Name,
			&role.Description,
		)
		if err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}

	err = rows.Err()
	return roles, err
}

// PermissionRepository handles permission data operations
type PermissionRepository struct {
	db *sql.DB
}

// NewPermissionRepository creates a new PermissionRepository
func NewPermissionRepository(db *sql.DB) *PermissionRepository {
	return &PermissionRepository{db: db}
}

// Create creates a new permission
func (r *PermissionRepository) Create(permission *Permission) error {
	query := `
		INSERT INTO permissions (name, description)
		VALUES ($1, $2)
	`

	result, err := r.db.Exec(
		query,
		permission.Name,
		permission.Description,
	)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	permission.ID = int(id)
	return nil
}

// FindByID finds a permission by ID
func (r *PermissionRepository) FindByID(id int) (*Permission, error) {
	var permission Permission

	query := `
		SELECT id, name, description
		FROM permissions
		WHERE id = $1
	`

	err := r.db.QueryRow(query, id).Scan(
		&permission.ID,
		&permission.Name,
		&permission.Description,
	)

	if err != nil {
		return nil, err
	}

	return &permission, nil
}

// FindByName finds a permission by name
func (r *PermissionRepository) FindByName(name string) (*Permission, error) {
	var permission Permission

	query := `
		SELECT id, name, description
		FROM permissions
		WHERE name = $1
	`

	err := r.db.QueryRow(query, name).Scan(
		&permission.ID,
		&permission.Name,
		&permission.Description,
	)

	if err != nil {
		return nil, err
	}

	return &permission, nil
}

// GetAll retrieves all permissions
func (r *PermissionRepository) GetAll() ([]Permission, error) {
	var permissions []Permission

	query := `
		SELECT id, name, description
		FROM permissions
		ORDER BY name
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var permission Permission
		err := rows.Scan(
			&permission.ID,
			&permission.Name,
			&permission.Description,
		)
		if err != nil {
			return nil, err
		}
		permissions = append(permissions, permission)
	}

	err = rows.Err()
	return permissions, err
}

// Update updates a permission
func (r *PermissionRepository) Update(permission *Permission) error {
	query := `
		UPDATE permissions
		SET name = $1, description = $2
		WHERE id = $3
	`

	_, err := r.db.Exec(query, permission.Name, permission.Description, permission.ID)
	return err
}

// Delete deletes a permission
func (r *PermissionRepository) Delete(id int) error {
	query := "DELETE FROM permissions WHERE id = $1"
	_, err := r.db.Exec(query, id)
	return err
}

// AssignPermission assigns a permission to a role
func (r *PermissionRepository) AssignPermission(roleID, permissionID int) error {
	query := `
		INSERT INTO role_permissions (role_id, permission_id)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`

	_, err := r.db.Exec(query, roleID, permissionID)
	return err
}

// RemovePermission removes a permission from a role
func (r *PermissionRepository) RemovePermission(roleID, permissionID int) error {
	query := `
		DELETE FROM role_permissions
		WHERE role_id = $1 AND permission_id = $2
	`

	_, err := r.db.Exec(query, roleID, permissionID)
	return err
}

// GetRolePermissions retrieves all permissions for a role
func (r *PermissionRepository) GetRolePermissions(roleID int) ([]Permission, error) {
	var permissions []Permission

	query := `
		SELECT p.id, p.name, p.description
		FROM permissions p
		JOIN role_permissions rp ON p.id = rp.permission_id
		WHERE rp.role_id = $1
		ORDER BY p.name
	`

	rows, err := r.db.Query(query, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var permission Permission
		err := rows.Scan(
			&permission.ID,
			&permission.Name,
			&permission.Description,
		)
		if err != nil {
			return nil, err
		}
		permissions = append(permissions, permission)
	}

	err = rows.Err()
	return permissions, err
}

// GetUserPermissions retrieves all permissions for a user
func (r *PermissionRepository) GetUserPermissions(userID int) ([]Permission, error) {
	var permissions []Permission

	query := `
		SELECT DISTINCT p.id, p.name, p.description
		FROM permissions p
		JOIN role_permissions rp ON p.id = rp.permission_id
		JOIN user_roles ur ON rp.role_id = ur.role_id
		WHERE ur.user_id = $1
		ORDER BY p.name
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var permission Permission
		err := rows.Scan(
			&permission.ID,
			&permission.Name,
			&permission.Description,
		)
		if err != nil {
			return nil, err
		}
		permissions = append(permissions, permission)
	}

	err = rows.Err()
	return permissions, err
}

// HasPermission checks if a user has a specific permission
func (r *PermissionRepository) HasPermission(userID int, permissionName string) (bool, error) {
	var hasPermission bool

	query := `
		SELECT EXISTS(
			SELECT 1
			FROM permissions p
			JOIN role_permissions rp ON p.id = rp.permission_id
			JOIN user_roles ur ON rp.role_id = ur.role_id
			WHERE ur.user_id = ? AND p.name = ?
		)
	`

	err := r.db.QueryRow(query, userID, permissionName).Scan(&hasPermission)
	return hasPermission, err
}
