import {HintElement, HintPosition} from "./HintElement";
import React, {useEffect, useState} from "react";
import axios from "axios";
import { getHintByIdEndpoint } from "../../structures/Endpoints";

export type HintId = {
    "page-location": string;
    "start-element-click": string;
}

export type Hint = {
    _id: string;
    hints: HintElement[];
    id: HintId;
    type: string;
    description: {
        [key: string]: string;
    };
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
                if(startElement != ''){
                    console.log(startElement)
                    console.log(url)
                    console.log(`http://localhost:8080/getHintById?url=${url}&startElement=${startElement}`)
                    axios.get<Hint>(getHintByIdEndpoint(url, startElement))
                        .then(response => {
                            setHint(response.data);
                            console.log(response.data)
                        }).catch(err => {
                        setError(err.message)
                    });
                }else {
                    setHint({
                        _id: "",
                        id: {
                            "page-location": '',
                            "start-element-click": '',
                        },
                        type: 'hints',
                        description: {},
                        hints: []
                    })
                }
            };
            if (hint === null) {
                fetchData().then(() => setIsLoading(false));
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
        hint.description[lang] = '';
        hint.hints.forEach((hintElement: { title: { [x: string]: string; }; description: { [x: string]: string; }; }) => {
            hintElement.title[lang] = '';
            hintElement.description[lang] = '';
        });
    }

    const handleNestedChange = (data: string, lang: string, field: 'name' | 'description' | 'id') => {
        setHint({
            ...hint,
            [field]: {...hint, [lang]: data},
        });
    };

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
                elementSelector: '',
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
