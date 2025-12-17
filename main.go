package main

import (
	"uas_peminjaman_aset_kampus/config"
	"uas_peminjaman_aset_kampus/controllers"
	"uas_peminjaman_aset_kampus/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDatabase()

	r := gin.Default()
	
	// Load semua file HTML di folder templates
	r.LoadHTMLGlob("templates/*")

	// === RUTE HALAMAN WEB (HTML) ===
	r.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/dashboard") // Redirect root ke dashboard
	})
	r.GET("/dashboard", controllers.PageDashboard) // Halaman Utama
	r.GET("/login", controllers.PageLogin)         // Halaman Login
	r.GET("/register", controllers.PageRegister)   // Halaman Daftar
	r.GET("/my-loans", controllers.PageMyLoans)    // Halaman History Pinjam

	// === RUTE API (BACKEND JSON) ===
	r.POST("/register", controllers.Register)
	r.POST("/login", controllers.Login)
	r.GET("/assets", controllers.GetAssets)

	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware())
	{
		api.POST("/assets", controllers.CreateAsset)
		api.POST("/borrow", controllers.BorrowAsset)
		api.GET("/my-loans", controllers.MyLoans)
		api.POST("/return/:id", controllers.ReturnAsset)
	}

	r.Run(":8081")
}