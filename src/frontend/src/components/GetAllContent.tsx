import React, { useState } from 'react';
import { Button, Card } from 'react-bootstrap';
import { EntitiesProps, Entity } from '../structures/Entities';
import { useNavigate } from 'react-router-dom';

const GetAllContent : React.FC<EntitiesProps> = ({ entities, editPage }) => {

    const [showDetails, setShowDetails] = useState(false);
    const [selectedElementIndex, setSelectedElementIndex] = useState<number>(-1);

    const navigate = useNavigate();

    function editElement(event: React.MouseEvent<HTMLButtonElement, MouseEvent>, element: Entity): void {
        event.stopPropagation();
        navigate(editPage, { state: { elementId: element.id } });
    }

    function expand(elementIndex:number): void {
        setShowDetails(!showDetails);
        setSelectedElementIndex(elementIndex);
    }

    return (
        <>
            {entities && entities.length > 0 && entities.map((entity, index) => {
                return(
                <Card key={index} onClick={() => expand(index)}>
                    <Card.Title>{entity.id['page-location']}</Card.Title>
                    {showDetails && index === selectedElementIndex && (
                        <>
                        <Card.Text>{entity.description['en']}</Card.Text>
                        <Button onClick={(e) => editElement(e, entity)}>edit</Button>
                        </>
                    )}
                </Card>
                )
            })}
            {entities && entities.length === 0 && (
                <Card>
                    <Card.Title>No elements found</Card.Title>
                </Card>
            )}
        </>
    )
};

export default GetAllContent;