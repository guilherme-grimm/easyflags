package easyflag

import (
	"easyflags/internal/domain"
	"fmt"
	"os"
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

func (f *Flag) Expired() bool {
	return f.isAlive()
}

// Set TTL to 0 to create a flag with no TTL
func New(flagName string, defaultState bool, ttl int) (*Flag, error) {
	return NewWithClock(flagName, defaultState, ttl, time.Now)
}

func NewWithClock(flagName string, defaultState bool, ttl int, now Clock) (*Flag, error) {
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
		name:         flagName,
		state:        defaultState,
		hasTTL:       hasTTL,
		ttl:          value,
		defaultState: defaultState,
		defaultTTL:   time.Second * time.Duration(ttl),
	}, nil
}

func (f *Flag) Get() (bool, error) {
	if !f.isAlive() {
		fmt.Fprintln(os.Stdout, "flag expired")
		return f.defaultState, domain.ErrFlagExpired
	}

	return f.state, nil
}

func (f *Flag) Renew() {
	if !f.hasTTL {
		fmt.Fprintln(os.Stdout, "no ttl to renew")
		return
	}

	f.ttl = f.now().Add(f.defaultTTL)

}

func (f *Flag) Toggle() error {
	if !f.isAlive() {
		fmt.Fprintln(os.Stdout, "flag expired")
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
