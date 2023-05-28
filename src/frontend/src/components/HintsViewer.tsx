import React, { useEffect, useState } from 'react';
import {Hints as IntroJSHints, Hint as IntroJSHint} from 'intro.js-react';
import { HintElement } from './Hint/HintElement';
import { HintsIntroJSProps } from './Entity';

const HintsViewer: React.FC<HintsIntroJSProps> = ({ hint }) => {
    const [introHints, setIntroHints] = useState<IntroJSHint[]>([]);
  
    useEffect(() => {
      if (hint && hint.hints) {
        const newIntroHints = hint.hints.map((hint: HintElement) => ({
          element: '#'+hint["element-selector"],
          hint: hint.description['en'],
          hintPosition: hint.position,
        }));
        setIntroHints(newIntroHints);
      }
    }, [hint]);
  
    return (
      <>
        <IntroJSHints enabled={true} hints={introHints} />
        {hint && hint.hints && hint.hints.map((hint: HintElement) => (
          <div key={hint["element-selector"]} id={hint["element-selector"]}>
            Dummy Element
          </div>
        ))}
      </>
    );
  };

export default HintsViewer;