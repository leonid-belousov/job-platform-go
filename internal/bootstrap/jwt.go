package bootstrap

import (
	"errors"
	"job_platform_back/internal/config"
	"job_platform_back/internal/domain/entity"
	"job_platform_back/internal/service"
	"time"

	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
	jwtv5 "github.com/golang-jwt/jwt/v5"
)

type JWTBundle struct {
	Middleware *jwt.GinJWTMiddleware
}

func NewJWT(cfg config.Config, authService *service.AuthService) (*JWTBundle, error) {
	timeout := time.Duration(cfg.JWT.TimeoutSec) * time.Second
	maxRefresh := time.Duration(cfg.JWT.MaxRefresh) * time.Second

	authMiddleware, err := jwt.New(&jwt.GinJWTMiddleware{
		Realm:       cfg.JWT.Realm,
		Key:         []byte(cfg.JWT.Key),
		Timeout:     timeout,
		MaxRefresh:  maxRefresh,
		IdentityKey: "identity",

		PayloadFunc: func(data any) jwtv5.MapClaims {
			u, ok := data.(*entity.User)
			if !ok {
				return jwtv5.MapClaims{}
			}

			return jwtv5.MapClaims{
				"user_id": u.ID,
				"email":   u.Email,
				"role":    string(u.Role),
			}
		},

		IdentityHandler: func(c *gin.Context) any {
			claims := jwt.ExtractClaims(c)
			return claims
		},

		Authenticator: func(c *gin.Context) (any, error) {
			type login struct {
				Email    string `json:"email" binding:"required,email"`
				Password string `json:"password" binding:"required"`
			}

			var req login
			if err := c.ShouldBindJSON(&req); err != nil {
				return nil, jwt.ErrMissingLoginValues
			}

			user, err := authService.Authenticate(c.Request.Context(), req.Email, req.Password)
			if err != nil {
				return nil, errors.New("invalid credentials")
			}

			return user, nil
		},

		Authorizer: func(c *gin.Context, data any) bool {
			return true
		},

		Unauthorized: func(c *gin.Context, code int, message string) {
			c.JSON(code, gin.H{
				"data": nil,
				"meta": nil,
				"error": gin.H{
					"code":    "unauthorized",
					"message": message,
				},
			})
		},

		TokenLookup:   "header:Authorization,query:token,cookie:jwt",
		TokenHeadName: "Bearer",
		TimeFunc:      time.Now,
	})
	if err != nil {
		return nil, err
	}

	return &JWTBundle{Middleware: authMiddleware}, nil
}
