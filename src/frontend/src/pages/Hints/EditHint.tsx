import {DocumentId} from '../../structures/Entities';
import HintForm from '../../components/Hint/HintForm';
import React from "react";
import {useLocation} from 'react-router-dom';
import {replaceHintEndpoint} from "../../structures/Endpoints";
import {Helmet} from "react-helmet";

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
        <>
            <Helmet>
                <title>Guidance Generation | Edit Hint</title>
            </Helmet>
            <HintForm startElement={id['start-element-click']} url={id['page-location']}
                      onSubmitEndpoint={replaceHintEndpoint} title={"Edit Hint"}/>
        </>
    );
}

export default EditHint;