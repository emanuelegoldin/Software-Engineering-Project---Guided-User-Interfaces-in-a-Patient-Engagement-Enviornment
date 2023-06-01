import React, {useState} from "react";
import {Button, Container, Navbar} from "react-bootstrap";
import {Hint} from "./Hint/Hint";
import PreviewModal from "./PreviewModal";
import {DocumentType, PreviewElement} from "../structures/Entities";

type PreviewAndSaveComponentProps = {
    previewElements: PreviewElement[];
    language: string;
};

const PreviewAndSaveComponent: React.FC<PreviewAndSaveComponentProps> = ({ previewElements, language }) => {

    const [showPreview, setShowPreview] = useState<boolean>(false);

    function preview(): void {
        setShowPreview(true);
    }

    return (
        <Navbar fixed={"bottom"} bg={"white"}>
            <Container>
                <Navbar.Brand href=""></Navbar.Brand>
                <div className={"d-flex gap-2"}>
                    <button type="submit" className="btn btn-success float-end">Save</button>
                    <Button onClick={preview}>Preview</Button>
                    <PreviewModal show={showPreview} onHide={() => setShowPreview(false)} elements={previewElements} language={language} documentType={DocumentType.HINT}/>
                </div>
            </Container>
        </Navbar>
    );
}

export default PreviewAndSaveComponent;