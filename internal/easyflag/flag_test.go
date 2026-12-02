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
			require.Equal(t, tt.wantErr, err)
		})
	}
}

// similarly to create, we should just test the toggle and see if it fails, in case of a expired ttl, we return to default
func TestFlag_Toggle(t *testing.T) {
	tests := []struct {
		name      string
		flagName  string
		flagValue bool
		TTL       int
		wantErr   error
		wantSkip  bool
	}{
		{
			name:      "toggle without ttl",
			flagName:  "test-a",
			flagValue: false,
			TTL:       0,
			wantErr:   nil,
			wantSkip:  false,
		},
		{
			name:      "toggle with valid ttl",
			flagName:  "test-ttl",
			flagValue: false,
			TTL:       60,
			wantErr:   nil,
			wantSkip:  false,
		},
		{
			name:      "toggle with invalid ttl",
			flagName:  "test-ttl",
			flagValue: false,
			TTL:       1,
			wantErr:   domain.ErrFlagExpired,
			wantSkip:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f, err := easyflag.New(tt.flagName, tt.flagValue, tt.TTL)
			if tt.wantSkip {
				time.Sleep(time.Duration(tt.TTL+1) * time.Second)
			}
			err = f.Toggle()
			require.Equal(t, tt.wantErr, err)
			v, _ := f.Get()
			require.Equal(t, !tt.flagValue, v)

		})
	}
}

func TestFlag_Renew(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		flagName     string
		defaultState bool
		ttl          int
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := easyflag.New(tt.flagName, tt.defaultState, tt.ttl)
			if err != nil {
				t.Fatalf("could not construct receiver type: %v", err)
			}
			f.Renew()
		})
	}
}
