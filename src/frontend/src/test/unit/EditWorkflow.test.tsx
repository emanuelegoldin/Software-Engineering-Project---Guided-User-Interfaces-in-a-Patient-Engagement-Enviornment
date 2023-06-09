import React from 'react';
import {render, screen} from '@testing-library/react';
import '@testing-library/jest-dom/extend-expect';
import EditWorkflow from "../../pages/Workflow/EditWorkflow";
import {MemoryRouter, useLocation} from "react-router-dom";
import {setupServer} from "msw/node";
import {rest} from "msw";

jest.mock('@ckeditor/ckeditor5-react');
jest.mock('@ckeditor/ckeditor5-build-classic');

// load workflow from json file
const workflow = require('../workflowtestdata.json');

const server = setupServer(
    rest.get('http://localhost:8080/getWorkflowById', (req, res, ctx) => {
        if (req.url.searchParams.get('url') === 'test' && req.url.searchParams.get('startElement') === 'test') {
            return res(
                ctx.status(200),
                ctx.json(workflow));
        }
    })
);

jest.spyOn(global.console, 'warn').mockImplementationOnce((message) => {
    if (!message.includes('to.shouldComponentUpdate')) {
        global.console.warn(message);
    }
});

const originalWarn = console.warn.bind(console.warn)
// establish API mocking before all tests
beforeAll(() => {
    server.listen();
    console.warn = (msg) =>
        !msg.toString().includes('to.shouldComponentUpdate') && originalWarn(msg);
})

// reset any request handlers that are declared as a part of our tests
// (i.e. for testing one-time error scenarios)
afterEach(() => server.resetHandlers())
// clean up once the tests are done
afterAll(() => {
        server.close();
        console.warn = originalWarn;
    }
)

jest.mock('react-router-dom', () => ({
    ...jest.requireActual('react-router-dom'), // Preserve other functions
    useLocation: jest.fn(), // Mock useLocation
}));

test('renders edit workflow form', async () => {

    (useLocation as jest.Mock).mockReturnValue({
        state: {documentId: {"page-location": 'test', "start-element-click": 'test'}}
    });


// directly use your component here
    render(
        // mock router
        <MemoryRouter initialEntries={['/']}>
            <EditWorkflow/>
        </MemoryRouter>
    );

// wait for the data to load
    await screen.findByTestId('Workflow Name', undefined, {timeout: 10000});

    expect(screen.getByTestId('Workflow Name')).toHaveValue('Overview Search Criteria');
    expect(screen.getByTestId('Workflow URL')).toHaveValue('group/physician-portal/overview');
    expect(screen.getByTestId('Workflow Start Element Selector')).toHaveValue('on-load');
// expect(screen.getBy('Workflow Description')).toHaveValue('Guide users through the search criteria for the Overview page');

// rest of the test
})
;
