package main

import (
	"doctor-appointment-backend/config"
	"doctor-appointment-backend/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDatabase()

	r := gin.Default()
	routes.RegisterRoutes(r)

	r.Run(":8080")
}
