package hint

type HintElement struct {
	ElementSelector string            `json:"element-selector" bson:"elementSelector"`
	Title           map[string]string `json:"title" bson:"title"`
	Description     map[string]string `json:"description" bson:"description"`
	Position        HintPosition      `json:"position" bson:"position"`
}
