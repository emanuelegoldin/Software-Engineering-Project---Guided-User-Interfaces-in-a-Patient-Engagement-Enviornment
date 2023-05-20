import React from 'react';
import { Routes ,Route } from 'react-router-dom';
import AddHintPage from './pages/AddHintPage';
import EditHintPage from './pages/EditHintPage';

const App = () => {
  return (
      <Routes>
          <Route path="/addHint" element={<AddHintPage/>} />
          <Route path="/editHint" element={<EditHintPage/>} />
      </Routes>
  );
};

export default App;
