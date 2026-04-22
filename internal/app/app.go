package app

import (
	"job_platform_back/internal/bootstrap"
	"job_platform_back/internal/config"

	"github.com/gin-gonic/gin"
)

func Run() error {
	cfg := config.MustLoadConfig()

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	if err := bootstrap.Register(router, *cfg); err != nil {
		return err
	}

	return router.Run(cfg.HTTPServer.Address)
}
