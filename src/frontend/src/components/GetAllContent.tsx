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
                    <Card className={"gy-2"} key={index} onClick={() => expand(index)}>
                        <Card.Title>{documentInfo.id['page-location']}</Card.Title>
                        {showDetails && index === selectedElementIndex && (
                            <>
                                <Card.Text>{documentInfo.description['en']}</Card.Text>
                                <ButtonGroup className={"pb-3"}>
                                    <EditButton redirectTo={editPage} documentId={documentInfo.id}/>
                                    <DeleteButton
                                        setId={() => setCurrentDocumentId(documentInfo.id)}
                                        setShowConfirmModal={() => setShowConfirmDeletionModal(true)}/>
                                </ButtonGroup>
                            </>
                        )}
                    </Card>
                )
            })}
            {documentsInfo && documentsInfo.length === 0 && (
                <Card>
                    <Card.Title>No elements found</Card.Title>
                </Card>
            )}
            {!documentsInfo && (
                <Card>
                    <Card.Title>Loading...</Card.Title>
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