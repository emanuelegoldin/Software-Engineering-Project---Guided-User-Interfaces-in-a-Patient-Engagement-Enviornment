import React, {useState} from 'react';
import 'bootstrap/dist/css/bootstrap.min.css';
import {CKEditor} from '@ckeditor/ckeditor5-react';
import ClassicEditor from '@ckeditor/ckeditor5-build-classic';
import {useWorkflow} from "./Workflow";
import StepComponent from "./StepComponent";
import axios from "axios";
import {Button, ButtonGroup, Container, Form, InputGroup} from "react-bootstrap";
import Accordion from "react-bootstrap/Accordion";


const EditWorkflowComponent: React.FC = () => {
    const {
        workflow,
        handleNestedChange,
        handleNestedStepChange,
        handleStepChange,
        handleAddStep,
        handleRemoveStep,
        handleNestedCKEditorChange
    } = useWorkflow(null, "group/physician-portal/overview", "on-load");

    const [language, setLanguage] = useState('en');

    if (workflow === null) {
        return <div>Loading...</div>;
    }

    const handleSubmit = (e: React.FormEvent) => {
        console.log(workflow);
        e.preventDefault();
        // remove the mongo id field from the workflow object
        workflow._id = undefined;
        axios.post('http://localhost:8080/replaceWorkflow', workflow)
            .then(response => {
                console.log(response.data);
            });
    };

    // get the available languages from the workflow name field
    const availableLanguages = Object.keys(workflow.name);

    return (
        <Container className={'mt-5'}>
            <h1>Edit Workflow</h1>
            <Form onSubmit={handleSubmit}>
                <div className="mt-3">
                    <Form.Label>Language:</Form.Label>
                    <Form.Select value={language} onChange={e => setLanguage(e.target.value)}>
                        {availableLanguages.map(lang => <option key={lang} value={lang}>{lang}</option>)}
                    </Form.Select>
                </div>
                <InputGroup className="mt-3">
                    <InputGroup.Text>Workflow Name</InputGroup.Text>
                    <Form.Control
                        type="text"
                        value={workflow.name[language] || ''}
                        onChange={(e) => handleNestedChange(e.target.value, language, 'name')}/>
                </InputGroup>

                <InputGroup className={"mt-3"}>
                    <InputGroup.Text>URL</InputGroup.Text>
                    <Form.Control
                        type="text"
                        name="page-location"
                        value={workflow.id["page-location"]}
                        onChange={(e) => handleNestedChange(e.target.value, 'page-location', 'id')}/>
                    <InputGroup.Text>Start Element Selector</InputGroup.Text>
                    <Form.Control
                        type="text" name="start-element-click"
                        value={workflow.id["start-element-click"]}
                        onChange={(e) => handleNestedChange(e.target.value, 'start-element-click', 'id')}/>
                </InputGroup>
                <div className="mt-3">
                    <Form.Label>Description:</Form.Label>
                    <CKEditor editor={ClassicEditor} data={workflow.description[language] || ''}
                              onChange={(event, editor) => {
                                  const data = editor.getData();
                                  handleNestedCKEditorChange(data, language, 'description');
                              }}/>
                </div>
                <div className="mt-3"><h2>Steps</h2>
                    <Accordion>
                        {workflow.steps.map((step, index) => (
                            <StepComponent key={`step-coermponent-${step.step}`} step={step} index={index}
                                           handleStepChange={handleStepChange}
                                           handleNestedStepChange={handleNestedStepChange}/>
                        ))}
                    </Accordion>

                    <ButtonGroup className={"mt-3"}>
                        <Button className="btn-primary" onClick={handleAddStep}>Add Step</Button>
                        <Button className="btn-danger"
                                onClick={() => handleRemoveStep(workflow.steps.length - 1)}>Remove Step
                        </Button>
                    </ButtonGroup>
                    <Button type={'submit'} className={'mt-3 float-end btn-primary'}>Update Workflow</Button>

                </div>
            </Form>
        </Container>
    );
};

export default EditWorkflowComponent;

