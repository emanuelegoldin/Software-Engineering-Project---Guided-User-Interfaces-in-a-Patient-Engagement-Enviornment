import React from "react";
import {Step} from "./Step";
import ClassicEditor from "@ckeditor/ckeditor5-build-classic";
import {CKEditor} from "@ckeditor/ckeditor5-react";
import Accordion from 'react-bootstrap/Accordion';
import {Button, Form, FormSelect, InputGroup} from "react-bootstrap";

type StepProps = {
    step: Step;
    index: number;
    handleStepChange: (data: string, key: keyof Step, index: number) => void;
    handleNestedStepChange: (e: string, field: 'title' | 'description', lang: string, index: number) => void;
};


const StepComponent: React.FC<StepProps> = ({step, index, handleStepChange, handleNestedStepChange}) => {

    const [language, setLanguage] = React.useState('en');

    // TODO: Make this take language from workflow
    const [availableLanguages, setAvailableLanguages] = React.useState(Object.keys(step.description));

    const handleAddLanguage = (lang: string) => {
        if (availableLanguages.includes(lang)) {
            return;
        }
        setLanguage(lang);
        setAvailableLanguages([...availableLanguages, lang]);
        step.description[language] = '';
        step.title[language] = '';
    };

    const handleRemoveLanguage = (index: number) => {
        // remove the language from the description object
    };

    return (
        <Accordion.Item eventKey={`${index}`} key={`step-item-${index}`}>
            <Accordion.Header>Step {index + 1}</Accordion.Header>
            <Accordion.Body>
                <div className="mt-3">
                    <Form.Label>Language:</Form.Label>
                    <Form.Select value={language} onChange={e => setLanguage(e.target.value)}>
                        {availableLanguages.map(lang => <option key={lang} value={lang}>{lang}</option>)}
                    </Form.Select>
                </div>
                <Button key={`add-language-for-step-${index}`} variant="danger" onClick={() => handleAddLanguage('de')}>Add Language</Button>
                <InputGroup className="mt-3" key={`${index}-elementSelector`}>
                    <InputGroup.Text>Element Selector</InputGroup.Text>
                    <Form.Control type="text" id={`element-selector-${index}`}
                                  value={step["element-selector"]}
                                  onChange={e => handleStepChange(e.target.value, 'element-selector', index)}/>
                </InputGroup>
                {availableLanguages.map((lang) => (
                    <InputGroup className="mt-3" key={`${index}-title-${lang}`}>
                        <InputGroup.Text>Title {lang}</InputGroup.Text>
                        <Form.Control type="text" id={`title-${lang}-${index}`} value={step.title[lang]}
                                      onChange={e => handleNestedStepChange(e.target.value, "title", lang, index)}/>
                    </InputGroup>
                ))}
                {availableLanguages.map((lang) => (
                    <div className="mt-3" key={`${index}-description-${lang}`}>
                        <Form.Label htmlFor={`description-${lang}-${index}`}>Description 
                            {lang}</Form.Label>
                        <CKEditor editor={ClassicEditor} data={step.description[lang]} onChange={(event, editor) => {
                            const data = editor.getData();
                            handleNestedStepChange(data, "description", lang, index);
                        }}
                        />
                    </div>
                ))}
                <InputGroup className="mt-3">
                    <InputGroup.Text>Position</InputGroup.Text>
                    <FormSelect id={`position-${index}`} value={step.position}
                            onChange={e => handleStepChange(e.target.value, "position", index)}>
                        <option value="select">Select...</option>
                        <option value="bottom">Bottom</option>
                        <option value="top">Top</option>
                        <option value="right">Right</option>
                        <option value="left">Left</option>
                    </FormSelect>
                </InputGroup>
                <InputGroup className="mt-3">
                    <InputGroup.Text>Step Number</InputGroup.Text>
                    <Form.Control type="number" disabled={true} id={`step-${index}`} value={step.step}
                           onChange={e => handleStepChange(e.target.value, 'step', index)}/>
                </InputGroup>
            </Accordion.Body>
        </Accordion.Item>
    );
};

export default StepComponent;