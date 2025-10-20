package routes

import (
	"laundry-backend/controllers"
	"laundry-backend/middleware"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	auth := r.Group("/auth")
	{
		auth.POST("/register", controllers.Register)
		auth.POST("/login", controllers.Login)
	}

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.POST("/logout", controllers.Logout)
		protected.POST("/services", controllers.CreateService)
		protected.GET("/services", controllers.GetAllServices)
		protected.PUT("/services/:id", controllers.UpdateService)
		protected.DELETE("/services/:id", controllers.DeleteService)

		protected.POST("/orders", controllers.CreateOrder)
		protected.GET("/orders", controllers.GetAllOrders)
		protected.PUT("/orders/:id", controllers.UpdateOrder)
		protected.DELETE("/orders/:id", controllers.DeleteOrder)

	}
}