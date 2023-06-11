import {DocumentId} from '../../structures/Entities';
import HintForm from '../../components/Hint/HintForm';
import React from "react";
import {useLocation} from 'react-router-dom';
import {replaceHintEndpoint} from "../../structures/Endpoints";

const EditHint: React.FC = () => {

    const location = useLocation();
    let id: DocumentId;

    if (location.state === null) {
        id = {
            "page-location": "test",
            "start-element-click": "test"
        }
    } else {
        id = location.state.documentId;
    }
    return (
        <div>
            <HintForm startElement={id['start-element-click']} url={id['page-location']}
                      onSubmitEndpoint={replaceHintEndpoint} title={"Edit Hint"} canEditId={false}/>
        </div>
    );
}

export default EditHint;