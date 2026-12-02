package easyflag

import (
	"easyflags/internal/domain"
	"time"
)

type Clock func() time.Time

type Flag struct {
	name         string
	state        bool
	hasTTL       bool
	ttl          time.Time // lazyly check
	now          Clock
	defaultState bool
	defaultTTL   time.Duration
}

func (f *Flag) Name() string {
	return f.name
}
func (f *Flag) State() bool {
	return f.state
}
func (f *Flag) TTL() time.Time {
	return f.ttl
}
func (f *Flag) DefaultState() bool {
	return f.defaultState
}
func (f *Flag) DefaultTTL() time.Duration {
	return f.defaultTTL
}

func (f *Flag) Expired() bool {
	return !f.isAlive()
}

// Set TTL to 0 to create a flag with no TTL
func New(flagName string, defaultState bool, ttl int) (*Flag, error) {
	return NewWithClock(flagName, defaultState, ttl, time.Now)
}

func NewWithClock(name string, defaultState bool, ttl int, now Clock) (*Flag, error) {
	if name == "" {
		return nil, domain.ErrFlagEmptyName
	}
	hasTTL := false
	value := time.Unix(0, 0).UTC()

	if ttl < 0 {
		return nil, domain.ErrFlagNegativeTTL
	}

	if ttl >= 1 {
		hasTTL = true
		value = now().Add(time.Second * time.Duration(ttl)).UTC()
	}

	return &Flag{
		name:         name,
		state:        defaultState,
		hasTTL:       hasTTL,
		ttl:          value,
		defaultState: defaultState,
		defaultTTL:   time.Second * time.Duration(ttl),
		now:          now,
	}, nil
}

func (f *Flag) Get() (bool, error) {
	if !f.isAlive() {
		return f.defaultState, domain.ErrFlagExpired
	}

	return f.state, nil
}

func (f *Flag) Renew() error {
	if !f.hasTTL {
		return domain.ErrFlagNoTTL
	}

	f.ttl = f.now().Add(f.defaultTTL)

	return nil
}

func (f *Flag) Toggle() error {
	if !f.isAlive() {
		return domain.ErrFlagExpired
	}

	f.state = !f.state
	return nil
}

func (f *Flag) isAlive() bool {
	if !f.hasTTL {
		return true // always enabled
	}

	return !f.now().After(f.ttl)
}

// restores from database trusting what it has
func Restore(name string, state, defaultState bool, ttl time.Time, defaultTTL time.Duration) (*Flag, error) {
	if name == "" {
		return nil, domain.ErrFlagEmptyName
	}
	if defaultTTL < 0 {
		return nil, domain.ErrFlagNegativeTTL
	}

	hasTTL := defaultTTL > 0
	if !hasTTL {
		ttl = time.Unix(0, 0).UTC() // same normalization as New
	}

	return &Flag{
		name:         name,
		state:        state,
		hasTTL:       hasTTL,
		ttl:          ttl.UTC(),
		defaultState: defaultState,
		defaultTTL:   defaultTTL,
		now:          time.Now,
	}, nil
}
