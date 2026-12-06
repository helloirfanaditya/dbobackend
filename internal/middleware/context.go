package middleware

import (
	"errors"

	authDTO "dbobackend/internal/dto/auth"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const contextKey = "dbo.auth_context"

var ErrUnauthenticated = errors.New("user is unauthenticated")

func SetAuth(c *gin.Context, value authDTO.AuthContext) {
	c.Set(contextKey, value)
}

func GetAuth(c *gin.Context) (authDTO.AuthContext, bool) {
	value, exists := c.Get(contextKey)
	if !exists {
		return authDTO.AuthContext{}, false
	}
	auth, ok := value.(authDTO.AuthContext)
	return auth, ok
}

// CurrentUser returns the authenticated user or ErrUnauthenticated.
func CurrentUser(c *gin.Context) (authDTO.AuthContext, error) {
	auth, ok := GetAuth(c)
	if !ok || auth.User.ID == uuid.Nil {
		return authDTO.AuthContext{}, ErrUnauthenticated
	}
	return auth, nil
}

func CurrentUserID(c *gin.Context) (uuid.UUID, bool) {
	auth, ok := GetAuth(c)
	return auth.User.ID, ok && auth.User.ID != uuid.Nil
}
