import React, {useState} from 'react';
import axios from 'axios';
import {CKEditor} from '@ckeditor/ckeditor5-react';
import ClassicEditor from '@ckeditor/ckeditor5-build-classic';
import 'bootstrap/dist/css/bootstrap.min.css';
import HintElementComponent from "./HintElementComponent";
import {Hint} from "../../components/Hint/Hint";
import {HintElement, HintPosition} from "../../components/Hint/HintElement";
import { createHintEndpoint } from '../../structures/Endpoints';


const CreateHint: React.FC = () => {
    const [hint, setHint] = useState<Hint>({
        _id: "",
        id: {
            "page-location": '',
            "start-element-click": '',
        },
        type: 'hint-guidance',
        name: {},
        description: {},
        hints: []
    });


    // Handling changes for nested values
    const handleNestedChange = (e: React.ChangeEvent<HTMLInputElement>, key: string, field: 'name' | 'description' | 'id') => {
        setHint({
            ...hint,
            [field]: {...hint[field], [key]: e.target.value},
        });
    };

    // TODO: Refactor
    const handleNestedHintElementChange = (e: React.ChangeEvent<HTMLInputElement> | string, field: 'title' | 'description', lang: string, index: number) => {
        let hints = [...hint.hints];
        if (typeof e == "string") {
            hints[index] = {
                ...hints[index],
                [field]: {...hints[index][field], [lang]: e}
            };
        } else {
            hints[index] = {
                ...hints[index],
                [field]: {...hints[index][field], [lang]: e.target.value},
            };
        }
        setHint({...hint, hints: hints});
    };


    const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
        setHint({...hint, [e.target.name]: e.target.value});
    };

    const handleHintElementChange = (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>, key: keyof HintElement, index: number) => {
        const hints = [...hint.hints];
        hints[index] = {...hints[index], [key]: e.target.value};
        setHint({...hint, hints});
    }


    const handleAddHintElement = () => {
        setHint({
            ...hint,
            hints: [...hint.hints, {
                title: {'en': ''},
                description: {'en': ''},
                position: HintPosition.BottomMiddle,
                elementSelector : ''
              //  hint: hint.hints.length + 1,
            }]
        });
    };

    const handleRemoveHintElement = (index: number) => {
        const hints = [...hint.hints];
        hints.splice(index, 1);
        setHint({...hint, hints});
    };

    const handleSubmit = (e: React.FormEvent) => {
        console.log(hint);
        e.preventDefault();
        axios.post(createHintEndpoint, hint)
            .then(response => {
                console.log(response.data);
            });
    };

    // Rest of the code from the previous example goes here...

    return (
        <div className={"container mt-5"}>
            <h1>Create a new Hint</h1>
            <form onSubmit={handleSubmit} className={"mt-3"}>
                <div className="input-group mb-3"><span className="input-group-text" id="addon-wrapping">Hint Name (en)</span><input
                    type="text" name="en"
                    value={hint.name.en || ''}
                    onChange={(e) => handleNestedChange(e, 'en', 'name')}
                    className="form-control"/></div>

                <div className={"input-group mb-3"}>
                    <span className="input-group-text" id="addon-wrapping">URL</span><input type="text"
                                                                                            name="page-location"
                                                                                            value={hint.id["page-location"]}
                                                                                            onChange={(e) => handleNestedChange(e, 'page-location', 'id')}
                                                                                            className="form-control"/>
                    <span className="input-group-text" id="addon-wrapping">Start Element Selector</span><input
                    type="text" name="start-element-click"
                    value={hint.id["start-element-click"]}
                    onChange={(e) => handleNestedChange(e, 'start-element-click', 'id')}
                    className="form-control"/>
                </div>
                <div className="mb-3">
                    <label>Description (English):</label>
                    <CKEditor editor={ClassicEditor} data={hint.description.en || ''} onChange={(event, editor) => {
                        const data = editor.getData();
                        setHint({...hint, description: {...hint.description, en: data}});
                    }}/>
                </div>
                <div className="mb-3"><h2>HintElements</h2>{hint.hints.map((hint, index) => (
                    <HintElementComponent hintElement={hint} index={index} handleHintElementChange={handleHintElementChange}
                                   handleNestedHintElementChange={handleNestedHintElementChange}/>))}
                    <div className={"btn-group"}>
                        <button type="button" className="btn btn-primary" onClick={handleAddHintElement}>Add HintElement</button>
                        <button type={"button"} className="btn btn-danger"
                                onClick={() => handleRemoveHintElement(hint.hints.length - 1)}>Remove HintElement
                        </button>
                    </div>

                </div>
                <button type="submit" className="btn btn-success float-end">Create Hint</button>
            </form>
        </div>);
};

export default CreateHint;
