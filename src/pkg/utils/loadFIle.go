package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
)

type (
	IntroEntity interface {
		CheckRequiredFields() error
		ErrParsing(error) error
	}
)

// TODO: variadic function to show all missing fields; format properly
var (
	ErrRequiredFieldMissing func(...string) error = func(field ...string) error {
		return fmt.Errorf("missing information in field '%s'", field)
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
