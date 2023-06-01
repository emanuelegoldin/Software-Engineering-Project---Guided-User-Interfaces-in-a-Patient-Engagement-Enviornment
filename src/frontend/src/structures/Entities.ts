import { Workflow } from "../components/Workflow/Workflow";
import { Hint } from "../components/Hint/Hint";

// Types
export type DocumentId = {
    "page-location": string;
    "start-element-click": string;
};

export type DocumentInfo = {
    id: DocumentId;
    name:{
        [key: string]: string;
    };
    description: {
        [key: string]: string;
    };
}

// Interfaces
export interface GetAllContentProps {
    documentsInfo: DocumentInfo[];
    editPage: string;
    deleteEndpoint: string;
};

export interface HintsAndWorkflowsInfo {
    workflows: DocumentInfo[];
    hints: DocumentInfo[];
};

export interface CreateButtonProps {
    redirectTo: string;
};

export interface EditButtonProps {
    redirectTo: string;
    documentId: DocumentId;
};

export interface DeleteButtonProps {
    setId: () => void;
    setShowConfirmModal: (show: boolean) => void;
};

export interface ConfirmDeletionProps{
    show: boolean;
    onHide: () => void;
    documentId: DocumentId;
    endpoint: string;
}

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

export interface WorkflowViewerProps {
    show: boolean;
    onHide: () => void;
    workflow: Workflow | undefined;
    language: string;
}

export interface WorkflowIntroJSProps {
    workflow: Workflow | undefined;
    language: string;
    enableStep: boolean;
    setEnableStep: (enableStep: boolean) => void;
}