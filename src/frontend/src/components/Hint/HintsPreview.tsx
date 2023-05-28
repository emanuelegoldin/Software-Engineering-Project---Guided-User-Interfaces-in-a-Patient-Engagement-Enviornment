import React, { useEffect, useState } from 'react';
import {Hints as IntroJSHints, Hint as IntroJSHint} from 'intro.js-react';
import { HintElement } from './HintElement';
import { HintsIntroJSProps } from '../../structures/Entities';

const HintsPreview: React.FC<HintsIntroJSProps> = ({ hint }) => {
    const [introHints, setIntroHints] = useState<IntroJSHint[]>([]);
  
    useEffect(() => {
      if (hint && hint.hints) {
        const newIntroHints = hint.hints.map((hint: HintElement) => ({
          element: hint.elementSelector,
          hint: hint.description['en'],
          hintPosition: hint.position,
        }));
        setIntroHints(newIntroHints);
      }
    }, [hint]);
  
    return (
      <>
        <IntroJSHints enabled={true} hints={introHints} />
      </>
    );
  };

export default HintsPreview;