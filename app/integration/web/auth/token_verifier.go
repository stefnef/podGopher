package auth

import (
	"context"
)

type ValidateTokenFunc func(ctx context.Context, token string) (interface{}, error)
