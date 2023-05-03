package database

import (
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

var (
	matchID func(pageLocation string, startElement string) bson.D = func(pageLocation string, startElement string) bson.D {
		return bson.D{{Key: "$match", Value: bson.D{
			{Key: "id.pageLocation", Value: pageLocation},
			{Key: "id.startElement", Value: startElement},
		}}}
	}

	lookupTitles func(s string) bson.D = func(s string) bson.D {
		return bson.D{{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: "titles"},
			{Key: "localField", Value: s + ".title"},
			{Key: "foreignField", Value: "_id"},
			{Key: "as", Value: s + ".title"},
		}}}
	}

	lookupDescriptions func(s string) bson.D = func(s string) bson.D {
		return bson.D{{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: "descriptions"},
			{Key: "localField", Value: s + ".description"},
			{Key: "foreignField", Value: "_id"},
			{Key: "as", Value: s + ".description"},
		}}}
	}

	unwind func(arr string) bson.D = func(arr string) bson.D {
		return bson.D{{Key: "$unwind", Value: bson.D{
			{Key: "path", Value: arr},
			{Key: "preserveNullAndEmptyArrays", Value: false},
		}}}
	}

	searchWorkflowPipeline func(pageLocation string, startElement string) mongo.Pipeline = func(pageLocation string, startElement string) mongo.Pipeline {
		return mongo.Pipeline{
			matchID(pageLocation, startElement),
			unwind("$steps"),
			lookupTitles("steps"),
			lookupDescriptions("steps"),
			unwind("$steps.title"),
			unwind("$steps.description"),
			{{Key: "$group", Value: bson.D{
				{Key: "_id", Value: "$_id"},
				{Key: "id", Value: bson.D{
					{Key: "$first", Value: "$id"},
				}},
				{Key: "name", Value: bson.D{
					{Key: "$first", Value: "$name"},
				}},
				{Key: "description", Value: bson.D{
					{Key: "$first", Value: "$description"},
				}},
				{Key: "labels", Value: bson.D{
					{Key: "$first", Value: "$labels"},
				}},
				{Key: "itemType", Value: bson.D{
					{Key: "$first", Value: "$itemType"},
				}},
				{Key: "steps", Value: bson.D{
					{Key: "$push", Value: "$steps"},
				}},
			},
			}},
		}
	}

	searchHintPipeline func(pageLocation string, startElement string) mongo.Pipeline = func(pageLocation string, startElement string) mongo.Pipeline {
		return mongo.Pipeline{
			matchID(pageLocation, startElement),
			unwind("$hints"),
			lookupTitles("hints"),
			lookupDescriptions("hints"),
			unwind("$hints.title"),
			unwind("$hints.description"),
			{{Key: "$group", Value: bson.D{
				{Key: "_id", Value: "$_id"},
				{Key: "id", Value: bson.D{
					{Key: "$first", Value: "$id"},
				}},
				{Key: "description", Value: bson.D{
					{Key: "$first", Value: "$description"},
				}},
				{Key: "itemType", Value: bson.D{
					{Key: "$first", Value: "$itemType"},
				}},
				{Key: "hints", Value: bson.D{
					{Key: "$push", Value: "$hints"},
				}},
			},
			}},
		}
	}
)
