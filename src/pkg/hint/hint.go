package hint

import (
	"encoding/json"
	"os"
)

type Hint struct {
	Hints  []HintElement
	HintId HintId `json:"id"`
}

func FromFile(filePath string) Hint {
	jsonBytes, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}
	return FromJson(string(jsonBytes))
}

func FromJson(content string) Hint {
	var hint Hint
	err := json.Unmarshal([]byte(content), &hint)
	if err != nil {
		panic(err)
	}
	return hint
}
