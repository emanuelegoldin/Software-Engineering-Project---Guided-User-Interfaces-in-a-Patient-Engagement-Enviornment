package workflow

import (
	"fmt"
	"src/pkg/structs"
	load "src/pkg/utils"
)

type Replacement struct {
	OldId    structs.Id `json:"oldId"`
	Workflow Workflow   `json:"workflow"`
}

func (replacement Replacement) CheckRequiredFields() error {
	return replacement.Workflow.CheckRequiredFields()
}

func (replacement Replacement) ErrParsing(err error) error {
	return fmt.Errorf("error parsing replacement for workflow: %w", err)
}

func (replacement Replacement) GenerateIntroJSCode(languageCode string) (string, error) {
	return replacement.Workflow.GenerateIntroJSCode(languageCode)
}

func FromReplacementJson(content []byte) (Replacement, error) {
	return load.FromJson[Replacement](content)
}
