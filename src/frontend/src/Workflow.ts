import {Step} from "./Step";
import React, {useEffect, useState} from "react";
import axios from "axios";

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

    useEffect(() => {
            const fetchData = async () => {
                setIsLoading(true);
                axios.get<Workflow>(`http://localhost:8080/getWorkflowById?url=${url}&startElement=${startElement}`)
                    .then(response => {
                        setWorkflow(response.data);
                    }).catch(err => {
                    setError(err.message)
                });
            };
            if (workflow === null) {
                fetchData().then(r => setIsLoading(false));
            }
        }, [workflow, url, startElement]
    );

    if (workflow === null) {
        return {workflow: null, isLoading, error};
    }

    // Handling changes for nested values
    const handleNestedChange = (e: React.ChangeEvent<HTMLInputElement>, key: string, field: 'name' | 'description' | 'id') => {
        setWorkflow({
            ...workflow,
            [field]: {...workflow[field], [key]: e.target.value},
        });
    };

    const handleNestedCKEditorChange = (data: string, key: string, field: 'name' | 'description' | 'id') => {
        setWorkflow({
            ...workflow,
            [field]: {...workflow[field], [key]: data},
        });
    }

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

    return {
        workflow,
        handleNestedChange,
        handleNestedStepChange,
        handleStepChange,
        handleAddStep,
        handleRemoveStep,
        handleNestedCKEditorChange
    };

};