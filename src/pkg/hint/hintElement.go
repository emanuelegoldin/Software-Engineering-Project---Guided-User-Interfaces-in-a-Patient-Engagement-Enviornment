package hint

type HintElement struct {
	ElementSelector string            `json:"element-selector"`
	Title           map[string]string `json:"title"`
	Description     map[string]string `json:"description"`
	Position        HintPosition      `json:"position"`
	Step            int               `json:"step"`
}
