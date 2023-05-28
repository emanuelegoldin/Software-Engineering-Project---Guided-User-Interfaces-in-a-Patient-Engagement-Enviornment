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
	http.HandleFunc("/getWorkflowByIdAndLanguage", getWorkflowByIdAndLanguage)
	http.HandleFunc("/getWorkflowById", getWorkflowById)
	http.HandleFunc("/createWorkflow", createWorkflow)
	http.HandleFunc("/overwriteWorkflow", overwriteWorkflow)
	http.HandleFunc("/replaceWorkflow", replaceWorkflow)
	http.HandleFunc("/deleteWorkflow", deleteWorkflow)
}

// Return all workflows available in the database
// An error with an error message is returned in case something went wrong
func getAllWorkflows(w http.ResponseWriter, r *http.Request) {

	c.Connect()
	workflowList, err := c.LoadAllWorkflows()
	if err != nil {
		http.Error(w, "Error when retrieving all workflows: "+err.Error(), http.StatusBadRequest)
	}
	SendResult(w, workflowList)
	c.MongoClient.Disconnect(context.Background())
}

func getWorkflowById(w http.ResponseWriter, r *http.Request) {
	c.Connect()

	queryparams := r.URL.Query()
	url := queryparams.Get("url")
	startElement := queryparams.Get("startElement")

	workflowID := Workflow.WorkflowId{
		PageLocation:      url,
		StartElementClick: startElement,
	}

	workflow, err := c.LoadWorkflow(workflowID)
	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusBadRequest)
	}

	SendResult(w, workflow)
	c.MongoClient.Disconnect(context.Background())
}

// Return a workflow by a given start element
// An error with an error message is returned in case something went wrong
func getWorkflowByIdAndLanguage(w http.ResponseWriter, r *http.Request) {
	c.Connect()

	queryparams := r.URL.Query()
	url := queryparams.Get("url")
	startElement := queryparams.Get("startElement")
	language := queryparams.Get("language")

	workflowID := Workflow.WorkflowId{
		PageLocation:      url,
		StartElementClick: startElement,
	}

	workflow, err := c.LoadLanguageSpecificVersionOfWorkflow(workflowID, language)
	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusBadRequest)
	}

	SendResult(w, workflow)
	c.MongoClient.Disconnect(context.Background())
}

// Create a new Workflow with the given information
// An error with an error message is returned in case something went wrong
func createWorkflow(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	w.Header().Set("Access-Control-Allow-Origin", "*")

	header := w.Header()
	header.Add("Access-Control-Allow-Methods", "DELETE, POST, GET, OPTIONS")
	header.Add("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
	w.WriteHeader(http.StatusOK)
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

func replaceWorkflow(w http.ResponseWriter, r *http.Request) {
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

	err = c.ReplaceWorkflow(workflow)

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
	key, errKey := getValue(w, payload, "key")
	value, errValue := getValue(w, payload, "value")
	startElement, errStartElement := getValue(w, payload, "startElement")
	if (errUrl != nil) || (errStartElement != nil) || (errKey != nil) || (errValue != nil) {
		return
	}

	workflowID := Workflow.WorkflowId{
		PageLocation:      url,
		StartElementClick: startElement,
	}
	err = c.UpdateWorkflow(workflowID, key, value)

	if err != nil {
		http.Error(w, "Could not overwrite workflow: "+err.Error(), http.StatusBadRequest)
		return
	}

	SendResult(w, "Workflow has been overwritten successfully")
	c.MongoClient.Disconnect(context.Background())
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
