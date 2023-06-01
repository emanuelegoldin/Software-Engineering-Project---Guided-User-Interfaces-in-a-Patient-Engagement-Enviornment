import React, {useEffect, useState} from 'react';
import 'bootstrap/dist/css/bootstrap.min.css';
import {CKEditor} from '@ckeditor/ckeditor5-react';
import ClassicEditor from '@ckeditor/ckeditor5-build-classic';
import {useWorkflow} from "../../components/Workflow/Workflow";
import axios from "axios";
import {Button, ButtonGroup, Container, Form, InputGroup} from "react-bootstrap";
import Accordion from "react-bootstrap/Accordion";
import "./workflow.css"
import {replaceWorkflowEndpoint} from '../../structures/Endpoints';
import StepComponent from "../../components/Workflow/StepComponent";
import { DocumentId, DocumentType } from '../../structures/Entities';
import {useLocation, useNavigate} from 'react-router-dom';
import PreviewModal from '../../components/PreviewModal';
import Notiflix from "notiflix";
import {isFormValid} from "./WorkflowValidator";
import LanguageNavigationComponent from "../../components/LanguageNavigationComponent";


const EditWorkflowComponent: React.FC = () => {
    const location = useLocation();
    let id: DocumentId;
    if (location.state === null) {
        id = {
            "page-location": "group/physician-portal/overview",
            "start-element-click": "on-load"
        }
    } else {
        id = location.state.documentId;
    }
    const [showPreview, setShowPreview] = useState<boolean>(false);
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
    } = useWorkflow(null, id['page-location'], id['start-element-click']);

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
        if(!isFormValid(workflow)) { return }
        // remove the mongo id field from the workflow object
        workflow._id = undefined;
        axios.post(replaceWorkflowEndpoint, workflow)
            .then(response => {
                if (response.status === 200) {
                    setStatus('success');
                    Notiflix.Notify.success("Workflow has been updated successfully!")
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

    // we need this for the new line
    Notiflix.Report.init({
        plainText: false,
    });

    function preview(): void {
        setShowPreview(true);
    }

    return (
        <>
            <Container>
                <LanguageNavigationComponent handleAddLanguage={handleAddLanguage}
                                             setSelectedLanguage={setSelectedLanguage}
                                             selectedLanguage={selectedLanguage}
                                             availableLanguages={availableLanguages}
                                             title={"Edit Workflow"}/>
                <Form onSubmit={handleSubmit}>
                    <InputGroup className="mt-3">
                        <InputGroup.Text>Workflow Name</InputGroup.Text>
                        <Form.Control
                            type="text"
                            id={"workflow-name"}
                            data-testid={"Workflow Name"}
                            value={workflow.name[selectedLanguage] || ''}
                            onChange={(e) => handleNestedChange(e.target.value, selectedLanguage, 'name')}/>
                    </InputGroup>

                    <InputGroup className={"mt-3"}>
                        <InputGroup.Text>URL</InputGroup.Text>
                        <Form.Control
                            type="text"
                            name="page-location"
                            id={"workflow-url"}
                            data-testid={"Workflow URL"}
                            value={workflow.id["page-location"]}
                            onChange={(e) => handleNestedChange(e.target.value, 'page-location', 'id')}
                            required={true}
                        />
                        <InputGroup.Text>Start Element Selector</InputGroup.Text>
                        <Form.Control
                            type="text" name="start-element-click"
                            id={"workflow-start-element-selector"}
                            data-testid={"Workflow Start Element Selector"}
                            value={workflow.id["start-element-click"]}
                            onChange={(e) => handleNestedChange(e.target.value, 'start-element-click', 'id')}
                            required={true}
                        />
                    </InputGroup>
                    <div className="mt-3">
                        <Form.Label>Description:</Form.Label>
                        <CKEditor key={`ckeditor-edit-${selectedLanguage}`} editor={ClassicEditor}
                                  data={workflow.description[selectedLanguage] || ''}
                                  data-testid={"Workflow Description"}
                                  onChange={(event, editor) => {
                                      const data = editor.getData();
                                      handleNestedChange(data, selectedLanguage, 'description');
                                  }}/>
                    </div>
                    <div className="mt-3"><h2>Steps</h2>
                        <Accordion>
                            {workflow.steps.map((step, index) => (
                                <StepComponent key={`step-coermponent-${step.step}`} step={step} index={index}
                                               handleStepChange={handleStepChange}
                                               handleNestedStepChange={handleNestedStepChange}
                                               language={selectedLanguage}/>
                            ))}
                        </Accordion>

                        <ButtonGroup className={"mt-3"}>
                            <Button className="btn-primary" id={"add-step-button"} onClick={handleAddStep}>Add Step</Button>
                            <Button className="btn-danger"
                                    id={"remove-step-button"}
                                    onClick={() => handleRemoveStep(workflow.steps.length - 1)}>Remove Step
                            </Button>
                        </ButtonGroup>
                        <Button type={'submit'} className={'mt-3 float-end btn-primary'}>Update Workflow</Button>

                    </div>
                </Form>
            </Container>
            <PreviewModal show={showPreview} onHide={() => setShowPreview(false)} elements={workflow.steps}
                           language={selectedLanguage} documentType={DocumentType.WORKFLOW}/>
            <Button onClick={preview}>Preview</Button>
        </>
    );
};

export default EditWorkflowComponent;

