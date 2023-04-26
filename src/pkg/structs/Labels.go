package structs

type Labels struct {
	NextLabel string `json:"next"`
	PrevLabel string `json:"prev"`
	DoneLabel string `json:"done"`
}
