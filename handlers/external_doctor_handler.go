package handlers

import (
	"net/http"

	"doctor-appointment-backend/clients"

	"github.com/gin-gonic/gin"
)

func GetDoctorProfile(c *gin.Context) {
	id := c.Param("id")

	doctorInfo, err := clients.GetExternalDoctorByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to get doctor info from external service",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Doctor profile loaded successfully",
		"doctor_info": doctorInfo,
	})
}
