package database

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	// "github.com/refalah/magic-stream-movies/Server/MagicStreamMoviesServer/database"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func DBInstance() *mongo.Client {
	err := godotenv.Load(".env")

	if err != nil {
		log.Println("Warning unable to find env file")
	}

	MongoDB := os.Getenv("MONGO_URI")

	if MongoDB == "" {
		log.Fatal("URI not set")
	}

	fmt.Println("URI check:", MongoDB)

	clientOptions := options.Client().ApplyURI(MongoDB)

	client, err := mongo.Connect(clientOptions)

	if err != nil {
		return nil
	}

	return client

}

var Client = DBInstance()

func OpenCollection(collectionName string) *mongo.Collection {
	err := godotenv.Load(".env")

	if err != nil {
		log.Println("Warning unable to find env file")
	}

	databaseName := os.Getenv("DATABASE_NAME")

	if databaseName == "" {
		log.Fatal("URI not set")
	}

	collection := Client.Database(databaseName).Collection(collectionName)

	return collection
}
