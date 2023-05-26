package database

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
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
)

var (
	connectionString string
	client           Client

	ErrDocumentAlreadyExists = fmt.Errorf("document already exists")
	ErrDocumentNotFound      = fmt.Errorf("document not found")
	ErrDocumentNotModified   = fmt.Errorf("unable to update document")
)

func init() {
	connStr, ok := os.LookupEnv("CONN_STR")
	if !ok {
		fmt.Println("Connection string not provided: setting host to localhost...")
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
func (c *Client) LoadAllWorkflows() (w []workflows.Workflow, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	filter := bson.D{}
	opt := options.Find().SetSort(bson.D{{Key: "id.pageLocation", Value: 1}})
	cursor, err := c.Collections.Workflows.Find(ctx, filter, opt)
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
		var workflow workflows.Workflow
		err = cursor.Decode(&workflow)
		if err != nil {
			if errors.Is(err, mongo.ErrNoDocuments) {
				return []workflows.Workflow{}, ErrDocumentNotFound
			}
			return
		}
		w = append(w, workflow)
	}
	return
}

type Document interface {
	workflows.Workflow | hint.Hint | WorkflowInfo | HintInfo
}

type WorkflowInfo struct {
	Id          workflows.WorkflowId `json:"id" bson:"id"`
	Name        map[string]string    `json:"name" bson:"name"`
	Description map[string]string    `json:"description" bson:"description"`
}

type HintInfo struct {
	Id          workflows.WorkflowId `bson:"id"`
	Description map[string]string    `bson:"description"`
}

func getSingleDocument[Doc Document](coll *mongo.Collection, filter bson.D, opt *options.FindOneOptions) (d Doc, err error) {
	// Set context
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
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
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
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

func (c *Client) GetAllWorkflowsInfo() (workflowsInfo []WorkflowInfo, err error) {
	workflowsInfo, err = getMultipleDocuments[WorkflowInfo](
		c.Collections.Workflows,
		bson.D{},
		options.Find().SetProjection(projectWorkflowInfo()))
	return
}

func (c *Client) GetAllHintsInfo() (hintsInfo []HintInfo, err error) {
	hintsInfo, err = getMultipleDocuments[HintInfo](
		c.Collections.Workflows,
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

func (c *Client) LoadWorkflow(id workflows.WorkflowId, lang string) (w workflows.Workflow, err error) {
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
		options.Find().SetSort(bson.D{{Key: "id.pageLocation", Value: 1}}))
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
	return doesDocumentExists(client.Collections.Workflows, id.PageLocation, id.StartElementClick)
}

func doHintsExist(id hint.HintId) (bool, error) {
	return doesDocumentExists(client.Collections.Hints, id.PageLocation, id.StartElementClick)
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
