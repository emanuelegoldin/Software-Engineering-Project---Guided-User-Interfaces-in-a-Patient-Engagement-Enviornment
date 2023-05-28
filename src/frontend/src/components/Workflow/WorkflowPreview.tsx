import React, { useEffect, useState } from 'react';
import {Steps, Step as IntroStep} from 'intro.js-react';
import { WorkflowIntroJSProps } from '../../structures/Entities';
import { Step } from '../../Step';

const WorkflowViewer: React.FC<WorkflowIntroJSProps> = ({ workflow, language }) => {
    const [steps, setSteps] = useState<IntroStep[]>([]);
    const [enabled, setEnabled] = useState(true);
    const [initialStep, setInitialStep] = useState(0);

    const onExit = () => {
        setEnabled(false);
    };
  
    useEffect(() => {
      if (workflow && workflow.steps) {
        const newIntroHints = workflow.steps.map((step: Step) => ({
            element: step['element-selector'],
            intro: step.description[language],
            position: step.position,
            title: step.title[language],
            step: step.step,
        }));
        setSteps(newIntroHints);
      }
    }, [workflow]);
  
    return (
      <>
        <Steps
        enabled={enabled}
        steps={steps}
        initialStep={initialStep}
        onExit={onExit}/>
      </>
    );
  };

export default WorkflowViewer;