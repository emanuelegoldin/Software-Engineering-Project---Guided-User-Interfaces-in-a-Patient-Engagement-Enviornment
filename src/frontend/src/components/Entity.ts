import { Workflow } from "../Workflow";
import { Hint } from "./Hint/Hint";

export type Entity = DocumentInfo;

export interface EntitiesProps {
    entities: Entity[];
    editPage: string;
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

export interface CreateButtonProps {
    redirectTo: string;
};

export interface EditProps {
    id: Id;
};

type Document = Workflow | Hint | undefined;

export interface StepViewerProps {
    show: boolean;
    onHide: () => void;
    hint: Hint | undefined;
};

export interface HintsIntroJSProps {
    hint: Hint | undefined;
};