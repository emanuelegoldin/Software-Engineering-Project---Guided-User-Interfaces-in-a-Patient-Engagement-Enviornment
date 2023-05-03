package database

import "go.mongodb.org/mongo-driver/bson/primitive"

type (
	LanguageMap struct {
		Lang    string `bson:"language"`
		Content string `bson:"content"`
	}

	Title struct {
		Languages []LanguageMap `bson:"languages"`
	}
	Description struct {
		Languages []LanguageMap `bson:"languages"`
	}

	ID struct {
		PageLocation string `bson:"pageLocation"`
		StartElement string `bson:"startElement"`
	}

	WorkflowDocument struct {
		MongoID     primitive.ObjectID `bson:"_id"`
		WorkflowID  ID                 `bson:"id"`
		ItemType    string             `bson:"itemType"`
		Name        string             `bson:"name"`
		Description string             `bson:"description"`
		Labels      struct {
			Next     string `bson:"next"`
			Previous string `bson:"previous"`
			Done     string `bson:"done"`
		} `bson:"labels"`
		Steps []struct {
			OnChange        string `bson:"onChange"`
			Step            int32  `bson:"step"`
			ElementSelector string `bson:"elementSelector"`
			Title           struct {
				Languages []struct {
					Language string `bson:"language"`
					Content  string `bson:"content"`
				} `bson:"languages"`
			} `bson:"title"`
			Description struct {
				Languages []struct {
					Language string `bson:"data.language"`
					Content  string `bson:"data.content"`
				} `bson:"languages"`
			} `bson:"description"`
			Position string `bson:"position"`
		} `bson:"steps"`
	}

	HintsDocument struct {
		MongoID     primitive.ObjectID `bson:"_id"`
		HintID      ID                 `bson:"id"`
		ItemType    string             `bson:"itemType"`
		Description string             `bson:"description"`
		Hints       []struct {
			ElementSelector string      `bson:"elementSelector"`
			Title           Title       `bson:"title"`
			Description     Description `bson:"description"`
			Position        string      `bson:"position"`
		} `bson:"hints"`
	}
)
