/*	TODO: create expected intermidiate results;
*	test edge cases:
*		- Update non-existent field in an existing document
*		- Update non-existent document
*		- Update with invalid value
*		- Store invalid document
 */
package database_test

import (
	"errors"
	"fmt"
	"reflect"
	"sort"
	"testing"

	. "src/internal/databaseMongo"
	db "src/pkg/db"
	"src/pkg/hint"
	"src/pkg/workflow"

	"github.com/google/go-cmp/cmp"
)

const (
	workflowPageLocation = "/group/patient-portal/health-record"
	workflowStartElement = "guidanceStart"
	hintPageLocation     = "location"
	hintStartElement     = "start-element"

	expected = "./dummies/expected"
)

var (
	expectedLanguageResultPath func(string, string) string = func(entity, lang string) string {
		return fmt.Sprintf("%s/%s-%s.json", expected, entity, lang)
	}

	pathsToValidWorkflow = []string{
		"./dummies/storedWorkflow.json",
		"../workflows/physician-overview-search-criteria.json",
		"../workflows/patient-healthcare-provideres.json",
	}

	pathsToValidHint = []string{
		"./dummies/storedHint.json",
		"../hints/physician-laboratory-hints.json",
		"../hints/patient-documents-hints.json",
	}

	c db.DB

	storedWorkflows     = []workflow.Workflow{}
	storedHints         = []hint.Hint{}
	storedWorkflowsInfo = []workflow.WorkflowInfo{}
	storedHintsInfo     = []hint.HintInfo{}
)

func cleanUpWorkflow(id workflow.WorkflowId) {
	c.DeleteWorkflow(id)
}

func cleanUpHint(id hint.HintId) {
	c.DeleteHint(id)
}

func init() {
	c = NewClient()
	for _, path := range pathsToValidWorkflow {
		w, _ := workflow.FromFile(path)
		storedWorkflows = append(storedWorkflows, w)
		storedWorkflowsInfo = append(storedWorkflowsInfo, workflow.WorkflowInfo{Id: w.WorkflowId, Name: w.Name, Description: w.Description})
	}
	sort.Slice(storedWorkflows, func(i, j int) bool {
		return storedWorkflows[i].DBId < storedWorkflows[j].DBId
	})
	sort.Slice(storedWorkflowsInfo, func(i, j int) bool {
		return storedWorkflowsInfo[i].Id.PageLocation < storedWorkflowsInfo[j].Id.PageLocation
	})
	for _, path := range pathsToValidHint {
		h, _ := hint.FromFile(path)
		storedHints = append(storedHints, h)
		storedHintsInfo = append(storedHintsInfo, hint.HintInfo{Id: h.HintId, Description: h.Description})
	}
	sort.Slice(storedHints, func(i, j int) bool {
		return storedHints[i].DBId < storedHints[j].DBId
	})
	sort.Slice(storedHintsInfo, func(i, j int) bool {
		return storedHintsInfo[i].Id.PageLocation < storedHintsInfo[j].Id.PageLocation
	})
}

func TestConnection(t *testing.T) {
	if err := c.Connect(); err != nil {
		t.Errorf("Connection failed: %v", err)
	}
}

