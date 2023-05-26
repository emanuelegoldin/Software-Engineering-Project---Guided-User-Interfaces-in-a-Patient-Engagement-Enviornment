package main

import (
	"bytes"
	"fmt"
	"log"
	"net/http"

	db "src/internal/database"
	"src/pkg/apis"
	Hint "src/pkg/hint"
	Workflow "src/pkg/workflow"
)

var (
	mux = http.NewServeMux()
)

func init() {
	// Add all the end points for the workflows to our http handler
	apis.AddHintEndpoints(mux)
	apis.AddWorkflowEndpoints(mux)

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
	introJSHint, err := Hint.GenerateIntroJSCodeForHint(&hint, "en")
	if err != nil {
		panic(err)
	}
	fmt.Println(introJSHint)

	startServer := true

	if startServer {
		http.HandleFunc("/generateWorkflow", generateWorkflow)

		log.Fatal(http.ListenAndServe(":8080", mux))
	}
}

func generateWorkflow(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		buf := new(bytes.Buffer)
		buf.ReadFrom(r.Body)
		body := buf.String()

		fmt.Println("Received POST request with body:", body)

		workflow, err := Workflow.FromJson([]byte(body))

		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(err.Error()))
		}

		introJSCode, err := workflow.GenerateIntroJSCode("en")
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
		}

		// Send a response back to the client
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(introJSCode))
	} else {
		// Send a response back to the client
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write([]byte("Only POST requests are allowed"))
	}
}
