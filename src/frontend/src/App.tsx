import React from 'react';
import { Routes ,Route } from 'react-router-dom';
import EditHintPage from './pages/Hints/EditHintPage';
import AddHintForm from "./pages/Hints/AddHintForm";
import CreateWorkflow from "./CreateWorkflow";
import StarterPage from "./pages/starterPage";
import WorkflowsPage from "./pages/Workflows/ShowAllWorkflows";
import HintsPage from "./pages/Hints/ShowAllHints";

const App = () => {
  return (
      <Routes>
          <Route path="/" element={<StarterPage/>} />
          <Route path="/createHint" element={<AddHintForm/>} />
          <Route path="/editHint" element={<EditHintPage/>} />
          <Route path="/createWorkflow" element={<CreateWorkflow/>} />
          <Route path="/showAllWorkflows" element={<WorkflowsPage/>} />
          <Route path="/showAllHints" element={<HintsPage/>} />
      </Routes>
  );
};

export default App;
