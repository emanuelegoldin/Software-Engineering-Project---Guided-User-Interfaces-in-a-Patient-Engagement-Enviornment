import React from 'react';
import ReactDOM from 'react-dom/client';
import './index.css';
import {createBrowserRouter, RouterProvider,} from "react-router-dom";
import reportWebVitals from "./reportWebVitals";
import CreateWorkflow from "./pages/Workflow/CreateWorkflow";
import EditWorkflow from "./pages/Workflow/EditWorkflow";
import StarterPage from './pages/StarterPage/starterPage';
import CreateHint from './pages/Hints/CreateHint';
import EditHint from './pages/Hints/EditHint';

const root = ReactDOM.createRoot(
    document.getElementById('root') as HTMLElement
);

const router = createBrowserRouter([
    {
        path: "/",
        element: <StarterPage/>,
    },
    {
        path: "/createWorkflow",
        element: <CreateWorkflow/>,
    },
    {
        path: "/editWorkflow",
        element: <EditWorkflow/>,
    },
    {
        path: "/createHint",
        element: <CreateHint/>,
    },
    {
        path: "/editHint",
        element: <EditHint/>,
    }
]);

root.render(
    <React.StrictMode>
        <RouterProvider router={router}/>
    </React.StrictMode>
);


// If you want to start measuring performance in your app, pass a function
// to log results (for example: reportWebVitals(console.log))
// or send to an analytics endpoint. Learn more: https://bit.ly/CRA-vitals
reportWebVitals();
