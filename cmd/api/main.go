package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"workout-tarcker/config"
)

func main() {

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "stan big ass",
		})
	})

	log.Println("Server running on port:", cfg.Port)

	err = r.Run(":" + cfg.Port)

	if err != nil {
		log.Fatal("Server failed:", err)
	}
}