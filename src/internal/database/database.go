package database

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"src/pkg/hint"
	workflows "src/pkg/workflow"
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
		workflows.Workflow | hint.Hint | WorkflowInfo | HintInfo
	}

	WorkflowInfo struct {
		Id          workflows.WorkflowId `json:"id" bson:"id"`
		Name        map[string]string    `json:"name" bson:"name"`
		Description map[string]string    `json:"description" bson:"description"`
	}

	HintInfo struct {
		Id          workflows.WorkflowId `json:"id" bson:"id"`
		Description map[string]string    `json:"description" bson:"description"`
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
	DBClient         Client

	ErrDocumentAlreadyExists = fmt.Errorf("document already exists")
	ErrDocumentNotFound      = fmt.Errorf("document not found")
	ErrDocumentNotModified   = fmt.Errorf("unable to update document")
)

func init() {
	connStr, ok := os.LookupEnv(ConnectionStringEnvVar)
	if !ok {
		fmt.Println("Connection string not provided: setting host to localhost...")
		connStr = "mongodb://admin:admin@localhost:27017"
	}
	connectionString = connStr
}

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

	err := c.MongoClient.Disconnect(context.TODO())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Connection to MongoDB closed.")
}

func NewClient() *Client {
	return &DBClient
}

func getSingleDocument[Doc Document](coll *mongo.Collection, filter bson.D, opt *options.FindOneOptions) (d Doc, err error) {
	// Set context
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
	// Set context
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

func (c *Client) LoadAllWorkflows() (w []workflows.Workflow, err error) {
	w, err = getMultipleDocuments[workflows.Workflow](
		c.Collections.Workflows,
		bson.D{},
		options.Find().SetSort(sortDocumentsByPageLocation()))
	return
}

func (c *Client) LoadWorkflow(id workflows.WorkflowId) (w workflows.Workflow, err error) {
	w, err = getSingleDocument[workflows.Workflow](
		c.Collections.Workflows,
		matchId(id.PageLocation, id.StartElementClick),
		options.FindOne())
	return
}

func (c *Client) GetAllWorkflowsInfo() (workflowsInfo []WorkflowInfo, err error) {
	workflowsInfo, err = getMultipleDocuments[WorkflowInfo](
		c.Collections.Workflows,
		bson.D{},
		options.Find().SetProjection(projectWorkflowInfo()))
	return
}

func (c *Client) GetAllHintsInfo() (hintsInfo []HintInfo, err error) {
	hintsInfo, err = getMultipleDocuments[HintInfo](
		c.Collections.Hints,
		bson.D{},
		options.Find().SetProjection(projectHintsInfo()))
	return
}

func (c *Client) LoadWorkflowsByPage(pageLocation string, lang string) (w []workflows.Workflow, err error) {
	w, err = getMultipleDocuments[workflows.Workflow](
		c.Collections.Workflows,
		matchPageLocation(pageLocation),
		options.Find().SetProjection(projectWorkflowLanguage(lang)))
	return
}

func (c *Client) LoadWorkflowByIdAndLanguage(id workflows.WorkflowId, lang string) (w workflows.Workflow, err error) {
	w, err = getSingleDocument[workflows.Workflow](
		c.Collections.Workflows,
		matchId(id.PageLocation, id.StartElementClick),
		options.FindOne().SetProjection(projectWorkflowLanguage(lang)))
	return
}

func (c *Client) LoadHints() (hints []hint.Hint, err error) {
	hints, err = getMultipleDocuments[hint.Hint](
		c.Collections.Hints,
		bson.D{},
		options.Find().SetSort(sortDocumentsByPageLocation()))
	return
}

func (c *Client) LoadHintById(id hint.HintId) (w hint.Hint, err error) {
	w, err = getSingleDocument[hint.Hint](
		c.Collections.Hints,
		matchId(id.PageLocation, id.StartElementClick),
		options.FindOne())
	return
}

func (c *Client) LoadHintsByPage(pageLocation string, lang string) (hints []hint.Hint, err error) {
	hints, err = getMultipleDocuments[hint.Hint](
		c.Collections.Hints,
		matchPageLocation(pageLocation),
		options.Find().SetProjection(projectHintsLanguage(lang)))
	return
}

func (c *Client) LoadHint(id hint.HintId, lang string) (h hint.Hint, err error) {
	h, err = getSingleDocument[hint.Hint](
		c.Collections.Hints,
		matchId(id.PageLocation, id.StartElementClick),
		options.FindOne().SetProjection(projectHintsLanguage(lang)))
	return
}

func (c *Client) StoreWorkflow(w workflows.Workflow) error {
	exists, err := doesWorkflowExist(w.WorkflowId)
	if err != nil {
		return fmt.Errorf("error checking if document exists: %w", err)
	}
	if exists {
		return ErrDocumentAlreadyExists
	}
	_, err = c.Collections.Workflows.InsertOne(context.Background(), w)
	return err
}
func (c *Client) StoreHints(h hint.Hint) (err error) {
	exists, err := doHintsExist(h.HintId)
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

func doesWorkflowExist(id workflows.WorkflowId) (bool, error) {
	return doesDocumentExists(DBClient.Collections.Workflows, id.PageLocation, id.StartElementClick)
}

func doHintsExist(id hint.HintId) (bool, error) {
	return doesDocumentExists(DBClient.Collections.Hints, id.PageLocation, id.StartElementClick)
}

func (c *Client) DeleteWorkflow(id workflows.WorkflowId) error {
	_, err := c.Collections.Workflows.DeleteOne(context.Background(), matchId(id.PageLocation, id.StartElementClick))
	return err
}

func (c *Client) DeleteHints(id hint.HintId) error {
	_, err := c.Collections.Hints.DeleteOne(context.Background(), matchId(id.PageLocation, id.StartElementClick))
	return err
}

func (c *Client) UpdateWorkflow(id workflows.WorkflowId, key string, value string) error {
	res, err := c.Collections.Workflows.UpdateOne(context.Background(), matchId(id.PageLocation, id.StartElementClick), bson.D{{Key: "$set", Value: bson.D{{Key: key, Value: value}}}})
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

// overwrite / update entire workflow
func (c *Client) ReplaceWorkflow(w workflows.Workflow) error {
	_id, err := primitive.ObjectIDFromHex(w.MongoID)
	if err != nil {
		return fmt.Errorf("error converting mongo id to object id: %w", err)
	}
	res, err := c.Collections.Workflows.ReplaceOne(context.Background(), bson.D{{Key: "_id", Value: _id}}, w.DropDBId())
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

func (c *Client) UpdateHints(id hint.HintId, key string, value string) error {
	res, err := c.Collections.Hints.UpdateOne(context.Background(), matchId(id.PageLocation, id.StartElementClick), bson.D{{Key: "$set", Value: bson.D{{Key: key, Value: value}}}})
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
	_id, err := primitive.ObjectIDFromHex(h.MongoId)
	if err != nil {
		return fmt.Errorf("error converting mongo id to object id: %w", err)
	}
	res, err := c.Collections.Hints.ReplaceOne(context.Background(), bson.D{{Key: "_id", Value: _id}}, h.DropDBId())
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
