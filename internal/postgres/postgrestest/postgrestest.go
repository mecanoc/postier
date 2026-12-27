// Package postgrestest gives each test its own database.
package postgrestest

import (
	"context"
	"crypto/rand"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// EmptyDatabase creates a database without any table and drops it after the test.
// It skips the test when POSTIER_TEST_DATABASE_URL is not set, except in CI, where that is an error.
func EmptyDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("POSTIER_TEST_DATABASE_URL")
	if url == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("POSTIER_TEST_DATABASE_URL is not set")
		}
		t.Skip("POSTIER_TEST_DATABASE_URL is not set: run make test-integration")
	}
	admin, err := pgxpool.New(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	name := "postier_test_" + strings.ToLower(rand.Text())
	if _, err := admin.Exec(t.Context(), "CREATE DATABASE "+name); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	config := admin.Config().Copy()
	config.ConnConfig.Database = name
	pool, err := pgxpool.NewWithConfig(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		// The context of the test is already canceled here.
		if _, err := admin.Exec(context.Background(), "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Error(err)
		}
		admin.Close()
	})
	return pool
}
