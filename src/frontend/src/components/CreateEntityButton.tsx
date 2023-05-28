import React from 'react';
import { CreateButtonProps } from '../structures/Entities';
import { Button } from 'react-bootstrap';
import { useNavigate } from 'react-router-dom';


const CreateEntityButton : React.FC<CreateButtonProps> = ({ redirectTo }) => {
    const navigate = useNavigate();

    const handleRedirect = () => {
        navigate(redirectTo);
    };
    return (
      <>
        <Button className='rounded-circle'
        onClick={handleRedirect}>
            +
        </Button>
      </>
    )
};

export default CreateEntityButton;