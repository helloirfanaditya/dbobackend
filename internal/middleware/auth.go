package middleware

import (
	"context"
	"strings"

	authDTO "dbobackend/internal/dto/auth"

	"github.com/gin-gonic/gin"
	"github.com/helloirfanaditya/go-response"
)

// Authenticator is the only thing this middleware needs from the auth service.
type Authenticator interface {
	Authenticate(ctx context.Context, accessToken string) (authDTO.AuthContext, error)
}

var errUnauthorized = response.NewError(401, "AUTH_UNAUTHORIZED", "authentication is required")

func RequireAuth(auth Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		accessToken, ok := bearerToken(c.GetHeader("Authorization"))
		if !ok {
			response.Error(c, errUnauthorized)
			c.Abort()
			return
		}

		authCtx, err := auth.Authenticate(c.Request.Context(), accessToken)
		if err != nil {
			response.Error(c, err)
			c.Abort()
			return
		}

		SetAuth(c, authCtx)
		c.Next()
	}
}

func bearerToken(header string) (string, bool) {
	scheme, token, ok := strings.Cut(strings.TrimSpace(header), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
		return "", false
	}
	return strings.TrimSpace(token), true
}
