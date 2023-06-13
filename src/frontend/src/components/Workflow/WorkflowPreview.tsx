import React, {useEffect, useState} from 'react';
import {Step as IntroStep, Steps} from 'intro.js-react';
import {IntroJSPreviewProps, PreviewElement} from '../../structures/Entities';

const WorkflowViewer: React.FC<IntroJSPreviewProps> = ({elements, language, enable, setEnable}) => {
    const [introSteps, setIntroSteps] = useState<IntroStep[]>([]);
    const initialStep = 0;
    const previewDummyId = "id"

    const onExit = () => {
        setEnable(false);
    };

    useEffect(() => {
        if (elements) {
            const newIntroSteps = elements.map((step: PreviewElement, index) => ({
                element: '#' + previewDummyId + '-' + index,
                intro: step.description[language],
                position: step.position,
                title: step.title[language],
                step: index,
            }));
            setIntroSteps(newIntroSteps);
        }
    }, [elements, language]);

    return (
        <>
            <Steps
                enabled={enable}
                steps={introSteps}
                initialStep={initialStep}
                onExit={onExit}
                options={
                    {
                        nextLabel: "→",
                        prevLabel: "←",
                        doneLabel: "×"
                    }
                }
            />
        </>
    );
};

export default WorkflowViewer;
