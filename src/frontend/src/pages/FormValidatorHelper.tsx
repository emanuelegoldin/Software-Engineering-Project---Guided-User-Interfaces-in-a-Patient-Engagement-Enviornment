import {HintElement} from "../components/Hint/HintElement";
import {Step} from "../components/Workflow/Step";
import {Workflow} from "../components/Workflow/Workflow";
import {Hint} from "../components/Hint/Hint";


export function hasInvalidBaseInformation(item: Workflow | Hint) {
    return !(item.name && item.description && item.id["page-location"] && item.id["start-element-click"])
}

export function mapHasInvalidValue(description: { [key: string]: string }): boolean {
    for (const key in description) {
        if (!description[key]) {
            return true;
        }
    }
    return Object.keys(description).length === 0;
}

export function hasInvalidDescription(items: HintElement[] | Step[] | undefined): boolean {
    if (items === undefined) return true;
    for (const item of items) {
        if (mapHasInvalidValue(item.description)) {
            return true;
        }
    }
    return false;
}

export function hasInvalidTitle(items: HintElement[] | Step[] | undefined): boolean {
    if (items === undefined) return true;
    for (const item of items) {
        if (mapHasInvalidValue(item.title)) {
            return true;
        }
    }
    return false;
}

export function hasInvalidElementSelector(items: HintElement[] | Step[] | undefined): boolean {
    if (items === undefined) return true;
    for (const item of items) {
        if (!item["element-selector"]) {
            return true;
        }
    }
    return false;
}

export const validURLRegex = /^(\/\w(\w|[-+_])*){2,10}$/i;

export const isValidUrl = (urlString: string | undefined) => {
    if (urlString === undefined) return false;
    // regex allows for 2-10 path segments (/test/whatever)
    // start with a /, then at least one word character, then any number of word characters, dashes, underscores, or plus signs
    return validURLRegex.test(urlString);
}
