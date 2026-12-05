package db

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func openMigrationTestDB(t *testing.T) *sql.DB {
	t.Helper()
	database, err := Open(filepath.Join(t.TempDir(), "corvex.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	return database
}

func TestMigrateCreatesSchemaBeforeIndexes(t *testing.T) {
	database := openMigrationTestDB(t)
	if err := Migrate(database); err != nil {
		t.Fatalf("Migrate() failed: %v", err)
	}

	var tableCount int
	if err := database.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'metrics_samples'`).Scan(&tableCount); err != nil {
		t.Fatal(err)
	}
	if tableCount != 1 {
		t.Fatalf("metrics_samples table count = %d, want 1", tableCount)
	}

	var indexCount int
	if err := database.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type = 'index' AND name = 'idx_metrics_server_time'`).Scan(&indexCount); err != nil {
		t.Fatal(err)
	}
	if indexCount != 1 {
		t.Fatalf("metrics index count = %d, want 1", indexCount)
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	database := openMigrationTestDB(t)
	if err := Migrate(database); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(database); err != nil {
		t.Fatalf("second Migrate() failed: %v", err)
	}
	var count int
	if err := database.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='table' AND name='servers'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("servers table count = %d, err = %v; want 1", count, err)
	}
}

func TestMigratePreservesExistingRows(t *testing.T) {
	database := openMigrationTestDB(t)
	if err := Migrate(database); err != nil {
		t.Fatal(err)
	}
	_, err := database.Exec(`INSERT INTO servers (id,name,edition,core_type,version,directory_path,port) VALUES ('server-1','Survival','java','paper','1.21.1','servers/survival',25565)`)
	if err != nil {
		t.Fatal(err)
	}
	if err := Migrate(database); err != nil {
		t.Fatalf("upgrade migration failed: %v", err)
	}
	var name string
	if err := database.QueryRow(`SELECT name FROM servers WHERE id='server-1'`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "Survival" {
		t.Fatalf("server name = %q, want Survival", name)
	}
}

func TestMigrateTracksSchemaVersion(t *testing.T) {
	database := openMigrationTestDB(t)
	if err := Migrate(database); err != nil {
		t.Fatal(err)
	}
	var version int
	if err := database.QueryRow(`SELECT version FROM schema_migrations`).Scan(&version); err != nil {
		t.Fatalf("read schema version: %v", err)
	}
	if version < 1 {
		t.Fatalf("schema version = %d, want >= 1", version)
	}
	if err := Migrate(database); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := database.QueryRow(`SELECT count(*) FROM schema_migrations`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("migration version rows = %d, err = %v; want 1", count, err)
	}
}
