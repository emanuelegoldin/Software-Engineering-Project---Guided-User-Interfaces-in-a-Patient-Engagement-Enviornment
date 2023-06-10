package apis

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
	"src/pkg/structs"
	Workflow "src/pkg/workflow"
)

// Return all workflows available in the database
// An error with an error message is returned in case something went wrong
func getAllWorkflows(w http.ResponseWriter, r *http.Request) {
	workflowList, err := Database.GetAllWorkflows()
	if err != nil {
		http.Error(w, "Error when retrieving all workflows: "+err.Error(), http.StatusFailedDependency)
	}
	SendResult(w, workflowList)
}

func getAllWorkflowsInfo(w http.ResponseWriter, r *http.Request) {

	workflowList, err := Database.GetAllWorkflowsInfo()
	if err != nil {
		http.Error(w, "Error when retrieving all workflows: "+err.Error(), http.StatusFailedDependency)
	}
	SendResult(w, workflowList)
}

func getWorkflowById(w http.ResponseWriter, r *http.Request) {
	queryparams := r.URL.Query()
	url := queryparams.Get("url")
	startElement := queryparams.Get("startElement")
	if url == "" || startElement == "" {
		http.Error(w, "Error when retrieving workflow: url or startElement not set", http.StatusBadRequest)
		return
	}

	workflowID := structs.Id{
		PageLocation:      url,
		StartElementClick: startElement,
	}

	workflow, err := Database.GetWorkflowById(workflowID)
	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusFailedDependency)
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
	if url == "" || startElement == "" || language == "" {
		http.Error(w, "Error when retrieving workflow: url, startElement or language not set", http.StatusBadRequest)
		return
	}

	workflowID := structs.Id{
		PageLocation:      url,
		StartElementClick: startElement,
	}

	workflow, err := Database.GetWorkflowByIdAndLanguage(workflowID, language)
	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusFailedDependency)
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

	workflow, err := Workflow.FromJson([]byte(body))

	if err != nil {
		http.Error(w, "Could not create workflow: "+err.Error(), http.StatusBadRequest)
		return
	}

	err = Database.CreateWorkflow(workflow)

	if err != nil {
		http.Error(w, "Could not store workflow: "+err.Error(), http.StatusFailedDependency)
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

	replacementWorkflow, err := Workflow.FromReplacementJson([]byte(body))

	if err != nil {
		http.Error(w, "Could not create workflow: "+err.Error(), http.StatusBadRequest)
		return
	}

	if replacementWorkflow.OldId != replacementWorkflow.Workflow.WorkflowId {
		if val, _ := Database.WorkflowByIdExists(replacementWorkflow.Workflow.WorkflowId); val {
			http.Error(w, "Workflow with given ID already exists", http.StatusBadRequest)
			return
		}

		err = Database.DeleteWorkflow(replacementWorkflow.OldId)
		if err != nil {
			http.Error(w, "Workflow not updated: Could not delete old workflow: "+err.Error(), http.StatusFailedDependency)
			return
		}

		err = Database.CreateWorkflow(replacementWorkflow.Workflow)

		if err != nil {
			http.Error(w, "Workflow not updated: Could not store workflow: "+err.Error(), http.StatusFailedDependency)
			return
		}
	} else {
		err = Database.ReplaceWorkflow(replacementWorkflow.Workflow)

		if err != nil {
			http.Error(w, "Workflow not updated: Could not store workflow: "+err.Error(), http.StatusFailedDependency)
			return
		}
	}

	SendResult(w, "Workflow has been updated successfully")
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

	workflowID := structs.Id{
		PageLocation:      url,
		StartElementClick: startElement,
	}

	err = Database.DeleteWorkflow(workflowID)

	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusFailedDependency)
	}

	SendResult(w, "Workflow has been deleted successfully")
}
