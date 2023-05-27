import React, { useEffect, useState } from 'react';
import { StepViewerProps } from './Entity';
import { Modal } from 'react-bootstrap';
import axios, { AxiosResponse } from 'axios';
import { generateHintsEndpoint } from '../structures/Endpoints';
import { HintsPreview } from '../structures/Preview';
import { Steps } from 'intro.js-react'
import HintsViewer from './HintsViewer';


const StepViewer : React.FC<StepViewerProps> = ({show, onHide, hint}) => {
  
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
      <HintsViewer hint={hint}/>
      </Modal.Body>
    </Modal>
    </>
  );
};

export default StepViewer;