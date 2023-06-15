import React from 'react';
import {render, screen} from '@testing-library/react';
import '@testing-library/jest-dom/extend-expect';
import {MemoryRouter} from "react-router-dom";
import {setupServer} from "msw/node";
import {rest} from "msw";
import {DocumentId, DocumentInfo} from "../../../structures/Entities";
import StarterPage from "../../../pages/StarterPage/starterPage";
import userEvent from "@testing-library/user-event";


jest.mock('@ckeditor/ckeditor5-react');
jest.mock('@ckeditor/ckeditor5-build-classic');


// load hint from json file
const workflows: DocumentInfo[] = [
    {
        id: {"page-location": '/workflow/test0', "start-element-click": 'on-load'},
        name: 'Test0 Results',
        description: 'Test0 Results'
    },
    {
        id: {
            "page-location": '/workflow/test1', "start-element-click": 'on-load'
        },
        name: 'Test1 Results',
        description: 'Test1 Results'
    },
    {
        id: {
            "page-location": '/workflow/test2', "start-element-click": 'on-load'
        },
        name: 'Test2 Results',
        description: 'Test2 Results'
    },
];

// load hint from json file
const hints: DocumentInfo[] = [
    {
        id: {
            "page-location": '/hint/test0', "start-element-click": 'on-load'
        },
        name: 'Test0 Results',
        description: 'Test0 Results'
    },
    {
        id: {
            "page-location": '/hint/test1', "start-element-click": 'on-load'
        },
        name: 'Test1 Results',
        description: 'Test1 Results'
    },
    {
        id: {
            "page-location": '/hint/test2', "start-element-click": 'on-load'
        },
        name: 'Test2 Results',
        description: 'Test2 Results'
    },
];

const server = setupServer(
    rest.get('http://localhost:8080/getAllWorkflowsInfo', (req, res, ctx) => {
        return res(
            ctx.status(200),
            ctx.json(workflows));
    }),
    rest.get('http://localhost:8080/getAllHintsInfo', (req, res, ctx) => {
        return res(
            ctx.status(200),
            ctx.json(hints));
    })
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

test('renders start page with mocked documents', async () => {

    render(
        // mock router
        <MemoryRouter initialEntries={['/']}>
            <StarterPage/>
        </MemoryRouter>
    );

    // wait for the data to load
    await screen.findByTestId('card-on-load=/hint/test0-name', undefined, {timeout: 10000});

    // hints

    expect(screen.getByTestId('card-on-load=/hint/test0-name')).toHaveTextContent('Test0 Results');
    expect(screen.getByTestId('card-on-load=/hint/test1-name')).toHaveTextContent('Test1 Results');
    expect(screen.getByTestId('card-on-load=/hint/test2-name')).toHaveTextContent('Test2 Results');

    expect(screen.getByTestId('card-on-load=/hint/test0-at')).toHaveTextContent('at /hint/test0');
    expect(screen.getByTestId('card-on-load=/hint/test1-at')).toHaveTextContent('at /hint/test1');
    expect(screen.getByTestId('card-on-load=/hint/test2-at')).toHaveTextContent('at /hint/test2');

    await userEvent.click(screen.getByTestId('card-on-load=/hint/test0-click'));

    expect(screen.getByTestId('card-on-load=/hint/test0-description')).toHaveTextContent('Test0 Results');
    await userEvent.click(screen.getByTestId('card-on-load=/hint/test1-click'));
    expect(screen.getByTestId('card-on-load=/hint/test1-description')).toHaveTextContent('Test1 Results');
    await userEvent.click(screen.getByTestId('card-on-load=/hint/test2-click'));
    expect(screen.getByTestId('card-on-load=/hint/test2-description')).toHaveTextContent('Test2 Results');

    // workflows

    expect(screen.getByTestId('card-on-load=/workflow/test0-name')).toHaveTextContent('Test0 Results');
    expect(screen.getByTestId('card-on-load=/workflow/test1-name')).toHaveTextContent('Test1 Results');
    expect(screen.getByTestId('card-on-load=/workflow/test2-name')).toHaveTextContent('Test2 Results');

    expect(screen.getByTestId('card-on-load=/workflow/test0-at')).toHaveTextContent('at /workflow/test0');
    expect(screen.getByTestId('card-on-load=/workflow/test1-at')).toHaveTextContent('at /workflow/test1');
    expect(screen.getByTestId('card-on-load=/workflow/test2-at')).toHaveTextContent('at /workflow/test2');

    await userEvent.click(screen.getByTestId('card-on-load=/workflow/test0-click'));

    expect(screen.getByTestId('card-on-load=/workflow/test0-description')).toHaveTextContent('Test0 Results');
    await userEvent.click(screen.getByTestId('card-on-load=/workflow/test1-click'));
    expect(screen.getByTestId('card-on-load=/workflow/test1-description')).toHaveTextContent('Test1 Results');
    await userEvent.click(screen.getByTestId('card-on-load=/workflow/test2-click'));
    expect(screen.getByTestId('card-on-load=/workflow/test2-description')).toHaveTextContent('Test2 Results');




});
