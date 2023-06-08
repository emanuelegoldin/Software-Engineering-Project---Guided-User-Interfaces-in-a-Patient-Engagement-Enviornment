package apis

import (
	"encoding/json"
	"io/ioutil"
	"net/http"

	Hint "src/pkg/hint"
	"src/pkg/structs"
)

// Return all hints available in the database
// An error with an error message is returned in case something went wrong
func getAllHints(w http.ResponseWriter, r *http.Request) {
	hintList, err := Database.GetAllHints()
	if err != nil {
		http.Error(w, "Error when retrieving all hints: "+err.Error(), http.StatusFailedDependency)
	}
	SendResult(w, hintList)
}

func getAllHintsInfo(w http.ResponseWriter, r *http.Request) {

	hintList, err := Database.GetAllHintsInfo()
	if err != nil {
		http.Error(w, "Error when retrieving all hints: "+err.Error(), http.StatusFailedDependency)
	}
	SendResult(w, hintList)
}

// Return a hint by a given start element
// An error with an error message is returned in case something went wrong
func getHintByIdAndLanguage(w http.ResponseWriter, r *http.Request) {

	queryparams := r.URL.Query()
	url := queryparams.Get("url")
	startElement := queryparams.Get("startElement")
	language := queryparams.Get("language")

	if url == "" || startElement == "" || language == "" {
		http.Error(w, "Error occurred: Missing parameters. Required parameters are: url, startElement, language", http.StatusBadRequest)
		return
	}

	hintID := structs.Id{
		PageLocation:      url,
		StartElementClick: startElement,
	}

	hint, err := Database.GetHintByIdAndLanguage(hintID, language)
	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusFailedDependency)
	}

	SendResult(w, hint)
}

func getHintById(w http.ResponseWriter, r *http.Request) {
	queryparams := r.URL.Query()
	url := queryparams.Get("url")
	startElement := queryparams.Get("startElement")

	if url == "" || startElement == "" {
		http.Error(w, "Error occurred: Missing parameters. Required parameters are: url, startElement", http.StatusBadRequest)
		return
	}

	hintID := structs.Id{
		PageLocation:      url,
		StartElementClick: startElement,
	}

	hint, err := Database.GetHintById(hintID)
	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusFailedDependency)
	}

	SendResult(w, hint)
}

// Create a new Hint with the given information
// An error with an error message is returned in case something went wrong
func createHint(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}

	hint, err := Hint.FromJson([]byte(body))

	if err != nil {
		http.Error(w, "Could not create hint: "+err.Error(), http.StatusBadRequest)
		return
	}

	err = Database.CreateHint(hint)

	if err != nil {
		http.Error(w, "Could not store hint: "+err.Error(), http.StatusFailedDependency)
		return
	}

	SendResult(w, "Hint has been created successfully")
}

// Delete the given hint
// An error with an error message is returned in case something went wrong
func deleteHint(w http.ResponseWriter, r *http.Request) {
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

	hintID := structs.Id{
		PageLocation:      url,
		StartElementClick: startElement,
	}

	err = Database.DeleteHint(hintID)

	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusFailedDependency)
	}

	SendResult(w, "Hint has been deleted successfully")
}

func replaceHint(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}
	hint, err := Hint.FromJson([]byte(body))

	if err != nil {
		http.Error(w, "Could not create hint: "+err.Error(), http.StatusBadRequest)
		return
	}

	err = Database.ReplaceHint(hint)

	if err != nil {
		http.Error(w, "Could not store hint: "+err.Error(), http.StatusFailedDependency)
		return
	}

	SendResult(w, "Hint has been updated successfully")
}
