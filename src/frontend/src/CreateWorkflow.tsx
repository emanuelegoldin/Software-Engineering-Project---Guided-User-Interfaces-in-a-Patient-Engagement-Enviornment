import React from 'react';
import axios from 'axios';
import {CKEditor} from '@ckeditor/ckeditor5-react';
import ClassicEditor from '@ckeditor/ckeditor5-build-classic';
import 'bootstrap/dist/css/bootstrap.min.css';
import StepComponent from "./StepComponent";
import {useWorkflow} from "./Workflow";
import {Button, ButtonGroup, Container, Form, InputGroup, Navbar} from "react-bootstrap";
import Accordion from "react-bootstrap/Accordion";
// import css
import './workflow.css';


const CreateWorkflow: React.FC = () => {
    const {
        workflow,
        handleNestedChange,
        handleNestedStepChange,
        handleStepChange,
        handleAddStep,
        handleRemoveStep,
        handleAddLanguage,
        availableLanguages,
        setLanguage,
        language
    } = useWorkflow({
        id: {
            "page-location": '',
            "start-element-click": '',
        },
        type: 'workflow-guidance',
        name: {
            "en": '',
        },
        description: {
            "en": '',
        },
        steps: [],
        labels: {
            next: '>',
            prev: '<',
            done: 'Done',
        },
    }, "", "");

    const [newLanguage, setNewLanguage] = React.useState("");

    //
    const handleSubmit = (e: React.FormEvent) => {
        console.log(workflow);
        e.preventDefault();
        axios.post('http://localhost:8080/createWorkflow', workflow)
            .then(response => {
                console.log(response.data);
            });
    };

    if (workflow === null) {
        return <div>Loading...</div>;
    }

    // Rest of the code from the previous example goes here...

    return (
        <Container className={"container"}>
            <Navbar sticky="top" bg={"white"} className={"mb-2"}>
                <Container fluid>
                    <Navbar.Brand href="">Create a new Workflow</Navbar.Brand>
                    <div className={"d-flex gap-2"}>
                        <Form className={"d-flex"}>
                            <Form.Control
                                id={"addLanguage"}
                                type="text"
                                placeholder="New Language"
                                className="me-2"
                                value={newLanguage}
                                onChange={(e) => setNewLanguage(e.target.value)}
                            />
                            <Button variant="outline-success" onClick={(e) => {
                                handleAddLanguage(newLanguage);
                                setNewLanguage("");
                            }}>Add
                                Language</Button>
                        </Form>
                        <Form>
                            <Form.Select value={language} onChange={e => setLanguage(e.target.value)}>
                                {availableLanguages.map(lang => <option key={lang} value={lang}>{lang}</option>)}
                            </Form.Select>
                        </Form>
                    </div>
                </Container>
            </Navbar>

            <Form onSubmit={handleSubmit} className={"mt-3"}>
                <InputGroup className="mb-3">
                    <InputGroup.Text>Workflow Name</InputGroup.Text>
                    <Form.Control
                        type="text"
                        value={workflow.name[language]}
                        onChange={(e) => handleNestedChange(e.target.value, language, 'name')}
                    /></InputGroup>

                <InputGroup className={"mt-3"}>
                    <InputGroup.Text>URL</InputGroup.Text>
                    <Form.Control type="text"
                                  name="page-location"
                                  value={workflow.id["page-location"]}
                                  onChange={(e) => handleNestedChange(e.target.value, 'page-location', 'id')}
                    />
                    <InputGroup.Text>Start Element Selector</InputGroup.Text>
                    <Form.Control
                        type="text" name="start-element-click"
                        value={workflow.id["start-element-click"]}
                        onChange={(e) => handleNestedChange(e.target.value, 'start-element-click', 'id')}
                        className="form-control"/>
                </InputGroup>
                <Form.Group className="mt-3">
                    <Form.Label>Description:</Form.Label>
                    <div id={"workflow-description"}>
                        <CKEditor key={`ckeditor-description-${language}`} editor={ClassicEditor}
                                  data={workflow.description[language]} onChange={(event, editor) => {
                            const data = editor.getData();
                            handleNestedChange(data, language, 'description');
                        }}/>
                    </div>
                </Form.Group>
                <div className="mt-3">
                    <h2>Steps</h2>
                    <Accordion>
                        {workflow.steps.map((step, index) => (
                            <StepComponent key={`step-${step.step}`} step={step} index={index}
                                           handleStepChange={handleStepChange}
                                           handleNestedStepChange={handleNestedStepChange}
                                           language={language}/>))}
                    </Accordion>
                    <ButtonGroup className={"mt-3"}>
                        <Button className="btn-primary" onClick={handleAddStep}>Add Step</Button>
                        <Button className="btn-danger"
                                onClick={() => handleRemoveStep(workflow.steps.length - 1)}>Remove Step
                        </Button>
                    </ButtonGroup>
                    <Button type="submit" className="mt-3 btn-success float-end">Create Workflow</Button>

                </div>
            </Form>
        </Container>);
};

export default CreateWorkflow;
