/*	TODO: create expected intermidiate results;
*	test edge cases:
*		- Update non-existent field in an existing document
*		- Update non-existent document
*		- Update with invalid value
*		- Store invalid document
 */
package database_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	. "src/internal/database"
	"src/pkg/hint"
	"src/pkg/workflow"

	"github.com/google/go-cmp/cmp"
)

const (
	workflowPageLocation = "/group/patient-portal/health-record"
	workflowStartElement = "#guidanceStart"
	hintPageLocation     = "location"
	hintStartElement     = "start-element"

	expected = "./dummies/expected"
)

var expectedResPath func(string, string) string = func(entity, lang string) string {
	return fmt.Sprintf("%s/%s-%s.json", expected, entity, lang)
}

var c = NewClient()

func TestSuiteDbInteractions(t *testing.T) {

	// Init
	c.Connect()
	w, _ := workflow.FromFile("./dummies/storedWorkflow.json")
	h, _ := hint.FromFile("./dummies/storedHint.json")
	c.StoreWorkflow(w)
	c.StoreHints(h)

	// Tests
	t.Run("Ping database", testConnection)
	t.Run("Get existing workflow", testReadExistingWorkflowFromDb)
	t.Run("Get existing hints", testReadExistingHintsFromDb)
	t.Run("Store valid workflow", testStoreValidWorkflowIntoDb)
	t.Run("Store valid hints", testStoreValidHintsIntoDb)
	t.Run("Store document with already existing id", testStoreAlreadyExistingDocumentShouldError)
	t.Run("Update workflow", testUpdateExistingFieldInExistingWorkflow)
	t.Run("Update hints", testUpdateExistingFieldInExistingHints)
	t.Run("Get all workflow of a given page", testRetrieveAllWorkflowOfAnExistingPage)
	t.Run("Get all hints of a given page", testRetrieveAllHintsOfAnExistingPage)

	// Clean up
	c.DeleteWorkflow(w.WorkflowId)
	c.DeleteHints(h.HintId)
	c.MongoClient.Disconnect(context.Background())
}

func testConnection(t *testing.T) {
	err := c.MongoClient.Ping(context.TODO(), nil)
	if err != nil {
		t.Errorf("Ping failed: %v", err)
	}
}

func testReadExistingWorkflowFromDb(t *testing.T) {
	en, _ := workflow.FromFile(expectedResPath("workflow", "en"))
	it, _ := workflow.FromFile(expectedResPath("workflow", "it"))

	testCases := []struct {
		id       workflow.WorkflowId
		language string
		want     workflow.Workflow
	}{
		{
			id: workflow.WorkflowId{
				PageLocation:      workflowPageLocation,
				StartElementClick: workflowStartElement,
			},
			language: "en",
			want:     en,
		},
		{
			id: workflow.WorkflowId{
				PageLocation:      workflowPageLocation,
				StartElementClick: workflowStartElement,
			},
			language: "it",
			want:     it,
		},
	}
	for _, tc := range testCases {
		got, err := c.LoadLanguageSpecificVersionOfWorkflow(tc.id, tc.language)
		if err != nil {
			t.Fatalf("LoadWorkflow failed: %+v", err)
		}
		if !reflect.DeepEqual(got, tc.want) {
			difference := cmp.Diff(tc.want, got)
			t.Errorf("(-want, +got):\n%s", difference)
		}
	}
}

func testReadExistingHintsFromDb(t *testing.T) {
	en, _ := hint.FromFile(expectedResPath("hint", "en"))
	it, _ := hint.FromFile(expectedResPath("hint", "it"))

	testCases := []struct {
		id       hint.HintId
		language string
		want     hint.Hint
	}{
		{
			id: hint.HintId{
				PageLocation:      hintPageLocation,
				StartElementClick: hintStartElement,
			},
			language: "en",
			want:     en,
		},
		{
			id: hint.HintId{
				PageLocation:      hintPageLocation,
				StartElementClick: hintStartElement,
			},
			language: "it",
			want:     it,
		},
	}
	for _, tc := range testCases {
		got, err := c.LoadHint(tc.id, tc.language)
		if err != nil {
			t.Fatalf("LoadHintsByPage failed: %+v", err)

		}
		if !reflect.DeepEqual(got, tc.want) {
			difference := cmp.Diff(tc.want, got)
			t.Errorf("(-want, +got):\n%s", difference)
		}
	}
}

