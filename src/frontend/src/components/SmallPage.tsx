import React, { useState } from 'react';
import { Tabs, Tab } from 'react-bootstrap';
import GetAllContent from './GetAllContent';
import { AllDocumentsProps } from './Entity';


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
          <GetAllContent entities={workflows} />
        </Tab>
        <Tab eventKey="hints" title="Hints">
          <GetAllContent entities={hints} />
        </Tab>
      </Tabs>
    </>
  );
};

export default SmallPage;