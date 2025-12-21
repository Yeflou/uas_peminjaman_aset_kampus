package main

import (
	"uas_peminjaman_aset_kampus/config"
	"uas_peminjaman_aset_kampus/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	// Connect to database
	config.ConnectDatabase()

	// Initialize Gin router
	r := gin.Default()

	// Setup all routes
	routes.SetupRoutes(r)

	// Start server
	r.Run("0.0.0.0:8081")
}