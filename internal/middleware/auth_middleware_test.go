package middleware_test

import (
	"crypto/rand"
	"crypto/rsa"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/tonysanchez64/diagram2iac/internal/middleware"
)

func generateTestRSAKey(t *testing.T) (*rsa.PrivateKey, *rsa.PublicKey) {
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	assert.NoError(t, err)
	return privKey, &privKey.PublicKey
}

func createTestToken(t *testing.T, privKey *rsa.PrivateKey, sub, issuer, audience string, ttl time.Duration) string {
	now := time.Now().UTC()
	claims := jwt.MapClaims{
		"sub": sub,
		"iss": issuer,
		"aud": audience,
		"iat": now.Unix(),
		"exp": now.Add(ttl).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tokenString, err := token.SignedString(privKey)
	assert.NoError(t, err)
	return tokenString
}

func TestAuthMiddleware_RequireAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	privKey, pubKey := generateTestRSAKey(t)

	issuer := "https://diagram2iac.zitadel.cloud"
	audience := "diagram2iac-api"

	customKeyfunc := func(token *jwt.Token) (interface{}, error) {
		return pubKey, nil
	}

	authMw := middleware.NewAuthMiddlewareWithKeyfunc(customKeyfunc, issuer, audience, logger)

	setupRouter := func() *gin.Engine {
		r := gin.New()
		r.Use(authMw.RequireAuth())
		r.GET("/test-protected", func(c *gin.Context) {
			userID, err := middleware.GetUserIDFromContext(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"user_id": userID})
		})
		return r
	}

	t.Run("Missing Authorization Header", func(t *testing.T) {
		r := setupRouter()
		req, _ := http.NewRequest(http.MethodGet, "/test-protected", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Contains(t, rec.Body.String(), "missing authorization header")
	})

	t.Run("Malformed Authorization Header", func(t *testing.T) {
		r := setupRouter()
		req, _ := http.NewRequest(http.MethodGet, "/test-protected", nil)
		req.Header.Set("Authorization", "Basic user:pass")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Contains(t, rec.Body.String(), "invalid authorization header format")
	})

	t.Run("Expired Token", func(t *testing.T) {
		r := setupRouter()
		token := createTestToken(t, privKey, "user-123", issuer, audience, -1*time.Minute)
		req, _ := http.NewRequest(http.MethodGet, "/test-protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Contains(t, rec.Body.String(), "invalid or expired token")
	})

	t.Run("Invalid Issuer", func(t *testing.T) {
		r := setupRouter()
		token := createTestToken(t, privKey, "user-123", "https://malicious-issuer.com", audience, 10*time.Minute)
		req, _ := http.NewRequest(http.MethodGet, "/test-protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("Invalid Audience", func(t *testing.T) {
		r := setupRouter()
		token := createTestToken(t, privKey, "user-123", issuer, "wrong-audience", 10*time.Minute)
		req, _ := http.NewRequest(http.MethodGet, "/test-protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("Valid Token - Authenticated and UserID Injected", func(t *testing.T) {
		r := setupRouter()
		expectedSub := "zitadel-user-uuid-98765"
		token := createTestToken(t, privKey, expectedSub, issuer, audience, 10*time.Minute)
		req, _ := http.NewRequest(http.MethodGet, "/test-protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), expectedSub)
	})
}
