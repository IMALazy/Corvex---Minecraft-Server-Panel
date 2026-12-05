package auth

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/corvex/panel/internal/db"
)

func TestInitJWTFromFilePreservesValidSessionAcrossRestart(t *testing.T) {
	keyPath := filepath.Join(t.TempDir(), "session.key")
	key, err := LoadOrCreateSessionKey(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := InitJWT(string(key)); err != nil {
		t.Fatal(err)
	}
	token, err := CreateToken("owner-1", "owner")
	if err != nil {
		t.Fatal(err)
	}
	if err := InitJWTFromFile(keyPath); err != nil {
		t.Fatal(err)
	}
	claims, err := ValidateToken(token)
	if err != nil || claims.UserID != "owner-1" {
		t.Fatalf("session did not survive key reload: claims=%+v err=%v", claims, err)
	}
}

func TestSessionKeyPersistsAcrossLoads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", "session.key")
	first, err := LoadOrCreateSessionKey(path)
	if err != nil {
		t.Fatal(err)
	}
	second, err := LoadOrCreateSessionKey(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatal("session key changed between loads")
	}
	if len(first) != 32 {
		t.Fatalf("key length = %d, want 32", len(first))
	}
}

func TestSessionKeyDoesNotOverwriteExisting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.key")
	want := []byte("0123456789abcdef0123456789abcdef")
	if err := os.WriteFile(path, want, 0600); err != nil {
		t.Fatal(err)
	}
	got, err := LoadOrCreateSessionKey(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("key = %q, want existing key", got)
	}
}

func TestSessionStoreCreateValidateRevoke(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "corvex.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := db.Migrate(database); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`INSERT INTO users (id, username, password_hash, role) VALUES ('owner-1','admin','hash','owner')`); err != nil {
		t.Fatal(err)
	}
	store := NewSQLiteSessionStore(database)
	ctx := context.Background()
	if err := store.Create(ctx, "owner-1", "hash-1", time.Now().Add(time.Hour), "127.0.0.1", "test"); err != nil {
		t.Fatal(err)
	}
	active, err := store.IsActive(ctx, "hash-1")
	if err != nil || !active {
		t.Fatalf("IsActive = %v, err = %v; want true", active, err)
	}
	if err := store.Revoke(ctx, "hash-1"); err != nil {
		t.Fatal(err)
	}
	active, err = store.IsActive(ctx, "hash-1")
	if err != nil || active {
		t.Fatalf("IsActive after revoke = %v, err = %v; want false", active, err)
	}
}

func TestHashTokenUsesSHA256(t *testing.T) {
	got := HashToken("token")
	if len(got) != 64 {
		t.Fatalf("hash length = %d, want 64", len(got))
	}
	if got == HashToken("different") {
		t.Fatal("token hashes must differ")
	}
	if got != HashToken("token") {
		t.Fatal("hash must be deterministic")
	}
}
