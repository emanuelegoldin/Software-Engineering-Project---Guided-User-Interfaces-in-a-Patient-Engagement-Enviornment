import {Step} from './Step';
import React, {useEffect, useState} from 'react';
import axios from 'axios';
import {getWorkflowById} from '../../structures/Endpoints';

/**
 * Structure of a workflow
 * @param _id: mongoID of the workflow (optional). TODO: @emanuele: are we removing this field?
 * @param id: id of the workflow consisting of the "page-location" within eHealthSolutions and the "start-element-click".
 *      "page-location" is the url of the page where the workflow can be triggered. It is up to the developer to make sure
 *          that the generated workflow is injected only on the correct page.
 *      "start-element-click" is the id of the element that triggers the workflow.
 * @param type: type of the workflow. It is always "workflow-guidance".
 * @param name: name of the workflow for internal use.
 * @param description: description of the workflow for internal use.
 * @param steps: array of steps that compose the workflow. See Step.ts for more details.
 * @param labels: labels of the buttons that appear in the workflow. Typically ">", "<" and "done". TODO: Localize these labels.
 */
export type Workflow = {
    _id?: string;
    id: {
        'page-location': string;
        'start-element-click': string;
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

const emptyWorkflow: Workflow = {
    id: {
        'page-location': '',
        'start-element-click': '',
    },
    type: 'workflow-guidance',
    name: '',
    description: '',
    steps: [],
    labels: {
        next: '>',
        prev: '<',
        done: 'Done',
    },
};

/**
 * Custom hook to fetch a workflow from the backend and provide necessary functions to manipulate it.
 * @param initialState initial state of the workflow. If null, the workflow will be fetched from the backend given the
 *  url and startElement (acting as id).
 * @param url url of the page where the workflow can be triggered.
 * @param startElement id of the element that triggers the workflow.
 */
export const useWorkflow = (
    initialState: Workflow | null,
    url: string,
    startElement: string
) => {
    const [workflow, setWorkflow] = useState<Workflow | null>(initialState);
    const [isLoading, setIsLoading] = useState(false);
    const [error, setError] = useState(null);
    const [availableLanguages, setAvailableLanguages] = React.useState(['en']);
    const [selectedLanguage, setSelectedLanguage] = React.useState('en');

    /**
     * Fetches a workflow from the backend given the url and startElement.
     * @param url url of the page where the workflow can be triggered.
     * @param startElement id of the element that triggers the workflow.
     */
    function fetchWorkflowById(url: string, startElement: string) {
        axios
            .get<Workflow>(
                getWorkflowById(
                    encodeURIComponent(url),
                    encodeURIComponent(startElement)
                )
            )
            .then(response => {
                setWorkflow(response.data);
                // get available languages from the entries of the name object
                setAvailableLanguages(Object.keys(response.data.name));
            })
            .catch(err => {
                setError(err.message);
            });
    }

    useEffect(() => {
        const fetchData = async () => {
            setIsLoading(true);

            // If the startElement is empty, we are creating a new workflow
            if (startElement === '') {
                setWorkflow(emptyWorkflow);
                return;
            }

            fetchWorkflowById(url, startElement);
        };

        if (workflow === null) {
            fetchData()
                .then(() => setIsLoading(false))
                .catch(err => {
                    setError(err.message);
                });
        }
    }, [workflow, url, startElement]);

    if (workflow === null) {
        return {workflow: null, isLoading, error};
    }

    /**
     * Adds a new language to the workflow.
     * @param lang language to be added. It is expected to be a valid language code that can be interpreted by the
     *  eHealthSolutions localization system.
     */
    const handleAddLanguage = (lang: string) => {
        // If the language is already present or it is empty, we do not add it
        if (availableLanguages.includes(lang) || lang.trim() === '') {
            return;
        }

        setSelectedLanguage(lang);
        setAvailableLanguages([...availableLanguages, lang]);

        // Add the new language to the name and description of each step
        workflow.steps.forEach(step => {
            step.title[lang] = '';
            step.description[lang] = '';
        });
    };

    /**
     * Handles changes to the id of the workflow. Used only when creating a new workflow.
     * @param data new "page-location" or "start-element-click" value.
     * @param nestedField either "page-location" or "start-element-click".
     * @param field has to be "id".
     *
     * Note that this function can easily be extended to handle changes to other nested fields of the workflow.
     */
    const handleNestedChange = (
        data: string,
        nestedField: 'page-location' | 'start-element-click',
        field: 'id'
    ) => {
        setWorkflow({
            ...workflow,
            [field]: {...workflow[field], [nestedField]: data},
        });
    };

    /**
     * Handles changes to the name or description of the workflow.
     * @param data new name or description value.
     * @param field has to be "name" or "description".
     */
    const handleChange = (data: string, field: 'name' | 'description') => {
        setWorkflow({
            ...workflow,
            [field]: data,
        });
    };

    /**
     * Handles changes to the title or description of a step.
     * @param data new title or description value.
     * @param field has to be "title" or "description".
     * @param lang language of the title or description to be changed.
     * @param index index of the step to be changed.
     */
    const handleNestedStepChange = (
        data: string,
        field: 'title' | 'description',
        lang: string,
        index: number
    ) => {
        const steps = [...workflow.steps];
        steps[index] = {
            ...steps[index],
            [field]: {...steps[index][field], [lang]: data},
        };
        setWorkflow({...workflow, steps: steps});
    };

    /**
     * Handles non-nested changes to a step.
     * @param data new value of a step field.
     * @param key has to be "on-change", "element-selector", "position" or "step".
     * @param index index of the step to be changed.
     */
    const handleStepChange = (
        data: string,
        key: 'on-change' | 'element-selector' | 'position' | 'step',
        index: number
    ) => {
        const steps = [...workflow.steps];
        steps[index] = {...steps[index], [key]: data};
        setWorkflow({...workflow, steps});
    };

    /**
     * Adds a new empty step to the workflow.
     * Note that the title and description of the new step will be empty for each language available.
     */
    const handleAddStep = () => {
        setWorkflow({
            ...workflow,
            steps: [
                ...workflow.steps,
                {
                    'on-change': '',
                    'element-selector': '',
                    // empty title and description for each language
                    title: Object.fromEntries(availableLanguages.map(lang => [lang, ''])),
                    description: Object.fromEntries(
                        availableLanguages.map(lang => [lang, ''])
                    ),
                    position: '',
                    step: workflow.steps.length + 1,
                },
            ],
        });
    };

    /**
     * Removes a step from the workflow.
     * @param index index of the step to be removed.
     */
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
