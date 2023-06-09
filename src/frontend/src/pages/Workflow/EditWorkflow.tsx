import React from 'react';
import 'bootstrap/dist/css/bootstrap.min.css';
import {replaceWorkflowEndpoint} from '../../structures/Endpoints';
import {DocumentId} from '../../structures/Entities';
import {Navigate, useLocation} from 'react-router-dom';
import "./workflow.css"
import WorkflowForm from "../../components/Workflow/WorkflowForm";

const EditWorkflow: React.FC = () => {
    const location = useLocation();
    let id: DocumentId;

    if (location.state === null) {
        return (<Navigate to="/"/>);
    }

    id = location.state.documentId;

    return (
        <WorkflowForm startElement={id["start-element-click"]} url={id["page-location"]}
                      onSubmitEndpoint={replaceWorkflowEndpoint} title={'Edit Workflow'}/>
    );
};

export default EditWorkflow;

