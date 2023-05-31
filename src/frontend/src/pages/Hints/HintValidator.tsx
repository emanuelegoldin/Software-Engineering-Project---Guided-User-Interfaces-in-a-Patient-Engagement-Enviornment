import {hasInvalidDescription, isValidUrl, mapHasInvalidValue} from "../FormValidatorHelper";
import Notiflix from "notiflix";
import {Hint} from "../../components/Hint/Hint";

export function isFormValid(hint: Hint) {
    let errorMsg: string = '';
    console.log(hint?.description)
    if(hint?.description === undefined || mapHasInvalidValue(hint?.description)){
        errorMsg += "The description can not be empty!<br>"
    }
    if(!isValidUrl(hint?.id["page-location"])){
        errorMsg += "The page location is not a valid url!<br>"
    }
    if(hint.hints.length === 0){
        errorMsg += "Please add at least one hint! <br>"
    }
    if(hasInvalidDescription(hint?.hints)){
        errorMsg += "All the hint elements must have a valid description!<br>"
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