import React from "react";
import ClassicEditor from "@ckeditor/ckeditor5-build-classic";
import {CKEditor} from "@ckeditor/ckeditor5-react";
import {HintElement} from "./HintElement";
import Accordion from "react-bootstrap/Accordion";
import {Form, FormSelect, InputGroup} from "react-bootstrap";

type HintElementProps = {
    hintElement: HintElement;
    index: number;
    handleHintElementChange: (data: string, key: keyof HintElement, index: number) => void;
    handleNestedHintElementChange: (e: React.ChangeEvent<HTMLInputElement> | string, field: 'title' | 'description', lang: string, index: number) => void;
    language: string;
};


const HintElementComponent: React.FC<HintElementProps> = ({
                                                              hintElement,
                                                              index,
                                                              handleHintElementChange,
                                                              handleNestedHintElementChange,
                                                              language
                                                          }) => (

    <Accordion.Item className={"hintElement-item"} eventKey={`${index}`} key={`hintElement-item-${index}`}
                    data-testid={'hintElement-item'}
                    id={`hintElement-item-${index}`}>
        <Accordion.Header id={`accordion-hintElement-${index}`}>HintElement {index + 1} {hintElement["element-selector"] === '' ?
            (<span></span>) : (
                <span>- Selector: {hintElement["element-selector"]} - Title ({language}): {hintElement.title[language]}</span>)}
        </Accordion.Header>
        <Accordion.Body>
            <InputGroup className="mt-3" key={`${index}-elementSelector`}>
                <InputGroup.Text>Element Selector</InputGroup.Text>
                <Form.Control type="text" id={`element-selector-${index}`}
                              data-testid={`element-selector-${index}`}
                              value={hintElement["element-selector"]}
                              onChange={e => handleHintElementChange(e.target.value, 'element-selector', index)}
                />
            </InputGroup>

            <InputGroup className="mt-3" key={`${index}-title-${language}`}>
                <InputGroup.Text>Title {language}</InputGroup.Text>
                <Form.Control type="text" id={`title-${language}-${index}`} value={hintElement.title[language]}
                              data-testid={`title-${language}-${index}`}
                              onChange={e => handleNestedHintElementChange(e.target.value, "title", language, index)}
                />
            </InputGroup>

            <div className="mt-3" key={`${index}-description-${language}`}>
                <Form.Label htmlFor={`description-${language}-${index}`}>Description {language}</Form.Label>
                <CKEditor key={`${index}-ckeditor-${language}`} editor={ClassicEditor}
                          data-testid={`description-${language}-${index}`}
                          data={hintElement.description[language]} onChange={(_, editor) => {
                    const data = editor.getData();
                    handleNestedHintElementChange(data, "description", language, index);
                }}
                />
            </div>
            <InputGroup className="mt-3">
                <InputGroup.Text>Position</InputGroup.Text>
                <FormSelect id={`position-${index}`} value={hintElement.position}
                            data-testid={`position-${index}`}
                            onChange={e => handleHintElementChange(e.target.value, "position", index)}>
                    <option value="bottom-right">Bottom Right</option>
                    <option value="bottom-middle">Bottom Middle</option>
                    <option value="bottom-left">Bottom Left</option>
                    <option value="top-right">Top Right</option>
                    <option value="top-middle">Top Middle</option>
                    <option value="top-left">Top Left</option>
                    <option value="middle-right">Middle Right</option>
                    <option value="middle-middle">Middle Middle</option>
                    <option value="middle-left">Middle Left</option>
                </FormSelect>
            </InputGroup>
        </Accordion.Body>
    </Accordion.Item>
);

export default HintElementComponent;