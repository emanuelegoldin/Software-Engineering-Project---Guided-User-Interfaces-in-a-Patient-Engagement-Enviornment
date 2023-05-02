package database

import (
	"context"
	"fmt"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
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

	LanguageMap struct {
		Lang    string `bson:"lang"`
		Content string `bson:"content"`
	}

	Title       []LanguageMap
	Description []LanguageMap

	ID struct {
		PageLocation string `bson:"pageLocation"`
		StartElement string `bson:"startElement"`
	}

	WorkflowDocument struct {
		MongoID     primitive.ObjectID `bson:"_id"`
		WorkflowID  ID                 `bson:"id"`
		ItemType    string             `bson:"itemType"`
		Name        string             `bson:"name"`
		Description Description        `bson:"description"`
		Labels      struct {
			Next     string `bson:"next"`
			Previous string `bson:"previous"`
			Done     string `bson:"done"`
		} `bson:"labels"`
		Steps []struct {
			Step            int64  `bson:"step"`
			ElementSelector string `bson:"elementSelector"`
			Title           Title  `bson:"title"`
			Description     string `bson:"description"`
			Position        string `bson:"position"`
		} `bson:"steps"`
	}

	HintDoc struct {
		ElementSelector string `bson:"elementSelector"`
		Title           Title  `bson:"title"`
		Description     string `bson:"description"`
		Position        string `bson:"position"`
	}

	HintsDocument struct {
		MongoID     primitive.ObjectID `bson:"_id"`
		HintID      ID                 `bson:"id"`
		Type        string             `bson:"type"`
		Description Description        `bson:"description"`
		Hints       []HintDoc          `bson:"hints"`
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
	filter := bson.D{{Key: "pageLocation", Value: pageLocation}, {Key: "startElement", Value: startElement}}
	cursor, err := c.Collections.Workflows.Find(ctx, filter)
	if err != nil {
		return
	}
	defer cursor.Close(ctx)
	for cursor.Next(ctx) {
		err = cursor.Decode(&workflow)
		if err != nil {
			return
		}
	}
	return
}

func (c *Client) LoadHints(pageLocation string, startElement string) (hints HintsDocument, err error) {
	ctx, _ := context.WithTimeout(context.Background(), 10*time.Second)
	filter := bson.D{{Key: "pageLocation", Value: pageLocation}, {Key: "startElement", Value: startElement}}
	opts := options.Find().SetProjection(bson.D{{Key: "itemType", Value: 0}})
	cursor, err := c.Collections.Hints.Find(ctx, filter, opts)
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
