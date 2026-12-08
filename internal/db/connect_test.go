package db_test

import (
	"testing"

	"github.com/riadafridishibly/quickstack/internal/db"
	"github.com/riadafridishibly/quickstack/internal/testdb"
)

func TestConnectRefusesRoleThatBypassesRLS(t *testing.T) {
	t.Parallel()
	if err := db.CheckRLS(t.Context(), testdb.New(t)); err != nil {
		t.Errorf("app role: %v", err)
	}
	pool, err := db.Connect(t.Context(), testdb.AdminURL(t).String())
	if err == nil {
		pool.Close()
		t.Error("Connect accepted a superuser")
	}
}
