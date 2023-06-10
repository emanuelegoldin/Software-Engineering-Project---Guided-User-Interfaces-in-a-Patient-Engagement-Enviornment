package databaseMongo

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	. "src/internal/databaseMongo/collections"
	database "src/pkg/db"
	"src/pkg/hint"
	"src/pkg/structs"
	"src/pkg/workflow"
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

	Document interface {
		GetId() structs.Id
	}
)

const (
	WorkflowsCollection    = "workflows"
	HintsCollection        = "hints"
	Database               = "development_db"
	ConnectionTimeout      = 20 * time.Second
	QueryTimeout           = 10 * time.Second
	ConnectionStringEnvVar = "CONN_STR"
)

var (
	connectionString string

	ErrDocumentAlreadyExists = fmt.Errorf("document already exists")
	ErrDocumentNotFound      = fmt.Errorf("document not found")
	ErrDocumentNotModified   = fmt.Errorf("unable to update document")
	ErrLanguageNotFound      = fmt.Errorf("language not found")
)

func init() {
	connStr, ok := os.LookupEnv(ConnectionStringEnvVar)
	if !ok {
		fmt.Println("Connection string not provided: setting host to localhost...")
		connStr = "mongodb://admin:admin@localhost:27017"
	}
	connectionString = connStr
}

func NewClient() database.DB {
	return &Client{}
}

// Connect methods

func (c *Client) Connect() (err error) {
	fmt.Printf("Connecting to %s ... \n", connectionString)
	ctx, cancel := context.WithTimeout(context.Background(), ConnectionTimeout)
	defer cancel()
	c.MongoClient, err = mongo.Connect(ctx, options.Client().ApplyURI(connectionString))
	if err != nil {
		return
	}
	c.MongoDatabase = c.MongoClient.Database(Database)
	c.Collections.Workflows = c.MongoDatabase.Collection(WorkflowsCollection)
	c.Collections.Hints = c.MongoDatabase.Collection(HintsCollection)
	return
}

func (c *Client) CloseConnection() {
	if c == nil {
		return
	}

	err := c.MongoClient.Disconnect(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Connection to MongoDB closed.")
}

// Create methods

func (c *Client) CreateWorkflow(w workflow.Workflow) error {
	return createSingleDocument(c.Collections.Workflows, WorkflowToDBRepresentation(w))
}

func (c *Client) CreateHint(h hint.Hint) (err error) {
	return createSingleDocument(c.Collections.Hints, HintToDBRepresentation(h))
}

func createSingleDocument[doc Document](coll *mongo.Collection, document doc) error {
	exists, err := doesDocumentExists(coll, document.GetId())
	if err != nil {
		return fmt.Errorf("error checking if document exists: %w", err)
	}
	if exists {
		return ErrDocumentAlreadyExists
	}
	_, err = coll.InsertOne(context.Background(), document)
	return err
}

func doesDocumentExists(coll *mongo.Collection, id structs.Id) (bool, error) {
	var res bson.M
	err := coll.FindOne(context.Background(), matchId(id.PageLocation, id.StartElementClick)).Decode(&res)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return false, nil
		} else {
			return false, err
		}
	}
	return true, nil
}

// Get methods

func (c *Client) GetAllWorkflows() (w []workflow.Workflow, err error) {
	mongoWorkflows, err := getMultipleDocuments[MongoWorkflow](
		c.Collections.Workflows,
		bson.D{},
		options.Find().SetSort(sortDocumentsByPageLocation()))
	if err != nil {
		return
	}
	w = WorkflowSliceFromDBRepresentation(mongoWorkflows)
	return
}

func (c *Client) GetAllWorkflowsInfo() (workflowsInfo []workflow.WorkflowInfo, err error) {
	mongoWorkflowsInfo, err := getMultipleDocuments[MongoWorkflowInfo](
		c.Collections.Workflows,
		bson.D{},
		options.Find().SetProjection(projectDocumentInfo()))
	if err != nil {
		return
	}
	workflowsInfo = WorkflowInfoSliceFromDBRepresentation(mongoWorkflowsInfo)
	return
}

func (c *Client) GetWorkflowById(id structs.Id) (w workflow.Workflow, err error) {
	mongoWorkflow, err := getSingleDocument[MongoWorkflow](
		c.Collections.Workflows,
		matchId(id.PageLocation, id.StartElementClick),
		options.FindOne())
	if err != nil {
		return
	}
	w = WorkflowFromDBRepresentation(mongoWorkflow)
	return
}

func (c *Client) WorkflowByIdExists(id structs.Id) (bool, error) {
	return doesDocumentExists(c.Collections.Workflows, id)
}

