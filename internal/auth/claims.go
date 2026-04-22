package auth

import (
	"fmt"

	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
)

func MustGetIdentity(c *gin.Context) Identity {
	claims := jwt.ExtractClaims(c)

	userID, _ := toInt64(claims["user_id"])
	email := claims["email"].(string)
	role := claims["role"].(string)

	return Identity{
		UserID: userID,
		Email:  email,
		Role:   role,
	}
}

func toInt64(v interface{}) (int64, bool) {
	switch t := v.(type) {
	case float64:
		return int64(t), true
	case int64:
		return t, true
	case int:
		return int64(t), true
	case string:
		var x int64
		_, err := fmt.Sscan(t, &x)
		return x, err == nil
	default:
		return 0, false
	}
}
