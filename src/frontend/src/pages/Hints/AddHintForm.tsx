import React, { useState } from 'react';

export type Hint = {
    _id: string;
    hints: HintElement[];
    id: HintId;
    itemType: string;
    'hints-description': { [key: string]: string };
};

export type HintId = {
    pageLocation: string;
    startElementClick: string;
};

export type HintElement = {
    elementSelector: string;
    title: { [key: string]: string };
    description: { [key: string]: string };
    position: HintPosition;
};

export enum HintPosition {
    TopMiddle = "top-middle",
    TopLeft = "top-left",
    TopRight = "top-right",
    BottomMiddle = "bottom-middle",
    BottomLeft = "bottom-left",
    BottomRight = "bottom-right",
    MiddleMiddle = "middle-middle",
    MiddleLeft = "middle-left",
    MiddleRight = "middle-right",
}

const initialHint: Hint = {
    _id: '',
    hints: [],
    id: {
        pageLocation: '',
        startElementClick: '',
    },
    itemType: '',
    'hints-description': {},
};

const HintForm: React.FC = () => {
    const [hint, setHint] = useState<Hint>(initialHint);

    const handleChange = (
        e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>
    ) => {
        const { name, value } = e.target;

        if (name === 'pageLocation' || name === 'startElementClick') {
            setHint((prevHint) => ({
                ...prevHint,
                id: {
                    ...prevHint.id,
                    [name]: value,
                },
            }));
        } else {
            setHint((prevHint) => ({
                ...prevHint,
                [name]: value,
            }));
        }
    };

    const handleElementChange = (
        e: React.ChangeEvent<HTMLInputElement>,
        index: number
    ) => {
        const { name, value } = e.target;

        setHint((prevHint) => {
            const hints = [...prevHint.hints];
            hints[index] = {
                ...hints[index],
                [name]: value,
            };
            return {
                ...prevHint,
                hints,
            };
        });
    };

    const handlePositionChange = (
        e: React.ChangeEvent<HTMLSelectElement>,
        index: number
    ) => {
        const { value } = e.target;

        setHint((prevHint) => {
            const hints = [...prevHint.hints];
            hints[index] = {
                ...hints[index],
                position: value as HintPosition,
            };
            return {
                ...prevHint,
                hints,
            };
        });
    };

    const addNewHint = () => {
        setHint((prevHint) => ({
            ...prevHint,
            hints: [
                ...prevHint.hints,
                {
                    elementSelector: '',
                    title: {},
                    description: {},
                    position: HintPosition.TopMiddle,
                },
            ],
        }));
    };

    const removeHint = (index: number) => {
        setHint((prevHint) => {
            const hints = [...prevHint.hints];
            hints.splice(index, 1);
            return {
                ...prevHint,
                hints,
            };
        });
    };

    const handleSubmit = (e: React.FormEvent) => {
        e.preventDefault();

        // Validate the input
        // Replace with your own validation logic

        // Send an HTTP request to the server (replace with your actual request code
    };

    return (
        <div className="row justify-content-center">
            <div className="col-lg-8">
                <form className="form" onSubmit={handleSubmit}>
                    {/* Hint ID */}
                    <div className="form-group">
                        <label htmlFor="pageLocation">Page Location:</label>
                        <input
                            type="text"
                            className="form-control"
                            id="pageLocation"
                            name="pageLocation"
                            value={hint.id.pageLocation}
                            onChange={handleChange}
                        />
                    </div>
                    <div className="form-group">
                        <label htmlFor="startElementClick">Start Element Click:</label>
                        <input
                            type="text"
                            className="form-control"
                            id="startElementClick"
                            name="startElementClick"
                            value={hint.id.startElementClick}
                            onChange={handleChange}
                        />
                    </div>

                    {/* Hints */}
                    <div className="form-group">
                        <button
                            type="button"
                            className="btn btn-primary mb-3"
                            onClick={addNewHint}
                        >
                            Add Hint
                        </button>
                        {hint.hints.map((hintElement, index) => (
                            <div className="card mb-3" key={index}>
                                <div className="card-body">
                                    <div className="form-group">
                                        <label htmlFor={`elementSelector-${index}`}>Element Selector:</label>
                                        <input
                                            type="text"
                                            className="form-control"
                                            id={`elementSelector-${index}`}
                                            name="elementSelector"
                                            value={hintElement.elementSelector}
                                            onChange={(e) => handleElementChange(e, index)}
                                        />
                                    </div>
                                    <div className="form-group">
                                        <label htmlFor={`title-${index}`}>Title:</label>
                                        <input
                                            type="text"
                                            className="form-control"
                                            id={`title-${index}`}
                                            name="title"
                                           // value={hintElement.title}
                                            onChange={(e) => handleElementChange(e, index)}
                                        />
                                    </div>
                                    <div className="form-group">
                                        <label htmlFor={`position-${index}`}>Position:</label>
                                        <select
                                            className="form-control"
                                            id={`position-${index}`}
                                            name="position"
                                            value={hintElement.position}
                                            onChange={(e) => handlePositionChange(e, index)}
                                        >
                                            {Object.values(HintPosition).map((position) => (
                                                <option key={position} value={position}>
                                                    {position}
                                                </option>
                                            ))}
                                        </select>
                                    </div>
                                    <button
                                        type="button"
                                        className="btn btn-outline-danger"
                                        onClick={() => removeHint(index)}
                                    >
                                        Hide Hint
                                    </button>
                                </div>
                            </div>
                        ))}
                        <button type="submit" className="btn btn-primary">
                            Submit
                        </button>
                    </div>
                </form>
            </div>
        </div>

);
};

export default HintForm;
