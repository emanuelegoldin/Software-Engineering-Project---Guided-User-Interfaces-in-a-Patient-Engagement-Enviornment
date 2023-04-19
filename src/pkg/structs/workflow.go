package structs

import (
	"fmt"
)

type Workflow struct {
	Name        string
	Description string
	Steps       []Step
}