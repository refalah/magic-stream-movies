package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/refalah/magic-stream-movies/Server/MagicStreamMoviesServer/database"
	"github.com/refalah/magic-stream-movies/Server/MagicStreamMoviesServer/models"
	"go.mongodb.org/mongo-driver/v2/bson"
)

var movieCollection = *database.OpenCollection("movies")

func GetMovies() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)

		defer cancel()

		movies := []models.Movie{}

		cursor, err := movieCollection.Find(ctx, bson.M{})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch movies"})
		}

		defer cursor.Close(ctx)

		err = cursor.All(ctx, &movies)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode"})
		}

		c.JSON(http.StatusOK, movies)
	}
}
