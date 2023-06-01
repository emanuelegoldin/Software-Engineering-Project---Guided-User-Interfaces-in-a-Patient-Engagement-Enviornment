import React, {useState} from "react";
import {Button, Container, Navbar} from "react-bootstrap";
import {Hint} from "./Hint/Hint";
import PreviewModal from "./PreviewModal";
import {DocumentType} from "../structures/Entities";

type PreviewAndSaveComponentProps = {
    hint: Hint
};

const PreviewAndSaveComponent: React.FC<PreviewAndSaveComponentProps> = ({ hint }) => {

    const [showPreview, setShowPreview] = useState<boolean>(false);

    function preview(): void {
        setShowPreview(true);
    }

    return (
        <Navbar fixed={"bottom"} bg={"white"}>
            <Container>
                <Navbar.Brand href=""></Navbar.Brand>
                <div className={"d-flex gap-2"}>
                    <button type="submit" className="btn btn-success float-end">Save Hint</button>
                    <Button onClick={preview}>Preview</Button>
                    <PreviewModal show={showPreview} onHide={() => setShowPreview(false)} elements={hint.hints} language={'en'} documentType={DocumentType.HINT}/>
                </div>
            </Container>
        </Navbar>
    );
}

export default PreviewAndSaveComponent;