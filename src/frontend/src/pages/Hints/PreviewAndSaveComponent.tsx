import React, {useState} from "react";
import {Button, Container, Navbar} from "react-bootstrap";
import HintsPreviewModal from "../../components/Hint/HintsPreviewModal";
import {Hint} from "../../components/Hint/Hint";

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
            <Container fluid>
                <Navbar.Brand href=""></Navbar.Brand>
                <div className={"d-flex gap-2"}>
                    <button type="submit" className="btn btn-success float-end">Save Hint</button>
                    <Button onClick={preview}>Preview</Button>
                    <HintsPreviewModal show={showPreview} onHide={() => setShowPreview(false)} hint={hint} language={'en'}/>
                </div>
            </Container>
        </Navbar>
    );
}

export default PreviewAndSaveComponent;