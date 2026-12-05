package auth

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/corvex/panel/internal/db"
)

func newAuthTestService(t *testing.T) (*Service, *sql.DB) {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(database); err != nil {
		database.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	if err := InitJWT("0123456789abcdef0123456789abcdef"); err != nil {
		t.Fatal(err)
	}
	return NewService(database, NewSQLiteSessionStore(database), NewRateLimiter()), database
}

func TestValidatePasswordCountsCharacters(t *testing.T) {
	if err := ValidatePassword(strings.Repeat("a", 11)); err == nil {
		t.Fatal("11-character password accepted")
	}
	if err := ValidatePassword(strings.Repeat("界", 12)); err != nil {
		t.Fatalf("12-rune password rejected: %v", err)
	}
}

func TestSetupCreatesOwnerOnlyOnce(t *testing.T) {
	service, database := newAuthTestService(t)
	ctx := context.Background()
	if err := service.Setup(ctx, "a-long-secure-password", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if err := service.Setup(ctx, "another-long-password", "127.0.0.1"); !errors.Is(err, ErrAlreadyInitialized) {
		t.Fatalf("second setup error = %v, want ErrAlreadyInitialized", err)
	}
	var owners, credentials int
	if err := database.QueryRow(`SELECT count(*) FROM users WHERE role='owner'`).Scan(&owners); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRow(`SELECT count(*) FROM admin_credentials`).Scan(&credentials); err != nil {
		t.Fatal(err)
	}
	if owners != 1 || credentials != 1 {
		t.Fatalf("owners=%d credentials=%d; want 1 each", owners, credentials)
	}
}

func TestLoginOnlyCountsFailedCredentials(t *testing.T) {
	service, _ := newAuthTestService(t)
	ctx := context.Background()
	if err := service.Setup(ctx, "a-long-secure-password", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		if _, err := service.Login(ctx, "wrong-password", "192.0.2.1", "test"); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("failure %d = %v, want invalid credentials", i+1, err)
		}
	}
	if _, err := service.Login(ctx, "a-long-secure-password", "192.0.2.1", "test"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("sixth attempt = %v, want rate limited", err)
	}
	if _, err := service.Login(ctx, "a-long-secure-password", "192.0.2.2", "test"); err != nil {
		t.Fatalf("other IP valid login failed: %v", err)
	}
}

func TestRateLimiterConcurrentFailures(t *testing.T) {
	limiter := NewRateLimiter()
	now := time.Now()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			limiter.RecordFailure("192.0.2.10", now)
		}()
	}
	wg.Wait()
	if limiter.AllowFailure("192.0.2.10", now) {
		t.Fatal("IP with 50 failed attempts was not locked")
	}
}

func TestResetRequiresOldPasswordTracksPRDState(t *testing.T) {
	service, _ := newAuthTestService(t)
	required, err := service.ResetRequiresOldPassword(context.Background())
	if err != nil || required {
		t.Fatalf("before setup required=%v err=%v; want false", required, err)
	}
	if err := service.Setup(context.Background(), "initial-secure-password", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	required, err = service.ResetRequiresOldPassword(context.Background())
	if err != nil || !required {
		t.Fatalf("after setup required=%v err=%v; want true", required, err)
	}
}

func TestPasswordResetConditionAAndB(t *testing.T) {
	service, database := newAuthTestService(t)
	ctx := context.Background()
	if err := service.ResetPassword(ctx, "", "first-secure-password", "first-secure-password"); err != nil {
		t.Fatalf("Condition A reset without previous password failed: %v", err)
	}
	if err := service.Setup(ctx, "initial-secure-password", "127.0.0.1"); !errors.Is(err, ErrAlreadyInitialized) {
		t.Fatalf("setup after Condition A reset = %v, want ErrAlreadyInitialized", err)
	}
	if err := service.ResetPassword(ctx, "", "replacement-password", "replacement-password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Condition B without old password = %v, want ErrInvalidCredentials", err)
	}
	if err := service.ResetPassword(ctx, "first-secure-password", "replacement-password", "replacement-password"); err != nil {
		t.Fatal(err)
	}
	var resets int
	if err := database.QueryRow(`SELECT password_reset_count FROM admin_credentials WHERE id=1`).Scan(&resets); err != nil {
		t.Fatal(err)
	}
	if resets != 1 {
		t.Fatalf("password_reset_count=%d; want 1", resets)
	}
	if err := service.ResetPassword(ctx, "wrong-old-password", "third-secure-password", "third-secure-password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong old password error = %v", err)
	}
}
