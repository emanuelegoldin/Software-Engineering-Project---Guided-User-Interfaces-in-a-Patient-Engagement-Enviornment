import React from 'react';
import { Routes ,Route } from 'react-router-dom';
import EditHintPage from './pages/Hints/EditHintPage';
import AddHintForm from "./pages/Hints/AddHintForm";

const App = () => {
  return (
      <Routes>
          <Route path="/addHint" element={<AddHintForm/>} />
          <Route path="/editHint" element={<EditHintPage/>} />
      </Routes>
  );
};

export default App;
