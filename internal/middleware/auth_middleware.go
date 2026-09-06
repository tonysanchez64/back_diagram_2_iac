package middleware

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const (
	UserIDContextKey contextKey = "authenticated_user_id"
	GinUserIDKey     string     = "userID"
)

type AuthConfig struct {
	JwksURL          string
	ExpectedIssuer   string
	ExpectedAudience string
}

type JWTKeyfunc func(token *jwt.Token) (interface{}, error)

type AuthMiddleware struct {
	keyfunc          JWTKeyfunc
	expectedIssuer   string
	expectedAudience string
	logger           *slog.Logger
}

// NewAuthMiddleware creates a production AuthMiddleware fetching JWKS from the given URL.
func NewAuthMiddleware(ctx context.Context, cfg AuthConfig, logger *slog.Logger) (*AuthMiddleware, error) {
	if cfg.JwksURL == "" || cfg.ExpectedIssuer == "" || cfg.ExpectedAudience == "" {
		return nil, errors.New("auth middleware configuration contains empty required parameters")
	}

	kf, err := keyfunc.NewDefaultCtx(ctx, []string{cfg.JwksURL})
	if err != nil {
		return nil, fmt.Errorf("failed to create JWKS keyfunc: %w", err)
	}

	return &AuthMiddleware{
		keyfunc:          kf.Keyfunc,
		expectedIssuer:   cfg.ExpectedIssuer,
		expectedAudience: cfg.ExpectedAudience,
		logger:           logger,
	}, nil
}

// NewAuthMiddlewareWithKeyfunc creates an AuthMiddleware with a custom keyfunc (e.g. for testing).
func NewAuthMiddlewareWithKeyfunc(keyfunc JWTKeyfunc, issuer, audience string, logger *slog.Logger) *AuthMiddleware {
	return &AuthMiddleware{
		keyfunc:          keyfunc,
		expectedIssuer:   issuer,
		expectedAudience: audience,
		logger:           logger,
	}
}

// RequireAuth validates the JWT in the Authorization header against the Zitadel JWKS.
func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format, expected 'Bearer <token>'"})
			return
		}

		rawToken := strings.TrimSpace(parts[1])
		if rawToken == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token cannot be empty"})
			return
		}

		token, err := jwt.Parse(rawToken, jwt.Keyfunc(m.keyfunc),
			jwt.WithIssuer(m.expectedIssuer),
			jwt.WithAudience(m.expectedAudience),
			jwt.WithExpirationRequired(),
			jwt.WithValidMethods([]string{
				jwt.SigningMethodRS256.Alg(),
				jwt.SigningMethodRS384.Alg(),
				jwt.SigningMethodRS512.Alg(),
				jwt.SigningMethodES256.Alg(),
				jwt.SigningMethodES384.Alg(),
				jwt.SigningMethodES512.Alg(),
			}),
		)

		if err != nil || !token.Valid {
			m.logger.Warn("JWT validation rejected",
				slog.Any("error", err),
				slog.String("client_ip", c.ClientIP()),
			)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "malformed token claims"})
			return
		}

		sub, err := claims.GetSubject()
		if err != nil || strings.TrimSpace(sub) == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing 'sub' subject claim"})
			return
		}

		// Set UserID in Gin context and request standard Context
		c.Set(GinUserIDKey, sub)
		ctxWithUser := context.WithValue(c.Request.Context(), UserIDContextKey, sub)
		c.Request = c.Request.WithContext(ctxWithUser)

		c.Next()
	}
}

// GetUserIDFromContext extracts the authenticated user ID from context.Context.
func GetUserIDFromContext(ctx context.Context) (string, error) {
	val := ctx.Value(UserIDContextKey)
	if userID, ok := val.(string); ok && strings.TrimSpace(userID) != "" {
		return userID, nil
	}
	return "", errors.New("unauthenticated: user ID not found in context")
}
