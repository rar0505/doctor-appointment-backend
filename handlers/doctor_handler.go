package handlers

import (
	"net/http"

	"doctor-appointment-backend/config"
	"doctor-appointment-backend/models"

	"github.com/gin-gonic/gin"
)

func GetDoctors(c *gin.Context) {
	var doctors []models.Doctor
	config.DB.Find(&doctors)
	c.JSON(http.StatusOK, doctors)
}

func GetDoctorByID(c *gin.Context) {
	id := c.Param("id")
	var doctor models.Doctor

	if err := config.DB.First(&doctor, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Doctor not found"})
		return
	}

	c.JSON(http.StatusOK, doctor)
}

func CreateDoctor(c *gin.Context) {
	var doctor models.Doctor

	if err := c.ShouldBindJSON(&doctor); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Create(&doctor)
	c.JSON(http.StatusCreated, doctor)
}
