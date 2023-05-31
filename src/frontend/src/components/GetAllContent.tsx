import React, { useState } from 'react';
import { Card } from 'react-bootstrap';
import { GetAllContentProps } from '../structures/Entities';
import EditButton from './EditEntityButton';

const GetAllContent : React.FC<GetAllContentProps> = ({ documentsInfo, editPage }) => {

    const [showDetails, setShowDetails] = useState(false);
    const [selectedElementIndex, setSelectedElementIndex] = useState<number>(-1);

    function expand(elementIndex:number): void {
        setShowDetails(!showDetails);
        setSelectedElementIndex(elementIndex);
    }

    return (
        <>
            {documentsInfo && documentsInfo.length > 0 && documentsInfo.map((documentInfo, index) => {
                return(
                <Card key={index} onClick={() => expand(index)}>
                    <Card.Title>{documentInfo.id['page-location']}</Card.Title>
                    {showDetails && index === selectedElementIndex && (
                        <>
                        <Card.Text>{documentInfo.description['en']}</Card.Text>
                        <EditButton redirectTo={editPage} documentId={documentInfo.id}/>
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
        </>
    )
};

export default GetAllContent;