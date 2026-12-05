package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"time"

	"database/sql"
)

var ErrSessionNotFound = errors.New("session not found")

type SessionStore interface {
	Create(ctx context.Context, userID, tokenHash string, expires time.Time, ip, userAgent string) error
	IsActive(ctx context.Context, tokenHash string) (bool, error)
	Revoke(ctx context.Context, tokenHash string) error
	RevokeAll(ctx context.Context, userID string) error
}

func InitJWTFromFile(path string) error {
	key, err := LoadOrCreateSessionKey(path)
	if err != nil {
		return err
	}
	return InitJWT(string(key))
}

func LoadOrCreateSessionKey(path string) ([]byte, error) {
	if b, err := os.ReadFile(path); err == nil {
		if len(b) != 32 {
			return nil, errors.New("session key must contain exactly 32 bytes")
		}
		return b, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return LoadOrCreateSessionKey(path)
		}
		return nil, err
	}
	if _, err := file.Write(key); err != nil {
		file.Close()
		os.Remove(path)
		return nil, err
	}
	if err := file.Close(); err != nil {
		os.Remove(path)
		return nil, err
	}
	return key, nil
}

type SQLiteSessionStore struct{ db *sql.DB }

func NewSQLiteSessionStore(database *sql.DB) *SQLiteSessionStore {
	return &SQLiteSessionStore{db: database}
}

func (s *SQLiteSessionStore) Create(ctx context.Context, userID, tokenHash string, expires time.Time, ip, userAgent string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO sessions (id,user_id,token_hash,expires_at,ip_address,user_agent) VALUES (?,?,?,?,?,?)`, tokenHash, userID, tokenHash, expires.UTC().Format(time.RFC3339Nano), ip, userAgent)
	return err
}

func (s *SQLiteSessionStore) IsActive(ctx context.Context, tokenHash string) (bool, error) {
	var active int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM sessions WHERE token_hash=? AND revoked_at IS NULL AND expires_at > ?`, tokenHash, time.Now().UTC().Format(time.RFC3339Nano)).Scan(&active)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (s *SQLiteSessionStore) Revoke(ctx context.Context, tokenHash string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE sessions SET revoked_at=CURRENT_TIMESTAMP WHERE token_hash=? AND revoked_at IS NULL`, tokenHash)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		return ErrSessionNotFound
	}
	return err
}

func (s *SQLiteSessionStore) RevokeAll(ctx context.Context, userID string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE sessions SET revoked_at=CURRENT_TIMESTAMP WHERE user_id=? AND revoked_at IS NULL`, userID)
	return err
}
