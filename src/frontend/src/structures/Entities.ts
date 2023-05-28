import { Workflow } from "../Workflow";
import { Hint } from "../components/Hint/Hint";

// Types
export type Id = {
    "page-location": string;
    "start-element-click": string;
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

export type Entity = DocumentInfo;

type Document = Workflow | Hint | undefined;

// Interfaces
export interface EntitiesProps {
    entities: Entity[];
    editPage: string;
};

export interface AllDocumentsProps {
    workflows: DocumentInfo[];
    hints: DocumentInfo[];
};

export interface CreateButtonProps {
    redirectTo: string;
};

export interface EditProps {
    id: Id;
};

export interface HintsViewerProps {
    show: boolean;
    onHide: () => void;
    hint: Hint | undefined;
    language: string;
};

export interface HintsIntroJSProps {
    hint: Hint | undefined;
    language: string;
    showHits: boolean;
    setShowHits: (showHits: boolean) => void;
};

export interface WorkflowIntroJSProps {
    workflow: Workflow | undefined;
    language: string;
    enableStep: boolean;
    setEnableStep: (enableStep: boolean) => void;
}

export interface WorkflowViewerProps {
    show: boolean;
    onHide: () => void;
    workflow: Workflow | undefined;
    language: string;
}