func TestSuiteDbInteractions(t *testing.T) {

	// Init
	c.Connect()

	// Tests
	t.Run("Store valid workflow", testStoreValidWorkflowIntoDb)
	t.Run("Store valid hints", testStoreValidHintsIntoDb)
	t.Run("Get existing workflow (by id)", testGetExistingWorkflowById)
	t.Run("Get existing workflow (by id and language)", testGetExistingWorkflowByIdAndLanguageFromDb)
	t.Run("Get existing hint (by id)", testGetExistingHintById)
	t.Run("Get existing hints (by id and language)", testGetExistingHintByIdAndLanguageFromDb)
	t.Run("Store workflow with already existing id should fail", testStoreAlreadyExistingWorkflowShouldError)
	t.Run("Store hint with already existing id should fail", testStoreAlreadyExistingHintShouldError)
	t.Run("Try to get a non-existing workflow (by id)", testGetNonExistingWorkflowByIdFromDb)
	t.Run("Try to get a non-existing workflow (by id and language)", testGetNonExistingWorkflowByIdAndLanguage)
	t.Run("Try to get a non-existing hint (by id)", testGetNonExistingHintByIdFromDb)
	t.Run("Try to get a non-existing hint (by id and language)", testGetNonExistingHintByIdAndLanguage)
	t.Run("Get all workflows", testGetAllWorkflowsFromDb)
	t.Run("Get all hints", testGetAllHintsFromDb)
	t.Run("Get all workflows info", testGetAllStoredWorkflowsInfoFromDb)
	t.Run("Get all hints info", testGetAllStoredHintsInfoFromDb)
	t.Run("Update workflow", testReplaceExistingWorkflow)
	t.Run("Update hint", testReplaceExistingHint)
	t.Run("Update non-existing workflow should fail", testReplaceNonExistingWorkflowShouldError)
	t.Run("Update non-existing hint should fail", testReplaceNonExistingHintShouldError)
	t.Run("Get workflow by id and language with invalid language should fail", testGetWorkflowByIdAndInvalidLanguageShouldError)
	t.Run("Get hint by id and language with invalid language should fail", testGetHintByIdAndInvalidLanguageShouldError)
	t.Run("Delete workflows", testDeleteExistingWorkflowsFromDb)
	t.Run("Delete hints", testDeleteExistingHintsFromDb)

	t.Cleanup(func() {
		for _, workflow := range storedWorkflows {
			cleanUpWorkflow(workflow.WorkflowId)
		}
		for _, hint := range storedHints {
			cleanUpHint(hint.HintId)
		}
	})

	c.CloseConnection()
}

func testStoreValidWorkflowIntoDb(t *testing.T) {

	for idx, workflow := range storedWorkflows {
		err := c.CreateWorkflow(workflow)
		if err != nil {
			t.Fatalf("Create workflow from file %s failed: %+v", pathsToValidWorkflow[idx], err)
		}
	}

}

func testStoreValidHintsIntoDb(t *testing.T) {
	for idx, hint := range storedHints {
		err := c.CreateHint(hint)
		if err != nil {
			t.Fatalf("Create hint from file %s failed: %+v", pathsToValidHint[idx], err)
		}
	}
}

func testGetExistingWorkflowByIdAndLanguageFromDb(t *testing.T) {
	en, _ := workflow.FromFile(expectedLanguageResultPath("workflow", "en"))
	it, _ := workflow.FromFile(expectedLanguageResultPath("workflow", "it"))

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
		got, err := c.GetWorkflowByIdAndLanguage(tc.id, tc.language)
		if err != nil {
			t.Fatalf("LoadWorkflow failed: %+v", err)
		}
		if !reflect.DeepEqual(got, tc.want) {
			difference := cmp.Diff(tc.want, got)
			t.Errorf("(-want, +got):\n%s", difference)
		}
	}
}

func testGetExistingHintByIdAndLanguageFromDb(t *testing.T) {
	en, _ := hint.FromFile(expectedLanguageResultPath("hint", "en"))
	it, _ := hint.FromFile(expectedLanguageResultPath("hint", "it"))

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
		got, err := c.GetHintByIdAndLanguage(tc.id, tc.language)
		if err != nil {
			t.Fatalf("LoadHintsByPage failed: %+v", err)

		}
		if !reflect.DeepEqual(got, tc.want) {
			difference := cmp.Diff(tc.want, got)
			t.Errorf("(-want, +got):\n%s", difference)
		}
	}
}

func testGetNonExistingWorkflowByIdFromDb(t *testing.T) {
	id := workflow.WorkflowId{
		PageLocation:      "not-existing",
		StartElementClick: "not-existing",
	}
	_, err := c.GetWorkflowById(id)
	if !errors.Is(err, ErrDocumentNotFound) {
		t.Fatalf("LoadWorkflow should have failed with ErrDocumentNotFound, got: %+v", err)
	}
}

