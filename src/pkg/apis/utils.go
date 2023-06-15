package apis

import (
	"encoding/json"
	"errors"
	"net/http"
	db "src/pkg/db"
)

const (
	genericErrorMessage     = "Error occurred"
	errorReadingBodyMessage = "Error reading request body"
)

var (
	Database db.DB
)

func RegisterDatabase(database db.DB) {
	Database = database
}

func SendResult(w http.ResponseWriter, payload interface{}) {
	// Convert the workflows to a JSON string
	jsonData, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
		return
	}

	// Set the Content-Type header and write the JSON data to the response
	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}

func getValue(w http.ResponseWriter, payload map[string]interface{}, key string) (string, error) {
	value, ok := payload[key].(string)
	if !ok {
		http.Error(w, "Missing '"+key+"' in payload", http.StatusBadRequest)
		return "", errors.New("Missing key")
	}
	return value, nil
}
