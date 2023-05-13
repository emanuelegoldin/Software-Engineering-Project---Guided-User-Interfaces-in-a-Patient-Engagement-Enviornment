package apis

import (
	"context"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"src/internal/database"
	Workflow "src/pkg/workflow"
)

var c = database.NewClient()

// Add all the end points for the workflows to our http handler
func AddWorkflowEndpoints() {
	http.HandleFunc("/getAllWorkflows", getAllWorkflows)
	http.HandleFunc("/getWorkflowForPage", getWorkflowForPage)
	http.HandleFunc("/getWorkflowByStartElement", getWorkflowByStartElement)
	http.HandleFunc("/createWorkflow", createWorkflow)
	http.HandleFunc("/overwriteWorkflow", overwriteWorkflow)
	http.HandleFunc("/deleteWorkflow", deleteWorkflow)
}

// Return all workflows available in the database
// An error with an error message is returned in case something went wrong
func getAllWorkflows(w http.ResponseWriter, r *http.Request) {

	c.Connect()
	SendResult(w, c.Collections.Workflows)
	c.MongoClient.Disconnect(context.Background())
}

// Return the workflow for a given page
// An error with an error message is returned in case something went wrong
func getWorkflowForPage(w http.ResponseWriter, r *http.Request) {
	c.Connect()
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}

	var payload map[string]interface{}
	err = json.Unmarshal(body, &payload)
	if err != nil {
		http.Error(w, "Error decoding JSON payload: "+err.Error(), http.StatusBadRequest)
		return
	}

	url, errUrl := getValue(w, payload, "url")
	language, errLang := getValue(w, payload, "language")

	if (errUrl != nil) || (errLang != nil) {
		return
	}

	workflow, err := Workflow.GetWorkflowForPage(language, url)
	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusBadRequest)
	}
	SendResult(w, workflow)
}

// Return a workflow by a given start element
// An error with an error message is returned in case something went wrong
func getWorkflowByStartElement(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}

	var payload map[string]interface{}
	err = json.Unmarshal(body, &payload)
	if err != nil {
		http.Error(w, "Error decoding JSON payload: "+err.Error(), http.StatusBadRequest)
		return
	}

	url, errUrl := getValue(w, payload, "url")
	language, errLang := getValue(w, payload, "language")
	startElement, errStartElement := getValue(w, payload, "startElement")
	if (errUrl != nil) || (errLang != nil) || (errStartElement != nil) {
		return
	}

	workflow, err := Workflow.GetWorkflowByStartElement(startElement, language, url)
	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusBadRequest)
	}

	SendResult(w, workflow)
}

// Create a new Workflow with the given information
// An error with an error message is returned in case something went wrong
func createWorkflow(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}

	c.Connect()
	workflow, err := Workflow.FromJson([]byte(body))

	if err != nil {
		http.Error(w, "Could not create workflow: "+err.Error(), http.StatusBadRequest)
		return
	}

	err = c.StoreWorkflow(workflow)

	if err != nil {
		http.Error(w, "Could not store workflow: "+err.Error(), http.StatusBadRequest)
		return
	}

	SendResult(w, "Workflow has been created successfully")
	c.MongoClient.Disconnect(context.Background())
}

// Overwrite an already existing workflow or create a new one if the workflow does not exist already
// An error with an error message is returned in case something went wrong
func overwriteWorkflow(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}

	_, err = Workflow.CreateWorkflow(string(body))

	if err != nil {
		http.Error(w, "Could not overwrite workflow: "+err.Error(), http.StatusBadRequest)
		return
	}

	SendResult(w, "Workflow has been overwritten successfully")
}

// Delete the given workflow
// An error with an error message is returned in case something went wrong
func deleteWorkflow(w http.ResponseWriter, r *http.Request) {
	c.Connect()
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}

	var payload map[string]interface{}
	err = json.Unmarshal(body, &payload)
	if err != nil {
		http.Error(w, "Error decoding JSON payload: "+err.Error(), http.StatusBadRequest)
		return
	}

	url, errUrl := getValue(w, payload, "url")
	startElement, errStartElement := getValue(w, payload, "startElement")
	if (errUrl != nil) || (errStartElement != nil) {
		return
	}

	workflowID := Workflow.WorkflowId{
		PageLocation:      url,
		StartElementClick: startElement,
	}

	err = c.DeleteWorkflow(workflowID)

	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusBadRequest)
	}

	SendResult(w, "Workflow has been deleted successfully")
	c.MongoClient.Disconnect(context.Background())
}
