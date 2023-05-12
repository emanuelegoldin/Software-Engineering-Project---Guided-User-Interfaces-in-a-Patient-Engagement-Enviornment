package structs

// Labels is a struct that contains the labels for the buttons in the guided UI.
type Labels struct {
	NextLabel string `json:"next" bson:"next"`
	PrevLabel string `json:"prev" bson:"previous"`
	DoneLabel string `json:"done" bson:"done"`
}
