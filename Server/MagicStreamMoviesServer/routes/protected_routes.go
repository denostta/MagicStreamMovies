package routes

import (
	controller "github.com/denostta/MagicStreamMovies/controllers"
	"github.com/denostta/MagicStreamMovies/middleware"
	"github.com/gin-gonic/gin"
)

func SetupProtectedRoutes(router *gin.Engine) {
	router.Use(middleware.AuthMiddleware())

	router.GET("/movies/:imdb_id", controller.GetMovie())

	router.POST("/addmovie", controller.AddMovie())
}
