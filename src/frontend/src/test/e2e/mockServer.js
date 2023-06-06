const express = require("express");
const cors = require("cors");

const expressMockServer = express();
const port = 8080;

expressMockServer.use(cors());

// Middleware to parse request body as JSON
expressMockServer.use(express.json());

const workflow = require('../workflowtestdata.json');


// Define a sample route
expressMockServer.get('/getWorkflowById', (req, res) => {
    res.json(workflow);
});

// Start the server
expressMockServer.listen(port, () => {
    console.log(`Server is running on port ${port}.`);
});

