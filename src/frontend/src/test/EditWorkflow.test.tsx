import React from 'react';
import {fireEvent, render, screen} from '@testing-library/react';
import '@testing-library/jest-dom/extend-expect';
import EditWorkflow from "../pages/Workflow/EditWorkflow";
import {rest} from 'msw'
import {setupServer} from 'msw/node'
import {Builder, By} from "selenium-webdriver";
import axios from "axios";
import {MemoryRouter} from "react-router-dom";

jest.mock('@ckeditor/ckeditor5-react');
jest.mock('@ckeditor/ckeditor5-build-classic');
jest.setTimeout(30000);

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
beforeAll(() => {
    // load workflow from json file
    const workflow = require('./workflowtestdata.json');

    // create workflow
    axios.post('http://localhost:8080/createWorkflow', workflow)
        .then(response => {
            console.log(response.data);
        })
        .catch(error => {
            console.log(error);
        });

    server.listen();
})

// reset any request handlers that are declared as a part of our tests
// (i.e. for testing one-time error scenarios)
afterEach(() => server.resetHandlers())
// clean up once the tests are done
afterAll(() => server.close())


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

test('renders edit workflow and allows to change the and id of workflows', async () => {
    let driver = await new Builder().forBrowser('chrome').build();

    try {
        await driver.get('http://localhost:3000/editWorkflow');
        await driver.sleep(2000);

        const workflowName = await driver.findElement(By.id('workflow-name'));
        const workflowURL = await driver.findElement(By.id('workflow-url'));
        const workflowStartElementSelector = await driver.findElement(By.id('workflow-start-element-selector'));

        expect(await workflowName.getAttribute('value')).toBe('Overview Search Criteria');
        expect(await workflowURL.getAttribute('value')).toBe('group/physician-portal/overview');
        expect(await workflowStartElementSelector.getAttribute('value')).toBe('on-load');

        await workflowName.clear();
        await workflowName.sendKeys('Overview Search Criteria 2');
        await workflowURL.clear();
        await workflowURL.sendKeys('group/physician-portal/overview2');
        await workflowStartElementSelector.clear();
        await workflowStartElementSelector.sendKeys('on-load2');

        expect(await workflowName.getAttribute('value')).toBe('Overview Search Criteria 2');
        expect(await workflowURL.getAttribute('value')).toBe('group/physician-portal/overview2');
        expect(await workflowStartElementSelector.getAttribute('value')).toBe('on-load2');

    } finally {
        await driver.quit();
    }
});

test('renders edit workflow and allows removing of steps', async () => {
    let driver = await new Builder().forBrowser('chrome').build();

    try {

        await driver.get('http://localhost:3000/editWorkflow');
        await driver.sleep(2000);

        const removeStepButton = await driver.findElement(By.id('remove-step-button'));
        var stepSize = await driver.findElements(By.className('step-item')).then((elements) => elements.length);
        expect(stepSize).toBe(5);

        for (var i = 4; i >= 0; i--) {
            await removeStepButton.click();
            await driver.sleep(100);
            stepSize = await driver.findElements(By.className('step-item')).then((elements) => elements.length);
            expect(stepSize).toBe(i);
        }

    } finally {
        await driver.quit();
    }
});
test('renders edit workflow and allows adding of steps', async () => {
    let driver = await new Builder().forBrowser('chrome').build();

    try {

        await driver.get('http://localhost:3000/editWorkflow');
        await driver.sleep(2000);

        const addStepButton = await driver.findElement(By.id('add-step-button'));
        var stepSize = await driver.findElements(By.className('step-item')).then((elements) => elements.length);
        expect(stepSize).toBe(5);

        for (var i = 1; i < 5; i++) {
            await addStepButton.click();
            await driver.sleep(100);
            stepSize = await driver.findElements(By.className('step-item')).then((elements) => elements.length);
            expect(stepSize).toBe(5 + i);
        }

    } finally {
        await driver.quit();
    }
});

test('renders edit workflow and allows to change individual steps', async () => {
    render(
        // mock router
        <MemoryRouter initialEntries={['/']}>
            <EditWorkflow/>
        </MemoryRouter>
    );

    // wait for the data to load
    await screen.findByTestId('Workflow Name', undefined, {timeout: 10000});

    // get all steps
    const stepItems = screen.getAllByTestId('step-item');

    // check if all steps are present
    expect(stepItems.length).toBe(5);

    // go through all steps
    for (var i = 0; i < stepItems.length; i++) {
        // open step
        fireEvent.click(stepItems[i]);
        await screen.findByTestId(`element-selector-${i}`, undefined, {timeout: 10000});

        // get all step fields
        const stepTitle = screen.getByTestId(`title-en-${i}`);
        // const stepDescription = screen.getByTestId('Step Description');
        const stepElementSelector = screen.getByTestId(`element-selector-${i}`);
        const stepPosition = screen.getByTestId(`position-${i}`);

        // check if all step fields are present
        expect(stepTitle).toBeInTheDocument();
        // expect(stepDescription).toBeInTheDocument();
        expect(stepElementSelector).toBeInTheDocument();
        expect(stepPosition).toBeInTheDocument();

        // clear all step fields
        fireEvent.change(stepTitle, {target: {value: ''}});
        // fireEvent.change(stepDescription, { target: { value: '' } });
        fireEvent.change(stepElementSelector, {target: {value: ''}});

        // check if all step fields have the correct values
        expect(stepTitle).toHaveValue('');
        // expect(stepDescription).toHaveValue('Search by last name of the physician you are looking for');
        expect(stepElementSelector).toHaveValue('');

        // change step fields
        fireEvent.change(stepTitle, {target: {value: 'Search by last name 2'}});
        // fireEvent.change(stepDescription, { target: { value: 'Search by last name of the physician you are looking for 2' } });
        fireEvent.change(stepElementSelector, {target: {value: 'newElementSelector'}});
        fireEvent.select(stepPosition, {target: {value: 'left'}});

        // check if all step fields have the correct values
        expect(stepTitle).toHaveValue('Search by last name 2');
        // expect(stepDescription).toHaveValue('Search by last name of the physician you are looking for 2');
        expect(stepElementSelector).toHaveValue('newElementSelector');
        expect(stepPosition).toHaveValue('left');
    }

});