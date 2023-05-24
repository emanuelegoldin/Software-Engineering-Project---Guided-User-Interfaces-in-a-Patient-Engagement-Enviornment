import React from "react";
import {Step} from "./Step";
import ClassicEditor from "@ckeditor/ckeditor5-build-classic";
import {CKEditor} from "@ckeditor/ckeditor5-react";
import Accordion from 'react-bootstrap/Accordion';
import {Form, FormSelect, InputGroup} from "react-bootstrap";

type StepProps = {
    step: Step;
    index: number;
    handleStepChange: (data: string, key: keyof Step, index: number) => void;
    handleNestedStepChange: (e: string, field: 'title' | 'description', lang: string, index: number) => void;
};


const StepComponent: React.FC<StepProps> = ({step, index, handleStepChange, handleNestedStepChange}) => {


    return (
        <Accordion.Item eventKey={`${index}`} key={`step-item-${index}`}>
            <Accordion.Header>Step {index + 1}</Accordion.Header>
            <Accordion.Body>
                <InputGroup className="mt-3" key={`${index}-elementSelector`}>
                    <InputGroup.Text>Element Selector</InputGroup.Text>
                    <Form.Control type="text" id={`element-selector-${index}`}
                                  value={step["element-selector"]}
                                  onChange={e => handleStepChange(e.target.value, 'element-selector', index)}/>
                </InputGroup>
                {Object.entries(step.title).map(([lang, value]) => (
                    <InputGroup className="mt-3" key={`${index}-title-${lang}`}>
                        <InputGroup.Text>Title</InputGroup.Text>
                        <Form.Control type="text" id={`title-${lang}-${index}`} value={value}
                                      onChange={e => handleNestedStepChange(e.target.value, "title", lang, index)}/>
                    </InputGroup>
                ))}
                {Object.entries(step.description).map(([lang, value]) => (
                    <div className="mt-3" key={`${index}-description-${lang}`}>
                        <Form.Label htmlFor={`description-${lang}-${index}`}>Description
                            ({lang})</Form.Label>
                        <CKEditor editor={ClassicEditor} data={value} onChange={(event, editor) => {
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