import React, { useEffect, useState } from 'react';
import { Button, Card } from 'react-bootstrap';
import { EntitiesProps, Entity } from './Entity';
import { useNavigate } from 'react-router-dom';

const GetAllContent : React.FC<EntitiesProps> = ({ entities, editPage }) => {

    const [showDetails, setShowDetails] = useState(false);

    const navigate = useNavigate();

    // TODO: redirect to edit page
    function editElement(event: React.MouseEvent<HTMLButtonElement, MouseEvent>, element: Entity): void {
        event.stopPropagation();
        console.log("Clicked on edit: " + element.id["start-element-click"]);
        navigate(editPage + `/?url=${encodeURIComponent(element.id['page-location'])}&startElement=${encodeURIComponent(element.id["start-element-click"])}`, { state: { elementId: element.id } });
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