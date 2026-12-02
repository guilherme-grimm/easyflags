package domain

import "errors"

var (
	ErrFlagNegativeTTL = errors.New("ttl must be greater than 0")
	ErrFlagExpired     = errors.New("flag expired")
)
