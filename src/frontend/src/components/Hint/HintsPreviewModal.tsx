import React, { useState } from 'react';
import { StepViewerProps } from '../../structures/Entities';
import { Modal } from 'react-bootstrap';
import HintsPreview from './HintsPreview';


const HintsPreviewModal : React.FC<StepViewerProps> = ({show, onHide, hint}) => {
  
  const [enabled, setEnabled] = useState(true);
  const [initialStep, setInitialStep] = useState(0);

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
      <HintsPreview hint={hint}/>
      </Modal.Body>
    </Modal>
    </>
  );
};

export default HintsPreviewModal;