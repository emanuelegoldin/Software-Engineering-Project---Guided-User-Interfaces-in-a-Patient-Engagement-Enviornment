import HintForm from '../../components/Hint/HintForm';
import React from "react";
import {createHintEndpoint} from "../../structures/Endpoints";
import {useHint} from "../../components/Hint/Hint";
import axios from "axios";

function CreateHint() {

    return (
        <div>
            <HintForm startElement={""} url={""} onSubmitEndpoint={createHintEndpoint} title={"Create Hint"}/>
        </div>
    );
}

export default CreateHint;