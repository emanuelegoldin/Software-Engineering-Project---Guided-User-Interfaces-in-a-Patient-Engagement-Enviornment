import React, {useEffect, useState} from 'react';
import DesktopPage from '../../components/DesktopPage';
import MobilePage from '../../components/MobilePage';
import axios from 'axios';
import {DocumentInfo} from '../../structures/Entities';
import {getAllHintsInfoEndpoint, getAllWorkflowsInfoEndpoint} from '../../structures/Endpoints';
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
        const endpoints = [getAllWorkflowsInfoEndpoint, getAllHintsInfoEndpoint]
        Promise.all(endpoints.map(async (endpoint) => await axios.get<DocumentInfo[]>(endpoint))).then(([wf, hints]) => {
            setWorkflows(wf.data);
            setHints(hints.data);
        }).catch((error) => {
            console.log(error);
        });
    }, [workflows, hints]);

    if (workflows.length === 0 || hints.length === 0) {
        return (<div>Loading...</div>)
    }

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
