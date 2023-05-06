package apis

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
	Hint "src/pkg/hint"
)

// Add all the end points for the hints to our http handler
func AddHintEndpoints() {
	http.HandleFunc("/getAllHints", getAllHints)
	http.HandleFunc("/getHintForPage", getHintForPage)
	http.HandleFunc("/getHintByStartElement", getHintByStartElement)
	http.HandleFunc("/createHint", createHint)
	http.HandleFunc("/overwriteHint", overwriteHint)
	http.HandleFunc("/deleteHint", deleteHint)
}

// Return all hints available in the database
// An error with an error message is returned in case something went wrong
func getAllHints(w http.ResponseWriter, r *http.Request) {

	hints, err := Hint.GetAllHints()

	if err != nil {
		http.Error(w, "Error: could not retrieve information from database: "+err.Error(), http.StatusInternalServerError)
		return
	}

	SendResult(w, hints)
}

// Return the hint for a given page
// An error with an error message is returned in case something went wrong
func getHintForPage(w http.ResponseWriter, r *http.Request) {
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

	hint, err := Hint.GetHintForPage(language, url)
	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusBadRequest)
	}

	SendResult(w, hint)
}

// Return a hint by a given start element
// An error with an error message is returned in case something went wrong
func getHintByStartElement(w http.ResponseWriter, r *http.Request) {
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

	hint, err := Hint.GetHintByStartElement(startElement, language, url)
	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusBadRequest)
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

	_, err = Hint.CreateHint(string(body))

	if err != nil {
		http.Error(w, "Could not create hint: "+err.Error(), http.StatusBadRequest)
		return
	}

	SendResult(w, "Hint has been created successfully")
}

// Overwrite an already existing hint or create a new one if the hint does not exist already
// An error with an error message is returned in case something went wrong
func overwriteHint(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}

	_, err = Hint.CreateHint(string(body))

	if err != nil {
		http.Error(w, "Could not overwrite hint: "+err.Error(), http.StatusBadRequest)
		return
	}

	SendResult(w, "Hint has been overwritten successfully")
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
	err = Hint.DeleteHintByStartElement(startElement, url)
	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusBadRequest)
	}

	SendResult(w, "Hint has been deleted successfully")
}
