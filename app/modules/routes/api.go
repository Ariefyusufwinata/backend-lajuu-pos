package routes

import (
	"backend-lajuu-pos/app/modules/config"
	"backend-lajuu-pos/app/modules/core/domains/auth"
	"backend-lajuu-pos/app/modules/core/domains/user"

	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"code": 200,
			"data": gin.H{
				"status":  "OK",
				"version": config.AppVersion,
			},
		})
	})

	api := r.Group("/api")
	{
		api.GET("/health", auth.HealthCheck)
		api.GET("/users", user.GetUsers)
	}

}
