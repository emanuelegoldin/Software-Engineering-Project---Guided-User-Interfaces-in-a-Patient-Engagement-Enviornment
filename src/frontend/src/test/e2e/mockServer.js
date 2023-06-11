const express = require("express");
const cors = require("cors");

const expressMockServer = express();
const port = 8080;

expressMockServer.use(cors());

// Middleware to parse request body as JSON
expressMockServer.use(express.json());

const workflow = require('../unit/workflow/workflowtestdata.json');
const hint = require('../unit/hints/hinttestdata.json');

// Define a sample route
expressMockServer.get('/getWorkflowById', (req, res) => {
    res.json(workflow);
});

expressMockServer.get('/getHintById', (req, res) => {
    res.json(hint);
});


// Start the server
expressMockServer.listen(port, () => {
    console.log(`Server is running on port ${port}.`);
});

