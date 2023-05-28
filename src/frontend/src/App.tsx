import React from 'react';
import { Routes ,Route } from 'react-router-dom';
import CreateWorkflow from "./CreateWorkflow";
import StarterPage from "./pages/starterPage";
import CreateHint from "./pages/Hints/CreateHint";
import EditHint from "./pages/Hints/EditHint";

const App = () => {
  return (
      <Routes>
          <Route path="/" element={<StarterPage/>} />
          <Route path="/createHint" element={<CreateHint/>} />
          <Route path="/editHint" element={<EditHint/>} />
          <Route path="/createWorkflow" element={<CreateWorkflow/>} />
      </Routes>
  );
};

export default App;
