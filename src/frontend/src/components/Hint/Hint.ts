import {HintElement} from "./HintElement";

export type Hint = {
    _id: string;
    hints: HintElement[];
    id: {
        "page-location": string;
        "start-element-click": string;
    };
    type: string;
    name: {
        [key: string]: string;
    };
    description: {
        [key: string]: string;
    };
}
