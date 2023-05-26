package apis

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
	db "src/internal/database"
	Hint "src/pkg/hint"
)

// AddHintEndpoints Add all the end points for the hints to our http handler
func AddHintEndpoints(mux *http.ServeMux) {
	mux.HandleFunc("/getAllHints", getAllHints)
	mux.HandleFunc("/getAllHintsInfo", getAllHintsInfo)
	mux.HandleFunc("/getHintByIdAndLanguage", getHintByIdAndLanguage)
	mux.HandleFunc("/createHint", createHint)
	mux.HandleFunc("/overwriteHint", overwriteHint)
	mux.HandleFunc("/deleteHint", deleteHint)
}

// Return all hints available in the database
// An error with an error message is returned in case something went wrong
func getAllHints(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	hintList, err := db.DBClient.LoadHints()
	if err != nil {
		http.Error(w, "Error when retrieving all hints: "+err.Error(), http.StatusBadRequest)
	}
	SendResult(w, hintList)
}

func getAllHintsInfo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")

	hintList, err := db.DBClient.GetAllHintsInfo()
	if err != nil {
		http.Error(w, "Error when retrieving all hints: "+err.Error(), http.StatusBadRequest)
	}
	SendResult(w, hintList)
}

// Return a hint by a given start element
// An error with an error message is returned in case something went wrong
func getHintByIdAndLanguage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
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

	hintID := Hint.HintId{
		PageLocation:      url,
		StartElementClick: startElement,
	}

	hint, err := db.DBClient.LoadHint(hintID, language)
	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusBadRequest)
	}

	SendResult(w, hint)
}

// Create a new Hint with the given information
// An error with an error message is returned in case something went wrong
func createHint(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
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

	err = db.DBClient.StoreHints(hint)

	if err != nil {
		http.Error(w, "Could not store hint: "+err.Error(), http.StatusBadRequest)
		return
	}

	SendResult(w, "Hint has been created successfully")
}

// Overwrite an already existing hint or create a new one if the hint does not exist already
// An error with an error message is returned in case something went wrong
func overwriteHint(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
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

	hintID := Hint.HintId{
		PageLocation:      url,
		StartElementClick: startElement,
	}
	err = db.DBClient.UpdateHints(hintID, key, value)

	if err != nil {
		http.Error(w, "Could not overwrite hint: "+err.Error(), http.StatusBadRequest)
		return
	}

	SendResult(w, "Hint has been overwritten successfully")
}

// Delete the given hint
// An error with an error message is returned in case something went wrong
func deleteHint(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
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

	hintID := Hint.HintId{
		PageLocation:      url,
		StartElementClick: startElement,
	}

	err = db.DBClient.DeleteHints(hintID)

	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusBadRequest)
	}

	SendResult(w, "Hint has been deleted successfully")
}
