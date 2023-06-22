import {
    hasInvalidBaseInformation,
    hasInvalidDescription,
    hasInvalidElementSelector,
    hasInvalidTitle,
    isValidUrl, validURLRegex
} from "../FormValidatorHelper";
import Notiflix from "notiflix";
import {Workflow} from "../../components/Workflow/Workflow";

export function isFormValid(workflow: Workflow) {
    let errorMsg: string = '';
    if(hasInvalidBaseInformation(workflow)){
        // only true when copying js code to clipboard
        errorMsg += "Please enter the base information of the workflow!<br>"
    }
    if (workflow?.description === undefined) {
        errorMsg += "The description can not be empty!<br>"
    }
    if (!isValidUrl(workflow?.id["page-location"])) {
        errorMsg += `The page location is not a valid url! Should be in form <code>${validURLRegex}</code><br>`
    }
    if (workflow.steps.length === 0) {
        errorMsg += "The workflow must have at least one step! <br>"
    }
    if(hasInvalidTitle(workflow?.steps)){
        errorMsg += "All the workflow steps must have a valid title!<br>"
    }
    if (hasInvalidDescription(workflow?.steps)) {
        errorMsg += "All the workflow steps must have a valid description!<br>"
    }
    if (hasInvalidElementSelector(workflow?.steps)){
        errorMsg += "All the workflow steps must have an element selector!<br>"
    }

    if (errorMsg !== '') {
        Notiflix.Report.warning(
            "Warning",
            errorMsg,
            "Okay"
        );
        return false;
    }
    return true;
}
