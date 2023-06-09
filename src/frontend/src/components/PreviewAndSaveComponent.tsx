import React, {useState} from "react";
import {Button, Container, Navbar} from "react-bootstrap";
import PreviewModal from "./PreviewModal";
import {DocumentType, PreviewElement} from "../structures/Entities";
import "../css/preview-and-save.css"

type PreviewAndSaveComponentProps = {
    previewElements: PreviewElement[];
    language: string;
    documentType: DocumentType;
};

const PreviewAndSaveComponent: React.FC<PreviewAndSaveComponentProps> = ({ previewElements, language, documentType }) => {

    const [showPreview, setShowPreview] = useState<boolean>(false);

    function preview(): void {
        setShowPreview(true);
    }

    return (
        <Navbar fixed={"bottom"} bg={"white"} id={"preview-and-save-navbar"}>
            <Container>
                <Navbar.Brand href=""></Navbar.Brand>
                <div className={"d-flex gap-2"}>
                    <Button id={"save-submit-button"} type="submit" className="btn-success float-end">Save</Button>
                    <Button onClick={preview}>Preview</Button>
                    <PreviewModal key={`preview-and-save-component`} show={showPreview} onHide={() => setShowPreview(false)} elements={previewElements} language={language} documentType={documentType}/>
                </div>
            </Container>
        </Navbar>
    );
}

export default PreviewAndSaveComponent;