func testGetNonExistingHintByIdFromDb(t *testing.T) {
	id := hint.HintId{
		PageLocation:      "not-existing",
		StartElementClick: "not-existing",
	}
	_, err := c.GetHintById(id)
	if !errors.Is(err, ErrDocumentNotFound) {
		t.Fatalf("LoadWorkflow should have failed with ErrDocumentNotFound, got: %+v", err)
	}
}

func testStoreAlreadyExistingWorkflowShouldError(t *testing.T) {
	err := c.CreateWorkflow(storedWorkflows[0])
	if !errors.Is(err, ErrDocumentAlreadyExists) {
		t.Fatalf("StoreWorkflow failed: %+v", err)
	}
}

func testStoreAlreadyExistingHintShouldError(t *testing.T) {
	err := c.CreateHint(storedHints[0])
	if !errors.Is(err, ErrDocumentAlreadyExists) {
		t.Fatalf("StoreWorkflow failed: %+v", err)
	}
}

func testGetAllWorkflowsFromDb(t *testing.T) {
	got, err := c.GetAllWorkflows()
	if err != nil {
		t.Fatalf("GetAllWorkflows failed: %+v", err)
	}
	sort.Slice(got, func(i, j int) bool {
		return got[i].DBId < got[j].DBId
	})
	if !reflect.DeepEqual(storedWorkflows, got) {
		difference := cmp.Diff(storedWorkflows, got)
		t.Errorf("(-want, +got):\n%s", difference)
	}
}

func testGetAllHintsFromDb(t *testing.T) {
	got, err := c.GetAllHints()
	if err != nil {
		t.Fatalf("GetAllHints failed: %+v", err)
	}
	sort.Slice(got, func(i, j int) bool {
		return got[i].DBId < got[j].DBId
	})
	if !reflect.DeepEqual(storedHints, got) {
		difference := cmp.Diff(storedHints, got)
		t.Errorf("(-want, +got):\n%s", difference)
	}
}

func testGetAllStoredWorkflowsInfoFromDb(t *testing.T) {
	got, err := c.GetAllWorkflowsInfo()
	if err != nil {
		t.Fatalf("GetAllStoredWorkflowsInfo failed: %+v", err)
	}
	sort.Slice(got, func(i, j int) bool {
		return got[i].Id.PageLocation < got[j].Id.PageLocation
	})
	if !reflect.DeepEqual(storedWorkflowsInfo, got) {
		difference := cmp.Diff(storedWorkflowsInfo, got)
		t.Errorf("(-want, +got):\n%s", difference)
	}
}

func testGetAllStoredHintsInfoFromDb(t *testing.T) {
	got, err := c.GetAllHintsInfo()
	if err != nil {
		t.Fatalf("GetAllStoredHintsInfo failed: %+v", err)
	}
	sort.Slice(got, func(i, j int) bool {
		return got[i].Id.PageLocation < got[j].Id.PageLocation
	})
	if !reflect.DeepEqual(storedHintsInfo, got) {
		difference := cmp.Diff(storedHintsInfo, got)
		t.Errorf("(-want, +got):\n%s", difference)
	}
}

func testGetExistingWorkflowById(t *testing.T) {
	got, err := c.GetWorkflowById(storedWorkflows[0].WorkflowId)
	if err != nil {
		t.Fatalf("GetWorkflowById failed: %+v", err)
	}
	if !reflect.DeepEqual(storedWorkflows[0], got) {
		difference := cmp.Diff(storedWorkflows[0], got)
		t.Errorf("(-want, +got):\n%s", difference)
	}
}

func testGetNonExistingWorkflowByIdAndLanguage(t *testing.T) {
	id := workflow.WorkflowId{
		PageLocation:      "not-existing",
		StartElementClick: "not-existing",
	}
	_, err := c.GetWorkflowByIdAndLanguage(id, "en")
	if !errors.Is(err, ErrDocumentNotFound) {
		t.Fatalf("GetWorkflowById should have failed with ErrDocumentNotFound, got: %+v", err)
	}
}

