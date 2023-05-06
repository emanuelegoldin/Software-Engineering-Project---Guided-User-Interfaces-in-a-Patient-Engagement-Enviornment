package apis

import (
	"encoding/json"
	"net/http"
	Workflow "src/pkg/workflow"
)

/*
1. GetAllWorkflows()
3. GetWorkflowsForPage(url, language)
5. GetWorkflowByStartElement(url, startElement, language)
7. CreateWorkflow(string jsonContent) --> not overwritting
9. OverwriteWorkflow(string jsonContent) --> return error if the workflow does not exist
11. DeleteWorkflow(url, startElement)
*/

func AddWorkflowEndpoints() {
	http.HandleFunc("/getAllWorkflows", getAllWorkflows)
}

func getAllWorkflows(w http.ResponseWriter, r *http.Request) {

	workflows, err := Workflow.GetAllWorkflows()

	if err != nil {
		http.Error(w, "Error: could not retrieve information from database: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Convert the workflows to a JSON string
	jsonData, err := json.Marshal(workflows)
	if err != nil {
		http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
		return
	}

	// Set the Content-Type header and write the JSON data to the response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}
