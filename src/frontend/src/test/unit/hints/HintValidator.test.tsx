import React from 'react';
import '@testing-library/jest-dom/extend-expect';
import {isFormValid} from "../../../pages/Hints/HintValidator";

const validHint = require('./hinttestdata.json');

describe('HintValidator', () => {
    test('valid hint should return true', async () => {
        expect(isFormValid(validHint).isValid).toBe(true);
        expect(isFormValid(validHint).errorMsg).toBe(undefined);
    });

    const missingBasedataHint = require('./hint-with-missing-base-data.json');
    test('hint without valid base information should return false', async () => {
        expect(isFormValid(missingBasedataHint).isValid).toBe(false);
        expect(isFormValid(missingBasedataHint).errorMsg).toContain('Please enter the base information of the hint!<br>');
    });

    const undefinedNameAndDescriptionHint = require('./hint-with-undefined-name-and-description.json');
    test('hint without valid name and description should return false', async () => {
        expect(isFormValid(undefinedNameAndDescriptionHint).isValid).toBe(false);
        expect(isFormValid(undefinedNameAndDescriptionHint).errorMsg).toContain('The name can not be empty!<br>The description can not be empty!<br>');
    });


    const invalidUrlHint = require('./hint-with-invalid-url.json');
    test('hint without valid url should return false', async () => {
        expect(isFormValid(invalidUrlHint).isValid).toBe(false);
        expect(isFormValid(invalidUrlHint).errorMsg).toContain('The page location is not a valid url! Should be in form <code>/^(\\/\\w(\\w|[-+_])*){2,10}$/i</code><br>');
    });

    const noHintsHint = require('./hint-with-no-hints.json');
    test('hint without hints should return false', async () => {
        expect(isFormValid(noHintsHint).isValid).toBe(false);
        expect(isFormValid(noHintsHint).errorMsg).toContain("Please add at least one hint! <br>");
    });

    const invalidHintsHint = require('./hint-with-invalid-hints.json');
    test('hint with invalid hints should return false', async () => {
        expect(isFormValid(invalidHintsHint).isValid).toBe(false);
        expect(isFormValid(invalidHintsHint).errorMsg).toContain("All the hint elements steps must have a valid titles!<br>All the hint elements must have a valid description!<br>All the hint elements must have a element selector!<br>");
    });
});
