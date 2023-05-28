import React, { useState } from 'react';
import { Tabs, Tab } from 'react-bootstrap';
import GetAllContent from './GetAllContent';
import { AllDocumentsProps } from '../structures/Entities';
import CreateEntityButton from './CreateEntityButton';


const SmallPage : React.FC<AllDocumentsProps> = ({ workflows, hints }) => {
  const [key, setKey] = useState<string>('workflows');
  
  return (
    <>
      <Tabs
        id="controlled-tab-example"
        activeKey={key}
        onSelect={(k) => setKey(k||'workflows')}
        className="mb-3"
      >
        <Tab eventKey="workflows" title="Workflows">
          <GetAllContent entities={workflows} editPage='/editWorkflow'/>
          <div className='d-flex justify-content-end'>
            <CreateEntityButton redirectTo='/createWorkflow'/>
          </div>  
        </Tab>
        <Tab eventKey="hints" title="Hints">
          <GetAllContent entities={hints} editPage='/editHint'/>
          <div className='d-flex justify-content-end'>
            <CreateEntityButton redirectTo='/createHint'/>
          </div> 
        </Tab>
      </Tabs>
    </>
  );
};

export default SmallPage;