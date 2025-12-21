package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/test", func(c *gin.Context) {
		c.String(200, "Test server works!")
	})

	r.GET("/dashboard", func(c *gin.Context) {
		c.String(200, "Dashboard endpoint works!")
	})

	r.Run("0.0.0.0:8082")
}
