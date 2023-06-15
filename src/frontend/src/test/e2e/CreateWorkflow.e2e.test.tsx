import '@testing-library/jest-dom/extend-expect';
import {Builder, By} from "selenium-webdriver";
import {Options} from "selenium-webdriver/chrome";


// Selenium tests take a long time to run, so we set the timeout to 30 seconds
jest.setTimeout(30000);
test('renders create workflow form and handles input', async () => {
    // CreateWorkflow test
    const chrome_options = new Options();
    chrome_options.addArguments("--headless");
    chrome_options.addArguments("--window-size=1920,1080");
    chrome_options.addArguments("--disable-gpu");
    chrome_options.addArguments("--no-sandbox");
    chrome_options.addArguments("--disable-extensions");
    chrome_options.addArguments("--disable-dev-shm-usage");


    const driver = await new Builder().forBrowser('chrome').setChromeOptions(chrome_options).build();

    try {
        await driver.get('http://localhost:3000/createWorkflow');


        await driver.sleep(1000);


        await driver.findElement(By.id('workflow-name')).sendKeys('Workflow test name english');
        await driver.findElement(By.id('workflow-url')).sendKeys('guidance/test/test');
        await driver.findElement(By.id('workflow-start-element-selector')).sendKeys('#on-load');
        await driver.findElement(By.css('body div#root div.container form div.mt-3 div.ck.ck-reset.ck-editor.ck-rounded-corners div.ck.ck-editor__main div.ck.ck-content.ck-editor__editable.ck-rounded-corners.ck-editor__editable_inline.ck-blurred')).sendKeys('Test description english');


        // scroll to bottom
        await driver.executeScript("window.scrollTo(0, document.body.scrollHeight)");
        // click step
        await driver.findElement(By.id('add-step-button')).click();
        await driver.manage().setTimeouts({implicit: 500});
        await driver.findElement(By.css('#accordion-step-0 > button')).click();
        await driver.findElement(By.id('element-selector-0')).sendKeys('#step0-selector');
        await driver.findElement(By.id('title-en-0')).sendKeys('Step 0 title english');
        await driver.findElement(By.css('#step-item-0.accordion-item div.accordion-collapse.collapse.show div.accordion-body div.mt-3 div.ck.ck-reset.ck-editor.ck-rounded-corners div.ck.ck-editor__main div.ck.ck-content.ck-editor__editable.ck-rounded-corners.ck-editor__editable_inline.ck-blurred')).sendKeys('Step 0 description english');
        await driver.findElement(By.id('position-0')).sendKeys('b');

        await driver.sleep(1000);

        await driver.findElement(By.id('addLanguage')).sendKeys('de');
        await driver.findElement(By.id('add-language-button')).click();

        const workflow_url = await driver.findElement(By.id('workflow-url')).getAttribute('value');

        const workflow_start_element_selector = await driver.findElement(By.id('workflow-start-element-selector')).getAttribute('value');

        expect(workflow_url).toBe('guidance/test/test');
        expect(workflow_start_element_selector).toBe('#on-load');

        await driver.findElement(By.id('workflow-name')).sendKeys('Workflow test name german');
        await driver.findElement(By.id('workflow-url')).sendKeys('guidance/test/test');
        await driver.findElement(By.id('workflow-start-element-selector')).sendKeys('#on-load');
        await driver.findElement(By.css('body div#root div.container form div.mt-3 div.ck.ck-reset.ck-editor.ck-rounded-corners div.ck.ck-editor__main div.ck.ck-content.ck-editor__editable.ck-rounded-corners.ck-editor__editable_inline.ck-blurred')).sendKeys('Test description german');

        await driver.manage().setTimeouts({implicit: 500});
        const step_0_element_selector = await driver.findElement(By.id('element-selector-0')).getAttribute('value');

        expect(step_0_element_selector).toBe('#step0-selector');

        await driver.findElement(By.id('title-de-0')).sendKeys('Step 0 title german');
        await driver.findElement(By.css('#step-item-0.accordion-item div.accordion-collapse.collapse.show div.accordion-body div.mt-3 div.ck.ck-reset.ck-editor.ck-rounded-corners div.ck.ck-editor__main div.ck.ck-content.ck-editor__editable.ck-rounded-corners.ck-editor__editable_inline.ck-blurred')).sendKeys('Step 0 description german');

        // scroll down to create workflow button
        await driver.executeScript('window.scrollTo(0, document.body.scrollHeight);');

        await driver.sleep(1000);

        // create new step (german selected)
        // click step

        await driver.findElement(By.id('add-step-button')).click();
        await driver.manage().setTimeouts({implicit: 500});
        await driver.findElement(By.css('#accordion-step-1 > button')).click();
        await driver.findElement(By.id('element-selector-1')).sendKeys('#step1-selector');
        await driver.findElement(By.id('title-de-1')).sendKeys('Step 1 title german');
        await driver.findElement(By.css('#step-item-1.accordion-item div.accordion-collapse.collapse.show div.accordion-body div.mt-3 div.ck.ck-reset.ck-editor.ck-rounded-corners div.ck.ck-editor__main div.ck.ck-content.ck-editor__editable.ck-rounded-corners.ck-editor__editable_inline.ck-blurred')).sendKeys('Step 1 description german');
        await driver.findElement(By.id('position-1')).sendKeys('t');

        await driver.sleep(1000);

        // switch to english
        await driver.findElement(By.id('language-selection')).sendKeys('en');
        await driver.findElement(By.id('title-en-1')).sendKeys('Step 1 title english');
        await driver.findElement(By.css('#step-item-1.accordion-item div.accordion-collapse.collapse.show div.accordion-body div.mt-3 div.ck.ck-reset.ck-editor.ck-rounded-corners div.ck.ck-editor__main div.ck.ck-content.ck-editor__editable.ck-rounded-corners.ck-editor__editable_inline.ck-blurred')).sendKeys('Step 1 description english');
        const step_1_element_selector = await driver.findElement(By.id('element-selector-1')).getAttribute('value');
        expect(step_1_element_selector).toBe('#step1-selector');

        await driver.sleep(1000);

        // scroll down to create workflow button
        await driver.executeScript('window.scrollTo(0, document.body.scrollHeight);');

        await driver.sleep(1000);

        await driver.findElement(By.id('save-submit-button')).click();

        await driver.sleep(1000);


    } finally {
        await driver.quit();
    }
});
