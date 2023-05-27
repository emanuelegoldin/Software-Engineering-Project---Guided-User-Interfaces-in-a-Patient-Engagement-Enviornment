import { Routes ,Route } from 'react-router-dom';
import EditHintPage from './pages/Hints/EditHintPage';
import AddHintForm from "./pages/Hints/AddHintForm";
import CreateWorkflow from "./CreateWorkflow";
import StarterPage from "./pages/starterPage";

import "intro.js/introjs.css";
import "./App.css";
import EditWorkflowComponent from './EditWorkflow';

const App = () => {
  return (
      <Routes>
          <Route path="/" element={<StarterPage/>} />
          <Route path="/createHint" element={<AddHintForm/>} />
          <Route path="/editHint" element={<EditHintPage/>} />
          <Route path="/createWorkflow" element={<CreateWorkflow/>} />
          <Route path="/editWorkflow" element={<EditWorkflowComponent/>} />
      </Routes>
  );
};

export default App;
