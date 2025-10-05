// master/internal/grpc/auth_interceptor.go
package grpc

import (
	"context"
	"errors"
	"log"

	"github.com/Ayush-Vish/CloudSync/master/internal/auth"
	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// AuthInterceptor is a server interceptor for authentication and authorization.
func AuthInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	// These are "public" methods that don't require authentication.
	if info.FullMethod == "/cloudsync.CloudSync/RegisterAgent" || info.FullMethod == "/cloudsync.CloudSync/RefreshToken" {
		return handler(ctx, req)
	}

	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Errorf(codes.Unauthenticated, "metadata is not provided")
	}

	values := md["authorization"]
	if len(values) == 0 {
		return nil, status.Errorf(codes.Unauthenticated, "authorization token is not provided")
	}

	token := values[0]
	agentID, err := auth.ValidateJWT(token)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, status.Error(codes.Unauthenticated, "token has expired")
		}
		// For all other errors, return a generic invalid token message.
		return nil, status.Errorf(codes.Unauthenticated, "invalid token")
	}

	// Add agentID to the context for use in RPC handlers
	ctx = context.WithValue(ctx, "agent_id", agentID)
	log.Printf("Authenticated request from agent: %s", agentID)

	return handler(ctx, req)
}
