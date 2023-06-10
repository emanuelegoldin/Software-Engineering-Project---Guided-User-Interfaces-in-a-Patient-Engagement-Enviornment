import React from 'react';
import 'bootstrap/dist/css/bootstrap.min.css';
import {createWorkflowEndpoint} from '../../structures/Endpoints';
import './workflow.css';
import WorkflowForm from "../../components/Workflow/WorkflowForm";


const CreateWorkflow: React.FC = () => {


    return (
        <WorkflowForm startElement={""} url={""} onSubmitEndpoint={createWorkflowEndpoint} title={"Create Workflow"} canEditId={true}/>
    );
};

export default CreateWorkflow;
