package main

import (
	"log"
	"net/http"

	db "src/internal/database"
	"src/pkg/apis"
)

var (
	mux *http.ServeMux
)

func init() {
	// Add all the end points for the workflows to our http handler
	mux = http.NewServeMux()
	apis.RegisterRoutes(mux)
	db.DBClient.Connect()
}

func main() {
	defer db.DBClient.CloseConnection()
	log.Fatal(http.ListenAndServe(":8080", mux))
}
