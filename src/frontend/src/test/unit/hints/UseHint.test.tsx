import axios from 'axios';
import {Hint, useHint} from "../../../components/Hint/Hint";
import {act, renderHook, waitFor} from "@testing-library/react";
import {HintPosition} from "../../../components/Hint/HintElement";

jest.mock('axios'); // mock axios module

describe('useHint', () => {
    const hintInitialState: Hint = {
        id: {
            "page-location": '',
            "start-element-click": '',
        },
        type: 'hint-guidance',
        name: '',
        description: '',
        hints: [],
    };

    it('handles empty startElement', async () => {
        const {result} = renderHook(() => useHint(null, '/test/test', ''));
        await waitFor(() => expect(result.current.hint).toEqual(hintInitialState));
    });

    it('fetches and sets the hint data', async () => {
        const mockedAxios = axios as jest.Mocked<typeof axios>;
        const hintData: Hint = {
            ...hintInitialState,
            name: 'Test Hint',
            description: 'Test value description',
        };
        mockedAxios.get.mockResolvedValueOnce({data: hintData}) ;

        const {result} = renderHook(() => useHint(null, '/test/test', 'start-element'));

        await waitFor(() => expect(result.current.hint).toEqual(hintData));
        expect(mockedAxios.get).toBeCalledWith('http://localhost:8080/getHintById?url=%2Ftest%2Ftest&startElement=start-element');
        expect(result.current.hint).toEqual(hintData);
    });

    it('handles add language', async () => {
        const {result} = renderHook(() => useHint(hintInitialState, '/test/test', 'start-element'));

        if (!result.current || !result.current.handleAddLanguage || !result) {
            throw new Error('result.current is undefined');
        }

        await waitFor(() => expect(result.current.hint).toEqual(hintInitialState));

        act(() => result.current?.handleAddLanguage?.('de'));

        expect(result.current.availableLanguages).toEqual(['en', 'de']);
        expect(result.current.hint.name).toEqual('');
        expect(result.current.hint.description).toEqual('');
        expect(result.current.hint.hints.every(hint => hint.title['de'] === '' && hint.description['de'] === '')).toBe(true);
    });

    // continue from the previous tests

    it('handles nested change', () => {
        const {result} = renderHook(() => useHint(hintInitialState, '/test/test', 'start-element'));

        if (!result.current || !result.current.handleAddLanguage || !result) {
            throw new Error('result.current is undefined');
        }

        act(() => result.current?.handleChange?.('Test value name', 'name'));
        act(() => result.current?.handleChange?.('Test value description', 'description'));

        expect(result.current?.hint.name).toEqual('Test value name');
        expect(result.current?.hint.description).toEqual('Test value description');
    });

    it('handles nested hint change', () => {
        const {result} = renderHook(() => useHint(hintInitialState, '/test/test', 'start-element'));

        if (!result.current || !result.current.handleAddLanguage || !result) {
            throw new Error('result.current is undefined');
        }

        act(() => result.current?.handleAddHintElement?.());

        act(() => result.current?.handleNestedHintElementChange?.('Test title', 'title', 'en', 0));

        expect(result.current?.hint.hints[0].title['en']).toEqual('Test title');
    });


    it('handles nested hint change should fail if there are no hints', () => {
        const {result} = renderHook(() => useHint(hintInitialState, '/test/test', 'start-element'));

        if (!result.current || !result.current.handleAddLanguage || !result) {
            throw new Error('result.current is undefined');
        }

        // try to call handleNestedChange with an unsupported field
        try {
            act(() => {
                result.current?.handleNestedHintElementChange?.('Test title', 'title', 'en', 0);
            });
            throw new Error('handleNestedChange should have thrown an error');
        } catch (error) {
            // eslint-disable-next-line jest/no-conditional-expect
            expect(error).toEqual(TypeError('Cannot read properties of undefined (reading \'title\')'));
        }
    });

    it('handles hint change', () => {
        const {result} = renderHook(() => useHint(hintInitialState, '/test/test', 'start-element'));

        if (!result.current || !result.current.handleAddLanguage || !result) {
            throw new Error('result.current is undefined');
        }

        act(() => result.current?.handleAddHintElement?.());

        act(() => result.current?.handleHintElementChange?.('Test hint change', 'on-change', 0));
        act(() => result.current?.handleHintElementChange?.('Test hint change element selector', 'element-selector', 0));

        //expect(result.current?.hint.hints[0]['on-change']).toEqual('Test hint change');
        expect(result.current?.hint.hints[0]['element-selector']).toEqual('Test hint change element selector');
    });

    it('handles add hint', () => {
        const {result} = renderHook(() => useHint(hintInitialState, '/test/test', 'start-element'));

        if (!result.current || !result.current.handleAddLanguage || !result) {
            throw new Error('result.current is undefined');
        }

        act(() => result.current?.handleAddHintElement?.());

        expect(result.current?.hint.hints.length).toEqual(1);

        act(() => result.current?.handleAddHintElement?.());

        expect(result.current?.hint.hints.length).toEqual(2);

    });

    it('handles remove hint', () => {
        const {result} = renderHook(() => useHint({
            ...hintInitialState,
            hints: [{
                "element-selector": '',
                title: {en: 'Hints title'},
                description: {en: 'Hints description'},
                position: HintPosition.BottomLeft,
            }]
        }, '/test/test', 'start-element'));

        if (!result.current || !result.current.handleAddLanguage || !result) {
            throw new Error('result.current is undefined');
        }

        expect(result.current?.hint.hints.length).toEqual(1);

        act(() => result.current?.handleRemoveHintElement?.(0));

        expect(result.current?.hint.hints.length).toEqual(0);
    });

});

