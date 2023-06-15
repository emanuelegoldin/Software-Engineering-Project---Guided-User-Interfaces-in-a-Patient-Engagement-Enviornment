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
import {generateHintsEndpoint} from "../../structures/Endpoints";
import Accordion from "react-bootstrap/Accordion";

interface HintId {
    startElement: string,
    url: string,
    onSubmitEndpoint: string;
    title: string;
    canEditId: boolean;
}

const HintForm: React.FC<HintId> = ({startElement, url, onSubmitEndpoint, title, canEditId}) => {
    const navigate = useNavigate();

    Notiflix.Report.init({
        plainText: false,
    });

    const {
        hint,
        handleChange,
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

        if (!isFormValid(hint).isValid) {
            return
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

    const handleCopyJSCode = () => {
        if(!isFormValid(hint).isValid){ return}
        axios.post(generateHintsEndpoint, {document: hint, lang: selectedLanguage})
            .then(response => {
                if (response.status === 200) {
                    navigator.clipboard.writeText(response.data).then(() => Notiflix.Notify.info("JavaScript code for the hint has been saved copied to the clipboard!"))
                } else if (response.status !== 200){
                    Notiflix.Notify.warning(response.data)
                }
            }).catch((err) => {
            Notiflix.Report.failure(
                "Error",
                err.response,
                "Okay"
            );
        });
    }


    return (
        <>
            <Container>
                <LanguageNavigationComponent title={title} setSelectedLanguage={setSelectedLanguage}
                                             availableLanguages={availableLanguages}
                                             selectedLanguage={selectedLanguage}
                                             handleAddLanguage={handleAddLanguage}/>
                <form onSubmit={handleSubmit} className={"mt-3"}>
                    <InputGroup className={"mb-3"}>
                        <InputGroup.Text id="addon-wrapping">URL</InputGroup.Text>
                        <Form.Control
                            type="text"
                            name="page-location"
                            data-testid={"Hint URL"}
                            value={hint.id["page-location"]}
                            onChange={(e) => handleNestedChange(e.target.value, 'page-location', 'id')}
                            className="form-control"
                            placeholder={"Please enter the url of the page"}
                            disabled={!canEditId}
                            required/>
                        <InputGroup.Text id="addon-wrapping">Start Element Selector</InputGroup.Text>
                        <Form.Control
                            data-testid={"Hint Start Element Selector"}
                            type="text" name="start-element-click"
                            value={hint.id["start-element-click"]}
                            onChange={(e) => handleNestedChange(e.target.value, 'start-element-click', 'id')}
                            className="form-control"
                            placeholder={"Please enter the trigger element"}
                            disabled={!canEditId}
                            required/>
                    </InputGroup>
                    <div className="mb-3">
                        <InputGroup className="mt-3">
                            <InputGroup.Text>Name</InputGroup.Text>
                            <Form.Control
                                type="text"
                                id={"hint-name"}
                                data-testid={"Hint Name"}
                                value={hint.name || ''}
                                placeholder={"Please enter the name of the hint"}
                                onChange={(e) => handleChange(e.target.value, 'name')}
                                required/>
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
                                placeholder={"Please enter a description"}
                                required
                                onChange={(e) => handleChange(e.target.value, 'description')}/>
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
                                            onClick={() => handleRemoveHintElement(hint.hints.length - 1)}>Remove Hint
                                        Element
                                    </button>
                                </div>
                            </Col>
                        </Row>
                        <Accordion>
                            {hint.hints.map((hint, index) => (
                                <HintElementComponent key={`hint-element-selector-${index}`}
                                                      hintElement={hint} index={index}
                                                      handleHintElementChange={handleHintElementChange}
                                                      handleNestedHintElementChange={handleNestedHintElementChange}
                                                      language={selectedLanguage}/>))}
                        </Accordion>
                    </div>
                    <PreviewAndSaveComponent previewElements={hint.hints} language={selectedLanguage}
                                             documentType={DocumentType.HINT}
                                             handleJSCodeCopy={handleCopyJSCode}/>
                </form>
            </Container>
        </>
    );
};

export default HintForm;

