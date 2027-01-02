package database

import (
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

func TestAdminRoleMigrationMakesNobodyAnAdmin(t *testing.T) {
	dsn := os.Getenv("PROBE_DSN")
	if dsn == "" {
		t.Skip("PROBE_DSN not set")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	db.SetMaxOpenConns(1)
	schema := fmt.Sprintf("fixture_%d", time.Now().UnixNano())
	prev := DB
	DB = db
	t.Cleanup(func() {
		DB = prev
		if _, err := db.Exec(`DROP SCHEMA IF EXISTS ` + schema + ` CASCADE`); err != nil {
			t.Errorf("fixture schema %s leaked: %v", schema, err)
		}
		db.Close()
	})

	if _, err := db.Exec(`CREATE SCHEMA ` + schema + `; SET search_path TO ` + schema + `;
		CREATE TABLE users (id SERIAL PRIMARY KEY); INSERT INTO users DEFAULT VALUES`); err != nil {
		t.Fatalf("fixture: %v", err)
	}
	if err := addAdminRole(); err != nil {
		t.Fatalf("addAdminRole: %v", err)
	}
	var admins int
	if err := db.QueryRow(`SELECT count(*) FROM users WHERE is_admin`).Scan(&admins); err != nil {
		t.Fatalf("count admins: %v", err)
	}
	if admins != 0 {
		t.Fatalf("admins = %d, want 0", admins)
	}
}
