import React from "react";
import {Step} from "./Step";
import ClassicEditor from "@ckeditor/ckeditor5-build-classic";
import {CKEditor} from "@ckeditor/ckeditor5-react";
import Accordion from 'react-bootstrap/Accordion';
import {Form, FormSelect, InputGroup} from "react-bootstrap";

type StepProps = {
    step: Step;
    index: number;
    handleStepChange: (data: string, key: 'on-change' | 'element-selector' | 'position' | 'step', index: number) => void;
    handleNestedStepChange: (e: string, field: 'title' | 'description', lang: string, index: number) => void;
    language: string;
};


const StepComponent: React.FC<StepProps> = ({
                                                step,
                                                index,
                                                handleStepChange,
                                                handleNestedStepChange,
                                                language
                                            }) => {
    return (
        <Accordion.Item className={"step-item"} eventKey={`${index}`} key={`step-item-${index}`}
                        data-testid={'step-item'}
                        id={`step-item-${index}`}>
            <Accordion.Header id={`accordion-step-${index}`}>Step {index + 1} {step["element-selector"] === '' ?
                (<span></span>) : (
                    <span>- Selector: {step["element-selector"]} - Title (en): {step.title['en']}</span>)}
            </Accordion.Header>
            <Accordion.Body>
                <InputGroup className="mt-3" key={`${index}-elementSelector`}>
                    <InputGroup.Text>Element Selector</InputGroup.Text>
                    <Form.Control type="text" id={`element-selector-${index}`}
                                  data-testid={`element-selector-${index}`}
                                  value={step["element-selector"]}
                                  onChange={e => handleStepChange(e.target.value, 'element-selector', index)}
                                  required={true}
                    />
                </InputGroup>

                <InputGroup className="mt-3" key={`${index}-title-${language}`}>
                    <InputGroup.Text>Title {language}</InputGroup.Text>
                    <Form.Control type="text" id={`title-${language}-${index}`} value={step.title[language]}
                                  data-testid={`title-${language}-${index}`}
                                  onChange={e => handleNestedStepChange(e.target.value, "title", language, index)}
                                  required={true}/>
                </InputGroup>

                <div className="mt-3" key={`${index}-description-${language}`}>
                    <Form.Label htmlFor={`description-${language}-${index}`}>Description {language}</Form.Label>
                    <CKEditor key={`${index}-ckeditor-${language}`} editor={ClassicEditor}
                              data-testid={`description-${language}-${index}`}
                              data={step.description[language]} onChange={(event, editor) => {
                        const data = editor.getData();
                        handleNestedStepChange(data, "description", language, index);
                    }}
                    />
                </div>
                <InputGroup className="mt-3">
                    <InputGroup.Text>Position</InputGroup.Text>
                    <FormSelect id={`position-${index}`} value={step.position}
                                data-testid={`position-${index}`}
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
                                  data-testid={`step-${index}`}
                                  onChange={e => handleStepChange(e.target.value, 'step', index)}/>
                </InputGroup>
            </Accordion.Body>
        </Accordion.Item>
    );
};

export default StepComponent;
