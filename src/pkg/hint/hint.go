package hint

import (
	"encoding/json"
	"os"
)

type Hint struct {
	HintId struct {
		PageLocation      string `json:"page-location"`
		StartElementClick string `json:"start-element-click"`
	} `json:"id"`
	Hints []HintElement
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
