package database

import (
	"context"
	"fmt"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type (
	Client struct {
		*mongo.Client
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
	c.Client, err = mongo.Connect(ctx, options.Client().ApplyURI(connectionString))
	return
}

func NewClient() *Client {
	return &client
}
