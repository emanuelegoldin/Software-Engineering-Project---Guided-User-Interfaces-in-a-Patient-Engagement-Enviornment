import React from 'react';
import '@testing-library/jest-dom/extend-expect';
import {Builder, By} from "selenium-webdriver";
import {Options} from "selenium-webdriver/chrome";


jest.mock('@ckeditor/ckeditor5-react');
jest.mock('@ckeditor/ckeditor5-build-classic');
jest.setTimeout(30000);


test('renders edit workflow and allows to change the and id of workflows', async () => {
    const chrome_options = new Options();
    chrome_options.addArguments("--headless");
    chrome_options.addArguments("--window-size=1920,1080");
    chrome_options.addArguments("--disable-gpu");
    chrome_options.addArguments("--no-sandbox");
    chrome_options.addArguments("--disable-dev-shm-usage");
    const driver = await new Builder().forBrowser('chrome').setChromeOptions(chrome_options).build();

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
    const chrome_options = new Options();
    chrome_options.addArguments("--headless");
    chrome_options.addArguments("--window-size=1920,1080");
    chrome_options.addArguments("--disable-gpu");
    chrome_options.addArguments("--no-sandbox");
    chrome_options.addArguments("--disable-dev-shm-usage");
    const driver = await new Builder().forBrowser('chrome').setChromeOptions(chrome_options).build();

    try {

        await driver.get('http://localhost:3000/editWorkflow');
        await driver.sleep(2000);

        const removeStepButton = await driver.findElement(By.id('remove-step-button'));
        var stepSize = await driver.findElements(By.className('step-item')).then((elements) => elements.length);
        expect(stepSize).toBe(5);

        for (var i = 4; i >= 0; i--) {
            await driver.executeScript("arguments[0].scrollIntoView(true);", removeStepButton)
            await driver.sleep(1000);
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
    chrome_options.addArguments("--disable-gpu");
    chrome_options.addArguments("--no-sandbox");
    chrome_options.addArguments("--disable-dev-shm-usage");
    const driver = await new Builder().forBrowser('chrome').setChromeOptions(chrome_options).build();

    try {

        await driver.get('http://localhost:3000/editWorkflow');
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