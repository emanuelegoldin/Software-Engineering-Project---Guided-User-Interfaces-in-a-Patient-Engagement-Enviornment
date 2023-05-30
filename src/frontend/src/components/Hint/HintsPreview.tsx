import React, { useEffect, useState } from 'react';
import {Hints as IntroJSHints, Hint as IntroJSHint} from 'intro.js-react';
import { HintElement } from './HintElement';
import { HintsIntroJSProps } from '../../structures/Entities';
import { Card } from 'react-bootstrap';

const HintsPreview: React.FC<HintsIntroJSProps> = ({ hint, language, showHits, setShowHits }) => {
    const [introHints, setIntroHints] = useState<IntroJSHint[]>([]);
    const previewDummyId = "id"
  
    useEffect(() => {
      if (hint && hint.hints) {
        const newIntroHints = hint.hints.map((hint: HintElement, index) => ({
          element: '#' + previewDummyId + '-' + index,
          hint: hint.description[language],
          hintPosition: hint.position,
        }));
        setIntroHints(newIntroHints);
      }
    }, [hint, language]);

    function onClose(): void {
      setShowHits(false);
    }
  
    return (
      <>
        <IntroJSHints enabled={showHits} hints={introHints} onClose={onClose}/>
        {hint && hint.hints && (
          hint.hints.map((hint: HintElement, index) => {
          return(
            <>
            <div key={index} id={previewDummyId+'-'+index}>
              <Card>
                <Card.Title>{hint["element-selector"]}</Card.Title>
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

export default HintsPreview;