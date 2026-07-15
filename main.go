package main

import (
	"github.com/HanifRobby/backend-desa/config"
	"github.com/HanifRobby/backend-desa/database"
	"github.com/HanifRobby/backend-desa/database/seeders"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load config .env
	config.LoadEnv()

	// Inisialisasi database
	database.InitDB()

	// Run seeders
	seeders.Seed()

	// Inisialisasi Gin
	router := gin.Default()

	// Membuat route dengan method GIN
	router.GET("/", func(ctx *gin.Context) {
		// return response JSON
		ctx.JSON(200, gin.H{
			"message": "Hello World!",
		})
	})

	// Mulai server dengan port 3000
	router.Run(":" + config.GetEnv("APP_PORT", "3000"))
}
