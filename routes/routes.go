package routes

import (
	"doctor-appointment-backend/handlers"
	"doctor-appointment-backend/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Doctor Appointment API is working"})
	})

	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)
	r.GET("/doctor-profile/:id", handlers.GetDoctorProfile)

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/users", handlers.GetUsers)
		protected.GET("/users/:id", handlers.GetUserByID)
		protected.POST("/users", handlers.CreateUser)
		protected.PUT("/users/:id", handlers.UpdateUser)
		protected.DELETE("/users/:id", handlers.DeleteUser)

		protected.GET("/doctors", handlers.GetDoctors)
		protected.GET("/doctors/:id", handlers.GetDoctorByID)
		protected.POST("/doctors", handlers.CreateDoctor)

		protected.GET("/appointments", handlers.GetAppointments)
		protected.POST("/appointments", handlers.CreateAppointment)
	}
}
