import React, {useState} from 'react';
import {Button, Card, Modal} from 'react-bootstrap';
import {DocumentType, previewDummyId, PreviewElement, PreviewProps} from '../structures/Entities';
import WorkflowViewer from './Workflow/WorkflowPreview';
import HintsPreview from './Hint/HintsPreview';


const PreviewModal: React.FC<PreviewProps> = ({show, onHide, documentType, elements, language}) => {

    const [enabled, setEnabled] = useState<boolean>(false);
    const [buttonLabel, setButtonLabel] = useState<string>(documentType === DocumentType.WORKFLOW ? 'Start Workflow' : 'Activate hints');

    function startPreview(): void {
        setEnabled(!enabled);
        if (documentType === DocumentType.HINT) {
            buttonLabel === 'Activate hints' ? setButtonLabel('Deactivate hints') : setButtonLabel('Activate hints}');
        }
    }

    function onCloseModal(): void {
        setEnabled(false);
        onHide();
    }

    return (
        <>
            <Modal
                key={`preview-modal-${documentType}-${language}-${show}`}
                data-testid={`preview-modal-${documentType}-${language}-${show}`}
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
                        <Button onClick={startPreview}>{buttonLabel}</Button>
                    </div>
                </Modal.Header>
                <Modal.Body>
                    {elements && elements.length > 0 && (
                        elements.map((element: PreviewElement, index) => {
                            return (
                                <Card id={previewDummyId + '-' + index}
                                      key={`previewElement-${element['element-selector']}`}>
                                    <Card.Body>
                                        <Card.Title>{element['element-selector']}</Card.Title>
                                        This would be the element on your page
                                    </Card.Body>
                                </Card>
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
