import React, {useState} from 'react';
import axios from 'axios';
import {CKEditor} from '@ckeditor/ckeditor5-react';
import ClassicEditor from '@ckeditor/ckeditor5-build-classic';
import 'bootstrap/dist/css/bootstrap.min.css';
import StepComponent from "./StepComponent";
import {Step} from "./Step";
import {Workflow} from "./Workflow";


const CreateWorkflow: React.FC = () => {
    const [workflow, setWorkflow] = useState<Workflow>({
        id: {
            "page-location": '',
            "start-element-click": '',
        },
        type: 'workflow-guidance',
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

    // TODO: Refactor
    const handleNestedStepChange = (e: React.ChangeEvent<HTMLInputElement> | string, field: 'title' | 'description', lang: string, index: number) => {
        let steps = [...workflow.steps];
        if (typeof e == "string") {
            steps[index] = {
                ...steps[index],
                [field]: {...steps[index][field], [lang]: e}
            };
        } else {
            steps[index] = {
                ...steps[index],
                [field]: {...steps[index][field], [lang]: e.target.value},
            };
        }
        setWorkflow({...workflow, steps: steps});
    };


    const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
        setWorkflow({...workflow, [e.target.name]: e.target.value});
    };

    const handleStepChange = (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>, key: keyof Step, index: number) => {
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
        <div className={"container mt-5"}>
            <h1>Create a new Workflow</h1>
            <form onSubmit={handleSubmit} className={"mt-3"}>
                <div className="input-group mb-3"><span className="input-group-text" id="addon-wrapping">Workflow Name (en)</span><input
                    type="text" name="en"
                    value={workflow.name.en || ''}
                    onChange={(e) => handleNestedChange(e, 'en', 'name')}
                    className="form-control"/></div>

                <div className={"input-group mb-3"}>
                    <span className="input-group-text" id="addon-wrapping">URL</span><input type="text"
                                                                                            name="page-location"
                                                                                            value={workflow.id["page-location"]}
                                                                                            onChange={(e) => handleNestedChange(e, 'page-location', 'id')}
                                                                                            className="form-control"/>
                    <span className="input-group-text" id="addon-wrapping">Start Element Selector</span><input
                    type="text" name="start-element-click"
                    value={workflow.id["start-element-click"]}
                    onChange={(e) => handleNestedChange(e, 'start-element-click', 'id')}
                    className="form-control"/>
                </div>
                <div className="mb-3">
                    <label>Description (English):</label>
                    <CKEditor editor={ClassicEditor} data={workflow.description.en || ''} onChange={(event, editor) => {
                        const data = editor.getData();
                        setWorkflow({...workflow, description: {...workflow.description, en: data}});
                    }}/>
                </div>
                <div className="mb-3"><h2>Steps</h2>{workflow.steps.map((step, index) => (
                    <StepComponent key={`step-${step.step}`} step={step} index={index} handleStepChange={handleStepChange}
                                   handleNestedStepChange={handleNestedStepChange}/>))}
                    <div className={"btn-group"}>
                        <button type="button" className="btn btn-primary" onClick={handleAddStep}>Add Step</button>
                        <button type={"button"} className="btn btn-danger"
                                onClick={() => handleRemoveStep(workflow.steps.length - 1)}>Remove Step
                        </button>
                    </div>
                </div>
                <button type="submit" className="btn btn-success float-end">Create Workflow</button>
            </form>
        </div>);
};

export default CreateWorkflow;
