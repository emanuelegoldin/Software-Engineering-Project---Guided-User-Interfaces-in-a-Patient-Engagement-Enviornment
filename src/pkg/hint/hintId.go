package hint

type HintId struct {
	PageLocation      string `json:"page-location" bson:"pageLocation"`
	StartElementClick string `json:"start-element-click" bson:"startElement"`
}
