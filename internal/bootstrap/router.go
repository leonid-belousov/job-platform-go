package bootstrap

import (
	"job_platform_back/internal/config"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Register(router *gin.Engine, cfg config.Config) error {
	router.Use(
		gin.Logger(),
		gin.Recovery(),
	)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	deps, err := BuildDependencies(cfg.ConnectionString)
	if err != nil {
		return err
	}

	jwtBundle, err := NewJWT(cfg, deps.AuthService)
	if err != nil {
		return err
	}

	if err := jwtBundle.Middleware.MiddlewareInit(); err != nil {
		return err
	}

	handlers := BuildHandlers(deps, jwtBundle)

	RegisterRoutes(router, jwtBundle, handlers)

	return nil
}
