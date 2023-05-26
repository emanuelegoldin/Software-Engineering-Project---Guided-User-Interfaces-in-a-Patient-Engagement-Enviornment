package apis

import (
	"context"
	"encoding/json"
	"io/ioutil"
	"net/http"
	Hint "src/pkg/hint"
)

// AddHintEndpoints Add all the end points for the hints to our http handler
func AddHintEndpoints(mux *http.ServeMux) {
	mux.HandleFunc("/getAllHints", getAllHints)
	mux.HandleFunc("/getAllHintsinfo", getAllHintsInfo)
	mux.HandleFunc("/getHintByIdAndLanguage", getHintByIdAndLanguage)
	mux.HandleFunc("/createHint", createHint)
	mux.HandleFunc("/overwriteHint", overwriteHint)
	mux.HandleFunc("/deleteHint", deleteHint)
}

// Return all hints available in the database
// An error with an error message is returned in case something went wrong
func getAllHints(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	c.Connect()
	hintList, err := c.LoadHints()
	if err != nil {
		http.Error(w, "Error when retrieving all hints: "+err.Error(), http.StatusBadRequest)
	}
	SendResult(w, hintList)
	c.MongoClient.Disconnect(context.Background())
}

func getAllHintsInfo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	c.Connect()

	hintList, err := c.GetAllHintsInfo()
	if err != nil {
		http.Error(w, "Error when retrieving all hints: "+err.Error(), http.StatusBadRequest)
	}
	SendResult(w, hintList)
	c.MongoClient.Disconnect(context.Background())
}

// Return a hint by a given start element
// An error with an error message is returned in case something went wrong
func getHintByIdAndLanguage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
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
	startElement, errStartElement := getValue(w, payload, "startElement")
	if (errUrl != nil) || (errLang != nil) || (errStartElement != nil) {
		return
	}

	hintID := Hint.HintId{
		PageLocation:      url,
		StartElementClick: startElement,
	}

	hint, err := c.LoadHint(hintID, language)
	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusBadRequest)
	}

	SendResult(w, hint)
	c.MongoClient.Disconnect(context.Background())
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

	c.Connect()
	hint, err := Hint.FromJson([]byte(body))

	if err != nil {
		http.Error(w, "Could not create hint: "+err.Error(), http.StatusBadRequest)
		return
	}

	err = c.StoreHints(hint)

	if err != nil {
		http.Error(w, "Could not store hint: "+err.Error(), http.StatusBadRequest)
		return
	}

	SendResult(w, "Hint has been created successfully")
	c.MongoClient.Disconnect(context.Background())
}

// Overwrite an already existing hint or create a new one if the hint does not exist already
// An error with an error message is returned in case something went wrong
func overwriteHint(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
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

	hintID := Hint.HintId{
		PageLocation:      url,
		StartElementClick: startElement,
	}
	err = c.UpdateHints(hintID, key, value)

	if err != nil {
		http.Error(w, "Could not overwrite hint: "+err.Error(), http.StatusBadRequest)
		return
	}

	SendResult(w, "Hint has been overwritten successfully")
	c.MongoClient.Disconnect(context.Background())
}

// Delete the given hint
// An error with an error message is returned in case something went wrong
func deleteHint(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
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

	hintID := Hint.HintId{
		PageLocation:      url,
		StartElementClick: startElement,
	}

	err = c.DeleteHints(hintID)

	if err != nil {
		http.Error(w, "Error occurred: "+err.Error(), http.StatusBadRequest)
	}

	SendResult(w, "Hint has been deleted successfully")
	c.MongoClient.Disconnect(context.Background())
}
