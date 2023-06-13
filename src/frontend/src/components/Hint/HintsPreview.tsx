import React, { useEffect, useState } from 'react';
import {Hints as IntroJSHints, Hint as IntroJSHint} from 'intro.js-react';
import { IntroJSPreviewProps, PreviewElement, previewDummyId } from '../../structures/Entities';

const HintsPreview: React.FC<IntroJSPreviewProps> = ({ elements, language, enable, setEnable }) => {
    const [introHints, setIntroHints] = useState<IntroJSHint[]>([]);
  
    useEffect(() => {
      if (elements) {
        const newIntroHints = elements.map((hint: PreviewElement, index) => ({
          element: '#' + previewDummyId + '-' + index,
          hint: '<h1 class="introjs-tooltip-title">' + hint.title[language] + '</h1>' + hint.description[language],
          hintPosition: hint.position,
        }));
        setIntroHints(newIntroHints);
      }
    }, [elements, language]);

    function onClose(): void {
      setEnable(false);
    }
  
    return (
      <>
        <IntroJSHints enabled={enable} hints={introHints} onClose={onClose}/>
      </>
    );
  };

export default HintsPreview;
