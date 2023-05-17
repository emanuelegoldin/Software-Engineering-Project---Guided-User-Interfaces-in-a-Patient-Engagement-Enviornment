import React from "react";
import {Step} from "./Step";

type StepProps = {
    step: Step;
    index: number;
    handleStepChange: (e: React.ChangeEvent<HTMLInputElement>, key: keyof Step, index: number) => void;
    handleNestedStepChange: (e: React.ChangeEvent<HTMLInputElement>, field: 'title' | 'description', lang: string, index: number) => void;
};

const StepComponent: React.FC<StepProps> = ({step, index, handleStepChange, handleNestedStepChange}) => (
    <div key={index}>
        <h3>Step {index + 1}</h3>
        <div className="mb-3">
            <label htmlFor={`element-selector-${index}`} className="form-label">Element Selector</label>
            <input type="text" className="form-control" id={`element-selector-${index}`}
                   value={step["element-selector"]}
                   onChange={e => handleStepChange(e, 'element-selector', index)}/>
        </div>
        {Object.entries(step.title).map(([lang, value]) => (
            <div className="mb-3" key={`${index}-title-${lang}`}>
                <label htmlFor={`title-${lang}-${index}`} className="form-label">Title ({lang})</label>
                <input type="text" className="form-control" id={`title-${lang}-${index}`} value={value}
                       onChange={e => handleNestedStepChange(e, "title", lang, index)}/>
            </div>
        ))}
        {Object.entries(step.description).map(([lang, value]) => (
            <div className="mb-3" key={`${index}-description-${lang}`}>
                <label htmlFor={`description-${lang}-${index}`} className="form-label">Description
                    ({lang})</label>
                <input type="text" className="form-control" id={`description-${lang}-${index}`}
                       value={value}
                       onChange={e => handleNestedStepChange(e, "description", lang, index)}/>
            </div>
        ))}
        <div className="mb-3">
            <label htmlFor={`position-${index}`} className="form-label">Position</label>
            <input type="text" className="form-control" id={`position-${index}`} value={step.position}
                   onChange={e => handleStepChange(e, 'position', index)}/>
        </div>
        <div className="mb-3">
            <label htmlFor={`step-${index}`} className="form-label">Step</label>
            <input type="number" disabled={true} className="form-control" id={`step-${index}`} value={step.step}
                   onChange={e => handleStepChange(e, 'step', index)}/>
        </div>
    </div>
);

export default StepComponent;