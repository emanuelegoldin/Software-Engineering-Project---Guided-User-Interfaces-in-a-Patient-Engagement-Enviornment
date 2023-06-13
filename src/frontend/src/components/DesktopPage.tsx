import React from 'react';
import {Col, Container, Row} from 'react-bootstrap';
import GetAllContent from './GetAllContent';
import {HintsAndWorkflowsInfo} from '../structures/Entities';
import CreateEntityButton from './CreateEntityButton';
import {deleteHintEndpoint, deleteWorkflowEndpoint} from '../structures/Endpoints';


const DesktopPage: React.FC<HintsAndWorkflowsInfo> = ({workflows, hints}) => {


    return (
        <>
            <Container className={"mt-3"}>
                <Row className={"gx-5"}>
                    <Col>
                        <Row>
                            <Col>
                                <h2 data-testid={'workflows'}>Workflows</h2>
                            </Col>
                            <Col>
                                <div className='float-end'>
                                    <CreateEntityButton redirectTo='/createWorkflow'/>
                                </div>
                            </Col>
                        </Row>
                        <Row>
                            <GetAllContent
                                documentsInfo={workflows}
                                editPage='/editWorkflow'
                                deleteEndpoint={deleteWorkflowEndpoint}/>
                        </Row>
                    </Col>
                    <Col>
                        <Row>
                            <Col>
                                <h2>Hints</h2>
                            </Col>
                            <Col>
                                <div className='float-end'>
                                    <CreateEntityButton redirectTo='/createHint'/>
                                </div>
                            </Col>
                        </Row>
                        <Row>
                            <GetAllContent
                                documentsInfo={hints}
                                editPage='/editHint'
                                deleteEndpoint={deleteHintEndpoint}/>
                        </Row>

                    </Col>
                </Row>
            </Container>
        </>
    )
};

export default DesktopPage;
