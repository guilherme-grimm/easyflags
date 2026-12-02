package easyflag_test

import (
	"easyflags/internal/domain"
	"easyflags/internal/easyflag"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFlag_New(t *testing.T) {
	tests := []struct {
		name      string
		flagName  string
		flagValue bool
		TTL       int
		wantErr   error
	}{
		{
			name:      "create without ttl",
			flagName:  "test-a",
			flagValue: false,
			TTL:       0,
			wantErr:   nil,
		},
		{
			name:      "create with ttl",
			flagName:  "test-ttl",
			flagValue: false,
			TTL:       60,
			wantErr:   nil,
		},
		{
			name:      "create with ttl negative ttl",
			flagName:  "test-ttl",
			flagValue: false,
			TTL:       -1,
			wantErr:   domain.ErrFlagNegativeTTL,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := easyflag.New(tt.flagName, tt.flagValue, tt.TTL)
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

// fakeClock returns a Clock frozen at a fixed instant plus a func to move it.
// Each subtest builds its own, so parallel subtests never share time.
func fakeClock() (easyflag.Clock, func(time.Duration)) {
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	advance := func(d time.Duration) { now = now.Add(d) }
	return clock, advance
}

func TestFlag_Toggle(t *testing.T) {
	tests := []struct {
		name         string
		defaultState bool
		ttl          int
		advance      time.Duration
		wantErr      error
		want         bool
	}{
		{name: "no ttl flips", defaultState: false, ttl: 0, advance: 0, want: true},
		{name: "no ttl ignores time", defaultState: false, ttl: 0, advance: 24 * time.Hour, want: true},
		{name: "alive ttl flips", defaultState: false, ttl: 60, advance: 30 * time.Second, want: true},
		{name: "alive at exact deadline", defaultState: false, ttl: 60, advance: 60 * time.Second, want: true},
		{name: "expired is rejected, returns default", defaultState: false, ttl: 60, advance: 61 * time.Second, wantErr: domain.ErrFlagExpired, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			clock, advance := fakeClock()
			f, err := easyflag.NewWithClock("flag", tt.defaultState, tt.ttl, clock)
			require.NoError(t, err)

			advance(tt.advance)

			require.ErrorIs(t, f.Toggle(), tt.wantErr)
			v, err := f.Get()
			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.want, v)
		})
	}
}

func TestFlag_Get_ExpiryKeepsState(t *testing.T) {
	clock, advance := fakeClock()
	f, err := easyflag.NewWithClock("flag", false, 60, clock)
	require.NoError(t, err)
	require.NoError(t, f.Toggle())

	advance(61 * time.Second)

	v, err := f.Get()
	require.ErrorIs(t, err, domain.ErrFlagExpired)
	require.False(t, v, "expired flag reads as default")
	require.True(t, f.State(), "expiry must not mutate stored state")
	require.True(t, f.Expired())
}

func TestFlag_Renew(t *testing.T) {
	tests := []struct {
		name        string
		ttl         int
		advance     time.Duration // before Renew
		wantErr     error
		wantExpired bool // checked 59s after Renew
	}{
		{name: "no ttl", ttl: 0, wantErr: domain.ErrFlagNoTTL},
		{name: "alive pushes deadline", ttl: 60, advance: 50 * time.Second},
		{name: "expired is revived", ttl: 60, advance: 120 * time.Second},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			clock, advance := fakeClock()
			f, err := easyflag.NewWithClock("flag", false, tt.ttl, clock)
			require.NoError(t, err)
			require.NoError(t, f.Toggle())

			advance(tt.advance)
			require.ErrorIs(t, f.Renew(), tt.wantErr)
			if tt.wantErr != nil {
				return
			}

			// Without the renew, every case here would be past the original 60s deadline.
			advance(59 * time.Second)
			require.False(t, f.Expired())
			v, err := f.Get()
			require.NoError(t, err)
			require.True(t, v, "renew keeps the toggled state")
		})
	}
}

func TestRestore(t *testing.T) {
	t.Run("round trip keeps every field", func(t *testing.T) {
		// Restore uses the real clock, so build the source on the real clock too.
		f, err := easyflag.NewWithClock("flag", false, 60, time.Now)
		require.NoError(t, err)
		require.NoError(t, f.Toggle())

		r, err := easyflag.Restore(f.Name(), f.State(), f.DefaultState(), f.TTL(), f.DefaultTTL())
		require.NoError(t, err)
		require.Equal(t, f.Name(), r.Name())
		require.Equal(t, f.State(), r.State())
		require.Equal(t, f.DefaultState(), r.DefaultState())
		require.Equal(t, f.DefaultTTL(), r.DefaultTTL())
		require.True(t, f.TTL().Equal(r.TTL()))
		require.False(t, r.Expired())
	})

	t.Run("past deadline stays expired", func(t *testing.T) {
		r, err := easyflag.Restore("flag", true, false, time.Now().Add(-time.Minute), time.Minute)
		require.NoError(t, err)
		require.True(t, r.Expired())
		v, err := r.Get()
		require.ErrorIs(t, err, domain.ErrFlagExpired)
		require.False(t, v)
		require.True(t, r.State())
	})

	t.Run("no ttl normalizes deadline", func(t *testing.T) {
		r, err := easyflag.Restore("flag", true, false, time.Now().Add(-time.Minute), 0)
		require.NoError(t, err)
		require.False(t, r.Expired())
		require.True(t, r.TTL().Equal(time.Unix(0, 0)))
	})

	t.Run("rejects invalid rows", func(t *testing.T) {
		_, err := easyflag.Restore("", false, false, time.Time{}, 0)
		require.ErrorIs(t, err, domain.ErrFlagEmptyName)
		_, err = easyflag.Restore("flag", false, false, time.Time{}, -time.Second)
		require.ErrorIs(t, err, domain.ErrFlagNegativeTTL)
	})
}
