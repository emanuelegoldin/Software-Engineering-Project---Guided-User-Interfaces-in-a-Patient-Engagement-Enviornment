print('Start #################################################################');

app_user = {
    user: 'app_user',
    pwd: 'app1234',
    roles: [{role: 'readWrite', db: 'development_db'}],
}

multilanguage_map_items = {
    bsonType: 'object',
    additionalProperties: {
        bsonType: 'string'
    }
}

custom_id = {
    bsonType: "object",
    required: [
        "pageLocation",
        "startElement"
    ],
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
}

workflow_positions = [
    "top",
	"left",
	"right",
	"bottom",
	"bottom-left-aligned",
	"bottom-middle-aligned",
	"bottom-right-aligned",
]

hint_positions = [
    "top-middle",
	"top-left",
	"top-right",
	"bottom-middle",
	"bottom-left",
	"bottom-right",
	"middle-middle",
	"middle-left",
	"middle-right"
]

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
                id: custom_id,
                itemType: {
                    enum: ["workflow-guidance"]
                },
                name: {
                    bsonType: "string",
                    description: "name of the workflow"
                },
                description: { 
                    bsonType: "string",
                    description: "description of the workflow"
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
                                bsonType: "string",
                                description: "javascript function called when the element changes"
                            },
                            elementSelector: {
                                bsonType: "string",
                                description: "css selector of the element this step is for"
                            },
                            title:multilanguage_map_items,
                            description:multilanguage_map_items,
                            position:{
                                enum: workflow_positions,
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
                "id",
                "name",
                "description",
                "hints"
            ],
            properties: {
                id: custom_id,
                itemType: {
                    enum: ["hints"]
                },
                name: {
                    bsonType: "string",
                    description: "name of the hints"
                },
                description: {
                    bsonType: "string",
                    description: "description of the hints"
                },
                hints: {
                    bsonType: "array",
                    items: {
                        bsonType: "object",
                        required: [
                            "elementSelector",
                            "title",
                            "description",
                            "position"
                        ],
                        properties: {
                            elementSelector: {
                                bsonType: "string",
                                description: "css selector of the element this hint is for"
                            },
                            title: multilanguage_map_items,
                            description: multilanguage_map_items,
                            position:{
                                enum: hint_positions,
                                description: "where to show the hint relative to the selected element"
                            }
                        }
                    }
                }
            }
        }
    }
}
print('Initialized options for collection hints #################################################################');

// Development DB
db = db.getSiblingDB("development_db");
db.createUser(app_user);
db.createCollection("workflows", workflow_options);
db.createCollection("hints", hints_options);
print('Initialized development_db #################################################################')

print('END #################################################################');