package database_test

import (
	"context"
	"testing"

	. "git.uibk.ac.at/c7031416/guided-ui-patient-portal/internal/database"
)

var c = NewClient()

func TestConnection(t *testing.T) {
	if err := c.Connect(); err != nil {
		t.Errorf("Connection failed: %v", err)
	}
	err := c.MongoClient.Ping(context.TODO(), nil)
	if err != nil {
		t.Errorf("Ping failed: %v", err)
	}
}

func TestReadExistingWorkflowFromDb(t *testing.T) {
	pageLocation := "/group/patient-portal/health-record"
	startElement := "#guidanceStart"
	c.Connect()
	_, err := c.LoadWorkflow(pageLocation, startElement)
	if err != nil {
		t.Fatalf("LoadWorkflow failed: %v", err)
	}
}

func TestReadExistingHintsFromDb(t *testing.T) {
	pageLocation := "location"
	startElement := "start-element"
	c.Connect()
	_, err := c.LoadHints(pageLocation, startElement)
	if err != nil {
		t.Fatalf("LoadHints failed: %v", err)
	}
}

func TestStoreValidDocumentIntoDb(t *testing.T) {

}
