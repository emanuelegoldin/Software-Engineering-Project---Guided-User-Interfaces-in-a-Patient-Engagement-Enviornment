import React, {useState} from 'react';
import {ButtonGroup, Card} from 'react-bootstrap';
import {DocumentId, GetAllContentProps} from '../structures/Entities';
import EditButton from './EditEntityButton';
import ConfirmDeletionModal from './ConfirmDeletetionModal';
import DeleteButton from './DeleteEntityButton';

const GetAllContent: React.FC<GetAllContentProps> = ({documentsInfo, editPage, deleteEndpoint}) => {

    const [showDetails, setShowDetails] = useState(false);
    const [showConfirmDeletionModal, setShowConfirmDeletionModal] = useState(false);
    const [currentDocumentId, setCurrentDocumentId] = useState<DocumentId>({
        "page-location": '',
        "start-element-click": ''
    });
    const [selectedElementIndex, setSelectedElementIndex] = useState<number>(-1);

    function expand(elementIndex: number): void {
        if (showDetails && elementIndex === selectedElementIndex)
            setShowDetails(false);
        else setShowDetails(true);
        setSelectedElementIndex(elementIndex);
    }

    return (
        <>
            {documentsInfo && documentsInfo.length > 0 && documentsInfo.map((documentInfo, index) => {
                return (
                    <Card className={"gy-2"}
                          data-testid={`card-${documentInfo.id["start-element-click"]}=${documentInfo.id["page-location"]}-click`}
                          key={`card-${documentInfo.id["start-element-click"]}=${documentInfo.id["page-location"]}`}
                          onClick={() => expand(index)}>
                        <Card.Body>
                            <Card.Title
                                data-testid={`card-${documentInfo.id["start-element-click"]}=${documentInfo.id["page-location"]}-name`}>{documentInfo.name}</Card.Title>
                            <Card.Subtitle
                                data-testid={`card-${documentInfo.id["start-element-click"]}=${documentInfo.id["page-location"]}-at`}>at {documentInfo.id['page-location']}</Card.Subtitle>
                            {showDetails && index === selectedElementIndex && (
                                <>
                                    <Card.Text
                                        data-testid={`card-${documentInfo.id["start-element-click"]}=${documentInfo.id["page-location"]}-description`}>
                                        {documentInfo.description}
                                    </Card.Text>
                                    <ButtonGroup className={"float-end"}>
                                        <EditButton redirectTo={editPage} documentId={documentInfo.id}/>
                                        <DeleteButton
                                            setId={() => setCurrentDocumentId(documentInfo.id)}
                                            setShowConfirmModal={() => setShowConfirmDeletionModal(true)}/>
                                    </ButtonGroup>
                                </>
                            )}
                        </Card.Body>
                    </Card>
                )
            })}
            {documentsInfo && documentsInfo.length === 0 && (
                <Card>
                    <Card.Title>No elements found</Card.Title>
                </Card>
            )}
            {!documentsInfo && (
                <Card className={"gy-2"}>
                    <Card.Body>
                        <Card.Title>Loading...</Card.Title>
                    </Card.Body>
                </Card>
            )}
            <ConfirmDeletionModal
                show={showConfirmDeletionModal}
                onHide={() => setShowConfirmDeletionModal(false)}
                documentId={currentDocumentId}
                endpoint={deleteEndpoint}/>
        </>
    )
};

export default GetAllContent;
