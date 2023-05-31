import HintForm from './HintForm';
import React from "react";
import {createHintEndpoint} from "../../structures/Endpoints";
import {useHint} from "../../components/Hint/Hint";
import axios from "axios";

function CreateHint() {

    return (
        <div>
            <h1>Create Hint</h1>
            <HintForm startElement={""} url={""} onSubmitEndpoint={createHintEndpoint}/>
        </div>
    );
}

export default CreateHint;