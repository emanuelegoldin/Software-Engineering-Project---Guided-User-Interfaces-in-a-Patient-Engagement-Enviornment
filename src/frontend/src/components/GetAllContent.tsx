import React, { useEffect, useState } from 'react';
import { Button, Card } from 'react-bootstrap';
import { EntitiesProps, Entity } from './Entity';

const GetAllContent : React.FC<EntitiesProps> = ({ entities }) => {

    const [showDetails, setShowDetails] = useState(false);

    // TODO: redirect to edit page
    function editElement(element: Entity): void {
        console.log(element);
    }

    return (
        <>
            {entities && entities.length > 0 && entities.map((e, index) => {
                return(
                <Card key={index}>
                    <Card.Title>{e.id['page-location']}</Card.Title>
                    {showDetails && (
                        <>
                        <Card.Text>{e.description['en']}</Card.Text>
                        <Button onClick={() => editElement(e)}>edit</Button></>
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