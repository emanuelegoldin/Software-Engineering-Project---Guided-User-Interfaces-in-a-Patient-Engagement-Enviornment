import {hasInvalidDescription, isValidUrl, mapHasInvalidValue} from "../FormValidatorHelper";
import Notiflix from "notiflix";
import {Workflow} from "../../components/Workflow/Workflow";

export function isFormValid(workflow: Workflow) {
    let errorMsg: string = '';
    console.log(workflow?.description)
    if(workflow?.description === undefined || mapHasInvalidValue(workflow?.description)){
        errorMsg += "The description can not be empty!<br>"
    }
    if(!isValidUrl(workflow?.id["page-location"])){
        errorMsg += "The page location is not a valid url!<br>"
    }
    if(workflow.steps.length === 0){
        errorMsg += "The workflow must have at least one step! <br>"
    }
    if(hasInvalidDescription(workflow?.steps)){
        errorMsg += "All the workflow steps must have a valid description!<br>"
    }

    if(errorMsg !== ''){
        Notiflix.Report.warning(
            "Warning",
            errorMsg,
            "Okay"
        );
        return false;
    }
    return true;
}
