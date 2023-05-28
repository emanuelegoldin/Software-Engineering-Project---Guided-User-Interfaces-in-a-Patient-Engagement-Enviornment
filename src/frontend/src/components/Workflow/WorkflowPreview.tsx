import React, { useEffect, useState } from 'react';
import {Steps, Step as IntroStep} from 'intro.js-react';
import { WorkflowIntroJSProps } from '../../structures/Entities';
import { Step } from '../../Step';
import { Card } from 'react-bootstrap';

const WorkflowViewer: React.FC<WorkflowIntroJSProps> = ({ workflow, language, enableStep, setEnableStep }) => {
    const [steps, setSteps] = useState<IntroStep[]>([]);
    const [initialStep, setInitialStep] = useState(0);
    const previewDummyId = "id"

    const onExit = () => {
        setEnableStep(false);
    };
  
    useEffect(() => {
      if (workflow && workflow.steps) {
        const newIntroHints = workflow.steps.map((step: Step) => ({
            element: '#' + previewDummyId + '-' + step.step,
            intro: step.description[language],
            position: step.position,
            title: step.title[language],
            step: step.step,
        }));
        setSteps(newIntroHints);
      }
    }, [workflow, language]);
  
    return (
      <>
        <Steps
        enabled={enableStep}
        steps={steps}
        initialStep={initialStep}
        onExit={onExit}
        />
        {workflow && workflow.steps && (
          workflow.steps.map((step: Step) => {
          return(
            <>
            <div key={step.step} id={previewDummyId+'-'+step.step}>
              <Card>
                <Card.Title>{step['element-selector']}</Card.Title>
                <Card.Body>
                  This would be the element on your page
                </Card.Body>
              </Card>
            </div>
            </>
          )
        }))}
      </>
    );
  };

export default WorkflowViewer;