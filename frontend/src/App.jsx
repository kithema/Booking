import React, { useState } from 'react';
import { BrowserRouter as Router, Route, Routes, Navigate } from 'react-router-dom';
import Login from './components/Login';
import Register from './components/Register';
import Analytics from './components/Analytics';
import Bookings from './components/Bookings';
import Layout from './components/Layout';

function App() {
  const [token, setToken] = useState(localStorage.getItem('token'));

  const logout = () => {
    localStorage.removeItem('token');
    setToken(null);
  };

  const ProtectedRoute = ({ children }) => {
    return token ? (
      <Layout logout={logout}>
        {children}
      </Layout>
    ) : (
      <Navigate to="/login" />
    );
  };

  return (
    <Router>
      <Routes>
        <Route path="/register" element={<Register />} />
        <Route path="/login" element={<Login setToken={setToken} />} />

        <Route
          path="/analytics"
          element={<ProtectedRoute><Analytics /></ProtectedRoute>}
        />
        <Route
          path="/bookings"
          element={<ProtectedRoute><Bookings /></ProtectedRoute>}
        />

        <Route path="*" element={<Navigate to={token ? "/analytics" : "/login"} />} />
      </Routes>
    </Router>
  );
}

export default App;