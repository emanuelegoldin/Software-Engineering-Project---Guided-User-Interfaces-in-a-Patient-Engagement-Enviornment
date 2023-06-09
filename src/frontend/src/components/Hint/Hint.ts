import {HintElement, HintPosition} from "./HintElement";
import React, {useEffect, useState} from "react";
import axios from "axios";
import {getHintByIdEndpoint} from "../../structures/Endpoints";

export type Hint = {
    _id?: string;
    hints: HintElement[];
    id: {
        "page-location": string;
        "start-element-click": string;
    }
    type: string;
    name: string;
    description: string;
};
export const useHint = (initialState: Hint | null, url: string, startElement: string) => {
    const [hint, setHint] = useState<Hint | null>(initialState);
    const [isLoading, setIsLoading] = useState(false);
    const [error, setError] = useState(null);
    const [availableLanguages, setAvailableLanguages] = React.useState(['en']);
    const [selectedLanguage, setSelectedLanguage] = React.useState('en');

    useEffect(() => {
            const fetchData = async () => {
                setIsLoading(true);
                if (startElement !== '') {
                    axios.get<Hint>(getHintByIdEndpoint(encodeURIComponent(url), encodeURIComponent(startElement)))
                        .then(response => {
                            setHint(response.data);
                        }).catch(err => {
                        setError(err.message)
                    });
                } else {
                    setHint({
                        _id: "",
                        id: {
                            "page-location": '',
                            "start-element-click": '',
                        },
                        type: 'hints',
                        name: '',
                        description: '',
                        hints: []
                    })
                }
            };
            if (hint === null) {
                fetchData().then(() => setIsLoading(false)).catch(err => setError(err.message));
            }
        }, [hint, url, startElement]
    );

    if (hint === null) {
        return {hint: null, isLoading, error};
    }

    const handleAddLanguage = (lang: string) => {
        if (availableLanguages.includes(lang) || lang.trim() === '') {
            return;
        }
        setSelectedLanguage(lang);
        setAvailableLanguages([...availableLanguages, lang]);
        hint.hints.forEach((hintElement: {
            title: { [x: string]: string; };
            description: { [x: string]: string; };
        }) => {
            hintElement.title[lang] = '';
            hintElement.description[lang] = '';
        });
    }

    const handleNestedChange = (data: string, nestedField: 'page-location' | 'start-element-click', field: 'id') => {
        setHint({
            ...hint,
            [field]: {...hint[field], [nestedField]: data},
        });
    };

    const handleChange = (data: string, field: 'name' | 'description') => {
        setHint({
            ...hint,
            [field]: data,
        });
    }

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

    const handleHintElementChange = (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>, key: keyof HintElement, index: number) => {
        const hints = [...hint.hints];
        hints[index] = {...hints[index], [key]: e.target.value};
        setHint({...hint, hints});
    }


    const handleAddHintElement = () => {
        setHint({
            ...hint,
            hints: [...hint.hints, {
                "element-selector": '',
                title: Object.fromEntries(availableLanguages.map(lang => [lang, ''])),
                description: Object.fromEntries(availableLanguages.map(lang => [lang, ''])),
                position: HintPosition.TopLeft,
            }]
        });
    };

    const handleRemoveHintElement = (index: number) => {
        const hints = [...hint.hints];
        hints.splice(index, 1);
        setHint({...hint, hints});
    };

    return {
        hint,
        setHint,
        handleChange,
        handleNestedChange,
        handleNestedHintElementChange,
        handleHintElementChange,
        handleAddHintElement,
        handleRemoveHintElement,
        handleAddLanguage,
        availableLanguages,
        setSelectedLanguage,
        selectedLanguage,
    };

};
