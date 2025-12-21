package routes

import (
	"time"
	"uas_peminjaman_aset_kampus/controllers"
	"uas_peminjaman_aset_kampus/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// Load semua file HTML di folder templates
	r.LoadHTMLGlob("templates/**/*.html")

	// Serve static files
	r.Static("/static", "./static")

	// === RUTE HALAMAN WEB (HTML) ===

	// Root redirect ke register
	r.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/register")
	})

	// Auth pages
	r.GET("/login", controllers.PageLogin)
	r.GET("/register", controllers.PageRegister)

	// User pages
	r.GET("/dashboard", controllers.PageDashboard)
	r.GET("/my-loans", controllers.PageMyLoans)
	r.GET("/user/pinjam", controllers.PagePinjamForm)

	// Admin pages (with middleware)
	r.GET("/admin/dashboard", middleware.AuthMiddleware(), middleware.AdminMiddleware(), controllers.PageAdminDashboard)
	r.GET("/admin/manajemen-stok", middleware.AuthMiddleware(), middleware.AdminMiddleware(), controllers.PageManajemenStok)

	// === RUTE API (BACKEND JSON) ===

	// Public auth endpoints
	r.POST("/register", controllers.Register)
	r.POST("/login", controllers.Login)

	// Test endpoints
	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Test endpoint working"})
	})

	// Debug endpoints
	r.GET("/debug-admin", controllers.DebugAdmin)
	r.GET("/debug-users", controllers.DebugUsers)
	r.POST("/fix-admin", controllers.FixAdminRole)
	r.POST("/force-fix-admin", controllers.ForceFixAdmin)
	r.GET("/test-password", controllers.TestPassword)
	r.GET("/assets", controllers.GetAssets)

	// API group dengan authentication
	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware())
	{
		// User endpoints
		api.POST("/borrow", controllers.BorrowAsset)
		api.GET("/my-loans", controllers.MyLoans)
		api.POST("/return/:id", controllers.ReturnAsset)
		api.GET("/notifications", controllers.GetMyNotifications)
		api.POST("/notifications/:id/read", controllers.MarkNotificationRead)
		api.GET("/notifications/unread-count", controllers.GetUnreadNotificationCount)
	}

	// Admin routes
	admin := r.Group("/admin")
	admin.Use(middleware.AuthMiddleware())
	admin.Use(middleware.AdminMiddleware())
	{
		// Asset management
		admin.POST("/register", controllers.Register) // Admin can create users with specific roles
		admin.POST("/assets", controllers.CreateAsset)
		admin.PUT("/assets/:id", controllers.UpdateAsset)
		admin.DELETE("/assets/:id", controllers.DeleteAsset)

		// Loan management
		admin.GET("/loans", controllers.GetAllLoans)
		admin.GET("/users", controllers.GetAllUsers)

		// Stock management
		admin.PUT("/stok", controllers.UpdateStock)
		admin.GET("/stok/:id", controllers.GetStockDetail)
		admin.POST("/stok/reset/:id", controllers.ResetStock)
	}

	// Background tasks
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				controllers.CheckOverdueLoans()
				controllers.CreateReminderNotifications()
			}
		}
	}()

	// Run background tasks once on startup
	go func() {
		time.Sleep(10 * time.Second) // Wait for database ready
		controllers.CheckOverdueLoans()
		controllers.CreateReminderNotifications()
	}()
}
