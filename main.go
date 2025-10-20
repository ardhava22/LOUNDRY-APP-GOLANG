package main

import (
	"laundry-backend/config"
	"laundry-backend/routes"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"time"
)

func main() {
	config.ConnectDB()

	r := gin.Default()

	// ✅ Tambah ini: konfigurasi CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"}, // frontend React
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge: 12 * time.Hour,
	}))

	// ✅ Rute tetap sama, gak diubah
	routes.SetupRoutes(r)

	// ✅ Port backend tetap sama
	r.Run(":8080")
}
