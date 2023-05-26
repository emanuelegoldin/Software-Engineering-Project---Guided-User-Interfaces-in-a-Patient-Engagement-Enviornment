import React from 'react';
import { AllDocumentsProps, CreateButtonProps, EntitiesProps } from './Entity';
import { Button } from 'react-bootstrap';
import { Navigate, useNavigate } from 'react-router-dom';


const CreateEntityButton : React.FC<CreateButtonProps> = ({ redirectTo }) => {
    const navigate = useNavigate();

    const handleRedirect = () => {
        navigate(redirectTo);
    };
    return (
      <>
        <Button className='rounded-circle'
        onClick={() => {handleRedirect()}}>
            +
        </Button>
      </>
    )
};

export default CreateEntityButton;