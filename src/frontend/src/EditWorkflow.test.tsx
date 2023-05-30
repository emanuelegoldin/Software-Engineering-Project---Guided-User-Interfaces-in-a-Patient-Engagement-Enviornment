import React from 'react';
import {render, screen} from '@testing-library/react';
import '@testing-library/jest-dom/extend-expect';
import EditWorkflow from "./pages/Workflow/EditWorkflow";
import {rest} from 'msw'
import {setupServer} from 'msw/node'


jest.mock('@ckeditor/ckeditor5-react');
jest.mock('@ckeditor/ckeditor5-build-classic');

const server = setupServer(
    rest.get('http://localhost:8080/getWorkflowById?url=group/physician-portal/overview&startElement=on-load', (req, res, ctx) => {
        return res(ctx.json({
            "id": {
                "page-location": "group/physician-portal/overview",
                "start-element-click": "on-load"
            },
            "type": "workflow-guidance",
            "name": {
                "en": "Overview Search Criteria",
                "it": "Panoramica Criteri di Ricerca"
            },
            "description": {
                "en": "Guide users through the search criteria for the Overview page",
                "it": "Guida gli utenti attraverso i criteri di ricerca per la pagina Panoramica"
            },
            "labels": {
                "next": ">",
                "prev": "<",
                "done": "Finish"
            },
            "steps": [
                {
                    "element-selector": "div.ehs-input-field-wrapper:nth-child(1)",
                    "title": {
                        "en": "Search by first name",
                        "it": "Cerca per nome"
                    },
                    "description": {
                        "en": "Enter the name of the physician you are looking for",
                        "it": "Inserisci il nome del medico che stai cercando"
                    },
                    "position": "right",
                    "step": 1
                },
                {
                    "element-selector": "div.ehs-input-field-wrapper:nth-child(2)",
                    "title": {
                        "en": "Search by last name",
                        "it": "Cerca per cognome"
                    },
                    "description": {
                        "en": "Enter the last name of the physician you are looking for",
                        "it": "Inserisci il cognome del medico che stai cercando"
                    },
                    "position": "right",
                    "step": 2
                },
                {
                    "element-selector": "div.ehs-input-field-wrapper:nth-child(3)",
                    "title": {
                        "en": "Search by gender",
                        "it": "Cerca per genere"
                    },
                    "description": {
                        "en": "Search by gender of the physician you are looking for",
                        "it": "Cerca per genere del medico che stai cercando"
                    },
                    "position": "right",
                    "step": 3
                },
                {
                    "element-selector": "div.ehs-input-field-wrapper:nth-child(4)",
                    "title": {
                        "en": "Search by date of birth",
                        "it": "Cerca per data di nascita"
                    },
                    "description": {
                        "en": "Search by date of birth of the physician you are looking for",
                        "it": "Cerca per data di nascita del medico che stai cercando"
                    },
                    "position": "right",
                    "step": 4
                },
                {
                    "element-selector": "form.ehs-panel > div:nth-child(3) > button:nth-child(1)",
                    "title": {
                        "en": "Submit search",
                        "it": "Invia Ricerca"
                    },
                    "description": {
                        "en": "Click to submit your search",
                        "it": "Clicca per inviare la tua ricerca"
                    },
                    "position": "right",
                    "step": 5
                }
            ]
        }))
    }),
)
// establish API mocking before all tests
beforeAll(() => server.listen())
// reset any request handlers that are declared as a part of our tests
// (i.e. for testing one-time error scenarios)
afterEach(() => server.resetHandlers())
// clean up once the tests are done
afterAll(() => server.close())


test('renders edit workflow form', async () => {

    render(<EditWorkflow/>); // directly use your component here

    // wait for the data to load
    await screen.findByTestId('Workflow Name', undefined, {timeout: 10000});

    expect(screen.getByTestId('Workflow Name')).toHaveValue('Overview Search Criteria');
    expect(screen.getByTestId('Workflow URL')).toHaveValue('group/physician-portal/overview');
    expect(screen.getByTestId('Workflow Start Element Selector')).toHaveValue('on-load');
    // expect(screen.getBy('Workflow Description')).toHaveValue('Guide users through the search criteria for the Overview page');

    // rest of the test
});
