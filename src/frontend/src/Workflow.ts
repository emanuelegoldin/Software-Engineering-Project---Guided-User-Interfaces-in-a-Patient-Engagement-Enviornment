import {Step} from "./Step";

export type Workflow = {
    _id?: string;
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
    steps: Step[];
    labels: {
        next: string;
        prev: string;
        done: string;
    };
};