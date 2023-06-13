import React from 'react';
import axios from 'axios';
import Notiflix from "notiflix";
import {DocumentId} from "../structures/Entities";

export function showConfirmDeletionModal(documentId: DocumentId, endpoint: string){
    console.log("DocumentID: ", documentId)
    Notiflix.Confirm.show(
        'Confirmation',
        'Are you sure you want to delete this element?',
        'Yes',
        'No',
        function okCb() {
            console.log("DocumentID: ", documentId)
            onDelete(documentId, endpoint).then(() => window.location.reload());
        },
        function cancelCb() {

        },
        {
            width: '320px',
            borderRadius: '8px',
            // etc...
        },
    );
}

async function onDelete(documentId: any, endpoint: string) {
    await axios.post(endpoint, {url: documentId['page-location'], startElement: documentId['start-element-click']})
        .then((response) => {
            console.log(response.data);
        })
        .catch((error) => {
            console.log(error);
        });
}