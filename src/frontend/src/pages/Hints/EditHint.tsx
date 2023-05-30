import { Id } from '../../structures/Entities';
import HintForm from './HintForm';
import React from "react";
import {replaceHintEndpoint} from "../../structures/Endpoints";
import { useLocation } from 'react-router-dom';

const EditHint:React.FC = () => {
    const location = useLocation();
    const id: Id = location.state.elementId;
    //const queryParameters = new URLSearchParams(window.location.search)
    //const url_value = queryParameters.get("url")
    //const startElement_value = queryParameters.get("startElement")
    if(id === null){
        return (
            <div>
                TODO: error handling
            </div>
        )
    }
    return (
        <div>
            <h1>Edit Hint</h1>
            <HintForm startElement = {startElement_value} url = {url_value} onSubmitEndpoint={replaceHintEndpoint}/>
        </div>
    );
}

export default EditHint;