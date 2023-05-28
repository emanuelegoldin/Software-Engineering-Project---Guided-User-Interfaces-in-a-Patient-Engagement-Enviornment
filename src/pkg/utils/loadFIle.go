package utils

import (
	"bytes"
	"encoding/json"
	"os"
)

type (
	IntroEntity interface {
		CheckRequiredFields() error
		ErrParsing(error) error
		GenerateIntroJSCode(string) (string, error)
	}
)

func FromFile[Output IntroEntity](filePath string) (o Output, err error) {
	jsonBytes, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}
	return FromJson[Output](jsonBytes)
}

func FromJson[Output IntroEntity](content []byte) (o Output, err error) {
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&o)
	if err != nil {
		return o, o.ErrParsing(err)
	}
	err = o.CheckRequiredFields()
	return
}
