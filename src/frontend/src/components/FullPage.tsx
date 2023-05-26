import React from 'react';
import { Container, Row, Col } from 'react-bootstrap';
import GetAllContent from './GetAllContent';
import { AllDocumentsProps } from './Entity';
import CreateEntityButton from './CreateEntityButton';


const ElementList : React.FC<AllDocumentsProps> = ({ workflows, hints}) => {
  
    return (
      <>
        <Container fluid className='text-center'>
          <Row>
            <Col>
              <Row>
                <h2>Workflows</h2>
                <GetAllContent entities={workflows} editPage='/editWorkflow'/>
              </Row>
              <div className='d-flex justify-content-end'>
                <CreateEntityButton redirectTo='/createWorkflow'/>
              </div>  
            </Col>
            <Col>
              <Row>
                <h2>Hints</h2>
                <GetAllContent entities={hints} editPage='/editHint'/>
              </Row>
              <div className='d-flex justify-content-end'>
                <CreateEntityButton redirectTo='/createHint'/>
              </div>  
            </Col>
          </Row>
        </Container>
      </>
    )
};

export default ElementList;