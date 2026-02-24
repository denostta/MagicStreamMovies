package main

import (
	"fmt"

	controller "github.com/denostta/MagicStreamMovies/controllers"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.GET("/hello", func(c *gin.Context) {
		c.String(200, "Hello, MagicStreamMovies")
	})

	router.GET("/movies", controller.GetMovies())

	router.GET("/movies/:imdb_id", controller.GetMovie())

	router.POST("/addmovie", controller.AddMovie())

	router.POST("/register", controller.RegisterUser())

	router.POST("/login", controller.LoginUser())

	if err := router.Run(":8080"); err != nil {
		fmt.Println("Failed to start server", err)
	}
}
