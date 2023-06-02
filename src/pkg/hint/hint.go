package hint

import (
	"fmt"
	load "src/pkg/utils"
)

type (
	Hint struct {
		MongoId     string            `json:"_id,omitempty" bson:"_id,omitempty"`
		Hints       []HintElement     `json:"hints" bson:"hints"`
		HintId      HintId            `json:"id" bson:"id"`
		Type        string            `json:"type" bson:"itemType"`
		Description map[string]string `json:"description" bson:"description"`
	}

	HintUpdateContent struct {
		HintId      HintId            `json:"id" bson:"id"`
		Hints       []HintElement     `json:"hints" bson:"hints"`
		Type        string            `json:"type" bson:"itemType"`
		Description map[string]string `json:"description" bson:"description"`
	}
)

func FromFile(filePath string) (Hint, error) {
	return load.FromFile[Hint](filePath)
}

func FromJson(content []byte) (Hint, error) {
	return load.FromJson[Hint](content)
}

func (h Hint) CheckRequiredFields() error {
	var missingFields []string
	if h.HintId.PageLocation == "" {
		missingFields = append(missingFields, "id.pageLocation")
	}
	if h.HintId.StartElementClick == "" {
		missingFields = append(missingFields, "id.startElementClick")
	}
	if h.Type == "" {
		missingFields = append(missingFields, "itemType")
	}
	if len(h.Description) == 0 {
		missingFields = append(missingFields, "description (at least one language)")
	}
	checkHintElements(h.Hints, &missingFields)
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

func (h Hint) ErrParsing(err error) error {
	return fmt.Errorf("error parsing hint: %w", err)
}

func (h Hint) DropDBId() HintUpdateContent {
	return HintUpdateContent{
		HintId:      h.HintId,
		Hints:       h.Hints,
		Type:        h.Type,
		Description: h.Description,
	}
}
