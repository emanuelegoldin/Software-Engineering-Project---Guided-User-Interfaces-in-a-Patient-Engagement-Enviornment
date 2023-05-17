import React, {useEffect, useState} from 'react';
import axios from 'axios';
import 'bootstrap/dist/css/bootstrap.min.css';
import {CKEditor} from '@ckeditor/ckeditor5-react';
import ClassicEditor from '@ckeditor/ckeditor5-build-classic';

type Workflow = {
    _id: string;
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

const WorkflowComponent: React.FC = () => {
    const [workflow, setWorkflow] = useState<Workflow | null>(null);
    const [language, setLanguage] = useState('en');

    useEffect(() => {
        axios.get<Workflow>('http://localhost:8080/getWorkflowByIdAndLanguage?url=group/physician-portal/overview&startElement=on-load&language=en')
            .then(response => {
                setWorkflow(response.data);
            });
    }, [language]);

    if (workflow === null) {
        return <div>Loading...</div>;
    }

    // get the available languages from the workflow name field
    const availableLanguages = Object.keys(workflow.name);

    return (
        <div className={'container mt-5'}>
            <form>
                <div className="mb-3">
                    <label className="form-label">Language:</label>
                    <select className="form-select" value={language} onChange={e => setLanguage(e.target.value)}>
                        {availableLanguages.map(lang => <option key={lang} value={lang}>{lang}</option>)}
                    </select>
                </div>
                <div className="mb-3">
                    <label className="form-label">Name:</label>
                    <input type="text" className="form-control" value={workflow.name[language] || ''} readOnly/>
                </div>
                <div className="mb-3">
                    <label className="form-label">Description:</label>
                    <CKEditor
                        editor={ClassicEditor}
                        data={workflow.description[language] || ''}
                    />
                </div>
                {workflow.steps.map((step, index) => (
                    <fieldset key={index} className="mb-3">
                        <legend>Step {step.step}</legend>
                        <div className="mb-3">
                            <label className="form-label">Title:</label>
                            <input type="text" className="form-control" value={step.title[language] || ''} readOnly/>
                        </div>
                        <div className="mb-3">
                            <label className="form-label">Step Description:</label>
                            <CKEditor
                                editor={ClassicEditor}
                                data={step.description[language] || ''}
                            />
                        </div>
                    </fieldset>
                ))}
            </form>
        </div>
    );
};

export default WorkflowComponent;

