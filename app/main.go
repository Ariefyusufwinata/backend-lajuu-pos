package main

import (
	"backend-lajuu-pos/app/modules/config"
	"backend-lajuu-pos/app/modules/routes"

	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadEnv()

	// Setup mode
	if config.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Init DB
	config.ConnectDB()

	// Init router
	r := gin.Default()

	r.SetTrustedProxies(nil)

	// Routes
	routes.SetupRoutes(r)

	url := fmt.Sprintf("localhost:%s", config.AppPort)
	
	log.Println("Server running on:", url)

	r.Run(":" + config.AppPort)
}