import React, {useEffect, useState} from 'react';

import 'bootstrap/dist/css/bootstrap.min.css';
import axios from "axios";
import {useNavigate} from 'react-router-dom';
import Notiflix from 'notiflix';
import {isFormValid} from "../../pages/Workflow/WorkflowValidator";
import LanguageNavigationComponent from "../../components/LanguageNavigationComponent";
import {useWorkflow} from "./Workflow";
import {Button, ButtonGroup, Col, Container, Form, InputGroup, Row} from "react-bootstrap";
import StepComponent from "./StepComponent";
import PreviewAndSaveComponent from "../PreviewAndSaveComponent";
import {DocumentType} from '../../structures/Entities';
import Accordion from "react-bootstrap/Accordion";
import {generateWorkflowsEndpoint} from "../../structures/Endpoints";

interface WorkflowId {
    startElement: string,
    url: string,
    onSubmitEndpoint: string;
    title: string;
    canEditId: boolean;
}

const WorkflowForm: React.FC<WorkflowId> = ({startElement, url, onSubmitEndpoint, title, canEditId}) => {

    const navigate = useNavigate();

    const {
        workflow,
        handleChange,
        handleNestedChange,
        handleNestedStepChange,
        handleStepChange,
        handleAddStep,
        handleRemoveStep,
        handleAddLanguage,
        availableLanguages,
        setSelectedLanguage,
        selectedLanguage
    } = useWorkflow(null, url, startElement);

    const [status, setStatus] = useState('none');
    useEffect(() => {
        if (status === 'success') {
            navigate('/');
        }
    }, [status])

    if (workflow === null) {
        return <div>Loading...</div>;
    }

    const handleSubmit = (e: React.FormEvent) => {
        console.log(workflow);
        e.preventDefault();
        if (!isFormValid(workflow)) {
            return
        }
        axios.post(onSubmitEndpoint, workflow)
            .then(response => {
                if (response.status === 200) {
                    setStatus('success');
                    Notiflix.Notify.success("Workflow has been updated successfully!")
                } else if (response.status !== 200) {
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

    // we need this for the new line
    Notiflix.Report.init({
        plainText: false,
    });

    const handleCopyJSCode = () => {
        if(!isFormValid(workflow)){ return}
        axios.post(generateWorkflowsEndpoint, {document: workflow, lang: selectedLanguage})
            .then(response => {
                if (response.status === 200) {
                    navigator.clipboard.writeText(response.data).then(() => Notiflix.Notify.info("JavaScript code for the workflow has been saved copied to the clipboard!"))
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
    }


    return (
        <>
            <Container>
                <LanguageNavigationComponent handleAddLanguage={handleAddLanguage}
                                             setSelectedLanguage={setSelectedLanguage}
                                             selectedLanguage={selectedLanguage}
                                             availableLanguages={availableLanguages}
                                             title={title}/>
                <Form onSubmit={handleSubmit}>
                    <InputGroup className={"mt-3"}>
                        <InputGroup.Text>URL</InputGroup.Text>
                        <Form.Control
                            type="text"
                            name="page-location"
                            id={"workflow-url"}
                            data-testid={"Workflow URL"}
                            value={workflow.id["page-location"]}
                            onChange={(e) => handleNestedChange(e.target.value, 'page-location', 'id')}
                            required
                            disabled={!canEditId}
                        />
                        <InputGroup.Text>Start Element Selector</InputGroup.Text>
                        <Form.Control
                            type="text" name="start-element-click"
                            id={"workflow-start-element-selector"}
                            data-testid={"Workflow Start Element Selector"}
                            value={workflow.id["start-element-click"]}
                            onChange={(e) => handleNestedChange(e.target.value, 'start-element-click', 'id')}
                            required
                            disabled={!canEditId}
                        />
                    </InputGroup>

                    <InputGroup className="mt-3">
                        <InputGroup.Text>Name</InputGroup.Text>
                        <Form.Control
                            type="text"
                            id={"workflow-name"}
                            data-testid={"Workflow Name"}
                            value={workflow.name || ''}
                            onChange={(e) => handleChange(e.target.value, 'name')}
                            required/>
                    </InputGroup>

                    <InputGroup className="mt-3">
                        <InputGroup.Text>Description</InputGroup.Text>
                        <Form.Control
                            as={"textarea"}
                            id={"workflow-description"}
                            data-testid={"Workflow Description"}
                            value={workflow.description || ''}
                            rows={3}
                            required
                            onChange={(e) => handleChange(e.target.value, 'description')}/>
                    </InputGroup>
                    <div className="mt-3">
                        <Row>
                            <Col><h2>Steps</h2></Col>
                            <Col>
                                <ButtonGroup className={"float-end"}>
                                    <Button className="btn-primary" id={"add-step-button"} onClick={handleAddStep}>Add
                                        Step</Button>
                                    <Button className="btn-danger"
                                            id={"remove-step-button"}
                                            onClick={() => handleRemoveStep(workflow.steps.length - 1)}>Remove Step
                                    </Button>
                                </ButtonGroup>
                            </Col>
                        </Row>
                        <Accordion>
                            {workflow.steps.map((step, index) => (
                                <StepComponent key={`step-component-${step.step}`} step={step} index={index}
                                               handleStepChange={handleStepChange}
                                               handleNestedStepChange={handleNestedStepChange}
                                               language={selectedLanguage}/>
                            ))}
                        </Accordion>


                        <PreviewAndSaveComponent previewElements={workflow.steps} language={selectedLanguage}
                                                 documentType={DocumentType.WORKFLOW}
                                                 handleJSCodeCopy={handleCopyJSCode}/>
                    </div>
                </Form>
            </Container>
        </>
    );
};

export default WorkflowForm;

