import {HintElement} from "../components/Hint/HintElement";
import {Step} from "../components/Workflow/Step";

export function mapHasInvalidValue(description: { [key: string]: string }): boolean {
    for (const key in description) {
        if (!description[key]) {
            return true;
        }
    }
    return Object.keys(description).length === 0;
}

export function hasInvalidDescription(items: HintElement[] | Step[] | undefined): boolean {
    if(items === undefined) return true;
    for (const item of items) {
        if (mapHasInvalidValue(item.description)) {
            return true;
        }
    }
    return false;
}
export 	const isValidUrl = (urlString: string | undefined)=> {
    if(urlString === undefined) return false;
    // regex allows for 2-10 path segments (/test/whatever)
    const urlPattern = /^(\/\w+){2,10}$/i; // validate fragment locator
    return urlPattern.test(urlString);
}