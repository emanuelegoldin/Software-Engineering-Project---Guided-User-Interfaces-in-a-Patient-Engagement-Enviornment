import React from 'react';
import {fireEvent, render, screen} from '@testing-library/react';
import '@testing-library/jest-dom/extend-expect';
import {MemoryRouter, useLocation} from "react-router-dom";
import EditHint from "../../../pages/Hints/EditHint";
import {setupServer} from "msw/node";
import {rest} from "msw";
import {generateHintsEndpoint, replaceHintEndpoint} from "../../../structures/Endpoints";


jest.mock('@ckeditor/ckeditor5-react');
jest.mock('@ckeditor/ckeditor5-build-classic');

// load hint from json file
const hint = require('./hinttestdata.json');

const server = setupServer(
    rest.get('http://localhost:8080/getHintById', (req, res, ctx) => {
        if (req.url.searchParams.get('url') === 'test' && req.url.searchParams.get('startElement') === 'test') {
            return res(
                ctx.status(200),
                ctx.json(hint));
        }
    }),
    rest.post(generateHintsEndpoint, (req, res, ctx) => {
        return res(
            ctx.status(200),
            ctx.text('OK'));
    }),
    rest.post(replaceHintEndpoint, (req, res, ctx) => {
            return res(
                ctx.status(200),
                ctx.text('OK'));
        }
    ),
);

beforeAll(() => {
    server.listen();
})

// reset any request handlers that are declared as a part of our tests
// (i.e. for testing one-time error scenarios)
afterEach(() => server.resetHandlers())
// clean up once the tests are done
afterAll(() => {
        server.close();
    }
)

jest.setTimeout(30000);

jest.mock('react-router-dom', () => ({
    ...jest.requireActual('react-router-dom'), // Preserve other functions
    useLocation: jest.fn(), // Mock useLocation
}));

test('renders edit hint form', async () => {

    (useLocation as jest.Mock).mockReturnValue({
        state: {documentId: {"page-location": 'test', "start-element-click": 'test'}}
    });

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

test('allows copying js code to clipboard from rendered hint form', async () => {

    // directly use your component here
    render(
        // mock router
        <MemoryRouter initialEntries={['/']}>
            <EditHint/>
        </MemoryRouter>
    );


    // wait for the data to load
    await screen.findByTestId('Hint Name', undefined, {timeout: 2000});

    expect(screen.getByTestId('Hint Name')).toHaveValue('Laboratory Results');
    expect(screen.getByTestId('Hint URL')).toHaveValue('/group/physician-portal/laboratory-results');
    expect(screen.getByTestId('Hint Start Element Selector')).toHaveValue('on-load');

    fireEvent.click(screen.getByTestId('copy-js-code-button'));

});

test('allows submitting hint form', async () => {

    // directly use your component here
    render(
        // mock router
        <MemoryRouter initialEntries={['/']}>
            <EditHint/>
        </MemoryRouter>
    );


    // wait for the data to load
    await screen.findByTestId('Hint Name', undefined, {timeout: 2000});

    expect(screen.getByTestId('Hint Name')).toHaveValue('Laboratory Results');
    expect(screen.getByTestId('Hint URL')).toHaveValue('/group/physician-portal/laboratory-results');
    expect(screen.getByTestId('Hint Start Element Selector')).toHaveValue('on-load');

    fireEvent.click(screen.getByTestId('submit-button'));

});

test('allows showing hints preview hint form', async () => {

    // directly use your component here
    render(
        // mock router
        <MemoryRouter initialEntries={['/']}>
            <EditHint/>
        </MemoryRouter>
    );


    // wait for the data to load
    await screen.findByTestId('Hint Name', undefined, {timeout: 2000});

    expect(screen.getByTestId('Hint Name')).toHaveValue('Laboratory Results');
    expect(screen.getByTestId('Hint URL')).toHaveValue('/group/physician-portal/laboratory-results');
    expect(screen.getByTestId('Hint Start Element Selector')).toHaveValue('on-load');

    expect(screen.queryByTestId('preview-modal-hint-en-true')).not.toBeInTheDocument();

    fireEvent.click(screen.getByTestId('preview-button'));

    expect(screen.getByTestId('preview-modal-hint-en-true')).toBeInTheDocument();

});
