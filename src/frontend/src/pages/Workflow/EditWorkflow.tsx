import React from 'react';
import 'bootstrap/dist/css/bootstrap.min.css';
import {replaceWorkflowEndpoint} from '../../structures/Endpoints';
import { DocumentId } from '../../structures/Entities';
import { useLocation } from 'react-router-dom';
import "./workflow.css"
import WorkflowForm from "../../components/Workflow/WorkflowForm";
import {Helmet} from "react-helmet";

const EditWorkflow: React.FC = () => {
    const location = useLocation();
    let id: DocumentId;

    // TODO: error handling
    if (location.state === null) {
        id = {
            "page-location": "test",
            "start-element-click": "test"
        }
    } else {
        id = location.state.documentId;
    }

    return (
        <>
            <Helmet>
                <title>Guidance Generation | Edit Workflow</title>
            </Helmet>
            <WorkflowForm startElement={id["start-element-click"]} url={id["page-location"]}
                          onSubmitEndpoint={replaceWorkflowEndpoint} title={'Edit Workflow'} canEditId={false}/>
        </>
    );
};

export default EditWorkflow;

