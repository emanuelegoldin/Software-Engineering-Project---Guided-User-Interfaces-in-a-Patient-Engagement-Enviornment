import React, {useEffect, useState} from 'react';
import {CKEditor} from '@ckeditor/ckeditor5-react';
import ClassicEditor from '@ckeditor/ckeditor5-build-classic';
import 'bootstrap/dist/css/bootstrap.min.css';
import HintElementComponent from "./HintElementComponent";
import {useHint} from "../../components/Hint/Hint";
import axios from "axios";
import {useNavigate} from 'react-router-dom';
import Notiflix from 'notiflix';
import {isFormValid} from "../../pages/Hints/HintValidator";
import PreviewAndSaveComponent from "../PreviewAndSaveComponent";
import LanguageNavigationComponent from "../../components/LanguageNavigationComponent";
import { DocumentType } from '../../structures/Entities';

interface HintId {
    startElement: string,
    url: string,
    onSubmitEndpoint: string;
    title: string;
}

const HintForm: React.FC<HintId> = ({startElement, url, onSubmitEndpoint, title}) => {
    const navigate = useNavigate();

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
        availableLanguages, setSelectedLanguage, selectedLanguage, handleAddLanguage
    } = useHint(null, url, startElement);

    const [status, setStatus] = useState('none');
    useEffect(() => {
        if (status === 'success') {
            navigate('/');
        }
    }, [status])

    if (hint === null) {
        return <div>Loading...</div>;
    }


    const handleSubmit = (e: React.FormEvent) => {
        e.preventDefault();

        if(!isFormValid(hint)){ return}
        
        if (hint._id !== undefined) {
            hint._id = undefined;
        }
        axios.post(onSubmitEndpoint, hint)
            .then(response => {
                if (response.status === 200) {
                    setStatus('success');
                    Notiflix.Notify.success("Hint has been saved successfully!")
                } else if (response.status !== 200){
                    Notiflix.Notify.warning(response.data)
                }
            }).catch((err) => {
            Notiflix.Report.failure(
                "Error",
                err.response.data,
                "Okay"
            );
        });
    };

    return (
        <div className={"container mt-5"}>
            <LanguageNavigationComponent        title={title} setSelectedLanguage={setSelectedLanguage}
                                                availableLanguages={availableLanguages}
                                                selectedLanguage={selectedLanguage}
                                                handleAddLanguage={handleAddLanguage}/>
            <form onSubmit={handleSubmit} className={"mt-3"}>
                <div className={"input-group mb-3 main-content"}>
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
                    <CKEditor key={`ckeditor-edit-${selectedLanguage}`} editor={ClassicEditor}
                              data={hint.description[selectedLanguage] || ''}
                              data-testid={"Hint Description"}
                              onChange={(event, editor) => {
                                  const data = editor.getData();
                                  handleNestedChange(data, selectedLanguage, 'description');
                              }}/>
                </div>
                <div className="mb-3 something"><h2>HintElements</h2>
                    {hint.hints.map((hint, index) => (
                        <HintElementComponent key={`hint-element-selector-${index}`}
                                              hintElement={hint} index={index}
                                              handleHintElementChange={handleHintElementChange}
                                              handleNestedHintElementChange={handleNestedHintElementChange}/>))}
                    <div className={"btn-group something"}>
                        <button type="button" className="btn btn-primary something" onClick={handleAddHintElement}>Add
                            HintElement
                        </button>
                        <button type={"button"} className="btn btn-danger something"
                                onClick={(e) => handleRemoveHintElement(hint.hints.length - 1)}>Remove HintElement
                        </button>
                    </div>
                </div>
                <div>
                    {/* TODO: this <br> looks very bad, i just did not manage to avoid the buttons to stick to the end */}
                    <br/><br/>
                </div>
                <PreviewAndSaveComponent previewElements={hint.hints} language={selectedLanguage} documentType={DocumentType.HINT}/>
            </form>
        </div>);
};

export default HintForm;

