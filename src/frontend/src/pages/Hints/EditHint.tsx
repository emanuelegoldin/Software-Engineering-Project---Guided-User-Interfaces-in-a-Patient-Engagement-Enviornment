import {DocumentId} from '../../structures/Entities';
import HintForm from '../../components/Hint/HintForm';
import React from "react";
import {useLocation} from 'react-router-dom';
import {replaceHintEndpoint} from "../../structures/Endpoints";

const EditHint: React.FC = () => {

    const location = useLocation();
    const id: DocumentId = location.state.documentId;

    if (id === null) {
        return (
            <div>
                TODO: error handling
            </div>
        )
    }
    return (
        <div>
            <h1>Edit Hint</h1>
            <HintForm startElement={id['start-element-click']} url={id['page-location']}
                      onSubmitEndpoint={replaceHintEndpoint}/>
        </div>
    );
}

export default EditHint;