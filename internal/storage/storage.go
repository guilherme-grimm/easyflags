// Package storage defines the persistence port for flags. Each connector
// (memory, sqlite, postgres, redis) implements Storage and runs the shared
// contract suite in storagetest.
package storage

import (
	"context"
	"time"

	"easyflags/internal/easyflag"
)

// Storage persists flags by name. Implementations must:
//   - return domain.ErrFlagExists from Create on a duplicate name,
//   - return domain.ErrFlagNotFound from Get, Update and Delete on a missing name,
//   - hand out flags that don't alias stored state (mutations need Update),
//   - return List sorted by name,
//   - honor ctx cancellation.
type Storage interface {
	Create(ctx context.Context, f *easyflag.Flag) error
	Get(ctx context.Context, name string) (*easyflag.Flag, error)
	Update(ctx context.Context, f *easyflag.Flag) error
	Delete(ctx context.Context, name string) error
	List(ctx context.Context) ([]*easyflag.Flag, error)
}

// Record is the flat, persistable shape of a flag. Connectors map it to
// rows/hashes and rebuild flags via Record.Flag, which goes through
// easyflag.Restore so stored data is validated like a fresh flag.
type Record struct {
	Name         string
	State        bool
	DefaultState bool
	TTL          time.Time     // absolute deadline; epoch when DefaultTTL is 0
	DefaultTTL   time.Duration // 0 means no TTL
}

// FromFlag flattens a flag into a Record.
func FromFlag(f *easyflag.Flag) Record {
	return Record{
		Name:         f.Name(),
		State:        f.State(),
		DefaultState: f.DefaultState(),
		TTL:          f.TTL(),
		DefaultTTL:   f.DefaultTTL(),
	}
}

// Flag rebuilds the domain flag from a Record.
func (r Record) Flag() (*easyflag.Flag, error) {
	return easyflag.Restore(r.Name, r.State, r.DefaultState, r.TTL, r.DefaultTTL)
}
