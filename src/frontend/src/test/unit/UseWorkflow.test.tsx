import axios from 'axios';
import {useWorkflow, Workflow} from "../../components/Workflow/Workflow";
import {act, renderHook, waitFor} from "@testing-library/react";

jest.mock('axios'); // mock axios module

describe('useWorkflow', () => {
    const workflowInitialState: Workflow = {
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
    };

    it('handles empty startElement', async () => {
        const {result} = renderHook(() => useWorkflow(null, 'http://test.com', ''));
        await waitFor(() => expect(result.current.workflow).toEqual(workflowInitialState));
    });

    it('fetches and sets the workflow data', async () => {
        const mockedAxios = axios as jest.Mocked<typeof axios>;
        const workflowData: Workflow = {
            ...workflowInitialState,
            name: {
                "en": 'Test Workflow',
            },
            description: {
                "en": 'This is a test workflow.',
            },
        };
        mockedAxios.get.mockResolvedValueOnce({data: workflowData});

        const {result} = renderHook(() => useWorkflow(null, 'www.test.com/test', 'start-element'));

        await waitFor(() => expect(result.current.workflow).toEqual(workflowData));
        expect(mockedAxios.get).toBeCalledWith('http://localhost:8080/getWorkflowById?url=www.test.com/test&startElement=start-element');
        expect(result.current.workflow).toEqual(workflowData);
    });

    it('handles add language', async () => {
        const {result} = renderHook(() => useWorkflow(workflowInitialState, 'http://test.com', 'start-element'));

        if (!result.current || !result.current.handleAddLanguage || !result) {
            throw new Error('result.current is undefined');
        }

        await waitFor(() => expect(result.current.workflow).toEqual(workflowInitialState));

        act(() => result.current?.handleAddLanguage?.('de'));

        expect(result.current.availableLanguages).toEqual(['en', 'de']);
        expect(result.current.workflow.name['de']).toEqual('');
        expect(result.current.workflow.description['de']).toEqual('');
        expect(result.current.workflow.steps.every(step => step.title['de'] === '' && step.description['de'] === '')).toBe(true);
    });

    // continue from the previous tests

    it('handles nested change', () => {
        const {result} = renderHook(() => useWorkflow(workflowInitialState, 'http://test.com', 'start-element'));

        if (!result.current || !result.current.handleAddLanguage || !result) {
            throw new Error('result.current is undefined');
        }

        act(() => result.current?.handleNestedChange?.('Test value name', 'en', 'name'));
        act(() => result.current?.handleNestedChange?.('Test value description', 'en', 'description'));

        expect(result.current?.workflow.name['en']).toEqual('Test value name');
        expect(result.current?.workflow.description['en']).toEqual('Test value description');
    });

    it('handles nested step change', () => {
        const {result} = renderHook(() => useWorkflow(workflowInitialState, 'http://test.com', 'start-element'));

        if (!result.current || !result.current.handleAddLanguage || !result) {
            throw new Error('result.current is undefined');
        }

        act(() => result.current?.handleAddStep?.());

        act(() => result.current?.handleNestedStepChange?.('Test title', 'title', 'en', 0));

        expect(result.current?.workflow.steps[0].title['en']).toEqual('Test title');
    });


    it('handles nested step change should fail if there are no steps', () => {
        const {result} = renderHook(() => useWorkflow(workflowInitialState, 'http://test.com', 'start-element'));

        if (!result.current || !result.current.handleAddLanguage || !result) {
            throw new Error('result.current is undefined');
        }

        // try to call handleNestedChange with an unsupported field
        try {
            act(() => {
                result.current?.handleNestedStepChange?.('Test title', 'title', 'en', 0);
            });
            throw new Error('handleNestedChange should have thrown an error');
        } catch (error) {
            // eslint-disable-next-line jest/no-conditional-expect
            expect(error).toEqual(TypeError('Cannot read properties of undefined (reading \'title\')'));
        }
    });

    it('handles step change', () => {
        const {result} = renderHook(() => useWorkflow(workflowInitialState, 'http://test.com', 'start-element'));

        if (!result.current || !result.current.handleAddLanguage || !result) {
            throw new Error('result.current is undefined');
        }

        act(() => result.current?.handleAddStep?.());

        act(() => result.current?.handleStepChange?.('Test step change', 'on-change', 0));
        act(() => result.current?.handleStepChange?.('Test step change element selector', 'element-selector', 0));

        expect(result.current?.workflow.steps[0]['on-change']).toEqual('Test step change');
        expect(result.current?.workflow.steps[0]['element-selector']).toEqual('Test step change element selector');
    });

    it('handles add step', () => {
        const {result} = renderHook(() => useWorkflow(workflowInitialState, 'http://test.com', 'start-element'));

        if (!result.current || !result.current.handleAddLanguage || !result) {
            throw new Error('result.current is undefined');
        }

        act(() => result.current?.handleAddStep?.());

        expect(result.current?.workflow.steps.length).toEqual(1);

        act(() => result.current?.handleAddStep?.());

        expect(result.current?.workflow.steps.length).toEqual(2);

    });

    it('handles remove step', () => {
        const {result} = renderHook(() => useWorkflow({
            ...workflowInitialState,
            steps: [{
                "on-change": '',
                "element-selector": '',
                title: {en: 'Step title'},
                description: {en: 'Step description'},
                position: '',
                step: 1,
            }]
        }, 'http://test.com', 'start-element'));

        if (!result.current || !result.current.handleAddLanguage || !result) {
            throw new Error('result.current is undefined');
        }

        expect(result.current?.workflow.steps.length).toEqual(1);

        act(() => result.current?.handleRemoveStep?.(0));

        expect(result.current?.workflow.steps.length).toEqual(0);
    });

});

