// Package storagetest is the contract suite every Storage connector runs.
// A connector passes when Run passes against a fresh, empty store.
package storagetest

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"easyflags/internal/domain"
	"easyflags/internal/easyflag"
	"easyflags/internal/storage"
)

// ttlPrecision tolerates backends that store timestamps at coarser
// resolution than time.Time (postgres: microseconds).
const ttlPrecision = time.Millisecond

// Run executes the contract against stores built by newStore. newStore must
// return an empty store isolated from other subtests.
func Run(t *testing.T, newStore func(t *testing.T) storage.Storage) {
	t.Helper()
	ctx := context.Background()

	t.Run("create then get round-trips every field", func(t *testing.T) {
		s := newStore(t)
		f := mustNew(t, "a", false, 60)
		require.NoError(t, f.Toggle())

		require.NoError(t, s.Create(ctx, f))
		got, err := s.Get(ctx, "a")
		require.NoError(t, err)
		requireSameFlag(t, f, got)
	})

	t.Run("create without ttl", func(t *testing.T) {
		s := newStore(t)
		f := mustNew(t, "a", true, 0)

		require.NoError(t, s.Create(ctx, f))
		got, err := s.Get(ctx, "a")
		require.NoError(t, err)
		requireSameFlag(t, f, got)
		require.False(t, got.Expired())
	})

	t.Run("create duplicate", func(t *testing.T) {
		s := newStore(t)
		require.NoError(t, s.Create(ctx, mustNew(t, "a", false, 0)))
		require.ErrorIs(t, s.Create(ctx, mustNew(t, "a", true, 0)), domain.ErrFlagExists)
	})

	t.Run("get missing", func(t *testing.T) {
		_, err := newStore(t).Get(ctx, "nope")
		require.ErrorIs(t, err, domain.ErrFlagNotFound)
	})

	t.Run("expired flag stays expired and keeps state", func(t *testing.T) {
		s := newStore(t)
		f, err := easyflag.Restore("a", true, false, time.Now().Add(-time.Minute), time.Minute)
		require.NoError(t, err)

		require.NoError(t, s.Create(ctx, f))
		got, err := s.Get(ctx, "a")
		require.NoError(t, err)
		require.True(t, got.Expired())
		require.True(t, got.State())
	})

	t.Run("returned flags don't alias storage", func(t *testing.T) {
		s := newStore(t)
		require.NoError(t, s.Create(ctx, mustNew(t, "a", false, 0)))

		got, err := s.Get(ctx, "a")
		require.NoError(t, err)
		require.NoError(t, got.Toggle()) // no Update

		again, err := s.Get(ctx, "a")
		require.NoError(t, err)
		require.False(t, again.State())
	})

	t.Run("update persists changes", func(t *testing.T) {
		s := newStore(t)
		require.NoError(t, s.Create(ctx, mustNew(t, "a", false, 60)))

		got, err := s.Get(ctx, "a")
		require.NoError(t, err)
		require.NoError(t, got.Toggle())
		require.NoError(t, s.Update(ctx, got))

		again, err := s.Get(ctx, "a")
		require.NoError(t, err)
		requireSameFlag(t, got, again)
	})

	t.Run("update missing", func(t *testing.T) {
		require.ErrorIs(t, newStore(t).Update(ctx, mustNew(t, "nope", false, 0)), domain.ErrFlagNotFound)
	})

	t.Run("delete removes", func(t *testing.T) {
		s := newStore(t)
		require.NoError(t, s.Create(ctx, mustNew(t, "a", false, 0)))
		require.NoError(t, s.Delete(ctx, "a"))

		_, err := s.Get(ctx, "a")
		require.ErrorIs(t, err, domain.ErrFlagNotFound)
	})

	t.Run("delete missing", func(t *testing.T) {
		require.ErrorIs(t, newStore(t).Delete(ctx, "nope"), domain.ErrFlagNotFound)
	})

	t.Run("list empty", func(t *testing.T) {
		got, err := newStore(t).List(ctx)
		require.NoError(t, err)
		require.Empty(t, got)
	})

	t.Run("list sorted by name", func(t *testing.T) {
		s := newStore(t)
		for _, name := range []string{"c", "a", "b"} {
			require.NoError(t, s.Create(ctx, mustNew(t, name, false, 0)))
		}

		got, err := s.List(ctx)
		require.NoError(t, err)
		names := make([]string, 0, len(got))
		for _, f := range got {
			names = append(names, f.Name())
		}
		require.Equal(t, []string{"a", "b", "c"}, names)
	})

	t.Run("cancelled context", func(t *testing.T) {
		s := newStore(t)
		cctx, cancel := context.WithCancel(ctx)
		cancel()

		require.ErrorIs(t, s.Create(cctx, mustNew(t, "a", false, 0)), context.Canceled)
		_, err := s.Get(cctx, "a")
		require.ErrorIs(t, err, context.Canceled)
		require.ErrorIs(t, s.Update(cctx, mustNew(t, "a", false, 0)), context.Canceled)
		require.ErrorIs(t, s.Delete(cctx, "a"), context.Canceled)
		_, err = s.List(cctx)
		require.ErrorIs(t, err, context.Canceled)
	})
}

func mustNew(t *testing.T, name string, defaultState bool, ttl int) *easyflag.Flag {
	t.Helper()
	f, err := easyflag.New(name, defaultState, ttl)
	require.NoError(t, err)
	return f
}

func requireSameFlag(t *testing.T, want, got *easyflag.Flag) {
	t.Helper()
	require.Equal(t, want.Name(), got.Name())
	require.Equal(t, want.State(), got.State())
	require.Equal(t, want.DefaultState(), got.DefaultState())
	require.Equal(t, want.DefaultTTL(), got.DefaultTTL())
	require.WithinDuration(t, want.TTL(), got.TTL(), ttlPrecision)
}
