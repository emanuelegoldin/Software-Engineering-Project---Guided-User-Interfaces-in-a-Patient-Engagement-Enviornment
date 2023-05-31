import {HintElement} from "../components/Hint/HintElement";
import {Step} from "../Step";
import {Workflow} from "../Workflow";
import {Hint} from "intro.js-react";


export function mapHasInvalidValue(description: { [key: string]: string }): boolean {
    for (const key in description) {
        if (!description[key]) {
            return true; // Found an invalid value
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

// TODO: what is a valid page location? the whole url (as defined below) or just the directory?
export 	const isValidUrl = (urlString: string | undefined)=> {
    if(urlString === undefined) return false;
    const urlPattern = new RegExp('^(https?:\\/\\/)?' + // validate protocol
        '((([a-z\\d]([a-z\\d-]*[a-z\\d])*)\\.)+[a-z]{2,}|' + // validate domain name
        '((\\d{1,3}\\.){3}\\d{1,3}))' + // validate OR ip (v4) address
        '(\\:\\d+)?(\\/[-a-z\\d%_.~+]*)*' + // validate port and path
        '(\\?[;&a-z\\d%_.~+=-]*)?' + // validate query string
        '(\\#[-a-z\\d_]*)?$', 'i'); // validate fragment locator
    return urlPattern.test(urlString);
}