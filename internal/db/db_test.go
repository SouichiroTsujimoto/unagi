package db

import (
	"testing"
)

func TestOpenPostgresHasSchema(t *testing.T) {
	database := OpenTest(t)

	var n int
	if err := database.NewSelect().
		ColumnExpr("count(*)").
		TableExpr("articles").
		Scan(t.Context(), &n); err != nil {
		t.Fatalf("query articles: %v", err)
	}
	if n != 0 {
		t.Fatalf("articles count = %d, want 0", n)
	}
}

func TestConfigWithDefaults(t *testing.T) {
	t.Parallel()

	got := Config{}.WithDefaults()
	if got.DSN == "" {
		t.Fatal("expected default DSN")
	}
	if got.Label() == "" {
		t.Fatal("expected Label")
	}
}

func TestOpenLazyAndPoolLimits(t *testing.T) {
	t.Parallel()

	database, err := Open(Config{DSN: "postgresql://postgres:postgres@127.0.0.1:1/postgres"})
	if err != nil {
		t.Fatalf("expected lazy Open without eager ping, got err: %v", err)
	}
	defer database.Close()

	if got := database.DB.Stats().MaxOpenConnections; got != defaultMaxOpenConns {
		t.Fatalf("MaxOpenConnections = %d, want %d", got, defaultMaxOpenConns)
	}

	if _, err := Open(Config{DSN: "://invalid"}); err == nil {
		t.Fatal("expected invalid DSN to return error")
	}
}
