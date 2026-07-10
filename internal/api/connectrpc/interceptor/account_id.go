package interceptor

import (
	"context"
	"errors"

	"connectrpc.com/connect"
)

type accountIDKey struct{}

const accountIDHeader = "Account-Id"

func AccountID() connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			id := req.Header().Get(accountIDHeader)
			if id == "" {
				return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("account id header required"))
			}
			return next(context.WithValue(ctx, accountIDKey{}, id), req)
		}
	}
}

func AccountIDFromContext(ctx context.Context) (string, error) {
	id, ok := ctx.Value(accountIDKey{}).(string)
	if !ok || id == "" {
		return "", errors.New("account id missing in context")
	}
	return id, nil
}
