import {HintElement} from "./HintElement";

export type Hint = {
    _id: string;
    hints: HintElement[];
    id: HintId;
    itemType: string;
    'hints-description': { [key: string]: string };
}

export type HintId = {
    pageLocation: string;
    startElementClick: string;
}
