package main

import (
	"bytes"
	"fmt"
	"log"
	"net/http"

	"src/pkg/apis"
	Hint "src/pkg/hint"
	Workflow "src/pkg/workflow"
)

func main() {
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
		http.HandleFunc("/hello", helloHandler)
		http.HandleFunc("/generateWorkflow", generateWorkflow)

		addEndpoints()

		log.Fatal(http.ListenAndServe(":8080", nil))
	}
}

func addEndpoints() {
	apis.AddHintEndpoints()
	apis.AddWorkflowEndpoints()
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, World!")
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
