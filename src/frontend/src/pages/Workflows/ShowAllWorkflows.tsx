import React, { useEffect, useState } from 'react';
import axios, { AxiosResponse } from 'axios';
import { Workflow } from '../../Workflow';
import WorkflowComponent from '../../ShowWorkflow';
import './ShowWorkflows.css';

type WorkflowId = {"page-location":string, "start-element-click": string};

const WorkflowsPage = () => {
  const [workflows, setWorkflows] = useState<Workflow[]>([]);
  const [expandedWorkflowId, setExpandedWorkflowId] = useState<WorkflowId | null>(null);

  useEffect(() => {
    const fetchWorkflows = async () => {
      try {
        const response: AxiosResponse<Workflow[]> = await axios.get('http://localhost:8080/getAllWorkflows');
        setWorkflows(response.data);
      } catch (error) {
        console.error('Error fetching workflows:', error);
      }
    };

    fetchWorkflows();
  }, []);

  const handleWorkflowClick = (workflowId: WorkflowId) => {
    setExpandedWorkflowId(workflowId === expandedWorkflowId ? null : workflowId);
  };

  return (
    <div className='container'>
      <h1>Workflow List</h1>
      {workflows.map((workflow) => (
        <div className='workflow-item' onClick={() => handleWorkflowClick(workflow.id)}>
          <p>{workflow.name["en"]}</p>
        {expandedWorkflowId === workflow.id && (
          <div>
            <WorkflowComponent />
          </div>
        )}
      </div>
      ))}
    </div>
  );
};

export default WorkflowsPage;