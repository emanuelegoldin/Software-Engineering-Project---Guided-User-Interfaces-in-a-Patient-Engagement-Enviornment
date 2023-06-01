import HintForm from '../../components/Hint/HintForm';
import React from "react";
import {createHintEndpoint} from "../../structures/Endpoints";
import {useHint} from "../../components/Hint/Hint";
import axios from "axios";

function CreateHint() {
    const {
        hint // TODO @Melanie: Unused variable
    } = useHint(null, '', '');


    // TODO @Melanie: Unused function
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
            <HintForm startElement={""} url={""} onSubmitEndpoint={createHintEndpoint}/>
        </div>
    );
}

export default CreateHint;