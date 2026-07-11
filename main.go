package main

import (
	"santrikoding/backend-desa/config"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load config .env
	config.LoadEnv()

	// Inisialisasi Gin
	router := gin.Default()

	// Mmebuat route dengan method GIN
	router.GET("/", func(ctx *gin.Context) {
		// return response JSON
		ctx.JSON(200, gin.H{
			"message": "Hello World!",
		})
	})

	// Mulai server dengan port 3000
	router.Run(":" + config.GetEnv("APP_PORT", "3000"))
}
