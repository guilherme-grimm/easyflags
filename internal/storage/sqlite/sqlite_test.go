package sqlite_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"easyflags/internal/easyflag"
	"easyflags/internal/storage"
	"easyflags/internal/storage/sqlite"
	"easyflags/internal/storage/storagetest"
)

func TestStore(t *testing.T) {
	storagetest.Run(t, func(t *testing.T) storage.Storage {
		// A file per subtest, not ":memory:": database/sql pools connections
		// and each new connection to ":memory:" is a separate, empty db.
		s, err := sqlite.Open(context.Background(), filepath.Join(t.TempDir(), "flags.db"))
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, s.Close()) })
		return s
	})
}

func TestOpen_ReopenKeepsData(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "flags.db")

	s, err := sqlite.Open(ctx, path)
	require.NoError(t, err)
	f, err := easyflag.New("a", false, 60)
	require.NoError(t, err)
	require.NoError(t, f.Toggle())
	require.NoError(t, s.Create(ctx, f))
	require.NoError(t, s.Close())

	// Schema is idempotent: reopening an existing db must not fail or wipe it.
	s, err = sqlite.Open(ctx, path)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, s.Close()) })

	got, err := s.Get(ctx, "a")
	require.NoError(t, err)
	require.True(t, got.State())
	require.True(t, f.TTL().Equal(got.TTL()), "unix-ns storage is lossless")
}

// The schema is a contract too: rows that violate domain invariants are
// rejected by sqlite itself, whoever writes them.
func TestSchema_RejectsInvalidRows(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "flags.db")
	s, err := sqlite.Open(ctx, path)
	require.NoError(t, err)
	require.NoError(t, s.Close())

	raw, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, raw.Close()) })

	const insert = `INSERT INTO flags (name, state, default_state, ttl_unix_ns, default_ttl_ns) VALUES (?, ?, ?, ?, ?)`
	// Control: a valid row goes in, so the failures below come from the
	// constraints and not from a missing table or bad connection.
	_, err = raw.ExecContext(ctx, insert, "valid", 1, 0, 0, 0)
	require.NoError(t, err)

	tests := []struct {
		name string
		args []any
	}{
		{name: "empty name", args: []any{"", 0, 0, 0, 0}},
		{name: "state not bool", args: []any{"x", 2, 0, 0, 0}},
		{name: "default_state not bool", args: []any{"x", 0, 2, 0, 0}},
		{name: "negative default ttl", args: []any{"x", 0, 0, 0, -1}},
		{name: "wrong type (STRICT)", args: []any{"x", "yes", 0, 0, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := raw.ExecContext(ctx, insert, tt.args...)
			require.Error(t, err)
		})
	}
}
