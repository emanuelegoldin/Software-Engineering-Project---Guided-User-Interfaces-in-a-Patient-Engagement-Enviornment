import React from 'react';
import {render, screen} from '@testing-library/react';
import '@testing-library/jest-dom/extend-expect';
import {MemoryRouter} from "react-router-dom";
import EditHint from "../../../pages/Hints/EditHint";

jest.mock('@ckeditor/ckeditor5-react');
jest.mock('@ckeditor/ckeditor5-build-classic');

test('renders edit hint form', async () => {
    render(
        // mock router
        <MemoryRouter initialEntries={['/']}>
            <EditHint/>
        </MemoryRouter>
    );

    // wait for the data to load
    await screen.findByTestId('Hint Name', undefined, {timeout: 10000});

    expect(screen.getByTestId('Hint Name')).toHaveValue('Laboratory Results');
    expect(screen.getByTestId('Hint URL')).toHaveValue('/group/physician-portal/laboratory-results');
    expect(screen.getByTestId('Hint Start Element Selector')).toHaveValue('on-load');

});
