import React, { useState } from 'react';
import {  WorkflowViewerProps } from '../../structures/Entities';
import { Button, Modal } from 'react-bootstrap';
import WorkflowViewer from './WorkflowPreview';


const WorkflowModal : React.FC<WorkflowViewerProps> = ({show, onHide, workflow, language}) => {

  const [enabled, setEnabled] = useState<boolean>(false);

  function startPreview(): void {
    setEnabled(true);
  }
  
  return (
    <>
    <Modal
      show={show}
      onHide={onHide}
      size="lg"
      aria-labelledby="contained-modal-title-vcenter"
      centered
      backdrop="static"
      keyboard={false}
    >
      <Modal.Header closeButton>
        <div className="modal-title" id="contained-modal-title-vcenter">
        <Modal.Title id="contained-modal-title-vcenter">
          Preview
        </Modal.Title>
        <Button onClick={startPreview}>Start</Button>
        </div>
      </Modal.Header>
      <Modal.Body>
      <WorkflowViewer workflow={workflow} language={language} enableStep={enabled} setEnableStep={setEnabled}/>
      </Modal.Body>
    </Modal>
    </>
  );
};

export default WorkflowModal;