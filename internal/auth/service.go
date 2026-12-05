package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrAlreadyInitialized = errors.New("panel is already initialized")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrRateLimited        = errors.New("too many failed login attempts")
	ErrPasswordTooShort   = errors.New("password must be at least 12 characters")
	ErrPasswordMismatch   = errors.New("password confirmation does not match")
	ErrNoOwner            = errors.New("owner account not found")
)

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

type Service struct {
	db       *sql.DB
	sessions SessionStore
	limiter  *RateLimiter
}

func NewService(database *sql.DB, sessions SessionStore, limiter *RateLimiter) *Service {
	return &Service{db: database, sessions: sessions, limiter: limiter}
}

func ValidatePassword(password string) error {
	if len([]rune(password)) < 12 {
		return ErrPasswordTooShort
	}
	return nil
}

func (s *Service) Setup(ctx context.Context, password, ip string) error {
	if err := ValidatePassword(password); err != nil {
		return err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var initialized int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM admin_credentials WHERE id=1`).Scan(&initialized)
	if err == nil {
		return ErrAlreadyInitialized
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	id, err := newID()
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := tx.ExecContext(ctx, `INSERT INTO admin_credentials (id,username,password_hash,password_set_at,password_reset_count) VALUES (1,'admin',?,?,0)`, hash, now); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO users (id,username,password_hash,role,is_active) VALUES (?,'admin',?,'owner',1)`, id, hash); err != nil {
		return err
	}
	if err := insertAudit(ctx, tx, "system", "setup", "owner_created", "admin", ip); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) IsInitialized(ctx context.Context) (bool, error) {
	var exists int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM admin_credentials WHERE id=1`).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (s *Service) Login(ctx context.Context, password, ip, userAgent string) (string, error) {
	if !s.limiter.AllowFailure(ip, time.Now()) {
		return "", ErrRateLimited
	}
	var userID, username, role, hash string
	err := s.db.QueryRowContext(ctx, `SELECT u.id,u.username,u.role,u.password_hash FROM users u WHERE u.role='owner' AND u.is_active=1 LIMIT 1`).Scan(&userID, &username, &role, &hash)
	if err != nil {
		return "", err
	}
	if !VerifyPassword(hash, password) {
		s.limiter.RecordFailure(ip, time.Now())
		return "", ErrInvalidCredentials
	}
	s.limiter.Reset(ip)
	token, err := CreateToken(userID, role)
	if err != nil {
		return "", err
	}
	claims, err := ValidateToken(token)
	if err != nil {
		return "", err
	}
	if err := s.sessions.Create(ctx, userID, HashToken(token), claims.ExpiresAt.Time, ip, userAgent); err != nil {
		return "", err
	}
	return token, nil
}

func (s *Service) Logout(ctx context.Context, tokenHash string) error {
	return s.sessions.Revoke(ctx, tokenHash)
}

func (s *Service) Me(ctx context.Context, tokenHash string) (User, error) {
	active, err := s.sessions.IsActive(ctx, tokenHash)
	if err != nil {
		return User{}, err
	}
	if !active {
		return User{}, ErrInvalidCredentials
	}
	claims, err := s.findClaimsByTokenHash(ctx, tokenHash)
	return claims, err
}

func (s *Service) findClaimsByTokenHash(ctx context.Context, tokenHash string) (User, error) {
	var user User
	err := s.db.QueryRowContext(ctx, `SELECT u.id,u.username,u.role FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token_hash=? AND s.revoked_at IS NULL AND s.expires_at>? AND u.is_active=1`, tokenHash, time.Now().UTC().Format(time.RFC3339Nano)).Scan(&user.ID, &user.Username, &user.Role)
	return user, err
}

// ResetPassword implements PRD Condition A before any password has been set,
// and Condition B once password_set_at or password_reset_count indicates prior setup/reset.
func (s *Service) ResetPassword(ctx context.Context, oldPassword, newPassword, confirmation string) error {
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	if newPassword != confirmation {
		return ErrPasswordMismatch
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var currentHash string
	var setAt sql.NullString
	var resetCount int
	err = tx.QueryRowContext(ctx, `SELECT password_hash,password_set_at,password_reset_count FROM admin_credentials WHERE id=1`).Scan(&currentHash, &setAt, &resetCount)
	conditionA := errors.Is(err, sql.ErrNoRows) || (!setAt.Valid && resetCount == 0)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if !conditionA && !VerifyPassword(currentHash, oldPassword) {
		_ = insertAudit(ctx, tx, "system", "resetpassword", "password_reset_rejected", "admin", "")
		if commitErr := tx.Commit(); commitErr != nil {
			return commitErr
		}
		return ErrInvalidCredentials
	}
	newHash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if conditionA {
		if _, err := tx.ExecContext(ctx, `INSERT INTO admin_credentials (id,username,password_hash,password_set_at,password_reset_count) VALUES (1,'admin',?,?,0) ON CONFLICT(id) DO UPDATE SET password_hash=excluded.password_hash,password_set_at=excluded.password_set_at`, newHash, now); err != nil {
			return err
		}
		var ownerID string
		ownerErr := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE role='owner' LIMIT 1`).Scan(&ownerID)
		if errors.Is(ownerErr, sql.ErrNoRows) {
			ownerID, err = newID()
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO users (id,username,password_hash,role,is_active) VALUES (?,'admin',?,'owner',1)`, ownerID, newHash); err != nil {
				return err
			}
		} else if ownerErr != nil {
			return ownerErr
		}
	} else {
		if _, err := tx.ExecContext(ctx, `UPDATE admin_credentials SET password_hash=?,password_set_at=?,password_reset_count=password_reset_count+1 WHERE id=1`, newHash, now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE users SET password_hash=? WHERE role='owner'`, newHash); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE sessions SET revoked_at=CURRENT_TIMESTAMP WHERE revoked_at IS NULL`); err != nil {
		return err
	}
	if err := insertAudit(ctx, tx, "system", "resetpassword", "password_reset_succeeded", "admin", ""); err != nil {
		return err
	}
	return tx.Commit()
}

func insertAudit(ctx context.Context, tx *sql.Tx, actorType, actorID, action, target, ip string) error {
	id, err := newID()
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO audit_logs (id,actor_type,actor_id,action,target,ip_address) VALUES (?,?,?,?,?,?)`, id, actorType, actorID, action, target, ip)
	return err
}

func newID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (u User) String() string { return fmt.Sprintf("%s (%s)", u.Username, strings.ToLower(u.Role)) }
