package main

import (
	"github.com/aruncs31s/Kannur-Solar-Battery-Monitoring-System-Microcontroller-Simulator/initializers"
	"github.com/aruncs31s/Kannur-Solar-Battery-Monitoring-System-Microcontroller-Simulator/model"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func init() {
	// Initialization code here
	initializers.InitDB()
}

func main() {
	router := gin.Default()
	// Add CORS middleware
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	router.Use(cors.New(config))

	router.GET("/data", func(c *gin.Context) {
		var data model.BatteryVoltage
		data.BatteryVoltage = 13.4 // Example value
		data.LedRelayState = true
		c.JSON(200, gin.H{
			"data": data,
		})
	})
	router.Run(":8080") // listen and serve on 0.0.0.0:8080
}
