import React from 'react';
import { Modal } from 'react-bootstrap';
import { ConfirmDeletionProps } from '../structures/Entities';
import axios from 'axios';

const ConfirmDeletionModal: React.FC<ConfirmDeletionProps> = ({show, onHide, documentId, endpoint}) => {

    const onDelete= async () => {
        await axios.post(endpoint, {url: documentId['page-location'], startElement: documentId['start-element-click']})
            .then((response) => {
                console.log(response.data);
            })
            .catch((error) => {
                console.log(error);
            });
        onHide();
    }

    return (
        <>
        <Modal
        show={show}
        onHide={onHide}
        size="lg"
        aria-labelledby="contained-modal-title-vcenter"
        centered
        backdrop="static"
        keyboard={false}
        >
        <Modal.Header closeButton>
            <Modal.Title id="contained-modal-title-vcenter">
                Are you sure you want to delete this element?
            </Modal.Title>
        </Modal.Header>
        <Modal.Footer>
            <button onClick={onHide}>Cancel</button>
            <button onClick={onDelete}>Delete</button>
        </Modal.Footer>
        </Modal>
        </>
    );
};

export default ConfirmDeletionModal;