import React from 'react';
import 'bootstrap/dist/css/bootstrap.min.css';
import {replaceWorkflowEndpoint} from '../../structures/Endpoints';
import { DocumentId, DocumentType } from '../../structures/Entities';
import {useLocation, useNavigate} from 'react-router-dom';
import "./workflow.css"
import WorkflowForm from "../../components/Workflow/WorkflowForm";

// TODO: Move the Form to a separate component

const EditWorkflow: React.FC = () => {
    const location = useLocation();
    let id: DocumentId;

    // TODO: error handling
    if (location.state === null) {
        id = {
            "page-location": "group/physician-portal/overview",
            "start-element-click": "on-load"
        }
    } else {
        id = location.state.documentId;
    }

    return (
        <>
            <WorkflowForm startElement={id["start-element-click"]} url={id["page-location"]}
                          onSubmitEndpoint={replaceWorkflowEndpoint} title={'Edit Workflow'}/>
        </>
    );
};

export default EditWorkflow;

