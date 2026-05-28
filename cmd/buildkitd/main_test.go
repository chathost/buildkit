package main

import (
	"context"
	"testing"

	"github.com/moby/buildkit/cmd/buildkitd/config"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type fakeStream struct {
	ctx context.Context
	grpc.ServerStream
}

func (f *fakeStream) Context() context.Context { return f.ctx }

func TestNewAuthInterceptors(t *testing.T) {
	t.Run("disabled", func(t *testing.T) {
		unary, _, err := newAuthInterceptors(config.AuthConfig{})
		require.NoError(t, err)

		called := false
		handler := func(ctx context.Context, req any) (any, error) {
			called = true
			return "ok", nil
		}
		resp, err := unary(context.Background(), nil, nil, handler)
		require.NoError(t, err)
		require.Equal(t, "ok", resp)
		require.True(t, called)
	})

	t.Run("missing header", func(t *testing.T) {
		_, _, err := newAuthInterceptors(config.AuthConfig{Token: "s"})
		require.Error(t, err)
	})

	t.Run("missing token", func(t *testing.T) {
		_, _, err := newAuthInterceptors(config.AuthConfig{Header: "h"})
		require.Error(t, err)
	})

	cfg := config.AuthConfig{Header: "x-auth-token", Token: "mysecret"}

	t.Run("valid token unary", func(t *testing.T) {
		unary, _, err := newAuthInterceptors(cfg)
		require.NoError(t, err)

		ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-auth-token", "mysecret"))
		called := false
		handler := func(ctx context.Context, req any) (any, error) {
			called = true
			return "ok", nil
		}
		resp, err := unary(ctx, nil, nil, handler)
		require.NoError(t, err)
		require.Equal(t, "ok", resp)
		require.True(t, called)
	})

	t.Run("wrong token unary", func(t *testing.T) {
		unary, _, err := newAuthInterceptors(cfg)
		require.NoError(t, err)

		ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-auth-token", "wrong"))
		_, err = unary(ctx, nil, nil, func(ctx context.Context, req any) (any, error) {
			t.Fatal("handler should not be called")
			return nil, nil
		})
		require.Error(t, err)
		require.Equal(t, codes.Unauthenticated, status.Code(err))
	})

	t.Run("missing metadata unary", func(t *testing.T) {
		unary, _, err := newAuthInterceptors(cfg)
		require.NoError(t, err)

		_, err = unary(context.Background(), nil, nil, func(ctx context.Context, req any) (any, error) {
			t.Fatal("handler should not be called")
			return nil, nil
		})
		require.Error(t, err)
		require.Equal(t, codes.Unauthenticated, status.Code(err))
	})

	t.Run("valid token stream", func(t *testing.T) {
		_, stream, err := newAuthInterceptors(cfg)
		require.NoError(t, err)

		ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-auth-token", "mysecret"))
		called := false
		err = stream(nil, &fakeStream{ctx: ctx}, nil, func(srv any, ss grpc.ServerStream) error {
			called = true
			return nil
		})
		require.NoError(t, err)
		require.True(t, called)
	})

	t.Run("wrong token stream", func(t *testing.T) {
		_, stream, err := newAuthInterceptors(cfg)
		require.NoError(t, err)

		ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-auth-token", "wrong"))
		err = stream(nil, &fakeStream{ctx: ctx}, nil, func(srv any, ss grpc.ServerStream) error {
			t.Fatal("handler should not be called")
			return nil
		})
		require.Error(t, err)
		require.Equal(t, codes.Unauthenticated, status.Code(err))
	})
}
