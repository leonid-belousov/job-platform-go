package main

import (
	_ "job_platform_back/docs"
	"job_platform_back/internal/app"
	"log"
)

//	@title			Job Platform API
//	@version		1.0
//	@description	API платформы по подбору персонала
//	@termsOfService	https://example.com/terms

//	@contact.name	API Support
//	@contact.email	support@example.com

//	@license.name	Proprietary

//	@host		localhost:8080
//	@BasePath	/api/v1

// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Введите JWT токен в формате: Bearer {token}
func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}

}
