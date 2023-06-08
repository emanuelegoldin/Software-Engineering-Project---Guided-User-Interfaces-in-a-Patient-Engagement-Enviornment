package structs

type Id struct {
	PageLocation      string `json:"page-location" bson:"pageLocation"`
	StartElementClick string `json:"start-element-click" bson:"startElement"`
}
