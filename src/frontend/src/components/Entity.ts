import { Workflow } from "../Workflow";
import { Hint } from "./Hint/Hint";

export type Entity = DocumentInfo;

export interface EntitiesProps {
    entities: Entity[];
};

export type DocumentInfo = {
    id: Id;
    name:{
        [key: string]: string;
    };
    description: {
        [key: string]: string;
    };
}

export interface AllDocumentsProps {
    workflows: DocumentInfo[];
    hints: DocumentInfo[];
};

export type Id = {
    "page-location": string;
    "start-element-click": string;
};