func testGetExistingHintById(t *testing.T) {
	got, err := c.GetHintById(storedHints[0].HintId)
	if err != nil {
		t.Fatalf("GetHintById failed: %+v", err)
	}
	if !reflect.DeepEqual(storedHints[0], got) {
		difference := cmp.Diff(storedHints[0], got)
		t.Errorf("(-want, +got):\n%s", difference)
	}
}

func testGetNonExistingHintByIdAndLanguage(t *testing.T) {
	id := hint.HintId{
		PageLocation:      "not-existing",
		StartElementClick: "not-existing",
	}
	_, err := c.GetHintByIdAndLanguage(id, "en")
	if !errors.Is(err, ErrDocumentNotFound) {
		t.Fatalf("GetHintById should have failed with ErrDocumentNotFound, got: %+v", err)
	}
}

func testDeleteExistingWorkflowsFromDb(t *testing.T) {
	for _, workflow := range storedWorkflows {
		err := c.DeleteWorkflow(workflow.WorkflowId)
		if err != nil {
			t.Fatalf("DeleteWorkflow failed: %+v", err)
		}
	}
}

func testReplaceExistingWorkflow(t *testing.T) {
	workflow := storedWorkflows[0]
	workflow.Name["en"] = "new name"
	err := c.ReplaceWorkflow(workflow)
	if err != nil {
		t.Fatalf("ReplaceWorkflow failed: %+v", err)
	}
	got, _ := c.GetWorkflowById(workflow.WorkflowId)
	if !reflect.DeepEqual(workflow, got) {
		difference := cmp.Diff(workflow, got)
		t.Errorf("(-want, +got):\n%s", difference)
	}
}

func testReplaceNonExistingWorkflowShouldError(t *testing.T) {
	workflow := storedWorkflows[0]
	workflow.WorkflowId.PageLocation = "not-existing"
	err := c.ReplaceWorkflow(workflow)
	if !errors.Is(err, ErrDocumentNotFound) {
		t.Fatalf("ReplaceWorkflow should have failed with ErrDocumentNotFound, got: %+v", err)
	}
}

func testReplaceExistingHint(t *testing.T) {
	hint := storedHints[0]
	hint.Description["en"] = "new description"
	err := c.ReplaceHint(hint)
	if err != nil {
		t.Fatalf("ReplaceHint failed: %+v", err)
	}
	got, _ := c.GetHintById(hint.HintId)
	if !reflect.DeepEqual(hint, got) {
		difference := cmp.Diff(hint, got)
		t.Errorf("(-want, +got):\n%s", difference)
	}
}

func testGetWorkflowByIdAndInvalidLanguageShouldError(t *testing.T) {
	_, err := c.GetWorkflowByIdAndLanguage(storedWorkflows[0].WorkflowId, "not-existing")
	if !errors.Is(err, ErrLanguageNotFound) {
		t.Fatalf("GetWorkflowByIdAndLanguage should have failed with ErrLanguageNotFound, got: %+v", err)
	}
}

func testGetHintByIdAndInvalidLanguageShouldError(t *testing.T) {
	_, err := c.GetHintByIdAndLanguage(storedHints[0].HintId, "not-existing")
	if !errors.Is(err, ErrLanguageNotFound) {
		t.Fatalf("GetHintByIdAndLanguage should have failed with ErrLanguageNotFound, got: %+v", err)
	}
}

func testReplaceNonExistingHintShouldError(t *testing.T) {
	hint := storedHints[0]
	hint.HintId.PageLocation = "not-existing"
	err := c.ReplaceHint(hint)
	if !errors.Is(err, ErrDocumentNotFound) {
		t.Fatalf("ReplaceHint should have failed with ErrDocumentNotFound, got: %+v", err)
	}
}

func testDeleteExistingHintsFromDb(t *testing.T) {
	for _, hint := range storedHints {
		err := c.DeleteHint(hint.HintId)
		if err != nil {
			t.Fatalf("DeleteHint failed: %+v", err)
		}
	}
}
