package service

import (
	"context"
	"net"

	"github.com/go-kratos/kratos/v3/transport"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/grpc/peer"

	"grindstone/internal/biz"
)

type clientIPKey struct{}

// WithClientIP records the client IP the transport layer resolved for the request.
func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, clientIPKey{}, ip)
}

// ClientIP returns the IP recorded by WithClientIP, or the connected peer's IP.
func ClientIP(ctx context.Context) string {
	if ip, ok := ctx.Value(clientIPKey{}).(string); ok {
		return ip
	}
	return RemoteIP(ctx)
}

// RemoteIP returns the IP of the connected peer, ignoring forwarding headers.
func RemoteIP(ctx context.Context) string {
	var addr string
	if r, ok := khttp.RequestFromServerContext(ctx); ok {
		addr = r.RemoteAddr
	} else if p, ok := peer.FromContext(ctx); ok && p.Addr != nil {
		addr = p.Addr.String()
	}
	ip, _, _ := net.SplitHostPort(addr)
	return ip
}

// requestedLanguage returns the language that the caller prefers.
func requestedLanguage(ctx context.Context) biz.Language {
	tr, ok := transport.FromServerContext(ctx)
	if !ok {
		return biz.DefaultLanguage
	}
	return biz.PreferredLanguage(tr.RequestHeader().Get("Accept-Language"))
}

type identityKey struct{}

func WithIdentity(ctx context.Context, id biz.Identity) context.Context {
	return context.WithValue(ctx, identityKey{}, id)
}
func Current(ctx context.Context) biz.Identity {
	return ctx.Value(identityKey{}).(biz.Identity)
}

// currentActor returns the caller as the use cases of workspaces know them.
func currentActor(ctx context.Context) biz.Actor {
	caller := Current(ctx)
	return biz.Actor{UserID: caller.Profile.ID, Identity: caller.Active}
}
