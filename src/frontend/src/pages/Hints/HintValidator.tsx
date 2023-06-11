import {
    hasInvalidBaseInformation,
    hasInvalidDescription,
    hasInvalidElementSelector,
    hasInvalidTitle,
    isValidUrl,
    validURLRegex
} from "../FormValidatorHelper";
import Notiflix from "notiflix";
import {Hint} from "../../components/Hint/Hint";

export type FormValidation = {
    isValid: boolean,
    errorMsg?: string
}

export function isFormValid(hint: Hint): FormValidation {
    let errorMsg: string = '';

    if (hasInvalidBaseInformation(hint)) {
        // only true when copying js code to clipboard
        errorMsg += "Please enter the base information of the hint!<br>"
    }
    if (hint?.name === undefined) {
        errorMsg += "The name can not be empty!<br>"
    }
    if (hint?.description === undefined) {
        errorMsg += "The description can not be empty!<br>"
    }
    if (!isValidUrl(hint?.id["page-location"])) {
        errorMsg += `The page location is not a valid url! Should be in form <code>${validURLRegex}</code><br>`
    }
    if (hint.hints.length === 0) {
        errorMsg += "Please add at least one hint! <br>"
    }
    if (hasInvalidTitle(hint?.hints)) {
        errorMsg += "All the hint elements steps must have a valid titles!<br>"
    }
    if (hasInvalidDescription(hint?.hints)) {
        errorMsg += "All the hint elements must have a valid description!<br>"
    }
    if (hasInvalidElementSelector(hint.hints)) {
        errorMsg += "All the hint elements must have a element selector!<br>"
    }

    if (errorMsg !== '') {
        Notiflix.Report.warning(
            "Warning",
            errorMsg,
            "Okay"
        );
        return {
            isValid: false,
            errorMsg: errorMsg
        };
    }
    return {
        isValid: true,
        errorMsg: undefined
    };
}
