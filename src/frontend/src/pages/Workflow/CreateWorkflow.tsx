import React, {useEffect, useState} from 'react';
import axios from 'axios';
import {CKEditor} from '@ckeditor/ckeditor5-react';
import ClassicEditor from '@ckeditor/ckeditor5-build-classic';
import 'bootstrap/dist/css/bootstrap.min.css';
import StepComponent from "../../components/Workflow/StepComponent";
import {useWorkflow} from "../../components/Workflow/Workflow";
import {Button, ButtonGroup, Container, Form, InputGroup} from "react-bootstrap";
import Accordion from "react-bootstrap/Accordion";
import LanguageNavigationComponent from "../../components/LanguageNavigationComponent";
import { createWorkflowEndpoint } from '../../structures/Endpoints';
import {isFormValid} from "./WorkflowValidator";
import Notiflix from "notiflix";
import {useNavigate} from "react-router-dom";
import './workflow.css';
import PreviewAndSaveComponent from '../../components/PreviewAndSaveComponent';
import { DocumentType } from '../../structures/Entities';


const CreateWorkflow: React.FC = () => {
    const navigate = useNavigate();

    const {
        workflow,
        handleNestedChange,
        handleNestedStepChange,
        handleStepChange,
        handleAddStep,
        handleRemoveStep,
        handleAddLanguage,
        availableLanguages,
        setSelectedLanguage,
        selectedLanguage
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

    const [status, setStatus] = useState('none');
    useEffect(() => {
        if (status === 'success') {
            navigate('/');
        }
    }, [status])

    if (workflow === null) {
        return <div>Loading...</div>;
    }

    // we need this for the new line
    Notiflix.Report.init({
        plainText: false,
    });

    const handleSubmit = (e: React.FormEvent) => {
        console.log(workflow);
        e.preventDefault();
        if(!isFormValid(workflow)) { return }
        axios.post(createWorkflowEndpoint, workflow)
            .then(response => {
                if (response.status === 200) {
                    setStatus('success');
                    Notiflix.Notify.success("Workflow has been created successfully!")
                } else if (response.status !== 200){
                    Notiflix.Notify.warning(response.data)
                }
            }).catch((err) => {
            Notiflix.Report.failure(
                "Error",
                err.response.data,
                "Okay"
            );
        });
    };


    // Rest of the code from the previous example goes here...

    return (
        <Container className={"container pb-5"}>
            <LanguageNavigationComponent title={"Create Workflow"} setSelectedLanguage={setSelectedLanguage}
                                         availableLanguages={availableLanguages}
                                         selectedLanguage={selectedLanguage}
                                         handleAddLanguage={handleAddLanguage}/>

            <Form onSubmit={handleSubmit} className={"mt-3"}>
                <InputGroup className="mb-3">
                    <InputGroup.Text>Workflow Name</InputGroup.Text>
                    <Form.Control
                        id={"workflow-name"}
                        data-testid={"Workflow Name"}
                        type="text"
                        value={workflow.name[selectedLanguage]}
                        onChange={(e) => handleNestedChange(e.target.value, selectedLanguage, 'name')}
                        required={true}
                    /></InputGroup>

                <InputGroup className={"mt-3"}>
                    <InputGroup.Text>URL</InputGroup.Text>
                    <Form.Control id={"workflow-url"}
                                  type="text"
                                  data-testid={"Workflow URL"}
                                  name="page-location"
                                  value={workflow.id["page-location"]}
                                  onChange={(e) => handleNestedChange(e.target.value, 'page-location', 'id')}
                                  required={true}
                    />
                    <InputGroup.Text>Start Element Selector</InputGroup.Text>
                    <Form.Control
                        id={"workflow-start-element-selector"}
                        type="text" name="start-element-click"
                        value={workflow.id["start-element-click"]}
                        onChange={(e) => handleNestedChange(e.target.value, 'start-element-click', 'id')}
                        className="form-control" required={true}/>
                </InputGroup>
                <Form.Group className="mt-3">
                    <Form.Label>Description:</Form.Label>
                    <div id={"workflow-description"}>
                        <CKEditor key={`ckeditor-description-${selectedLanguage}`} editor={ClassicEditor}
                                  data={workflow.description[selectedLanguage]} onChange={(event, editor) => {
                            const data = editor.getData();
                            handleNestedChange(data, selectedLanguage, 'description');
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
                                           language={selectedLanguage}/>))}
                    </Accordion>
                    <ButtonGroup className={"mt-3"}>
                        <Button className="btn-primary" id={"add-step"} onClick={handleAddStep}>Add Step</Button>
                        <Button className="btn-danger" id={"remove-step"}
                                onClick={() => handleRemoveStep(workflow.steps.length - 1)}>Remove Step
                        </Button>
                    </ButtonGroup>
                    <PreviewAndSaveComponent previewElements={workflow.steps} language={selectedLanguage} documentType={DocumentType.WORKFLOW}/>
                </div>
            </Form>
        </Container>);
};

export default CreateWorkflow;
