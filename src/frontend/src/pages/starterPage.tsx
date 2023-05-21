import React from 'react';
import { useNavigate } from 'react-router-dom';


const StarterPage: React.FC = () => {
    const navigate = useNavigate();

    const handleRedirect = (path: string) => {
        navigate(path);
    };

    return (
        <div>
            <h1>Home</h1>
            <form>
                {/* Form fields go here */}
            </form>
            <div>
                <button
                    type="button"
                    className="btn btn-primary"
                    onClick={() => handleRedirect('/createWorkflow')}
                >
                    Create Workflow
                </button>
                <button
                    type="button"
                    className="btn btn-secondary"
                    onClick={() => handleRedirect('/editWorkflow')}
                >
                    Edit Workflow
                </button>
                <button
                    type="button"
                    className="btn btn-info"
                    onClick={() => handleRedirect('/createHint')}
                >
                    Create Hint
                </button>
                <button
                    type="button"
                    className="btn btn-info"
                    onClick={() => handleRedirect('/editHint')}
                >
                    Edit Hint
                </button>
                <button
                    type="button"
                    className="btn btn-info"
                    onClick={() => handleRedirect('/showAllWorkflows')}
                >
                    Show all Workflows
                </button>
                <button
                    type="button"
                    className="btn btn-info"
                    onClick={() => handleRedirect('/showAllHints')}
                >
                    Show all Hints
                </button>
            </div>
        </div>
    );
};

export default StarterPage;
