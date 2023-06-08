package main

import (
	"log"
	"net/http"

	mongodb "src/internal/databaseMongo"
	"src/pkg/apis"
)

var (
	mux *http.ServeMux
)

func init() {
	// Add all the end points for the workflows to our http handler
	mux = http.NewServeMux()
	apis.RegisterRoutes(mux)
	apis.RegisterDatabase(mongodb.NewClient())
}

func main() {
	err := apis.Database.Connect()
	if err != nil {
		log.Fatalf("Unable to connect to the database: %v", err)
	}
	defer apis.Database.CloseConnection()
	log.Fatal(http.ListenAndServe(":8080", mux))
}
