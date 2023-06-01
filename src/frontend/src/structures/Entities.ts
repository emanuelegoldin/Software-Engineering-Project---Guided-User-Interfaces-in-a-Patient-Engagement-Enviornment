import { Step } from "../components/Workflow/Step";
import { HintElement } from "../components/Hint/HintElement";

// Constants
export const previewDummyId = "id";

// Enums
export enum DocumentType {
    HINT = "hint",
    WORKFLOW = "workflow"
};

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

export type PreviewElement = Step | HintElement;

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

export interface PreviewProps {
    show: boolean;
    onHide: () => void;
    documentType: DocumentType;
    elements: PreviewElement[];
    language: string;
};

export interface IntroJSPreviewProps {
    elements: PreviewElement[];
    enable: boolean;
    setEnable: (enable: boolean) => void;
    language: string;
};