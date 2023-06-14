import React from 'react';
import axios from 'axios';
import Notiflix from "notiflix";
import {DocumentId} from "../structures/Entities";

export function showConfirmDeletionModal(documentId: DocumentId, endpoint: string){
    Notiflix.Confirm.show(
        'Confirmation',
        'Are you sure you want to delete this element?',
        'Yes',
        'No',
        function okCb() {
            onDelete(documentId, endpoint)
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
           if(response.status == 200){
               window.location.reload();
               Notiflix.Notify.success("Item has been deleted successfully!")
           } else if (response.status !== 200) {
               Notiflix.Notify.warning(response.data)
           }
        })
        .catch((err) => {
            Notiflix.Report.failure(
                "Error",
                err.response.data,
                "Okay"
            );
        });
}
