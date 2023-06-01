import React, { useEffect, useState } from 'react';
import DesktopPage from '../../components/DesktopPage';
import MobilePage from '../../components/MobilePage';
import axios from 'axios';
import { DocumentInfo } from '../../structures/Entities';
import { getAllHintsInfoEndpoint, getAllWorkflowsInfoEndpoint } from '../../structures/Endpoints';
import "intro.js/introjs.css";
import "./starterPage.css";

const StarterPage: React.FC = () => {

    const [width, setWidth] = useState(window.innerWidth);
    const breakpoint = 768;
    const [workflows, setWorkflows] = useState<DocumentInfo[]>([]);
    const [hints, setHints] = useState<DocumentInfo[]>([]);

    useEffect(() => {
        const handleWindowResize = () => setWidth(window.innerWidth);
        window.addEventListener('resize', handleWindowResize);

        return () => window.removeEventListener('resize', handleWindowResize);
    }, [width]);

    useEffect(() => {
        getWorkflowsAndHints();
    }, [workflows, hints]);

    const getWorkflowsAndHints = async () => {
        const endpoints = [getAllWorkflowsInfoEndpoint, getAllHintsInfoEndpoint]
        Promise.all(endpoints.map(async (endpoint) => await axios.get<DocumentInfo[]>(endpoint))).then(([workflows, hints] )=> {
            setWorkflows(workflows.data);
            setHints(hints.data);
        }).catch((error) => {
            console.log(error);
        });
    };
 
    return (
        <>
        {width < breakpoint ? (
            <MobilePage workflows={workflows} hints={hints}/>
        ) : (
            <DesktopPage workflows={workflows} hints={hints}/>
        )}
        </>
    );
};

export default StarterPage;
