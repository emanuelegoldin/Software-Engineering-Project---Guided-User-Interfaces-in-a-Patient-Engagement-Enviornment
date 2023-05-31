import React from 'react';
import { Container, Row, Col } from 'react-bootstrap';
import GetAllContent from './GetAllContent';
import { HintsAndWorkflowsInfo } from '../structures/Entities';
import CreateEntityButton from './CreateEntityButton';


const LargePage : React.FC<HintsAndWorkflowsInfo> = ({ workflows, hints}) => {
  
    return (
      <>
        <Container fluid className='text-center'>
          <Row>
            <Col>
              <Row>
                <h2>Workflows</h2>
                <GetAllContent documentsInfo={workflows} editPage='/editWorkflow'/>
              </Row>
              <div className='d-flex justify-content-end'>
                <CreateEntityButton redirectTo='/createWorkflow'/>
              </div>  
            </Col>
            <Col>
              <Row>
                <h2>Hints</h2>
                <GetAllContent documentsInfo={hints} editPage='/editHint'/>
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

export default LargePage;