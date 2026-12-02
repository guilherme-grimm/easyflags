// Package memory is an in-process Storage. It keeps Records, not *Flag
// pointers, so it behaves like a real database: callers get fresh copies
// and must Update to persist changes.
package memory

import (
	"context"
	"sort"
	"sync"

	"easyflags/internal/domain"
	"easyflags/internal/easyflag"
	"easyflags/internal/storage"
)

var _ storage.Storage = (*Store)(nil)

type Store struct {
	mu    sync.RWMutex
	flags map[string]storage.Record
}

func New() *Store {
	return &Store{flags: make(map[string]storage.Record)}
}

func (s *Store) Create(ctx context.Context, f *easyflag.Flag) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.flags[f.Name()]; ok {
		return domain.ErrFlagExists
	}
	s.flags[f.Name()] = storage.FromFlag(f)
	return nil
}

func (s *Store) Get(ctx context.Context, name string) (*easyflag.Flag, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	rec, ok := s.flags[name]
	s.mu.RUnlock()

	if !ok {
		return nil, domain.ErrFlagNotFound
	}
	return rec.Flag()
}

func (s *Store) Update(ctx context.Context, f *easyflag.Flag) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.flags[f.Name()]; !ok {
		return domain.ErrFlagNotFound
	}
	s.flags[f.Name()] = storage.FromFlag(f)
	return nil
}

func (s *Store) Delete(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.flags[name]; !ok {
		return domain.ErrFlagNotFound
	}
	delete(s.flags, name)
	return nil
}

func (s *Store) List(ctx context.Context) ([]*easyflag.Flag, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	recs := make([]storage.Record, 0, len(s.flags))
	for _, rec := range s.flags {
		recs = append(recs, rec)
	}
	s.mu.RUnlock()

	sort.Slice(recs, func(i, j int) bool { return recs[i].Name < recs[j].Name })

	out := make([]*easyflag.Flag, 0, len(recs))
	for _, rec := range recs {
		f, err := rec.Flag()
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}
