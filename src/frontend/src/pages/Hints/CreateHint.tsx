import HintForm from './HintForm';
import React from "react";
import {createHintEndpoint} from "../../structures/Endpoints";
import { createHintEndpoint } from '../../structures/Endpoints';

function CreateHint() {
    const {
        hint
    } = useHint(null, '', '');


    const handleFormSubmit = (e: React.FormEvent, hint: any) => {
        console.log(JSON.stringify(hint));
        e.preventDefault();
        axios.post(createHintEndpoint, hint)
            .then((response: { data: any; }) => {
                console.log(response.data);
            });
    };

    return (
        <div>
            <h1>Create Hint</h1>
            <HintForm startElement= {""} url = {""} onSubmitEndpoint = {createHintEndpoint}/>
        </div>
    );
}

export default CreateHint;