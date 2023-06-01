import React from 'react';
import {Col, Container, Row} from 'react-bootstrap';
import GetAllContent from './GetAllContent';
import {HintsAndWorkflowsInfo} from '../structures/Entities';
import CreateEntityButton from './CreateEntityButton';
import {deleteHintEndpoint, deleteWorkflowEndpoint} from '../structures/Endpoints';


const DesktopPage: React.FC<HintsAndWorkflowsInfo> = ({workflows, hints}) => {

    return (
        <>
            <Container className='text-center'>
                <Row className={"gx-5"}>
                    <Col>
                        <Row>
                            <h2>Workflows</h2>
                            <GetAllContent
                                documentsInfo={workflows}
                                editPage='/editWorkflow'
                                deleteEndpoint={deleteWorkflowEndpoint}/>
                        </Row>
                        <div className='d-flex justify-content-end'>
                            <CreateEntityButton redirectTo='/createWorkflow'/>
                        </div>
                    </Col>
                    <Col>
                        <Row>
                            <h2>Hints</h2>
                            <GetAllContent
                                documentsInfo={hints}
                                editPage='/editHint'
                                deleteEndpoint={deleteHintEndpoint}/>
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

export default DesktopPage;