import React, {useState} from 'react';
import {Button, Card, Modal} from 'react-bootstrap';
import {DocumentType, previewDummyId, PreviewElement, PreviewProps} from '../structures/Entities';
import WorkflowViewer from './Workflow/WorkflowPreview';
import HintsPreview from './Hint/HintsPreview';


const PreviewModal: React.FC<PreviewProps> = ({show, onHide, documentType, elements, language}) => {

    const [enabled, setEnabled] = useState<boolean>(false);

    function startPreview(): void {
        setEnabled(true);
    }

    function onCloseModal(): void {
        setEnabled(false);
        onHide();
    }

    return (
        <>
            <Modal
                key={`preview-modal-${documentType}-${language}-${show}`}
                show={show}
                onHide={onCloseModal}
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
                <Modal.Body key={`preview-modal-body-${documentType}-${language}-${show}`}>
                    {elements && elements.length > 0 && (
                        elements.map((element: PreviewElement, index) => {
                            return (
                                <>
                                    <div key={index} id={previewDummyId + '-' + index}>
                                        <Card>
                                            <Card.Title>{element['element-selector']}</Card.Title>
                                            <Card.Body>
                                                This would be the element on your page
                                            </Card.Body>
                                        </Card>
                                    </div>
                                </>
                            )
                        }))}
                    {documentType === DocumentType.WORKFLOW ? (
                        <>
                            <WorkflowViewer elements={elements} language={language} enable={enabled}
                                            setEnable={setEnabled}/>
                        </>
                    ) : (
                        <>
                            <HintsPreview elements={elements} language={language} enable={enabled}
                                          setEnable={setEnabled}/>
                        </>
                    )}
                </Modal.Body>
            </Modal>
        </>
    );
};

export default PreviewModal;