import React, { useEffect, useState } from 'react';
import { StepViewerProps } from './Entity';
import { Modal } from 'react-bootstrap';
import axios, { AxiosResponse } from 'axios';
import { generateHintsEndpoint } from '../structures/Endpoints';
import { HintsPreview } from '../structures/Preview';


const StepViewer : React.FC<StepViewerProps> = ({show, onHide, document}) => {
    const [introJS, setIntroJS] = useState<HintsPreview>();
    useEffect(() => {
            const generateIntroJSCode = async () => {
            try {
                const response: AxiosResponse<HintsPreview> = await axios.post(generateHintsEndpoint, {...document});
                setIntroJS(response.data);
            } catch (error) {
                console.error('Error generating introJS code for hints:', error);
            }
            };
    
        generateIntroJSCode();
        },[])	
  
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
        <p>{document?.type}</p>
        <h4>introJS Code</h4>
        <p>{introJS?.introJSScript}</p>
      </Modal.Body>
    </Modal>
    </>
  );
};

export default StepViewer;