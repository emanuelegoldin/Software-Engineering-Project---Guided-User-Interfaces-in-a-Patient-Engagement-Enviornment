import { Routes ,Route } from 'react-router-dom';
import CreateWorkflow from "./pages/Workflow/CreateWorkflow";
import StarterPage from "./pages/starterPage";
import CreateHint from "./pages/Hints/CreateHint";
import EditHint from "./pages/Hints/EditHint";

import "intro.js/introjs.css";
import "./App.css";
import EditWorkflowComponent from './pages/Workflow/EditWorkflow';

const App = () => {
  return (
      <Routes>
          <Route path="/" element={<StarterPage/>} />
          <Route path="/createHint" element={<CreateHint/>} />
          <Route path="/editHint" element={<EditHint/>} />
          <Route path="/createWorkflow" element={<CreateWorkflow/>} />
          <Route path="/editWorkflow" element={<EditWorkflowComponent/>} />
      </Routes>
  );
};

export default App;
