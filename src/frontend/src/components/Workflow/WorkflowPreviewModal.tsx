import React from 'react';
import {  WorkflowViewerProps } from '../../structures/Entities';
import { Modal } from 'react-bootstrap';
import WorkflowViewer from './WorkflowPreview';


const WorkflowModal : React.FC<WorkflowViewerProps> = ({show, onHide, introJSProps}) => {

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
        <Modal.Title id="contained-modal-title-vcenter">
          Preview
        </Modal.Title>
      </Modal.Header>
      <Modal.Body>
      <WorkflowViewer workflow={introJSProps.workflow} language={introJSProps.language}/>
      </Modal.Body>
    </Modal>
    </>
  );
};

export default WorkflowModal;