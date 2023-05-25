import React, { useEffect, useState } from 'react';
import { Container, Row, Col } from 'react-bootstrap';
import { prependOnceListener } from 'process';
import axios, { AxiosResponse } from 'axios';
import { Workflow } from '../Workflow';
import GetAllContent from './GetAllContent';
import { Hint } from './Hint/Hint';
import { AllDocumentsProps } from './Entity';


const ElementList : React.FC<AllDocumentsProps> = ({ workflows, hints}) => {
  
    return (
        <>
        <Container fluid className='text-center'>
      <Row>
        <Col>
          <h2>Workflows</h2>
          <GetAllContent entities={workflows} />
        </Col>
        <Col>
          <h2>Hints</h2>
          <GetAllContent entities={hints} />
        </Col>
      </Row>
    </Container>
        </>
    )
};

export default ElementList;