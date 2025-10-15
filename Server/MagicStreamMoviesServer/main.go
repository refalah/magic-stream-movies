package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	controller "github.com/refalah/magic-stream-movies/Server/MagicStreamMoviesServer/controllers"
)

func main() {
	router := gin.Default()

	router.GET("/hello", func(c *gin.Context) {
		c.String(200, "Hello Magic")
	})

	router.GET("/movies", controller.GetMovies())

	err := router.Run(":8080")

	if err != nil {
		fmt.Println("Failed to start server", err)
	}
}
