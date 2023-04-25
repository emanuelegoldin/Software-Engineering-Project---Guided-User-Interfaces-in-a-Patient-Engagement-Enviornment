package database_test

import (
	"context"
	"testing"

	. "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/database"
)

func TestConnection(t *testing.T) {
	c := NewClient()
	if err := c.Connect(); err != nil {
		t.Errorf("Connection failed: %v", err)
	}
	err := c.Ping(context.TODO(), nil)
	if err != nil {
		t.Errorf("Ping failed: %v", err)
	}
}
