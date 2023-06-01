import React from "react";
import {Button, Container, Form, Navbar} from "react-bootstrap";
import "./pages/Workflow/workflow.css";


type CreateAndEditorNavigationProps = {
    title: string;
    setSelectedLanguage: (React.Dispatch<React.SetStateAction<string>>);
    availableLanguages: string[];
    selectedLanguage: string;
    handleAddLanguage: (newLanguage: string) => void;

};

const CreateAndEditorNavigationComponent: React.FC<CreateAndEditorNavigationProps> = ({
                                                                                          title,
                                                                                          setSelectedLanguage,
                                                                                          availableLanguages,
                                                                                          selectedLanguage,
                                                                                          handleAddLanguage
                                                                                      }) => {

    const [newLanguage, setNewLanguage] = React.useState("");

    return (
        <Navbar sticky="top" bg={"white"} className={"mb-2"}>
            <Container fluid>
                <Navbar.Brand href="">{title}</Navbar.Brand>
                <div className={"d-flex gap-2"}>
                    <Form className={"d-flex"}>
                        <Form.Control
                            id={"addLanguage"}
                            type="text"
                            placeholder="New Language"
                            className="me-2"
                            value={newLanguage}
                            onChange={(e) => setNewLanguage(e.target.value)}
                            required={true}
                        />
                        <Button type="submit" id={"add-language-button"} variant="outline-success" onClick={() => {
                            handleAddLanguage(newLanguage);
                            setNewLanguage("");
                        }}>Add
                            Language</Button>
                    </Form>
                    <Form>
                        <Form.Select id={"language-selection"} value={selectedLanguage} onChange={e => setSelectedLanguage(e.target.value)}>
                            {availableLanguages.map(lang => <option key={lang} value={lang}>{lang}</option>)}
                        </Form.Select>
                    </Form>
                </div>
            </Container>
        </Navbar>
    );
}

export default CreateAndEditorNavigationComponent;