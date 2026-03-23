package routes

import "github.com/gin-gonic/gin"

func SetupRoutes(r *gin.Engine) {
	// 🌐 Route gốc
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Hello Gin!"})
	})

	LoginRoutes(r)

}
