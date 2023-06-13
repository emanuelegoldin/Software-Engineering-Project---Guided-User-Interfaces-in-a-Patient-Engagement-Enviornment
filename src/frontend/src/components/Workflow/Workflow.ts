import {Step} from "./Step";
import React, {useEffect, useState} from "react";
import axios from "axios";
import {getWorkflowById} from "../../structures/Endpoints";

export type Workflow = {
    id: {
        "page-location": string;
        "start-element-click": string;
    };
    type: string;
    name: string;
    description: string;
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
                        name: '',
                        description: '',
                        steps: [],
                        labels: {
                            next: '>',
                            prev: '<',
                            done: 'Done',
                        }
                    })
                    return;
                }

                axios.get<Workflow>(getWorkflowById(encodeURIComponent(url), encodeURIComponent(startElement)))
                    .then(response => {
                        setWorkflow(response.data);
                        // get available languages from the entries of the first step title object. This could be improved
                        // by saving a list of available languages in the database
                        setAvailableLanguages(Object.keys(response.data.steps[0].title));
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
        workflow.steps.forEach(step => {
            step.title[lang] = '';
            step.description[lang] = '';
        });
    }

    // Handling changes for nested values
    const handleNestedChange = (data: string, nestedField: 'page-location' | 'start-element-click', field: 'id') => {
        setWorkflow({
            ...workflow,
            [field]: {...workflow[field], [nestedField]: data},
        });
    };

    const handleChange = (data: string, field: 'name' | 'description') => {
        setWorkflow({
            ...workflow,
            [field]: data,
        });
    }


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
        handleChange,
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
