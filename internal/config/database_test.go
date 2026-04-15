package config

import (
	"strings"
	"testing"
)

func TestBuildDatabase_SQLite_Default(t *testing.T) {
	t.Setenv("HUB_DB_DRIVER", "")
	t.Setenv("HUB_DB_DSN", "")
	t.Setenv("HUB_SQLITE_PATH", "./data/test.db")
	db, err := BuildDatabase()
	if err != nil {
		t.Fatal(err)
	}
	if db.Driver != "sqlite" {
		t.Fatalf("driver %q", db.Driver)
	}
	if !strings.Contains(db.DSN, "data/test.db") {
		t.Fatalf("dsn %q", db.DSN)
	}
	if !strings.Contains(db.DSN, "_foreign_keys") {
		t.Fatalf("expected FK pragma in dsn: %q", db.DSN)
	}
}

func TestBuildDatabase_Postgres_DSN(t *testing.T) {
	t.Setenv("HUB_DB_DRIVER", "postgres")
	t.Setenv("HUB_DB_DSN", "host=h user=u password=p dbname=d port=5432 sslmode=disable")
	db, err := BuildDatabase()
	if err != nil {
		t.Fatal(err)
	}
	if db.Driver != "postgres" || db.DSN != "host=h user=u password=p dbname=d port=5432 sslmode=disable" {
		t.Fatalf("%+v", db)
	}
}

func TestBuildDatabase_MySQL_Parts(t *testing.T) {
	t.Setenv("HUB_DB_DRIVER", "mysql")
	t.Setenv("HUB_DB_DSN", "")
	t.Setenv("HUB_MYSQL_HOST", "db")
	t.Setenv("HUB_MYSQL_PORT", "3307")
	t.Setenv("HUB_MYSQL_USER", "u")
	t.Setenv("HUB_MYSQL_PASSWORD", "p")
	t.Setenv("HUB_MYSQL_DB", "app")
	db, err := BuildDatabase()
	if err != nil {
		t.Fatal(err)
	}
	if db.Driver != "mysql" {
		t.Fatalf("driver %q", db.Driver)
	}
	if !strings.Contains(db.DSN, "u:p@tcp(db:3307)/app") {
		t.Fatalf("dsn %q", db.DSN)
	}
}

func TestBuildDatabase_UnknownDriver(t *testing.T) {
	t.Setenv("HUB_DB_DRIVER", "oracle")
	_, err := BuildDatabase()
	if err == nil {
		t.Fatal("expected error")
	}
}
