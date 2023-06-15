import React from 'react';
import {fireEvent, render, screen} from '@testing-library/react';
import '@testing-library/jest-dom/extend-expect';
import EditWorkflow from "../../../pages/Workflow/EditWorkflow";
import {MemoryRouter} from "react-router-dom";
import {setupServer} from "msw/node";
import {rest} from "msw";
import {generateWorkflowsEndpoint, replaceWorkflowEndpoint} from "../../../structures/Endpoints";
import userEvent from "@testing-library/user-event";


jest.mock('@ckeditor/ckeditor5-react');
jest.mock('@ckeditor/ckeditor5-build-classic');

// load workflow from json file
const workflow = require('./workflowtestdata.json');

const server = setupServer(
    rest.get('http://localhost:8080/getWorkflowById', (req, res, ctx) => {
        if (req.url.searchParams.get('url') === 'test' && req.url.searchParams.get('startElement') === 'test') {
            return res(
                ctx.status(200),
                ctx.json(workflow));
        }
    }),
    rest.post(generateWorkflowsEndpoint, (req, res, ctx) => {
        return res(
            ctx.status(200),
            ctx.text('OK'));
    }),
    rest.post(replaceWorkflowEndpoint, (req, res, ctx) => {
            return res(
                ctx.status(200),
                ctx.text('OK'));
        }
    ),
);

const originalWarn = console.warn.bind(console.warn)
// establish API mocking before all tests
beforeAll(() => {
    server.listen();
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
test('renders edit workflow form', async () => {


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
    expect(screen.getByTestId('Workflow URL')).toHaveValue('/group/physician-portal/overview');
    expect(screen.getByTestId('Workflow Start Element Selector')).toHaveValue('on-load');
    // expect(screen.getBy('Workflow Description')).toHaveValue('Guide users through the search criteria for the Overview page');

    // rest of the test
});


test('allows copying js code to clipboard from rendered edit form', async () => {

    // directly use your component here
    render(
        // mock router
        <MemoryRouter initialEntries={['/']}>
            <EditWorkflow/>
        </MemoryRouter>
    );


    // wait for the data to load
    await screen.findByTestId('Workflow Name', undefined, {timeout: 2000});

    expect(screen.getByTestId('Workflow Name')).toHaveValue('Overview Search Criteria');
    expect(screen.getByTestId('Workflow URL')).toHaveValue('/group/physician-portal/overview');
    expect(screen.getByTestId('Workflow Start Element Selector')).toHaveValue('on-load');

    fireEvent.click(screen.getByTestId('copy-js-code-button'));

});

test('allows submitting edit form', async () => {

    // directly use your component here
    render(
        // mock router
        <MemoryRouter initialEntries={['/']}>
            <EditWorkflow/>
        </MemoryRouter>
    );


    // wait for the data to load
    await screen.findByTestId('Workflow Name', undefined, {timeout: 2000});

    expect(screen.getByTestId('Workflow Name')).toHaveValue('Overview Search Criteria');
    expect(screen.getByTestId('Workflow URL')).toHaveValue('/group/physician-portal/overview');
    expect(screen.getByTestId('Workflow Start Element Selector')).toHaveValue('on-load');

    fireEvent.click(screen.getByTestId('submit-button'));

});

test('allows showing hints preview edit form', async () => {

    // directly use your component here
    render(
        // mock router
        <MemoryRouter initialEntries={['/']}>
            <EditWorkflow/>
        </MemoryRouter>
    );


    // wait for the data to load
    await screen.findByTestId('Workflow Name', undefined, {timeout: 2000});

    expect(screen.getByTestId('Workflow Name')).toHaveValue('Overview Search Criteria');
    expect(screen.getByTestId('Workflow URL')).toHaveValue('/group/physician-portal/overview');
    expect(screen.getByTestId('Workflow Start Element Selector')).toHaveValue('on-load');

    expect(screen.queryByTestId('preview-modal-workflow-en-true')).not.toBeInTheDocument();

    fireEvent.click(screen.getByTestId('preview-button'));

    expect(screen.getByTestId('preview-modal-workflow-en-true')).toBeInTheDocument();

});
test('language addition should add new step descriptions', async () => {

    // directly use your component here
    render(
        // mock router
        <MemoryRouter initialEntries={['/']}>
            <EditWorkflow/>
        </MemoryRouter>
    );


    // wait for the data to load
    await screen.findByTestId('Workflow Name', undefined, {timeout: 2000});

    expect(screen.getByTestId('Workflow Name')).toHaveValue('Overview Search Criteria');
    expect(screen.getByTestId('Workflow URL')).toHaveValue('/group/physician-portal/overview');
    expect(screen.getByTestId('Workflow Start Element Selector')).toHaveValue('on-load');

    fireEvent.click(screen.getByTestId('step-item-0'));

    expect(screen.getByTestId('title-en-0')).toHaveValue("Search by first name");

    expect(screen.queryByTestId('title-de-0')).not.toBeInTheDocument();

    userEvent.type(screen.getByTestId('add-language-input'), "de");
    fireEvent.click(screen.getByTestId('add-language-button'));

    expect(screen.getByTestId('title-de-0')).toHaveValue("");

});
