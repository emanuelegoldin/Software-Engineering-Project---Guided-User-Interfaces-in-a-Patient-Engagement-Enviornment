package hint

import (
	"fmt"
	"src/pkg/structs"
	load "src/pkg/utils"
)

type (
	Hint struct {
		HintId      structs.Id    `json:"id"`
		Name        string        `json:"name"`
		Description string        `json:"description"`
		Hints       []HintElement `json:"hints"`
		Type        string        `json:"type"`
	}

	HintInfo struct {
		Id          structs.Id `json:"id"`
		Name        string     `json:"name"`
		Description string     `json:"description"`
	}
)

func (hint Hint) GenerateIntroJSCode(languageCode string) (string, error) {
	introJSHintElements, err := getIntroJSHintElementsFromHint(&hint, languageCode)

	if err != nil {
		return "", err
	}
	introJSHint := generateInternalIntroJSHintRepresentation(&hint, introJSHintElements)

	// Generate the JavaScript code using a template
	tmpl, err := loadIntroJSGenerationTemplate()

	if err != nil {
		return "", err
	}

	jsCode, err := executeIntroJSTemplate(tmpl, introJSHint)

	if err != nil {
		return "", err
	}

	return jsCode.String(), nil
}

func FromFile(filePath string) (Hint, error) {
	return load.FromFile[Hint](filePath)
}

func FromJson(content []byte) (Hint, error) {
	return load.FromJson[Hint](content)
}

func (hint Hint) CheckRequiredFields() error {
	var missingFields []string
	if hint.HintId.PageLocation == "" {
		missingFields = append(missingFields, "id.pageLocation")
	}
	if hint.HintId.StartElementClick == "" {
		missingFields = append(missingFields, "id.startElementClick")
	}
	if hint.Type == "" {
		missingFields = append(missingFields, "itemType")
	}
	if hint.Name == "" {
		missingFields = append(missingFields, "name for the hints is missing")
	}
	if hint.Description == "" {
		missingFields = append(missingFields, "description for the hints is missing")
	}
	checkHintElements(hint.Hints, &missingFields)
	if len(missingFields) > 0 {
		return fmt.Errorf("missing information in fields '%v'", missingFields)
	}
	return nil
}

func checkHintElements(hints []HintElement, missingFields *[]string) {
	for i, hint := range hints {
		if hint.ElementSelector == "" {
			*missingFields = append(*missingFields, fmt.Sprintf("hint[%d].elementSelector", i))
		}
		if len(hint.Title) == 0 {
			*missingFields = append(*missingFields, fmt.Sprintf("hint[%d].title (at least one language)", i))
		}
		if len(hint.Description) == 0 {
			*missingFields = append(*missingFields, fmt.Sprintf("hint[%d].description (at least one language)", i))
		}
		if hint.Position == "" {
			*missingFields = append(*missingFields, fmt.Sprintf("hint[%d].position", i))
		}
	}
}

func (hint Hint) ErrParsing(err error) error {
	return fmt.Errorf("error parsing hint: %w", err)
}
