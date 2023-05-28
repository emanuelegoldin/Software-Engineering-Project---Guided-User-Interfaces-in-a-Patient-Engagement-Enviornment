import React, { useEffect, useState } from 'react';
import { EditProps } from '../../structures/Entities';
import { Hint } from './Hint';
import axios, { AxiosResponse } from 'axios';
import { getHintByIdAndLanguageEndpoint } from '../../structures/Endpoints';
import { Button } from 'react-bootstrap';
import HintsPreviewModal from './HintsPreviewModal';

const EditHint:React.FC<EditProps> = ({id}) => {
    const [hint, setHint] = useState<Hint>();
    const [showPreview, setShowPreview] = useState<boolean>(false);

    useEffect(() => {
        const fetchHints = async () => {
        try {
            const response: AxiosResponse<Hint> = await axios.get(getHintByIdAndLanguageEndpoint(id['page-location'], id['start-element-click'], 'en'));
            setHint(response.data);
        } catch (error) {
            console.error('Error fetching Hints:', error);
        }
        };

    fetchHints();
    },[])

    function preview(): void {
        setShowPreview(true);
    }

    return (
        <>
            <div>
                <h2>Edit Hint</h2>
                {hint && (
                    <>
                    <p>{hint.description['en']}</p>
                    </>
                )}
            </div>
            <HintsPreviewModal show={showPreview} onHide={() => setShowPreview(false)} hint={hint} language={'en'}/>
            <Button onClick={preview}>Preview</Button>
        </>
    );
};

export default EditHint;
