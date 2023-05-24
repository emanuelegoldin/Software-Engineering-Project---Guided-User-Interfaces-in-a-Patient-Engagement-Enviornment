import React from "react";
import {Step} from "./Step";
import ClassicEditor from "@ckeditor/ckeditor5-build-classic";
import {CKEditor} from "@ckeditor/ckeditor5-react";

type StepProps = {
    step: Step;
    index: number;
    handleStepChange: (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>, key: keyof Step, index: number) => void;
    handleNestedStepChange: (e: React.ChangeEvent<HTMLInputElement> | string, field: 'title' | 'description', lang: string, index: number) => void;
};


const StepComponent: React.FC<StepProps> = ({step, index, handleStepChange, handleNestedStepChange}) => {


    return (
        <div key={index}>
            <h3>Step {index + 1}</h3>
            <div className="mb-3 input-group" key={`${index}-elementSelector`}><span className={"input-group-text"}>Element Selector</span>
                <input type="text" className="form-control" id={`element-selector-${index}`}
                       value={step["element-selector"]}
                       onChange={e => handleStepChange(e, 'element-selector', index)}/>
            </div>
            {Object.entries(step.title).map(([lang, value]) => (
                <div className="mb-3 input-group" key={`${index}-title-${lang}`}>
                    <span className={"input-group-text"}>Title</span>
                    <input type="text" className="form-control" id={`title-${lang}-${index}`} value={value}
                           onChange={e => handleNestedStepChange(e, "title", lang, index)}/>
                </div>
            ))}
            {Object.entries(step.description).map(([lang, value]) => (
                <div className="mb-3" key={`${index}-description-${lang}`}>
                    <label htmlFor={`description-${lang}-${index}`} className="form-label">Description
                        ({lang})</label>
                    <CKEditor editor={ClassicEditor} data={value} onChange={(event, editor) => {
                        const data = editor.getData();
                        handleNestedStepChange(data, "description", lang, index);
                    }}
                    />
                </div>
            ))}
            <div className="mb-3 input-group">
                <span className={"input-group-text"}>Position</span>
                <select className="form-select" id={`position-${index}`} value={step.position}
                        onChange={e => handleStepChange(e, "position", index)}>
                    <option value="select">Select...</option>
                    <option value="bottom">Bottom</option>
                    <option value="top">Top</option>
                    <option value="right">Right</option>
                    <option value="left">Left</option>
                </select>
            </div>
            <div className="mb-3 input-group">
                <span className={"input-group-text"}>Step Number</span>
                <input type="number" disabled={true} className="form-control" id={`step-${index}`} value={step.step}
                       onChange={e => handleStepChange(e, 'step', index)}/>
            </div>
        </div>
    );
};

export default StepComponent;