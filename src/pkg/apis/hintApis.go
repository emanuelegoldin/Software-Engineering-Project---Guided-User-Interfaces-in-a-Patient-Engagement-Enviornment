package apis

import (
	"encoding/json"
	"net/http"
	Hint "src/pkg/hint"
)

/*
2. GetAllHints()
4. GetHintsForPage(url, language)
6. GetHintByStartElement(url, startElement, language)
8. CreateHint(string jsonContent) --> not overwritting
10. OverwriteHint(string jsonContent) --> return error if the hint does not exist
12. DeleteHint(url, startElement)
*/

func AddHintEndpoints() {
	http.HandleFunc("/getAllHints", getAllHints)
}

func getAllHints(w http.ResponseWriter, r *http.Request) {

	hints := make([]Hint.Hint, 0)

	// Convert the hints to a JSON string
	jsonData, err := json.Marshal(hints)
	if err != nil {
		http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
		return
	}

	// Set the Content-Type header and write the JSON data to the response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}
