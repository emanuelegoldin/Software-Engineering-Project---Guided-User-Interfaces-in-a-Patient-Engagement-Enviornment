import React from 'react';
import { EditButtonProps } from '../structures/Entities';
import { Button } from 'react-bootstrap';
import { useNavigate } from 'react-router-dom';


const EditButton : React.FC<EditButtonProps> = ({ redirectTo, documentId }) => {
    const navigate = useNavigate();

    const handleRedirect = () => {
        navigate(redirectTo, { state: { documentId: documentId } });
    };
    return (
      <>
        <Button className={"btn-primary"}
        onClick={handleRedirect}>
            edit
        </Button>
      </>
    )
};

export default EditButton;