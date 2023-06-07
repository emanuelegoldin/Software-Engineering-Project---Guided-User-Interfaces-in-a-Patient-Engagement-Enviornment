import React, {useEffect, useState} from 'react';
import 'bootstrap/dist/css/bootstrap.min.css';
import HintElementComponent from "./HintElementComponent";
import {useHint} from "./Hint";
import axios from "axios";
import {useNavigate} from 'react-router-dom';
import Notiflix from 'notiflix';
import {isFormValid} from "../../pages/Hints/HintValidator";
import PreviewAndSaveComponent from "../PreviewAndSaveComponent";
import LanguageNavigationComponent from "../../components/LanguageNavigationComponent";
import {DocumentType} from '../../structures/Entities';
import {Col, Container, Form, InputGroup, Row} from "react-bootstrap";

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
    }, [status, navigate])

    if (hint === null) {
        return <div>Loading...</div>;
    }


    const handleSubmit = (e: React.FormEvent) => {
        e.preventDefault();

        if (!isFormValid(hint)) {
            return
        }

        if (hint._id !== undefined) {
            hint._id = undefined;
        }
        axios.post(onSubmitEndpoint, hint)
            .then(response => {
                if (response.status === 200) {
                    setStatus('success');
                    Notiflix.Notify.success("Hint has been saved successfully!")
                } else if (response.status !== 200) {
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
        <>
            <Container>
                <LanguageNavigationComponent title={title} setSelectedLanguage={setSelectedLanguage}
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
                        <InputGroup className="mt-3">
                            <InputGroup.Text>Name</InputGroup.Text>
                            <Form.Control
                                type="text"
                                id={"hint-name"}
                                data-testid={"Hint Name"}
                                value={hint.name || ''}
                                onChange={(e) => handleNestedChange(e.target.value, selectedLanguage, 'name')}/>
                        </InputGroup>
                        <InputGroup className="mt-3">
                            <InputGroup.Text>Description</InputGroup.Text>
                            <Form.Control
                                as={"textarea"}
                                type="text"
                                id={"hint-description"}
                                data-testid={"Hint Description"}
                                rows={3}
                                value={hint.description || ''}
                                onChange={(e) => handleNestedChange(e.target.value, selectedLanguage, 'description')}/>
                        </InputGroup>
                    </div>
                    <div className="mb-3">
                        <Row>
                            <Col>
                                <h2>Hint Elements</h2>
                            </Col>
                            <Col>
                                <div className={"btn-group float-end"}>
                                    <button type="button" className="btn btn-primary something"
                                            onClick={handleAddHintElement}>Add Hint Element
                                    </button>
                                    <button type={"button"} className="btn btn-danger something"
                                            onClick={(e) => handleRemoveHintElement(hint.hints.length - 1)}>Remove Hint
                                        Element
                                    </button>
                                </div>
                            </Col>
                        </Row>
                        {hint.hints.map((hint, index) => (
                            <HintElementComponent key={`hint-element-selector-${index}`}
                                                  hintElement={hint} index={index}
                                                  handleHintElementChange={handleHintElementChange}
                                                  handleNestedHintElementChange={handleNestedHintElementChange}/>))}
                    </div>
                    <PreviewAndSaveComponent previewElements={hint.hints} language={selectedLanguage}
                                             documentType={DocumentType.HINT}/>
                </form>
            </Container>
        </>
    );
};

export default HintForm;

