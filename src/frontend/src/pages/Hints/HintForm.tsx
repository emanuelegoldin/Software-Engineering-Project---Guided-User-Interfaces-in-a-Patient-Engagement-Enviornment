import React, {useEffect, useState} from 'react';
import {CKEditor} from '@ckeditor/ckeditor5-react';
import ClassicEditor from '@ckeditor/ckeditor5-build-classic';
import 'bootstrap/dist/css/bootstrap.min.css';
import HintElementComponent from "./HintElementComponent";
import {useHint} from "../../components/Hint/Hint";
import HintsPreviewModal from '../../components/Hint/HintsPreviewModal';
import {Button} from 'react-bootstrap';
import axios from "axios";
import {useNavigate} from 'react-router-dom';
import Notiflix from 'notiflix';
import {hasInvalidDescription, isValidUrl, mapHasInvalidValue} from "../FormValidatorHelper";

interface HintId {
    startElement: string,
    url: string,
    onSubmitEndpoint: string;
}

const HintForm: React.FC<HintId> = ({startElement, url, onSubmitEndpoint}) => {
    const navigate = useNavigate();

    // we need this for the new line
    Notiflix.Report.init({
        plainText: false,
    });

    const {
        hint,
        setHint,
        handleNestedChange,
        handleNestedHintElementChange,
        handleHintElementChange,
        handleAddHintElement,
        handleRemoveHintElement,
    } = useHint(null, url, startElement);
    const [showPreview, setShowPreview] = useState<boolean>(false);

    const [status, setStatus] = useState('none');
    useEffect(() => {
        if (status === 'success') {
            navigate('/');
        }
    }, [status])

    if (hint === null) {
        return <div>Loading...</div>;
    }


    function isFormValid() {
        let errorMsg: string = '';
        console.log(hint?.description)
        if(hint?.description === undefined || mapHasInvalidValue(hint?.description)){
            errorMsg += "The description can not be empty!<br>"
        }
        if(!isValidUrl(hint?.id["page-location"])){
            errorMsg += "The page location is not a valid url!<br>"
        }
        if(hasInvalidDescription(hint?.hints)){
            errorMsg += "All of the hint elements must have a valid description!<br>"
        }

        if(errorMsg !== ''){
            Notiflix.Report.warning(
                "Warning",
                errorMsg,
                "Okay"
            );
            return false;
        }
        return true;
    }

    const handleSubmit = (e: React.FormEvent) => {
        e.preventDefault();
        if(isFormValid()){
            if (hint._id !== undefined) {
                hint._id = undefined;
            }
            axios.post(onSubmitEndpoint, hint)
                .then(response => {
                    if (response.status === 200) {
                        setStatus('success');
                        Notiflix.Notify.success("Hint has been saved successfully!")
                    }
                }).catch((err) => {
                Notiflix.Report.failure(
                    "Error",
                    err.response.data,
                    "Okay"
                );
            });
        }
    };

    function preview(): void {
        setShowPreview(true);
    }

    return (
        <div className={"container mt-5"}>
            <form onSubmit={handleSubmit} className={"mt-3"}>
                <div className={"input-group mb-3"}>
                    <span className="input-group-text" id="addon-wrapping">URL</span><input type="text"
                                                                                            name="page-location"
                                                                                            value={hint.id["page-location"]}
                                                                                            onChange={(e) => handleNestedChange(e.target.value, 'page-location', 'id')}
                                                                                            className="form-control"
                                                                                            placeholder={"Please enter the url of the page"}
                                                                                            required/>
                    <span className="input-group-text" id="addon-wrapping">Start Element Selector</span><input
                                                                                            type="text" name="start-element-click"
                                                                                            value={hint.id["start-element-click"]}
                                                                                            onChange={(e) => handleNestedChange(e.target.value, 'start-element-click', 'id')}
                                                                                            className="form-control"
                                                                                            placeholder={"Please enter the trigger element"}
                                                                                            required/>
                </div>
                <div className="mb-3">
                    <label>Description (English):</label>
                    <CKEditor editor={ClassicEditor} data={hint.description.en || ''} onChange={(event, editor) => {
                        const data = editor.getData();
                        setHint({...hint, description: {...hint.description, en: data}});
                    }}/>
                </div>
                <div className="mb-3"><h2>HintElements</h2>
                    {hint.hints.map((hint, index) => (
                        <HintElementComponent key={`hint-${hint["element-selector"]}`}
                                              hintElement={hint} index={index}
                                              handleHintElementChange={handleHintElementChange}
                                              handleNestedHintElementChange={handleNestedHintElementChange}/>))}
                    <div className={"btn-group"}>
                        <button type="button" className="btn btn-primary" onClick={handleAddHintElement}>Add
                            HintElement
                        </button>
                        <button type={"button"} className="btn btn-danger"
                                onClick={(e) => handleRemoveHintElement(hint.hints.length - 1)}>Remove HintElement
                        </button>
                    </div>

                </div>
                <button type="submit" className="btn btn-success float-end">Save Hint</button>
            </form>
            <HintsPreviewModal show={showPreview} onHide={() => setShowPreview(false)} hint={hint} language={'en'}/>
            <Button onClick={preview}>Preview</Button>
        </div>);
};

export default HintForm;

