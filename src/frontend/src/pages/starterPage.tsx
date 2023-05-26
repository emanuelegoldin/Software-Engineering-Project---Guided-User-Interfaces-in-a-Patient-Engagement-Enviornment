import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import ElementList from '../components/FullPage';
import SmallPage from '../components/SmallPage';
import { Workflow } from '../Workflow';
import { Hint } from '../components/Hint/Hint';
import axios, { AxiosResponse } from 'axios';
import { DocumentInfo } from '../components/Entity';
import { getAllHintsEndpoint, getAllWorkflowsInfoEndpoint } from '../structures/Endpoints';


const StarterPage: React.FC = () => {
    const navigate = useNavigate();

    const handleRedirect = (path: string) => {
        navigate(path);
    };

    const [width, setWidth] = useState(window.innerWidth);
    const breakpoint = 768;

    const [workflows, setWorkflows] = useState<DocumentInfo[]>([]);
    const [hints, setHints] = useState<DocumentInfo[]>([]);

    useEffect(() => {
        const handleWindowResize = () => setWidth(window.innerWidth);
        window.addEventListener('resize', handleWindowResize);

        return () => window.removeEventListener('resize', handleWindowResize);
    }, []);

    useEffect(() => {
        const fetchWorkflows = async () => {
        try {
            const response: AxiosResponse<DocumentInfo[]> = await axios.get(getAllWorkflowsInfoEndpoint);
            setWorkflows(response.data);
        } catch (error) {
            console.error('Error fetching workflows:', error);
        }
        };
        fetchWorkflows();
    }, [width]);

    useEffect(() => {
        const fetchHints = async () => {
        try {
            const response: AxiosResponse<DocumentInfo[]> = await axios.get(getAllHintsEndpoint);
            setHints(response.data);
        } catch (error) {
            console.error('Error fetching Hints:', error);
        }
        };

    fetchHints();
    },[workflows, width])
 
    return (
        <>
        {width < breakpoint ? (
            <SmallPage workflows={workflows} hints={hints}/>
        ) : (
            <ElementList workflows={workflows} hints={hints}/>
        )}
        </>
    );
};

export default StarterPage;
