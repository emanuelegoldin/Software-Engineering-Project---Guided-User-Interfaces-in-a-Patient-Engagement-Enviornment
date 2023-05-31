import React, {useEffect, useState} from 'react';
import axios from 'axios';
import 'bootstrap/dist/css/bootstrap.min.css';
import {CKEditor} from '@ckeditor/ckeditor5-react';
import ClassicEditor from '@ckeditor/ckeditor5-build-classic';
import {Workflow} from "./components/Workflow/Workflow";
import { getWorkflowByIdAndLanguageEndpoint } from './structures/Endpoints';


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
        axios.get<Workflow>(getWorkflowByIdAndLanguageEndpoint('/group/physician-portal/overview', 'on-load', 'en'))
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

