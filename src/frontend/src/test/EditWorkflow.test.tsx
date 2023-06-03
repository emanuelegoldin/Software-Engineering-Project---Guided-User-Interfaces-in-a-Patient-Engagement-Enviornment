import React from 'react';
import {fireEvent, render, screen, waitFor} from '@testing-library/react';
import '@testing-library/jest-dom/extend-expect';
import EditWorkflow from "../pages/Workflow/EditWorkflow";
import {rest} from 'msw'
import {setupServer} from 'msw/node'
import {Builder, By} from "selenium-webdriver";
import axios from "axios";
import {MemoryRouter} from "react-router-dom";
import userEvent from "@testing-library/user-event";
import {Options} from "selenium-webdriver/chrome";

jest.mock('@ckeditor/ckeditor5-react');
jest.mock('@ckeditor/ckeditor5-build-classic');
jest.setTimeout(30000);

// load workflow from json file
const workflow = require('./workflowtestdata.json');

const server = setupServer(
    rest.get('http://localhost:8080/getWorkflowById?url=group/physician-portal/overview&startElement=on-load', (req, res, ctx) => {
        return res(ctx.json(workflow));
    })
);
// establish API mocking before all tests
beforeAll(() => {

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
    const chrome_options = new Options();
    chrome_options.addArguments("--headless");
    chrome_options.addArguments("--window-size=1920,1080");
    const driver = await new Builder().forBrowser('chrome').setChromeOptions(chrome_options).build();

    try {
        await driver.get('http://localhost:80/editWorkflow');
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
    const chrome_options = new Options();
    chrome_options.addArguments("--headless");
    chrome_options.addArguments("--window-size=1920,1080");
    const driver = await new Builder().forBrowser('chrome').setChromeOptions(chrome_options).build();

    try {

        await driver.get('http://localhost:80/editWorkflow');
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
    const chrome_options = new Options();
    chrome_options.addArguments("--headless");
    chrome_options.addArguments("--window-size=1920,1080");
    const driver = await new Builder().forBrowser('chrome').setChromeOptions(chrome_options).build();

    try {

        await driver.get('http://localhost:80/editWorkflow');
        await driver.sleep(2000);

        const addStepButton = await driver.findElement(By.id('add-step-button'));
        var stepSize = await driver.findElements(By.className('step-item')).then((elements) => elements.length);
        expect(stepSize).toBe(5);


        for (var i = 1; i < 5; i++) {
            await driver.executeScript("arguments[0].scrollIntoView(true);", addStepButton)
            await driver.sleep(1000);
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
    for (let i = 0; i < stepItems.length; i++) {
        // open step
        userEvent.click(stepItems[i]);
        await screen.findByTestId(`element-selector-${i}`, undefined, {timeout: 10000});

        // get all step fields
        const stepTitle = screen.getByTestId(`title-en-${i}`);
        // const stepDescription = screen.getByTestId('Step Description');
        const stepElementSelector = screen.getByTestId(`element-selector-${i}`);
        const stepPosition = screen.getByTestId(`position-${i}`);

        // check if all step fields are present
        await waitFor(() => expect(stepTitle).toBeInTheDocument());
        // expect(stepDescription).toBeInTheDocument();
        expect(stepElementSelector).toBeInTheDocument();
        expect(stepPosition).toBeInTheDocument();

        // clear all step fields
        userEvent.clear(stepTitle);
        // fireEvent.input(stepDescription, { target: { value: '' } });
        userEvent.clear(stepElementSelector);

        // check if all step fields have the correct values
        expect(stepTitle).toHaveValue('');
        // expect(stepDescription).toHaveValue('Search by last name of the physician you are looking for');
        expect(stepElementSelector).toHaveValue('');

        // change step fields
        userEvent.type(stepTitle, 'Search by last name 2');
        // fireEvent.change(stepDescription, { target: { value: 'Search by last name of the physician you are looking for 2' } });
        userEvent.type(stepElementSelector, 'newElementSelector');
        fireEvent.select(stepPosition, {target: {value: 'left'}});

        // check if all step fields have the correct values
        expect(stepTitle).toHaveValue('Search by last name 2');
        // expect(stepDescription).toHaveValue('Search by last name of the physician you are looking for 2');
        expect(stepElementSelector).toHaveValue('newElementSelector');
        expect(stepPosition).toHaveValue('left');
    }

});