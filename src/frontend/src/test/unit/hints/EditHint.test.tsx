import React from 'react';
import {render, screen} from '@testing-library/react';
import '@testing-library/jest-dom/extend-expect';
import {MemoryRouter} from "react-router-dom";
import {setupServer} from "msw/node";
import {rest} from "msw";
import EditHint from "../../../pages/Hints/EditHint";


jest.mock('@ckeditor/ckeditor5-react');
jest.mock('@ckeditor/ckeditor5-build-classic');

// load hint from json file
const hint = require('../../hinttestdata.json');

const server = setupServer(
    rest.get('http://localhost:8080/getHintById', (req, res, ctx) => {
        if (req.url.searchParams.get('url') === 'test' && req.url.searchParams.get('startElement') === 'test') {
            return res(
                ctx.status(200),
                ctx.json(hint));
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
test('renders edit hint form', async () => {


    // directly use your component here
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
    // expect(screen.getBy('Hint Description')).toHaveValue('Guide users through the search criteria for the Overview page');

    // rest of the test
});
