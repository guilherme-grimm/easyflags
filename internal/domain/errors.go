package domain

import "errors"

var (
	ErrFlagNegativeTTL = errors.New("ttl must be greater than 0")
	ErrFlagExpired     = errors.New("flag expired")
	ErrFlagNoTTL       = errors.New("no ttl")
	ErrFlagEmptyName   = errors.New("empty flag name")
	ErrFlagNotFound    = errors.New("flag not found")
	ErrFlagExists      = errors.New("flag already exists")
)
