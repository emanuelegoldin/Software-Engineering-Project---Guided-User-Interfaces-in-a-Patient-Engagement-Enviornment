package collections

import (
	. "src/pkg/hint"
	"src/pkg/structs"
)

type MongoHint struct {
	Id          structs.Id         `json:"id" bson:"_id"`
	Name        string             `json:"name" bson:"name"`
	Description string             `json:"description" bson:"description"`
	Hints       []MongoHintElement `json:"hints" bson:"hints"`
	Type        string             `json:"type" bson:"itemType"`
}

type MongoHintElement struct {
	ElementSelector string            `bson:"elementSelector"`
	Title           map[string]string `bson:"title"`
	Description     map[string]string `bson:"description"`
	Position        HintPosition      `bson:"position"`
}

type MongoHintInfo struct {
	Id          structs.Id `bson:"_id"`
	Name        string     `bson:"name"`
	Description string     `bson:"description"`
}

type ReplaceHint struct {
	Name        string             `bson:"name"`
	Description string             `bson:"description"`
	Hints       []MongoHintElement `bson:"hints"`
	Type        string             `bson:"itemType"`
}

func HintSliceFromDBRepresentation(internal []MongoHint) []Hint {
	hintSlice := make([]Hint, len(internal))
	for i, hint := range internal {
		hintSlice[i] = HintFromDBRepresentation(hint)
	}
	return hintSlice
}

func HintToDBRepresentation(h Hint) MongoHint {
	return MongoHint{
		Id:          h.HintId,
		Name:        h.Name,
		Description: h.Description,
		Hints:       hintsToMongoHints(h.Hints),
		Type:        h.Type,
	}
}

func HintFromDBRepresentation(internal MongoHint) Hint {
	return Hint{
		HintId:      internal.Id,
		Name:        internal.Name,
		Description: internal.Description,
		Hints:       mongoHintsToHints(internal.Hints),
		Type:        internal.Type,
	}
}

func hintsToMongoHints(hints []HintElement) []MongoHintElement {
	mongoHints := make([]MongoHintElement, len(hints))
	for i, hint := range hints {
		mongoHints[i] = MongoHintElement{
			ElementSelector: hint.ElementSelector,
			Title:           hint.Title,
			Description:     hint.Description,
			Position:        hint.Position,
		}
	}
	return mongoHints
}

func mongoHintsToHints(mongoHints []MongoHintElement) []HintElement {
	hints := make([]HintElement, len(mongoHints))
	for i, mongoHint := range mongoHints {
		hints[i] = HintElement{
			ElementSelector: mongoHint.ElementSelector,
			Title:           mongoHint.Title,
			Description:     mongoHint.Description,
			Position:        mongoHint.Position,
		}
	}
	return hints
}

func (h MongoHint) GetId() structs.Id {
	return h.Id
}

func HintInfoSliceFromDBRepresentation(internal []MongoHintInfo) []HintInfo {
	hintInfoSlice := make([]HintInfo, len(internal))
	for i, hintInfo := range internal {
		hintInfoSlice[i] = HintInfoFromDBRepresentation(hintInfo)
	}
	return hintInfoSlice
}

func HintInfoFromDBRepresentation(internal MongoHintInfo) HintInfo {
	return HintInfo{
		Id:          internal.Id,
		Name:        internal.Name,
		Description: internal.Description,
	}
}

func (info MongoHintInfo) GetId() structs.Id {
	return info.Id
}

func DropHintId(hint Hint) ReplaceHint {
	return ReplaceHint{
		Name:        hint.Name,
		Description: hint.Description,
		Hints:       hintsToMongoHints(hint.Hints),
		Type:        hint.Type,
	}
}
