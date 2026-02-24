package routes

import (
	controller "github.com/denostta/MagicStreamMovies/controllers"
	"github.com/gin-gonic/gin"
)

func SetupUnProtectedRoutes(router *gin.Engine) {
	router.GET("/hello", func(c *gin.Context) {
		c.String(200, "Hello, MagicStreamMovies")
	})

	router.GET("/movies", controller.GetMovies())

	router.POST("/register", controller.RegisterUser())

	router.POST("/login", controller.LoginUser())
}
