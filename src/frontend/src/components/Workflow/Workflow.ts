import {Step} from "./Step";
import React, {useEffect, useState} from "react";
import axios from "axios";
import {getWorkflowById} from "../../structures/Endpoints";

export type Workflow = {
    _id?: string;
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

export const useWorkflow = (initialState: Workflow | null, url: string, startElement: string) => {
    const [workflow, setWorkflow] = useState<Workflow | null>(initialState);
    const [isLoading, setIsLoading] = useState(false);
    const [error, setError] = useState(null);
    const [availableLanguages, setAvailableLanguages] = React.useState(['en']);
    const [selectedLanguage, setSelectedLanguage] = React.useState('en');

    useEffect(() => {
            const fetchData = async () => {
                setIsLoading(true);

                if (startElement === '') {
                    setWorkflow({
                        id: {
                            "page-location": '',
                            "start-element-click": '',
                        },
                        type: 'workflow-guidance',
                        name: {
                            "en": '',
                        },
                        description: {
                            "en": '',
                        },
                        steps: [],
                        labels: {
                            next: '>',
                            prev: '<',
                            done: 'Done',
                        }
                    })
                    return;
                }

                console.log(getWorkflowById(url, startElement));

                axios.get<Workflow>(getWorkflowById(url, startElement))
                    .then(response => {
                        setWorkflow(response.data);
                        // get available languages from the entries of the name object
                        setAvailableLanguages(Object.keys(response.data.name));
                    }).catch(err => {
                    setError(err.message)
                });
            };
            if (workflow === null) {
                fetchData().then(() => setIsLoading(false)).catch(err => {
                    setError(err.message)
                });
            }
        }, [workflow, url, startElement]
    );

    if (workflow === null) {
        return {workflow: null, isLoading, error};
    }

    const handleAddLanguage = (lang: string) => {
        if (availableLanguages.includes(lang) || lang.trim() === '') {
            return;
        }
        setSelectedLanguage(lang);
        setAvailableLanguages([...availableLanguages, lang]);
        workflow.name[lang] = '';
        workflow.description[lang] = '';
        workflow.steps.forEach(step => {
            step.title[lang] = '';
            step.description[lang] = '';
        });
    }

    // Handling changes for nested values
    const handleNestedChange = (data: string, lang: string, field: 'name' | 'description' | 'id') => {
        setWorkflow({
            ...workflow,
            [field]: {...workflow[field], [lang]: data},
        });
    };

    const handleNestedStepChange = (data: string, field: 'title' | 'description', lang: string, index: number) => {
        let steps = [...workflow.steps];
        steps[index] = {
            ...steps[index],
            [field]: {...steps[index][field], [lang]: data}
        };
        setWorkflow({...workflow, steps: steps});
    };


    const handleStepChange = (data: string, key: keyof Step, index: number) => {
        const steps = [...workflow.steps];
        steps[index] = {...steps[index], [key]: data};
        setWorkflow({...workflow, steps});
    }


    const handleAddStep = () => {
        setWorkflow({
            ...workflow,
            steps: [...workflow.steps, {
                "on-change": '',
                "element-selector": '',
                // empty title and description for each language
                title: Object.fromEntries(availableLanguages.map(lang => [lang, ''])),
                description: Object.fromEntries(availableLanguages.map(lang => [lang, ''])),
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

    return {
        workflow,
        handleNestedChange,
        handleNestedStepChange,
        handleStepChange,
        handleAddStep,
        handleRemoveStep,
        handleAddLanguage,
        availableLanguages,
        setSelectedLanguage,
        selectedLanguage,
    };

};