package databaseMongo

import (
	"go.mongodb.org/mongo-driver/bson"
)

var (
	matchPageLocation func(pageLocation string) bson.D = func(pageLocation string) bson.D {
		return bson.D{
			{Key: "_id.pageLocation", Value: pageLocation},
		}
	}

	matchId func(string, string) bson.D = func(pageLocation string, startElement string) bson.D {
		return bson.D{
			{Key: "_id.pageLocation", Value: pageLocation},
			{Key: "_id.startElement", Value: startElement},
		}
	}

	projectWorkflowLanguage func(string) bson.D = func(lang string) bson.D {
		return bson.D{
			{Key: "name", Value: 1},
			{Key: "labels", Value: 1},
			{Key: "_id", Value: 1},
			{Key: "itemType", Value: 1},
			{Key: "description", Value: 1},
			{Key: "steps.title." + lang, Value: 1},
			{Key: "steps.description." + lang, Value: 1},
			{Key: "steps.onChange", Value: 1},
			{Key: "steps.step", Value: 1},
			{Key: "steps.elementSelector", Value: 1},
			{Key: "steps.position", Value: 1},
		}
	}

	projectDocumentInfo func() bson.D = func() bson.D {
		return bson.D{
			{Key: "name", Value: 1},
			{Key: "_id", Value: 1},
			{Key: "description", Value: 1},
		}
	}

	projectHintsLanguage func(string) bson.D = func(lang string) bson.D {
		return bson.D{
			{Key: "_id", Value: 1},
			{Key: "itemType", Value: 1},
			{Key: "name", Value: 1},
			{Key: "description", Value: 1},
			{Key: "hints.elementSelector", Value: 1},
			{Key: "hints.title." + lang, Value: 1},
			{Key: "hints.description." + lang, Value: 1},
			{Key: "hints.position", Value: 1},
		}
	}

	sortDocumentsByPageLocation func() bson.D = func() bson.D {
		return bson.D{
			{Key: "_id.pageLocation", Value: 1},
		}
	}
)
