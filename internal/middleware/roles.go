package middleware

import (
	"job_platform_back/internal/auth"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RequireRoles(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}

	return func(c *gin.Context) {
		identity := auth.MustGetIdentity(c)

		if _, ok := allowed[identity.Role]; !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"data": nil,
				"meta": nil,
				"error": gin.H{
					"code":    "forbidden",
					"message": "access denied",
				},
			})
			return
		}

		c.Next()
	}
}
