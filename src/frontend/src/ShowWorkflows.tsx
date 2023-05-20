import React, { useEffect, useState } from 'react';
import axios, { AxiosResponse } from 'axios';
import { Workflow } from './Workflow';

const WorkflowPage = () => {
  const [workflows, setWorkflows] = useState<Workflow[]>([]);

  useEffect(() => {
    const fetchWorkflows = async () => {
      try {
        const response: AxiosResponse<Workflow[]> = await axios.get('https://localhost:8080/getAllWorkflows');
        setWorkflows(response.data);
      } catch (error) {
        console.error('Error fetching workflows:', error);
      }
    };

    fetchWorkflows();
  }, []);

  return (
    <div>
      <h1>Workflow List</h1>
      {workflows.map((workflow) => (
        <div key={workflow.id['page-location']}>
          <h2>{workflow.name[0]}</h2>
        </div>
      ))}
    </div>
  );
};

export default WorkflowPage;