func (c *Client) GetWorkflowByIdAndLanguage(id structs.Id, lang string) (w workflow.Workflow, err error) {
	mongoWorkflow, err := getSingleDocument[MongoWorkflow](
		c.Collections.Workflows,
		matchId(id.PageLocation, id.StartElementClick),
		options.FindOne().SetProjection(projectWorkflowLanguage(lang)))
	if mongoWorkflow.Steps != nil && len(mongoWorkflow.Steps[0].Description) == 0 {
		return w, ErrLanguageNotFound
	}
	if err != nil {
		return
	}
	w = WorkflowFromDBRepresentation(mongoWorkflow)
	return
}

func (c *Client) GetAllHints() (hints []hint.Hint, err error) {
	mongoHints, err := getMultipleDocuments[MongoHint](
		c.Collections.Hints,
		bson.D{},
		options.Find().SetSort(sortDocumentsByPageLocation()))
	if err != nil {
		return
	}
	hints = HintSliceFromDBRepresentation(mongoHints)
	return
}

func (c *Client) GetAllHintsInfo() (hintsInfo []hint.HintInfo, err error) {
	mongoHintsInfo, err := getMultipleDocuments[MongoHintInfo](
		c.Collections.Hints,
		bson.D{},
		options.Find().SetProjection(projectDocumentInfo()))
	if err != nil {
		return
	}
	hintsInfo = HintInfoSliceFromDBRepresentation(mongoHintsInfo)
	return
}

func (c *Client) GetHintById(id structs.Id) (h hint.Hint, err error) {
	mongoHint, err := getSingleDocument[MongoHint](
		c.Collections.Hints,
		matchId(id.PageLocation, id.StartElementClick),
		options.FindOne())
	if err != nil {
		return
	}
	h = HintFromDBRepresentation(mongoHint)
	return
}

func (c *Client) GetHintByIdAndLanguage(id structs.Id, lang string) (h hint.Hint, err error) {
	mongoHint, err := getSingleDocument[MongoHint](
		c.Collections.Hints,
		matchId(id.PageLocation, id.StartElementClick),
		options.FindOne().SetProjection(projectHintsLanguage(lang)))
	if mongoHint.Hints != nil && len(mongoHint.Hints[0].Description) == 0 {
		return h, ErrLanguageNotFound
	}
	if err != nil {
		return
	}
	h = HintFromDBRepresentation(mongoHint)
	return
}

func getSingleDocument[Doc Document](coll *mongo.Collection, filter bson.D, opt *options.FindOneOptions) (d Doc, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), QueryTimeout)
	defer cancel()

	response := coll.FindOne(ctx, filter, opt)

	err = response.Decode(&d)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return d, ErrDocumentNotFound
		}
		return
	}
	return
}

func getMultipleDocuments[Doc Document](coll *mongo.Collection, filter bson.D, opt *options.FindOptions) (docs []Doc, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), QueryTimeout)
	defer cancel()

	cursor, err := coll.Find(ctx, filter, opt)
	if err != nil {
		return
	}
	defer func(cursor *mongo.Cursor, ctx context.Context) {
		err := cursor.Close(ctx)
		if err != nil {
			fmt.Println(err)
		}
	}(cursor, ctx)

	for cursor.Next(ctx) {
		var doc Doc
		err = cursor.Decode(&doc)
		if err != nil {
			if errors.Is(err, mongo.ErrNoDocuments) {
				return []Doc{}, ErrDocumentNotFound
			}
			return
		}
		docs = append(docs, doc)
	}
	return
}

// Set methods
func (c *Client) ReplaceWorkflow(w workflow.Workflow) error {
	res, err := c.Collections.Workflows.ReplaceOne(
		context.Background(),
		matchId(w.WorkflowId.PageLocation, w.WorkflowId.StartElementClick),
		DropWorkflowId(w))
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrDocumentNotFound
	}
	if res.ModifiedCount == 0 {
		return ErrDocumentNotModified
	}
	return err
}

func (c *Client) ReplaceHint(h hint.Hint) error {
	res, err := c.Collections.Hints.ReplaceOne(
		context.Background(),
		matchId(h.HintId.PageLocation, h.HintId.StartElementClick),
		DropHintId(h))
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrDocumentNotFound
	}
	if res.ModifiedCount == 0 {
		return ErrDocumentNotModified
	}
	return err
}

// Delete methods

func (c *Client) DeleteWorkflow(id structs.Id) error {
	_, err := c.Collections.Workflows.DeleteOne(context.Background(), matchId(id.PageLocation, id.StartElementClick))
	return err
}

func (c *Client) DeleteHint(id structs.Id) error {
	_, err := c.Collections.Hints.DeleteOne(context.Background(), matchId(id.PageLocation, id.StartElementClick))
	return err
}
