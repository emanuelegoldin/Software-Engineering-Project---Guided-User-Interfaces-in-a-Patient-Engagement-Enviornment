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
	exists, err := c.doesWorkflowExist(w.WorkflowId)
	if err != nil {
		return fmt.Errorf("error checking if document exists: %w", err)
	}
	if exists {
		return ErrDocumentAlreadyExists
	}
	_, err = c.Collections.Workflows.InsertOne(context.Background(), w)
	return err
}

func (c *Client) CreateHint(h hint.Hint) (err error) {
	exists, err := c.doHintsExist(h.HintId)
	if err != nil {
		return fmt.Errorf("error checking if document exists: %w", err)
	}
	if exists {
		return ErrDocumentAlreadyExists
	}
	_, err = c.Collections.Hints.InsertOne(context.Background(), h)
	return
}

func doesDocumentExists(coll *mongo.Collection, pageLocation, startElement string) (bool, error) {
	var res bson.M
	err := coll.FindOne(context.Background(), matchId(pageLocation, startElement)).Decode(&res)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return false, nil
		} else {
			return false, err
		}
	}
	return true, nil
}

func (c *Client) doesWorkflowExist(id structs.Id) (bool, error) {
	return doesDocumentExists(c.Collections.Workflows, id.PageLocation, id.StartElementClick)
}

func (c *Client) doHintsExist(id structs.Id) (bool, error) {
	return doesDocumentExists(c.Collections.Hints, id.PageLocation, id.StartElementClick)
}

// Get methods

func (c *Client) GetAllWorkflows() (w []workflow.Workflow, err error) {
	w, err = getMultipleDocuments[workflow.Workflow](
		c.Collections.Workflows,
		bson.D{},
		options.Find().SetSort(sortDocumentsByPageLocation()))
	return
}

func (c *Client) GetAllWorkflowsInfo() (workflowsInfo []workflow.WorkflowInfo, err error) {
	workflowsInfo, err = getMultipleDocuments[workflow.WorkflowInfo](
		c.Collections.Workflows,
		bson.D{},
		options.Find().SetProjection(projectDocumentInfo()))
	return
}

func (c *Client) GetWorkflowById(id structs.Id) (w workflow.Workflow, err error) {
	w, err = getSingleDocument[workflow.Workflow](
		c.Collections.Workflows,
		matchId(id.PageLocation, id.StartElementClick),
		options.FindOne())
	return
}

func (c *Client) GetWorkflowByIdAndLanguage(id structs.Id, lang string) (w workflow.Workflow, err error) {
	w, err = getSingleDocument[workflow.Workflow](
		c.Collections.Workflows,
		matchId(id.PageLocation, id.StartElementClick),
		options.FindOne().SetProjection(projectWorkflowLanguage(lang)))
	if w.Steps != nil && len(w.Steps[0].Description) == 0 {
		return w, ErrLanguageNotFound
	}
	return
}

func (c *Client) GetAllHints() (hints []hint.Hint, err error) {
	hints, err = getMultipleDocuments[hint.Hint](
		c.Collections.Hints,
		bson.D{},
		options.Find().SetSort(sortDocumentsByPageLocation()))
	return
}

func (c *Client) GetAllHintsInfo() (hintsInfo []hint.HintInfo, err error) {
	hintsInfo, err = getMultipleDocuments[hint.HintInfo](
		c.Collections.Hints,
		bson.D{},
		options.Find().SetProjection(projectDocumentInfo()))
	return
}

func (c *Client) GetHintById(id structs.Id) (w hint.Hint, err error) {
	w, err = getSingleDocument[hint.Hint](
		c.Collections.Hints,
		matchId(id.PageLocation, id.StartElementClick),
		options.FindOne())
	return
}

func (c *Client) GetHintByIdAndLanguage(id structs.Id, lang string) (h hint.Hint, err error) {
	h, err = getSingleDocument[hint.Hint](
		c.Collections.Hints,
		matchId(id.PageLocation, id.StartElementClick),
		options.FindOne().SetProjection(projectHintsLanguage(lang)))
	if h.Hints != nil && len(h.Hints[0].Description) == 0 {
		return h, ErrLanguageNotFound
	}
	return
}

func getSingleDocument[Doc database.ReturnedStructure](coll *mongo.Collection, filter bson.D, opt *options.FindOneOptions) (d Doc, err error) {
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

func getMultipleDocuments[Doc database.ReturnedStructure](coll *mongo.Collection, filter bson.D, opt *options.FindOptions) (docs []Doc, err error) {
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
	res, err := c.Collections.Workflows.ReplaceOne(context.Background(), matchId(w.WorkflowId.PageLocation, w.WorkflowId.StartElementClick), w)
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
	res, err := c.Collections.Hints.ReplaceOne(context.Background(), matchId(h.HintId.PageLocation, h.HintId.StartElementClick), h)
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
