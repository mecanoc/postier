package postgres

import (
	"sync"
	"testing"

	"github.com/mecanoc/postier/internal/postgres/postgrestest"
)

func TestMigrateTogetherThenDown(t *testing.T) {
	pool := postgrestest.EmptyDatabase(t)
	ctx := t.Context()

	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			if err := Migrate(ctx, pool); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()

	provider, closeDB, err := newProvider(pool)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()
	if pending, err := provider.HasPending(ctx); err != nil || pending {
		t.Fatalf("pending migrations: %v, %v", pending, err)
	}
	if _, err := provider.DownTo(ctx, 0); err != nil {
		t.Fatalf("down: %v", err)
	}
	var left int
	const query = `SELECT count(*) FROM pg_tables WHERE schemaname = 'public' AND tablename <> 'goose_db_version'`
	if err := pool.QueryRow(ctx, query).Scan(&left); err != nil || left != 0 {
		t.Fatalf("tables left after down: %d, %v", left, err)
	}
}

func TestSchemaRefusesInconsistentRows(t *testing.T) {
	pool := postgrestest.EmptyDatabase(t)
	ctx := t.Context()
	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	for name, query := range map[string]string{
		"relay transport without a relay": `INSERT INTO domains (name, transport, return_path_host, managed_by)
			VALUES ('example.com', 'relay', 'bounces.example.com', 'api')`,
		"credentials without TLS": `INSERT INTO relays (name, host, port, tls, username, managed_by)
			VALUES ('r', 'smtp.example.com', 25, 'none', 'user', 'api')`,
		"upper case suppression": `INSERT INTO suppressions (id, address, reason)
			VALUES ('00000000-0000-0000-0000-000000000001', 'Jane@example.com', 'manual')`,
	} {
		if _, err := pool.Exec(ctx, query); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
