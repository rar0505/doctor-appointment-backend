package handlers

import (
	"net/http"

	"doctor-appointment-backend/config"
	"doctor-appointment-backend/models"

	"github.com/gin-gonic/gin"
)

func GetAppointments(c *gin.Context) {
	var appointments []models.Appointment
	config.DB.Find(&appointments)
	c.JSON(http.StatusOK, appointments)
}

func CreateAppointment(c *gin.Context) {
	var appointment models.Appointment

	if err := c.ShouldBindJSON(&appointment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Create(&appointment)
	c.JSON(http.StatusCreated, appointment)
}
