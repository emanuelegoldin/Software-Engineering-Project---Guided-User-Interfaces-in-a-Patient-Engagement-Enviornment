package utils

import (
	"encoding/json"
	"os"
)

func FromFile[Output any](filePath string) Output {
	jsonBytes, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}
	return FromJson[Output](jsonBytes)
}

func FromJson[Output any](content []byte) (o Output) {
	err := json.Unmarshal([]byte(content), &o)
	if err != nil {
		panic(err)
	}
	return
}
