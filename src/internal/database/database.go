package database

import (
	"context"
	"fmt"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	Hint "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/hint"
	Workflow "git.uibk.ac.at/c7031416/guided-ui-patient-portal/pkg/workflow"
)

type (
	Client struct {
		MongoClient   *mongo.Client
		MongoDatabase *mongo.Database
		Collections   struct {
			Workflows *mongo.Collection
			Hints     *mongo.Collection
		}
	}
)

var (
	connectionString string
	client           Client
)

func init() {
	connStr, ok := os.LookupEnv("CONN_STR")
	if !ok {
		connStr = "mongodb://admin:admin@localhost:27017"
	}
	connectionString = connStr
}

func (c *Client) Connect() (err error) {
	fmt.Printf("Connecting to %s ... \n", connectionString)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	c.MongoClient, err = mongo.Connect(ctx, options.Client().ApplyURI(connectionString))
	if err != nil {
		return
	}
	c.MongoDatabase = c.MongoClient.Database("development_db")
	c.Collections.Workflows = c.MongoDatabase.Collection("workflows")
	c.Collections.Hints = c.MongoDatabase.Collection("hints")
	return
}

func NewClient() *Client {
	return &client
}

// TODO: Implement the following functions

func (c *Client) LoadWorkflow(pageLocation string, startElement string) (workflow WorkflowDocument, err error) {
	ctx, _ := context.WithTimeout(context.Background(), 10*time.Second)
	aggCursor, err := c.Collections.Workflows.Aggregate(ctx, searchWorkflowPipeline(pageLocation, startElement))
	if err != nil {
		return
	}
	defer aggCursor.Close(ctx)
	for aggCursor.Next(ctx) {
		err = aggCursor.Decode(&workflow)
		if err != nil {
			return
		}
	}
	return
}

func (c *Client) LoadHints(pageLocation string, startElement string) (hints HintsDocument, err error) {
	ctx, _ := context.WithTimeout(context.Background(), 10*time.Second)
	cursor, err := c.Collections.Hints.Aggregate(ctx, searchHintPipeline(pageLocation, startElement))
	if err != nil {
		return
	}
	defer cursor.Close(ctx)
	for cursor.Next(ctx) {
		err = cursor.Decode(&hints)
		if err != nil {
			return
		}
	}
	fmt.Println(hints)
	return
}

func (c *Client) StoreWorkflow(w Workflow.Workflow) (err error) {
	return
}
func (c *Client) StoreHints(h Hint.Hint) (err error) {
	return
}

/* Need to create functions for
* 1. Add a language to a workflow description/title
* 2. Add a language to a hint description/title
 */
