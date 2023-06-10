import {Hint, useHint} from "../../../components/Hint/Hint";
import {act, renderHook, waitFor} from "@testing-library/react";

jest.mock('axios'); // mock axios module

describe('useHint', () => {
    const hintInitialState: Hint = {
        id: {
            "page-location": '',
            "start-element-click": '',
        },
        type: 'hints',
        name: '',
        description: '',
        hints: [],
    };

    it('handles empty startElement', async () => {
        const {result} = renderHook(() => useHint(null, '/test/test', ''));
        await waitFor(() => expect(result.current.hint).toEqual(hintInitialState));
    });

});

