package main

import (
	"doctor-appointment-backend/config"
	"doctor-appointment-backend/models"
	"doctor-appointment-backend/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDatabase()

	config.DB.AutoMigrate(
		&models.User{},
		&models.Doctor{},
		&models.Appointment{},
	)

	r := gin.Default()

	routes.RegisterRoutes(r)

	r.Run(":8080")
}
