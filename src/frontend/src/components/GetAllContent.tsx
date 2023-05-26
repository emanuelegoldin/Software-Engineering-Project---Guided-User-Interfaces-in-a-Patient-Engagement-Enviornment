import React, { useEffect, useState } from 'react';
import { Button, Card } from 'react-bootstrap';
import { EntitiesProps, Entity } from './Entity';

const GetAllContent : React.FC<EntitiesProps> = ({ entities }) => {

    const [showDetails, setShowDetails] = useState(false);

    // TODO: redirect to edit page
    function editElement(event: React.MouseEvent<HTMLButtonElement, MouseEvent>, element: Entity): void {
        event.stopPropagation();
        console.log("Clicked on edit: " + element);
    }

    function expand(): void {
        setShowDetails(!showDetails);
    }

    return (
        <>
            {entities && entities.length > 0 && entities.map((entity, index) => {
                return(
                <Card key={index} onClick={expand}>
                    <Card.Title>{entity.id['page-location']}</Card.Title>
                    {showDetails && (
                        <>
                        <Card.Text>{entity.description['en']}</Card.Text>
                        <Button onClick={(e) => editElement(e, entity)}>edit</Button></>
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