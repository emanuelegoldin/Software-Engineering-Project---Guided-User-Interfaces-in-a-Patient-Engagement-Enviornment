print('Start #################################################################');

app_user = {
    user: 'app_user',
    pwd: 'app1234',
    roles: [{role: 'readWrite', db: 'development_db'}],
}

workflow_options = {
    validator: {
        $jsonSchema: {
            bsonType: "object",
            required: [
                "id", 
                "itemType",
                "name", 
                "steps"
            ],
            properties: {
                id: {
                    bsonType: "object",
                    properties: {
                        pageLocation: {
                            bsonType: "string",
                            description: "page the workflow is for"
                        },
                        startElement: {
                            bsonType: "string",
                            description: "start element for the workflow"
                        }
                    }
                },
                itemType: {
                    enum: ["workflow-guidance"]
                },
                name: {
                    bsonType: "string",
                    description: "workflow name"
                },
                description: {
                    bsonType: "string",
                    description: "brief description of the workflow"
                },
                labels:{
                    bsonType: "object",
                    properties: {
                        next:{
                            bsonType: "string",
                            description: "next button label"
                        },
                        previous:{
                            bsonType: "string",
                            description: "previous button label"
                        },
                        done:{
                            bsonType: "string",
                            description: "done button label"
                        }
                    }
                },
                steps: {
                    bsonType: "array",
                    items: {
                        bsonType: "object",
                        required: [
                            "title",
                            "elementSelector",
                            "position",
                            "step"
                        ],
                        properties: {
                            onChange: {
                                bsonType: "javascript",
                                description: "javascript function called when the element changes"
                            },
                            elementSelector: {
                                bsonType: "string",
                                description: "css selector of the element this step is for"
                            },
                            title:{
                                bsonType: "objectId",
                                description: "reference to title document"
                            },
                            description:{
                                bsonType: "objectId",
                                description: "reference to description document"
                            },
                            position:{
                                enum: ["left", "right", "top", "bottom"],
                                description: "where to show the guidance relative to the selected element"
                            },
                            step:{
                                bsonType: "int",
                                description: "step position in the workflow"
                            }
                        }
                    },
                    description: "must be an array of steps and is required"
                }
            }
        }
    }
}

print('Initialized options for collections: workflows #################################################################');	

hints_options = {
    validator: {
        $jsonSchema: {
            bsonType: "object",
            required: [
                "itemType",
                "pageLocation",
                "startElementClick",
                "description",
                "hints"
            ],
            properties: {
                itemType: {
                    enum: ["hints"]
                },
                pageLocation: {
                    bsonType: "string",
                    description: "page the hints are for"
                },
                startElementClick: {
                    bsonType: "string",
                    description: "element that triggers the hints"
                },
                description: {
                    bsonType: "objectId",
                    description: "reference to description document"
                },
                hints: {
                    bsonType: "array",
                    items: {
                        bsonType: "object",
                        required: [
                            "elementSelector",
                            "title",
                            "description",
                            "position",
                            "step"
                        ],
                        properties: {
                            elementSelector: {
                                bsonType: "string",
                                description: "css selector of the element this hint is for"
                            },
                            title:{
                                bsonType: "string",
                                description: "meaningful title for the hint"
                            },
                            description:{
                                bsonType: "string",
                                description: "description of this specific hint"
                            },
                            position:{
                                enum: ["left", "right", "top", "bottom"],
                                description: "where to show the hint relative to the selected element"
                            },
                            step:{
                                bsonType: "int",
                                description: "hint position in the hints"
                            }
                        }
                    }
                }
            }
        }
    }
}
print('Initialized options for collection hints #################################################################');

multilanguage_validator = {
    validator: {
        $jsonSchema: {
            bsonType: "object",
            properties: {
                languages:{
                    bsonType: "array",
                    items:{
                        bsonType: "object",
                        required: [
                            "language",
                            "content"
                        ],
                        properties: {
                            language: {
                                bsonType: "string",
                                description: "language"
                            },
                            content: {
                                bsonType: "string",
                                description: "Actual content"
                            }
                        }
                    }
                }
            }
        }
    }
}

// Development DB
db = db.getSiblingDB("development_db");
db.createUser(app_user);
db.createCollection("workflows", workflow_options);
db.createCollection("hints", hints_options);
db.createCollection("titles", multilanguage_validator);
db.createCollection("descriptions", multilanguage_validator);
print('Initialized development_db #################################################################')

// Production DB
db = db.getSiblingDB("production_db");
db.createUser(app_user);
db.createCollection("workflows", workflow_options);
db.createCollection("hints", hints_options);
db.createCollection("titles", multilanguage_validator);
db.createCollection("descriptions", multilanguage_validator);
print('Initialized production_db #################################################################')

print('END #################################################################');