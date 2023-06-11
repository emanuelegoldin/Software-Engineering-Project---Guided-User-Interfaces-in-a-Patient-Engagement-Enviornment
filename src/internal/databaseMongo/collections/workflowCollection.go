package collections

import (
	"src/pkg/structs"
	. "src/pkg/workflow"
)

type MongoWorkflow struct {
	Id          structs.Id          `bson:"_id"`
	Type        string              `bson:"itemType"`
	Name        string              `bson:"name"`
	Description string              `bson:"description"`
	Steps       []MongoWorkflowStep `bson:"steps"`
	Labels      structs.Labels      `bson:"labels"`
}

type MongoWorkflowStep struct {
	OnChange        string            `bson:"onChange"`
	ElementSelector string            `bson:"elementSelector"`
	Title           map[string]string `bson:"title,omitempty"`
	Description     map[string]string `bson:"description,omitempty"`
	Position        TooltipPosition   `bson:"position"`
	Step            int               `bson:"step"`
}

type MongoWorkflowInfo struct {
	Id          structs.Id `bson:"_id"`
	Name        string     `bson:"name"`
	Description string     `bson:"description"`
}

type ReplaceWorkflow struct {
	Type        string              `bson:"itemType"`
	Name        string              `bson:"name"`
	Description string              `bson:"description"`
	Steps       []MongoWorkflowStep `bson:"steps"`
	Labels      structs.Labels      `bson:"labels"`
}

func WorkflowSliceFromDBRepresentation(internal []MongoWorkflow) []Workflow {
	workflowSlice := make([]Workflow, len(internal))
	for i, workflow := range internal {
		workflowSlice[i] = WorkflowFromDBRepresentation(workflow)
	}
	return workflowSlice
}

func WorkflowToDBRepresentation(w Workflow) MongoWorkflow {
	return MongoWorkflow{
		Id:          w.WorkflowId,
		Name:        w.Name,
		Description: w.Description,
		Steps:       stepsToMongoSteps(w.Steps),
		Labels:      w.Labels,
		Type:        w.Type,
	}
}

func stepsToMongoSteps(steps []Step) []MongoWorkflowStep {
	mongoSteps := make([]MongoWorkflowStep, len(steps))
	for i, step := range steps {
		mongoSteps[i] = MongoWorkflowStep{
			OnChange:        step.OnChange,
			ElementSelector: step.ElementSelector,
			Title:           step.Title,
			Description:     step.Description,
			Position:        step.Position,
			Step:            step.Step,
		}
	}
	return mongoSteps
}

func WorkflowFromDBRepresentation(internal MongoWorkflow) Workflow {
	return Workflow{
		WorkflowId:  internal.Id,
		Name:        internal.Name,
		Description: internal.Description,
		Steps:       mongoStepsToSteps(internal.Steps),
		Labels:      internal.Labels,
		Type:        internal.Type,
	}
}

func mongoStepsToSteps(mongoWorkflowStep []MongoWorkflowStep) []Step {
	steps := make([]Step, len(mongoWorkflowStep))
	for i, mongoStep := range mongoWorkflowStep {
		steps[i] = Step{
			OnChange:        mongoStep.OnChange,
			ElementSelector: mongoStep.ElementSelector,
			Title:           mongoStep.Title,
			Description:     mongoStep.Description,
			Position:        mongoStep.Position,
			Step:            mongoStep.Step,
		}
	}
	return steps
}

func (m MongoWorkflow) GetId() structs.Id {
	return m.Id
}

func WorkflowFromInfoDBRepresentation(internal MongoWorkflowInfo) WorkflowInfo {
	return WorkflowInfo{
		Id:          internal.Id,
		Name:        internal.Name,
		Description: internal.Description,
	}
}

func WorkflowInfoSliceFromDBRepresentation(mongoWorkflowsInfo []MongoWorkflowInfo) []WorkflowInfo {
	workflowInfoSlice := make([]WorkflowInfo, len(mongoWorkflowsInfo))
	for i, mongoWorkflowInfo := range mongoWorkflowsInfo {
		workflowInfoSlice[i] = WorkflowFromInfoDBRepresentation(mongoWorkflowInfo)
	}
	return workflowInfoSlice
}

func (info MongoWorkflowInfo) GetId() structs.Id {
	return info.Id
}

func DropWorkflowId(w Workflow) ReplaceWorkflow {
	return ReplaceWorkflow{
		Type:        w.Type,
		Name:        w.Name,
		Description: w.Description,
		Steps:       stepsToMongoSteps(w.Steps),
		Labels:      w.Labels,
	}
}
