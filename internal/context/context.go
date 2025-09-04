package context

import (
	"context"

	"github.com/beng888/go-home/internal/types"
)

func User(ctx context.Context) types.User {
	if value, ok := ctx.Value(types.UserContextKey).(types.User); ok {
		return value
	}
	return types.User{}
}
