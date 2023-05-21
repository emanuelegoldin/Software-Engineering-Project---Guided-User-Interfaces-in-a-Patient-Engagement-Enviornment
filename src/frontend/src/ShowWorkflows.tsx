import React, { useEffect, useState } from 'react';
import axios, { AxiosResponse } from 'axios';
import { Workflow } from './Workflow';
import WorkflowComponent from './ShowWorkflow';

type WorkflowId = {"page-location":string, "start-element-click": string};

const WorkflowPage = () => {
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
    <div>
      <h1>Workflow List</h1>
      {workflows.map((workflow) => (
        <div key={workflow.id['page-location']} onClick={() => handleWorkflowClick(workflow.id)}>
        <h2>{workflow.name["en"]}</h2>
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

export default WorkflowPage;