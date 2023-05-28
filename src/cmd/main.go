package main

import (
	"fmt"
	"log"
	"net/http"

	db "src/internal/database"
	"src/pkg/apis"
	Hint "src/pkg/hint"
	Workflow "src/pkg/workflow"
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
	// generate intro.js code for the workflow
	fmt.Println("*********** WORKFLOW ***********")
	workflow, err := Workflow.FromFile("../tests/workflows/physician-overview-search-criteria.json")
	if err != nil {
		panic(err)
	}
	introJSCode, err := workflow.GenerateIntroJSCode("en")
	if err != nil {
		panic(err)
	}
	fmt.Println(introJSCode)

	// generate intro.js code for the hint
	fmt.Println("*********** HINT ***********")
	hint, _ := Hint.FromFile("../tests/hints/physician-laboratory-hints.json")
	introJSHint, err := hint.GenerateIntroJSCode("en")
	if err != nil {
		panic(err)
	}
	fmt.Println(introJSHint)

	startServer := true

	if startServer {
		log.Fatal(http.ListenAndServe(":8080", mux))
	}
}

func CORSHandler(h http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "OPTIONS" {
			//handle preflight in here
			w.Header().Set("Access-Control-Allow-Origin", "*")
		} else {
			h.ServeHTTP(w, r)
		}
	}
}
