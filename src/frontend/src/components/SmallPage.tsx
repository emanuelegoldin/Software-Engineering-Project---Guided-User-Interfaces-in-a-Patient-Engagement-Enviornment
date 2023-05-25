import React, { useEffect, useState } from 'react';
import { Container, Row, Col, Tabs, Tab } from 'react-bootstrap';
import { prependOnceListener } from 'process';
import axios, { AxiosResponse } from 'axios';
import { Workflow } from '../Workflow';
import GetAllContent from './GetAllContent';
import { Hint } from './Hint/Hint';
import { AllDocumentsProps } from './Entity';


const SmallPage : React.FC<AllDocumentsProps> = ({ workflows, hints }) => {
  const [key, setKey] = useState<string>('workflows');
  
  return (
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
  );
};

export default SmallPage;