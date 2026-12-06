package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/helloirfanaditya/go-response"
)

var errForbidden = response.NewError(403, "AUTH_FORBIDDEN", "you do not have permission to access this resource")

func GrantRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authCtx, err := CurrentUser(c)
		if err != nil {
			response.Error(c, err)
			c.Abort()
			return
		}

		if authCtx.User.Role != role {
			response.Error(c, errForbidden)
			c.Abort()
			return
		}

		c.Next()
	}
}
