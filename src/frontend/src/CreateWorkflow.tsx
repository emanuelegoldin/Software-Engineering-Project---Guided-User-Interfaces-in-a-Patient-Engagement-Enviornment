import React, {useState} from 'react';
import axios from 'axios';
import {CKEditor} from '@ckeditor/ckeditor5-react';
import ClassicEditor from '@ckeditor/ckeditor5-build-classic';
import 'bootstrap/dist/css/bootstrap.min.css';


type Workflow = {
    id: {
        "page-location": string;
        "start-element-click": string;
    };
    type: string;
    name: {
        [key: string]: string;
    };
    description: {
        [key: string]: string;
    };
    steps: Step[];
    labels: {
        next: string;
        prev: string;
        done: string;
    };
};

type Step = {
    "on-change": string;
    "element-selector": string;
    title: {
        [key: string]: string;
    };
    description: {
        [key: string]: string;
    };
    position: string;
    step: number;
};

const CreateWorkflow: React.FC = () => {
    const [workflow, setWorkflow] = useState<Workflow>({
        id: {
            "page-location": '',
            "start-element-click": '',
        },
        type: '',
        name: {},
        description: {},
        steps: [],
        labels: {
            next: '>',
            prev: '<',
            done: 'Done',
        },
    });

    // Handling changes for nested values
    const handleNestedChange = (e: React.ChangeEvent<HTMLInputElement>, key: string, field: 'name' | 'description' | 'id') => {
        setWorkflow({
            ...workflow,
            [field]: {...workflow[field], [key]: e.target.value},
        });
    };

    const handleNestedStepChange = (e: React.ChangeEvent<HTMLInputElement>, field: 'title' | 'description', lang: string, index: number) => {
        let steps = [...workflow.steps];
        steps[index] = {
            ...steps[index],
            [field]: {...steps[index][field], [lang]: e.target.value},
        };
        setWorkflow({...workflow, steps: steps});
    };


    const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
        setWorkflow({...workflow, [e.target.name]: e.target.value});
    };

    const handleStepChange = (e: React.ChangeEvent<HTMLInputElement>, key: keyof Step, index: number) => {
        const steps = [...workflow.steps];
        steps[index] = {...steps[index], [key]: e.target.value};
        setWorkflow({...workflow, steps});
    }


    const handleAddStep = () => {
        setWorkflow({
            ...workflow,
            steps: [...workflow.steps, {
                "on-change": '',
                "element-selector": '',
                title: {'en': ''},
                description: {'en': ''},
                position: '',
                step: workflow.steps.length + 1,
            }]
        });
    };

    const handleRemoveStep = (index: number) => {
        const steps = [...workflow.steps];
        steps.splice(index, 1);
        setWorkflow({...workflow, steps});
    };

    const handleSubmit = (e: React.FormEvent) => {
        console.log(workflow);
        e.preventDefault();
        axios.post('http://localhost:8080/createWorkflow', workflow)
            .then(response => {
                console.log(response.data);
            });
    };

    // Rest of the code from the previous example goes here...

    return (
        <form onSubmit={handleSubmit} className="container">
            {/* ... */}
            <div className="mb-3">
                <label>Name (English):</label>
                <input type="text" name="en" value={workflow.name.en || ''}
                       onChange={(e) => handleNestedChange(e, 'en', 'name')} className="form-control"/>
            </div>
            <div className="mb-3">
                <label>Type:</label>
                <input type="text" name="type" value={workflow.type} onChange={handleChange} className="form-control"/>
            </div>
            <div className="mb-3">
                <label>URL:</label>
                <input type="text" name="page-location" value={workflow.id["page-location"]}
                       onChange={(e) => handleNestedChange(e, 'page-location', 'id')} className="form-control"/>
            </div>
            <div className="mb-3">
                <label>Start Element:</label>
                <input type="text" name="start-element-click" value={workflow.id["start-element-click"]}
                       onChange={(e) => handleNestedChange(e, 'start-element-click', 'id')} className="form-control"/>
            </div>
            <div className="mb-3">
                <label>Description (English):</label>
                <CKEditor
                    editor={ClassicEditor}
                    data={workflow.description.en || ''}
                    onChange={(event, editor) => {
                        const data = editor.getData();
                        setWorkflow({...workflow, description: {...workflow.description, en: data}});
                    }}
                />
            </div>
            <div className="mb-3">
                <h2>Steps</h2>
                {workflow.steps.map((step, index) => (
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
                            <input type="number" className="form-control" id={`step-${index}`} value={step.step}
                                   onChange={e => handleStepChange(e, 'step', index)}/>
                        </div>
                    </div>
                ))}
                <button type="button" className="btn btn-primary" onClick={handleAddStep}>Add Step</button>
            </div>
            <button type="submit" className="btn btn-success">Create Workflow</button>
        </form>
    );
};

export default CreateWorkflow;
