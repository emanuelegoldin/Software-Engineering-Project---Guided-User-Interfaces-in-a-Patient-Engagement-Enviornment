import React from 'react';
import {fireEvent, render, screen, waitFor} from '@testing-library/react';
import '@testing-library/jest-dom/extend-expect';
import EditWorkflow from "../../pages/Workflow/EditWorkflow";
import {MemoryRouter} from "react-router-dom";
import userEvent from "@testing-library/user-event";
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
    expect(screen.getByTestId('Workflow URL')).toHaveValue('group/physician-portal/overview');
    expect(screen.getByTestId('Workflow Start Element Selector')).toHaveValue('on-load');
    // expect(screen.getBy('Workflow Description')).toHaveValue('Guide users through the search criteria for the Overview page');

    // rest of the test
});


// // test('renders edit workflow and allows to change individual steps', async () => {
// //     render(
// //         // mock router
// //         <MemoryRouter initialEntries={['/']}>
// //             <EditWorkflow/>
// //         </MemoryRouter>
// //     );
// //
// //     // wait for the data to load
// //     await screen.findByTestId('Workflow Name', undefined, {timeout: 10000});
// //
// //     // get all steps
// //     const stepItems = screen.getAllByTestId('step-item');
// //
// //     // check if all steps are present
// //     expect(stepItems.length).toBe(5);
// //
// //     // go through all steps
// //     for (let i = 0; i < stepItems.length; i++) {
// //         // open step
// //         userEvent.click(stepItems[i]);
// //         await screen.findByTestId(`element-selector-${i}`, undefined, {timeout: 10000});
// //
// //         // get all step fields
// //         const stepTitle = screen.getByTestId(`title-en-${i}`);
// //         // const stepDescription = screen.getByTestId('Step Description');
// //         const stepElementSelector = screen.getByTestId(`element-selector-${i}`);
// //         const stepPosition = screen.getByTestId(`position-${i}`);
// //
// //         // check if all step fields are present
// //         await waitFor(() => expect(stepTitle).toBeInTheDocument());
// //         // expect(stepDescription).toBeInTheDocument();
// //         expect(stepElementSelector).toBeInTheDocument();
// //         expect(stepPosition).toBeInTheDocument();
// //
// //         // clear all step fields
// //         userEvent.clear(stepTitle);
// //         // fireEvent.input(stepDescription, { target: { value: '' } });
// //         userEvent.clear(stepElementSelector);
// //
// //         // check if all step fields have the correct values
// //         expect(stepTitle).toHaveValue('');
// //         // expect(stepDescription).toHaveValue('Search by last name of the physician you are looking for');
// //         expect(stepElementSelector).toHaveValue('');
// //
// //         // change step fields
// //         userEvent.type(stepTitle, 'Search by last name 2');
// //         // fireEvent.change(stepDescription, { target: { value: 'Search by last name of the physician you are looking for 2' } });
// //         userEvent.type(stepElementSelector, 'newElementSelector');
// //         fireEvent.select(stepPosition, {target: {value: 'left'}});
// //
// //         // check if all step fields have the correct values
// //         expect(stepTitle).toHaveValue('Search by last name 2');
// //         // expect(stepDescription).toHaveValue('Search by last name of the physician you are looking for 2');
// //         expect(stepElementSelector).toHaveValue('newElementSelector');
// //         expect(stepPosition).toHaveValue('left');
// //     }
//
// });