package cli

import (
	"bytes"
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/corvex/panel/internal/auth"
	"github.com/corvex/panel/internal/db"
)

func newResetTestService(t *testing.T) (*auth.Service, *sql.DB) {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "reset.db"))
	if err != nil { t.Fatal(err) }
	if err := db.Migrate(database); err != nil { database.Close(); t.Fatal(err) }
	if err := auth.InitJWT("0123456789abcdef0123456789abcdef"); err != nil { database.Close(); t.Fatal(err) }
	t.Cleanup(func() { database.Close() })
	store := auth.NewSQLiteSessionStore(database)
	return auth.NewService(database, store, auth.NewRateLimiter()), database
}

func TestResetPasswordUsesPRDConditionA(t *testing.T) {
	service, database := newResetTestService(t)
	var input bytes.Buffer
	input.WriteString("first-secure-password\nfirst-secure-password\n")
	var output bytes.Buffer
	if err := ResetPassword(context.Background(), service, &input, &output); err != nil { t.Fatal(err) }
	if strings.Contains(strings.ToLower(output.String()), "password lama") { t.Fatalf("Condition A unexpectedly asks for old password: %s", output.String()) }
	var count int
	if err := database.QueryRow(`SELECT count(*) FROM users WHERE role='owner'`).Scan(&count); err != nil || count != 1 { t.Fatalf("owner count=%d err=%v", count, err) }
}

func TestResetPasswordUsesPRDConditionB(t *testing.T) {
	service, database := newResetTestService(t)
	if err := service.Setup(context.Background(), "initial-secure-password", "127.0.0.1"); err != nil { t.Fatal(err) }
	token, err := service.Login(context.Background(), "initial-secure-password", "127.0.0.1", "test")
	if err != nil { t.Fatal(err) }
	var input bytes.Buffer
	input.WriteString("initial-secure-password\nreplacement-secure-password\nreplacement-secure-password\n")
	var output bytes.Buffer
	if err := ResetPassword(context.Background(), service, &input, &output); err != nil { t.Fatal(err) }
	active, err := auth.NewSQLiteSessionStore(database).IsActive(context.Background(), auth.HashToken(token))
	if err != nil || active { t.Fatalf("previous session active=%v err=%v; want revoked", active, err) }
	if !strings.Contains(output.String(), "Password updated") { t.Fatalf("success confirmation missing: %s", output.String()) }
}
