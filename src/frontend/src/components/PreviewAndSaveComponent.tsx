import React, {useState} from "react";
import {Button, Container, Navbar} from "react-bootstrap";
import PreviewModal from "./PreviewModal";
import {DocumentType, PreviewElement} from "../structures/Entities";
import "./preview-and-save.css"

type PreviewAndSaveComponentProps = {
    previewElements: PreviewElement[];
    language: string;
    documentType: DocumentType;
    handleJSCodeCopy: () => void;
};

const PreviewAndSaveComponent: React.FC<PreviewAndSaveComponentProps> = ({ previewElements, language, documentType, handleJSCodeCopy }) => {

    const [showPreview, setShowPreview] = useState<boolean>(false);

    function preview(): void {
        setShowPreview(true);
    }

    return (
        <Navbar fixed={"bottom"} bg={"white"} id={"preview-and-save-navbar"}>
            <Container>
                <Navbar.Brand href=""></Navbar.Brand>
                <div className={"d-flex gap-2"}>
                    <Button data-testid={"submit-button"} id={"save-submit-button"} type="submit" className="btn-success float-end">Save</Button>
                    <Button data-testid={"preview-button"} onClick={preview}>Preview</Button>
                    <Button data-testid={"copy-js-code-button"} onClick={handleJSCodeCopy} className="btn-secondary float-end" >Copy JS Code</Button>
                    <PreviewModal key={`preview-and-save-component`} show={showPreview} onHide={() => setShowPreview(false)} elements={previewElements} language={language} documentType={documentType}/>
                </div>
            </Container>
        </Navbar>
    );
}

export default PreviewAndSaveComponent;
