import React, {useState} from 'react';
import {Tab, Tabs} from 'react-bootstrap';
import GetAllContent from './GetAllContent';
import {HintsAndWorkflowsInfo} from '../structures/Entities';
import CreateEntityButton from './CreateEntityButton';
import {deleteHintEndpoint, deleteWorkflowEndpoint} from '../structures/Endpoints';


const MobilePage: React.FC<HintsAndWorkflowsInfo> = ({workflows, hints}) => {
    const [key, setKey] = useState<string>('workflows');

    return (
        <>
            <Tabs
                id="controlled-tab-example"
                activeKey={key}
                onSelect={(k) => setKey(k || 'workflows')}
                className="mb-3"
            >
                <Tab eventKey="workflows" title="Workflows">
                    <GetAllContent
                        documentsInfo={workflows}
                        editPage='/editWorkflow'
                        deleteEndpoint={deleteWorkflowEndpoint}/>
                    <div className='d-flex justify-content-end'>
                        <CreateEntityButton redirectTo='/createWorkflow'/>
                    </div>
                </Tab>
                <Tab eventKey="hints" title="Hints">
                    <GetAllContent
                        documentsInfo={hints}
                        editPage='/editHint'
                        deleteEndpoint={deleteHintEndpoint}/>
                    <div className='d-flex justify-content-end'>
                        <CreateEntityButton redirectTo='/createHint'/>
                    </div>
                </Tab>
            </Tabs>
        </>
    );
};

export default MobilePage;
