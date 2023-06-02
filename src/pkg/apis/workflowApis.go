package apis

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
	db "src/internal/database"
	Workflow "src/pkg/workflow"
)

// Return all workflows available in the database
// An error with an error message is returned in case something went wrong
func getAllWorkflows(w http.ResponseWriter, r *http.Request) {
	workflowList, err := db.DBClient.LoadAllWorkflows()
	if err != nil {
		http.Error(w, "Error when retrieving all workflows: "+err.Error(), http.StatusBadRequest)
	}
	SendResult(w, workflowList)
}

func getAllWorkflowsInfo(w http.ResponseWriter, r *http.Request) {

	workflowList, err := db.DBClient.GetAllWorkflowsInfo()
	if err != nil {
		http.Error(w, "Error when retrieving all workflows: "+err.Error(), http.StatusBadRequest)
	}
	SendResult(w, workflowList)
}

func getWorkflowById(w http.ResponseWriter, r *http.Request) {
	queryparams := r.URL.Query()
	url := queryparams.Get("url")
	startElement := queryparams.Get("startElement")

	workflowID := Workflow.WorkflowId{
		PageLocation:      url,
		StartElementClick: startElement,
	}

	workflow, err := db.DBClient.LoadWorkflow(workflowID)
	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusBadRequest)
	}

	SendResult(w, workflow)
}

// Return a workflow by a given start element
// An error with an error message is returned in case something went wrong
func getWorkflowByIdAndLanguage(w http.ResponseWriter, r *http.Request) {

	queryparams := r.URL.Query()
	url := queryparams.Get("url")
	startElement := queryparams.Get("startElement")
	language := queryparams.Get("language")

	workflowID := Workflow.WorkflowId{
		PageLocation:      url,
		StartElementClick: startElement,
	}

	workflow, err := db.DBClient.LoadWorkflowByIdAndLanguage(workflowID, language)
	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusBadRequest)
	}

	SendResult(w, workflow)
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

	workflow, err := Workflow.FromJson([]byte(body))

	if err != nil {
		http.Error(w, "Could not create workflow: "+err.Error(), http.StatusBadRequest)
		return
	}

	err = db.DBClient.StoreWorkflow(workflow)

	if err != nil {
		http.Error(w, "Could not store workflow: "+err.Error(), http.StatusBadRequest)
		return
	}

	SendResult(w, "Workflow has been created successfully")
}

func replaceWorkflow(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}
	workflow, err := Workflow.FromJson([]byte(body))

	if err != nil {
		http.Error(w, "Could not create workflow: "+err.Error(), http.StatusBadRequest)
		return
	}

	err = db.DBClient.ReplaceWorkflow(workflow)

	if err != nil {
		http.Error(w, "Could not store workflow: "+err.Error(), http.StatusBadRequest)
		return
	}

	SendResult(w, "Workflow has been created successfully")
}

// Overwrite an already existing workflow or create a new one if the workflow does not exist already
// An error with an error message is returned in case something went wrong
func overwriteWorkflow(w http.ResponseWriter, r *http.Request) {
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
	err = db.DBClient.UpdateWorkflow(workflowID, key, value)

	if err != nil {
		http.Error(w, "Could not overwrite workflow: "+err.Error(), http.StatusBadRequest)
		return
	}

	SendResult(w, "Workflow has been overwritten successfully")
}

// Delete the given workflow
// An error with an error message is returned in case something went wrong
func deleteWorkflow(w http.ResponseWriter, r *http.Request) {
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

	err = db.DBClient.DeleteWorkflow(workflowID)

	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusBadRequest)
	}

	SendResult(w, "Workflow has been deleted successfully")
}
