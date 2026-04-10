package routes

import (
	"doctor-appointment-backend/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	r.GET("/users", handlers.GetUsers)
	r.GET("/users/:id", handlers.GetUserByID)
	r.POST("/users", handlers.CreateUser)
	r.PUT("/users/:id", handlers.UpdateUser)
	r.DELETE("/users/:id", handlers.DeleteUser)

	r.GET("/doctors", handlers.GetDoctors)
	r.GET("/doctors/:id", handlers.GetDoctorByID)
	r.POST("/doctors", handlers.CreateDoctor)

	r.GET("/appointments", handlers.GetAppointments)
	r.POST("/appointments", handlers.CreateAppointment)
}
