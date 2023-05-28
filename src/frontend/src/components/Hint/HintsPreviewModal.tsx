import React, { useState } from 'react';
import { HintsViewerProps } from '../../structures/Entities';
import { Button, Modal } from 'react-bootstrap';
import HintsPreview from './HintsPreview';


const HintsPreviewModal : React.FC<HintsViewerProps> = ({show, onHide, hint, language}) => {
  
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
        <Modal.Title id="contained-modal-title-vcenter">
          Preview
        </Modal.Title>
        <Button onClick={startPreview}>Start</Button>
      </Modal.Header>
      <Modal.Body>
      <HintsPreview hint={hint} language={language} showHits={enabled} setShowHits={setEnabled}/>
      </Modal.Body>
    </Modal>
    </>
  );
};

export default HintsPreviewModal;