import {hasInvalidDescription, isValidUrl} from "../FormValidatorHelper";
import Notiflix from "notiflix";
import {Hint} from "../../components/Hint/Hint";

export function isFormValid(hint: Hint) {
    let errorMsg: string = '';
    if (hint?.name === undefined) {
        errorMsg += "The name can not be empty!<br>"
    }
    if (hint?.description === undefined) {
        errorMsg += "The description can not be empty!<br>"
    }
    if (!isValidUrl(hint?.id["page-location"])) {
        errorMsg += "The page location is not a valid url! Should be in form <code>/^(\\/\\w+){2,10}$/i</code><br>"
    }
    if (hint.hints.length === 0) {
        errorMsg += "Please add at least one hint! <br>"
    }
    if (hasInvalidDescription(hint?.hints)) {
        errorMsg += "All the hint elements must have a valid description!<br>"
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