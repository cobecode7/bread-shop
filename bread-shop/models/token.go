
package models

import (
	"database/sql"
	"time"
)

// Token represents a token in the system
type Token struct {
	ID         int       `json:"id"`
	UserID     int       `json:"user_id"`
	Token      string    `json:"token"`
	Expiration time.Time `json:"expiration"`
	CreatedAt  time.Time `json:"created_at"`
}

// TokenRepository handles token data operations
type TokenRepository struct {
	db *sql.DB
}

// NewTokenRepository creates a new TokenRepository
func NewTokenRepository(db *sql.DB) *TokenRepository {
	return &TokenRepository{db: db}
}

// Create creates a new token
func (r *TokenRepository) Create(token *Token) error {
	query := `
		INSERT INTO tokens (user_id, token, expiration)
		VALUES (?, ?, ?)
	`

	result, err := r.db.Exec(
		query,
		token.UserID,
		token.Token,
		token.Expiration,
	)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	token.ID = int(id)
	return nil
}

// FindByToken finds a token by token string
func (r *TokenRepository) FindByToken(tokenString string) (*Token, error) {
	var token Token

	query := `
		SELECT id, user_id, token, expiration, created_at
		FROM tokens
		WHERE token = ?
	`

	err := r.db.QueryRow(query, tokenString).Scan(
		&token.ID,
		&token.UserID,
		&token.Token,
		&token.Expiration,
		&token.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &token, nil
}

// Delete deletes a token
func (r *TokenRepository) Delete(id int) error {
	query := `DELETE FROM tokens WHERE id = ?`
	_, err := r.db.Exec(query, id)
	return err
}

// DeleteByToken deletes a token by token string
func (r *TokenRepository) DeleteByToken(tokenString string) error {
	query := `DELETE FROM tokens WHERE token = ?`
	_, err := r.db.Exec(query, tokenString)
	return err
}

// DeleteExpiredTokens deletes all expired tokens
func (r *TokenRepository) DeleteExpiredTokens() error {
	query := `DELETE FROM tokens WHERE expiration < ?`
	_, err := r.db.Exec(query, time.Now())
	return err
}

// IsExpired checks if a token is expired
func (t *Token) IsExpired() bool {
	return time.Now().After(t.Expiration)
}