func testStoreValidWorkflowIntoDb(t *testing.T) {
	w, err := workflow.FromFile("../../tests/workflows/physician-overview-search-criteria.json")
	if err != nil {
		t.Fatalf("workflow.FromFile failed: %+v", err)
	}
	err = c.StoreWorkflow(w)
	if err != nil {
		t.Fatalf("StoreWorkflow failed: %+v", err)
	}
	c.DeleteWorkflow(w.WorkflowId)
}

func testStoreValidHintsIntoDb(t *testing.T) {
	h, err := hint.FromFile("../../tests/hints/physician-laboratory-hints.json")
	if err != nil {
		t.Fatalf("FromFile failed: %+v", err)
	}
	err = c.StoreHints(h)
	if err != nil {
		t.Fatalf("StoreHints failed: %+v", err)
	}
	c.DeleteHints(h.HintId)
}

func testStoreAlreadyExistingDocumentShouldError(t *testing.T) {
	w, _ := workflow.FromFile("../../tests/workflows/physician-overview-search-criteria.json")
	h, _ := hint.FromFile("../../tests/hints/physician-laboratory-hints.json")

	c.StoreWorkflow(w)
	c.StoreHints(h)
	err := c.StoreWorkflow(w)
	if !errors.Is(err, ErrDocumentAlreadyExists) {
		t.Fatalf("StoreWorkflow failed: %+v", err)
	}
	err = c.StoreHints(h)
	if !errors.Is(err, ErrDocumentAlreadyExists) {
		t.Fatalf("StoreWorkflow failed: %+v", err)
	}
	c.DeleteWorkflow(w.WorkflowId)
	c.DeleteHints(h.HintId)
}

func testUpdateExistingFieldInExistingWorkflow(t *testing.T) {
	c.UpdateWorkflow(workflow.WorkflowId{PageLocation: workflowPageLocation, StartElementClick: workflowStartElement}, "name.en", "Workflow's new name")
	c.UpdateWorkflow(workflow.WorkflowId{PageLocation: workflowPageLocation, StartElementClick: workflowStartElement}, "name.en", "Workflow's name")
}

func testUpdateExistingFieldInExistingHints(t *testing.T) {
	c.UpdateHints(hint.HintId{PageLocation: hintPageLocation, StartElementClick: hintStartElement}, "description.en", "Hints new description")
	c.UpdateHints(hint.HintId{PageLocation: hintPageLocation, StartElementClick: hintStartElement}, "description.en", "Hints description")
}

func testRetrieveAllWorkflowOfAnExistingPage(t *testing.T) {
	en, _ := workflow.FromFile(expectedResPath("workflow", "en"))

	testCases := []struct {
		page     string
		language string
		want     []workflow.Workflow
	}{
		{
			page:     workflowPageLocation,
			language: "en",
			want:     []workflow.Workflow{en},
		},
	}
	for _, tc := range testCases {
		got, err := c.LoadWorkflowsByPage(tc.page, tc.language)
		if err != nil {
			t.Fatalf("LoadWorkflow failed: %+v", err)
		}
		if !reflect.DeepEqual(got, tc.want) {
			difference := cmp.Diff(tc.want, got)
			t.Errorf("(-want, +got):\n%s", difference)
		}
	}
}

func testRetrieveAllHintsOfAnExistingPage(t *testing.T) {
	en, _ := hint.FromFile(expectedResPath("hint", "en"))

	testCases := []struct {
		page     string
		language string
		want     []hint.Hint
	}{
		{
			page:     hintPageLocation,
			language: "en",
			want:     []hint.Hint{en},
		},
	}
	for _, tc := range testCases {
		got, err := c.LoadHintsByPage(tc.page, tc.language)
		if err != nil {
			t.Fatalf("LoadHint failed: %+v", err)
		}
		if !reflect.DeepEqual(got, tc.want) {
			difference := cmp.Diff(tc.want, got)
			t.Errorf("(-want, +got):\n%s", difference)
		}
	}
}
