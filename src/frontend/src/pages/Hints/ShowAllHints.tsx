import React, { useEffect, useState } from 'react';
import axios, { AxiosResponse } from 'axios';
import { HintElement } from '../../components/Hint/HintElement';

type HintId = {"page-location":string, "start-element-click": string};

type Hints = {
  _id?: string;
  hints: HintElement[];
  id: {
      "page-location": string;
      "start-element-click": string;
  };
  type: string;
  "hints-description": {
      [key: string]: string;
  };
}

const HintsPage = () => {
  const [hints, setHints] = useState<Hints[]>([]);
  const [expandedHintId, setExpandedHintId] = useState<HintId | null>(null);

  useEffect(() => {
    const fetchHints = async () => {
      try {
        const response: AxiosResponse<Hints[]> = await axios.get('http://localhost:8080/getAllHints');
        setHints(response.data);
      } catch (error) {
        console.error('Error fetching Hints:', error);
      }
    };

    fetchHints();
  }, []);

  const handleHintClick = (HintId: HintId) => {
    setExpandedHintId(HintId === expandedHintId ? null : HintId);
  };

  return (
    <div className='container'>
      <h1>Hint List</h1>
      {hints.map((hint) => (
        <div className='Hint-item' onClick={() => handleHintClick(hint.id)}>
          <p>{hint.id['page-location']}</p>
        {expandedHintId === hint.id && (
          <div>
            <p>{hint['hints-description']["en"]}</p>
          </div>
        )}
      </div>
      ))}
    </div>
  );
};

export default HintsPage;