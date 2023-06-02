import React from 'react';
import {DeleteButtonProps} from '../structures/Entities';
import {Button} from 'react-bootstrap';


const DeleteButton: React.FC<DeleteButtonProps> = ({setShowConfirmModal, setId}) => {

    const handleDelete = () => {
        setId();
        setShowConfirmModal(true);
    };


    return (
        <>
            <Button
                className={"btn-danger"}
                onClick={handleDelete}>
                delete
            </Button>
        </>
    )
};

export default DeleteButton;