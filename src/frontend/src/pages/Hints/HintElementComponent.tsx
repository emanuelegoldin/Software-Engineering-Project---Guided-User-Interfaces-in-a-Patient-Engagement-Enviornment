import React from "react";
import ClassicEditor from "@ckeditor/ckeditor5-build-classic";
import {CKEditor} from "@ckeditor/ckeditor5-react";
import {HintElement} from "../../components/Hint/HintElement";

type HintElementProps = {
    hintElement: HintElement;
    index: number;
    handleHintElementChange: (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>, key: keyof HintElement, index: number) => void;
    handleNestedHintElementChange: (e: React.ChangeEvent<HTMLInputElement> | string, field: 'title' | 'description', lang: string, index: number) => void;
};


const HintElementComponent: React.FC<HintElementProps> = ({
                                                              hintElement,
                                                              index,
                                                              handleHintElementChange,
                                                              handleNestedHintElementChange
                                                          }) => (
    <div key={index}>
        <h3>HintElement {index + 1}</h3>
        <div className="mb-3 input-group" key={`${index}-element-selector`}><span className={"input-group-text"}>Element Selector</span>
            <input type="text" className="form-control" id={`element-selector-${index}`}
                   value={hintElement["element-selector"]}
                   onChange={e => handleHintElementChange(e, "element-selector", index)} required/>
        </div>
        {Object.entries(hintElement.title).map(([lang, value]) => (
            <div className="mb-3 input-group" key={`${index}-title-${lang}`}>
                <span className={"input-group-text"}>Title ({lang})</span>
                <input type="text" className="form-control" id={`title-${lang}-${index}`} value={value}
                       onChange={e => handleNestedHintElementChange(e, "title", lang, index)} required/>
            </div>
        ))}
        {Object.entries(hintElement.description).map(([lang, value]) => (
            <div className="mb-3" key={`${index}-description-${lang}`}>
                <label htmlFor={`description-${lang}-${index}`} className="form-label">Description
                    ({lang})</label>
                <CKEditor editor={ClassicEditor} data={value}
                          onChange={(event, editor) => {
                              const data = editor.getData();
                              handleNestedHintElementChange(data, "description", lang, index);
                          }}
                />
            </div>
        ))}
        <div className="mb-3 input-group">
            <span className={"input-group-text"}>Position</span>
            <select className="form-select" id={`position-${index}`} value={hintElement.position}
                    onChange={e => handleHintElementChange(e, "position", index)}>
                <option value="bottom-right">Bottom Right</option>
                <option value="bottom-middle">Bottom Middle</option>
                <option value="bottom-left">Bottom Left</option>
                <option value="top-right">Top Right</option>
                <option value="top-middle">Top Middle</option>
                <option value="top-left">Top Left</option>
                <option value="middle-right">Middle Right</option>
                <option value="middle-middle">Middle Middle</option>
                <option value="middle-left">Middle Left</option>
            </select>
        </div>
    </div>
);

export default HintElementComponent;