import HintForm from './HintForm';
import React from "react";
import {useHint} from "../../components/Hint/Hint";
import axios from "axios";

function CreateHint() {
    const {
        hint
    } = useHint(null, '', '');


    const handleFormSubmit = (e: React.FormEvent, hint: any) => {
        console.log(JSON.stringify(hint));
        e.preventDefault();
        axios.post('http://localhost:8080/createHint', hint)
            .then((response: { data: any; }) => {
                console.log(response.data);
            });
    };

    return (
        <div>
            <h1>Create Hint</h1>
            <HintForm startElement= {""} url = {""}/>
        </div>
    );
}

export default CreateHint;